# Upgrading to 4.0

Version 4.0.0 of the webhook and its Helm chart is a security release. It changes how the webhook gets Infoblox credentials and how it connects to Infoblox, and some 3.x configurations stop working. This guide walks you through the upgrade.

Related documents: [Infoblox TLS Certificates](infoblox-tls.md), [Security Model](security-model.md), [README](../README.md).

- [Why 4.0 Is a Breaking Release](#why-40-is-a-breaking-release)
- [What Changed](#what-changed)
- [Am I Affected?](#am-i-affected)
- [Upgrade Steps](#upgrade-steps)
  - [Step 1: Take an Inventory](#step-1-take-an-inventory)
  - [Step 2: Move Credentials From the hostPath File to a Secret](#step-2-move-credentials-from-the-hostpath-file-to-a-secret)
  - [Step 3: Make the Infoblox Certificate Verifiable](#step-3-make-the-infoblox-certificate-verifiable)
  - [Step 4: Update Your Helm Values](#step-4-update-your-helm-values)
  - [Step 5: Update Your Issuers](#step-5-update-your-issuers)
  - [Step 6: Upgrade the Chart](#step-6-upgrade-the-chart)
  - [Step 7: Verify Certificate Issuance](#step-7-verify-certificate-issuance)
  - [Step 8: Clean Up](#step-8-clean-up)
- [New Error Messages](#new-error-messages)
- [Running the Image Without the Helm Chart](#running-the-image-without-the-helm-chart)
- [Rolling Back](#rolling-back)

## Why 4.0 Is a Breaking Release

In 3.x and earlier, an Issuer with `getUserFromVolume: true` made the webhook read the platform's Infoblox credentials from the node, for any challenge. The same Issuer also chose the Infoblox host, port and TLS settings, and TLS verification was off by default. So anyone who could create a namespaced `Issuer`, for example a user with the built-in `edit` role in one namespace, could make the webhook send the platform's Infoblox username and password to a server they control.

Version 4.0 closes this:

- Platform credentials are only used when cert-manager allows "ambient" credentials for the issuer. By default that means `ClusterIssuer`s only.
- Platform credentials are only sent to the host, port and WAPI version the operator pins in the chart values.
- TLS verification of the Infoblox server is on by default.

Upgrade every 3.x installation, and treat the Infoblox account as possibly exposed if untrusted users could create Issuers in your cluster: rotate its password after you upgrade.

This issue was reported privately by ozgun kultekin of wakefield ([wakefield.co](https://wakefield.co)). Thank you.

## What Changed

| Area                        | 3.x                                                                                                       | 4.0                                                                                                                                                   |
| --------------------------- | --------------------------------------------------------------------------------------------------------- | ----------------------------------------------------------------------------------------------------------------------------------------------------- |
| Platform credentials source | JSON file on each node, mounted with `secretVolume.hostPath`                                              | Kubernetes Secret in the webhook namespace, set with `infoblox.credentials.existingSecret`. `secretVolume.hostPath` is removed and fails the install. |
| Who can use them            | Any Issuer or ClusterIssuer with `getUserFromVolume: true`                                                | Only issuers cert-manager allows ambient credentials for: `ClusterIssuer`s by default                                                                 |
| Infoblox host               | Always taken from the Issuer                                                                              | Pinned by the operator with `infoblox.host`. Required for platform credentials, recommended always.                                                   |
| DNS view                    | Always taken from the Issuer                                                                              | Can be pinned with `infoblox.view`                                                                                                                    |
| TLS verification            | Off unless the Issuer set `sslVerify: true`                                                               | On by default (`infoblox.sslVerify: true`). Custom CAs through `infoblox.caBundle`.                                                                   |
| `sslVerify` in the Issuer   | Any value                                                                                                 | Must match the chart value when `getUserFromVolume` is used                                                                                           |
| Secret refs and volume      | Secret refs silently won when both were set                                                               | Setting both is an error. Setting only one of the two refs is an error.                                                                               |
| Host, port, version values  | Not validated                                                                                             | Must be a hostname or IP, a TCP port, and a version such as `2.10`                                                                                    |
| Logging                     | Verbosity 4 hard-coded in the image; Infoblox username logged                                             | Verbosity set with the `logLevel` chart value (default 2); username no longer logged                                                                  |
| Image                       | CA roots downloaded at build time; entrypoint `/webhook -v=4`; runs as root unless the pod says otherwise | CA roots from the digest-pinned build image; entrypoint `/webhook`; runs as UID 65534 by default                                                      |
| NetworkPolicy               | Selected the `default` namespace for API server access, which does not work on most clusters              | Takes the API server and Infoblox CIDRs explicitly; fails to render if they are missing                                                               |
| Resources                   | None set                                                                                                  | Requests 25m CPU and 64Mi memory, limit 256Mi memory                                                                                                  |
| `helm test` pod             | `curlimages/curl:latest`, `curl -k`, no security context                                                  | Pinned by digest, verifies the webhook's CA, runs with the chart's security contexts                                                                  |

## Am I Affected?

You need to act if any of these are true:

- You set `secretVolume.hostPath` in your chart values. The 4.0 chart refuses to install until you move to a Secret.
- Any Issuer or ClusterIssuer sets `getUserFromVolume: true`.
- Any Issuer leaves `sslVerify` out or sets it to `false`, and the Infoblox grid's certificate is not issued by a public CA. Those challenges fail until the webhook can verify the certificate.
- You use the NetworkPolicy (`networkPolicy.enabled: true`).
- You run the image without the Helm chart.

If you only use per-issuer Secret credentials, and your grid has a certificate from a public CA, the upgrade needs no changes. You should still pin `infoblox.host`.

## Upgrade Steps

Do these steps in order. Steps 1 to 5 can be done while 3.x is still running.

### Step 1: Take an Inventory

List every issuer that uses this webhook, with the settings that matter for the upgrade:

```sh
kubectl get issuers,clusterissuers -A -o json | jq -r '
  .items[]
  | . as $i
  | .spec.acme.solvers[]?
  | select(.dns01.webhook.solverName == "infoblox-wapi")
  | .dns01.webhook.config as $c
  | [$i.kind, ($i.metadata.namespace // "-"), $i.metadata.name,
     "getUserFromVolume=\($c.getUserFromVolume // false)",
     "sslVerify=\($c.sslVerify // "unset")",
     "host=\($c.host // "-")", "view=\($c.view // "-")"]
  | @tsv'
```

Write down:

- every namespaced `Issuer` with `getUserFromVolume=true`. These stop working in 4.0 (see [step 5](#step-5-update-your-issuers)).
- every distinct `host`. With platform credentials, all issuers must use the same host.
- every issuer with `sslVerify=unset` or `sslVerify=false`.

Also save your current chart values:

```sh
helm -n cert-manager get values cert-manager-webhook -o yaml > webhook-values-3x.yaml
```

### Step 2: Move Credentials From the hostPath File to a Secret

Skip this step if you did not use `secretVolume.hostPath`.

The 3.x file looked like this. The webhook used the values exactly as written. (The 3.x README said they had to be base64 encoded, but the webhook never decoded them, so a working file contains the plain values.)

```json
{
  "username": "infoblox-user",
  "password": "infoblox-password"
}
```

Copy the file from a node to your workstation, then create the Secret in the namespace the webhook runs in. Writing the values to files first keeps the password out of your shell history and the process list:

```sh
jq -j .username secrets.json > username
jq -j .password secrets.json > password
kubectl -n cert-manager create secret generic infoblox-credentials \
  --from-file=username=./username \
  --from-file=password=./password
rm -f username password secrets.json
```

If you plan to rotate the Infoblox password after the upgrade (recommended, see [Why 4.0 Is a Breaking Release](#why-40-is-a-breaking-release)), you can create the Secret with the new password now and change it in Infoblox at the same time as the upgrade.

### Step 3: Make the Infoblox Certificate Verifiable

Check what certificate the grid presents:

```sh
openssl s_client -connect infoblox.mycompany.com:443 -servername infoblox.mycompany.com </dev/null 2>/dev/null \
  | openssl x509 -noout -subject -issuer -ext subjectAltName -dates
```

Check three things:

1. **Who issued it.** If the issuer is a public CA, there is nothing to configure. If it is self-signed or from an internal CA, the webhook needs that CA.
2. **The names it covers.** The host you set in `infoblox.host` must appear in the subject alternative names. If you connect by IP address, the IP must be in the certificate.
3. **The dates.** An expired certificate fails verification.

[Infoblox TLS Certificates](infoblox-tls.md) covers each case:

- Give the webhook the CA in a ConfigMap you create by hand.
- Let trust-manager (from the cert-manager project) build and update the CA bundle.
- Use cert-manager itself to issue the grid's certificate from your internal CA, so you control both sides.

### Step 4: Update Your Helm Values

Start from your 3.x values and:

1. Remove `secretVolume.hostPath`.
2. Add the `infoblox` section.
3. If you use the NetworkPolicy, add the CIDRs.

Before:

```yaml
groupName: acme.mycompany.com
secretVolume:
  hostPath: /etc/secrets/secrets.json
networkPolicy:
  enabled: true
  egressRules:
    - to:
        - ipBlock:
            cidr: 10.20.30.40/32
      ports:
        - protocol: TCP
          port: 443
```

After:

```yaml
groupName: acme.mycompany.com

infoblox:
  host: infoblox.mycompany.com # the host every issuer used, from step 1
  view: default # optional, pins the DNS view
  credentials:
    existingSecret: infoblox-credentials
  # Only if the grid's certificate is not from a public CA (step 3):
  caBundle:
    configMap:
      name: infoblox-ca
      key: ca.crt

networkPolicy:
  enabled: true
  infobloxCIDRs:
    - 10.20.30.40/32
  apiServer:
    # kubectl get endpointslices -n default -l kubernetes.io/service-name=kubernetes
    cidrs:
      - 192.168.1.10/32
```

Check that the new values render before you upgrade:

```sh
helm template cert-manager-webhook cert-manager-webhook-infoblox-wapi/cert-manager-webhook-infoblox-wapi \
  --version 4.0.0 -n cert-manager -f webhook-values-4x.yaml > /dev/null
```

### Step 5: Update Your Issuers

Work through the list from step 1.

**ClusterIssuers with `getUserFromVolume: true`** keep working, as long as:

- `host`, `port` and `version` are left out or equal the chart values. The simplest change is to remove them.
- `view` is left out or equals `infoblox.view`, if you set it.
- `sslVerify` is left out or equals `infoblox.sslVerify`. Remove `sslVerify: false`.

```yaml
config:
  getUserFromVolume: true
```

**Namespaced Issuers with `getUserFromVolume: true`** stop working. Choose one of:

1. **Recommended:** replace them with a shared `ClusterIssuer` that uses the platform credentials, and point the namespace's Certificates and Ingress annotations at it (`issuerRef.kind: ClusterIssuer`, or the `cert-manager.io/cluster-issuer` annotation).
2. Give the namespace its own Infoblox account: a Secret in that namespace, a Role and RoleBinding that let the webhook read it, and `usernameSecretRef` / `passwordSecretRef` in the Issuer. See [Per-Issuer Secret Credentials](../README.md#per-issuer-secret-credentials).
3. Only if every namespace in the cluster belongs to the same trusted team: run cert-manager with `--issuer-ambient-credentials` so namespaced Issuers may use ambient credentials. With the cert-manager Helm chart:

   ```yaml
   extraArgs:
     - --issuer-ambient-credentials
   ```

   This lets every namespaced Issuer use the platform credentials again (still only against the pinned host). Do not do this in a cluster shared between teams.

**Issuers with `sslVerify: false`** fail when the webhook uses platform credentials. Remove the setting once step 3 is done. Issuers that use their own Secret credentials may keep `sslVerify: false`, but should not.

### Step 6: Upgrade the Chart

```sh
helm repo update
helm -n cert-manager upgrade cert-manager-webhook \
  cert-manager-webhook-infoblox-wapi/cert-manager-webhook-infoblox-wapi \
  --version 4.0.0 -f webhook-values-4x.yaml
```

Then check that the webhook is running and that its built-in test passes:

```sh
kubectl -n cert-manager rollout status deploy/cert-manager-webhook-infoblox-wapi
helm -n cert-manager test cert-manager-webhook --logs
```

The webhook logs its pinned settings at startup:

```sh
kubectl -n cert-manager logs deploy/cert-manager-webhook-infoblox-wapi | grep 'Operator configuration'
```

### Step 7: Verify Certificate Issuance

Issue a test certificate from each issuer you changed. The Let's Encrypt staging server avoids production rate limits:

```yaml
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: infoblox-v4-test
  namespace: cert-manager
spec:
  dnsNames:
    - v4-test.mycompany.com
  issuerRef:
    name: letsencrypt-staging
    kind: ClusterIssuer
  secretName: infoblox-v4-test-tls
```

```sh
kubectl apply -f infoblox-v4-test.yaml
kubectl -n cert-manager wait certificate/infoblox-v4-test --for=condition=Ready --timeout=10m
```

If it does not become ready, read the challenge status. Errors from the webhook appear there:

```sh
kubectl get challenges -A
kubectl -n cert-manager describe challenge <name>
```

See [New Error Messages](#new-error-messages) for what each error means. To check an existing certificate end to end, renew it with [cmctl](https://cert-manager.io/docs/reference/cmctl/):

```sh
cmctl renew -n <namespace> <certificate-name>
```

Delete the test certificate when you are done:

```sh
kubectl -n cert-manager delete certificate infoblox-v4-test
kubectl -n cert-manager delete secret infoblox-v4-test-tls
```

### Step 8: Clean Up

1. Delete the credentials file (`/etc/secrets/secrets.json` or whatever `secretVolume.hostPath` pointed at) from every node.
2. Rotate the Infoblox account's password if untrusted users could create Issuers while 3.x was running, and update the Secret:

   ```sh
   kubectl -n cert-manager create secret generic infoblox-credentials \
     --from-file=username=./username --from-file=password=./password \
     --dry-run=client -o yaml | kubectl apply -f -
   ```

   The webhook reads the mounted Secret on every challenge, so it picks up the new password once the kubelet updates the mount (usually within a minute or two). No restart is needed.
3. Review the Infoblox audit log for WAPI logins by the platform account from unexpected addresses.

## New Error Messages

These appear in the Challenge status (`kubectl describe challenge`) and in the webhook log.

| Error                                                                                                               | Meaning and fix                                                                                                                                |
| ------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------- |
| `getUserFromVolume uses the platform's Infoblox credentials, which cert-manager only allows for ClusterIssuers ...` | A namespaced Issuer asked for platform credentials. Use a ClusterIssuer or the namespace's own Secret ([step 5](#step-5-update-your-issuers)). |
| `getUserFromVolume requires the webhook operator to set infoblox.host ...`                                          | Set `infoblox.host` in the chart values.                                                                                                       |
| `platform credentials are not mounted ...`                                                                          | Set `infoblox.credentials.existingSecret` and check that the Secret exists in the webhook namespace.                                           |
| `host in the issuer config does not match the Infoblox host pinned ...`                                             | Remove `host` from the Issuer, or make it equal to `infoblox.host`. The same applies to `port`, `version` and `view`.                          |
| `sslVerify cannot be changed in the issuer config when getUserFromVolume is used ...`                               | Remove `sslVerify` from the Issuer.                                                                                                            |
| `set either getUserFromVolume or usernameSecretRef/passwordSecretRef, not both`                                     | Keep one credential source.                                                                                                                    |
| `usernameSecretRef and passwordSecretRef must both be set`                                                          | Add the missing reference.                                                                                                                     |
| `x509: certificate signed by unknown authority`                                                                     | The webhook does not trust the grid's CA. See [Infoblox TLS Certificates](infoblox-tls.md).                                                    |
| `x509: certificate is valid for ..., not ...`                                                                       | The host does not match the grid certificate's names. Use a name that is in the certificate, or reissue it.                                    |
| Chart: `secretVolume.hostPath was removed in chart 4.0.0 ...`                                                       | See [step 2](#step-2-move-credentials-from-the-hostpath-file-to-a-secret) and [step 4](#step-4-update-your-helm-values).                       |
| Chart: `infoblox.credentials.existingSecret requires infoblox.host ...`                                             | Set `infoblox.host`.                                                                                                                           |
| Chart: `networkPolicy.enabled requires ...`                                                                         | Add `networkPolicy.infobloxCIDRs` and `networkPolicy.apiServer.cidrs`.                                                                         |

## Running the Image Without the Helm Chart

If you deploy the image with your own manifests, apply the same changes the chart makes:

- The entrypoint is now `/webhook` with no flags. Pass `--v=2` (or another level) yourself if you want a specific verbosity; 3.x hard-coded `-v=4`.
- The image runs as UID and GID 65534 unless your pod sets otherwise.
- Operator settings are environment variables:

  | Variable                   | Purpose                                                            | Default                     |
  | -------------------------- | ------------------------------------------------------------------ | --------------------------- |
  | `INFOBLOX_HOST`            | Pins the grid host. Required for platform credentials.             | none                        |
  | `INFOBLOX_PORT`            | Pinned port. Only with `INFOBLOX_HOST`.                            | `443`                       |
  | `INFOBLOX_WAPI_VERSION`    | Pinned WAPI version. Only with `INFOBLOX_HOST`.                    | `2.10`                      |
  | `INFOBLOX_VIEW`            | Pins the DNS view.                                                 | none                        |
  | `INFOBLOX_SSL_VERIFY`      | `true` or `false`.                                                 | `true`                      |
  | `INFOBLOX_CA_FILE`         | Path to a PEM CA bundle that replaces the public roots.            | none                        |
  | `INFOBLOX_CREDENTIALS_DIR` | Directory with `username` and `password` files (a mounted Secret). | `/etc/infoblox/credentials` |

- The webhook exits at startup if any of these are invalid, including a CA file it cannot read or parse.
- `/etc/secrets/creds.json` is no longer read.

## Rolling Back

`helm rollback` to a 3.x release brings back the vulnerability, so only roll back briefly to restore service while you fix the configuration. A 3.x release needs its old values: the hostPath file must still exist on the nodes, and issuers must set `host` again.
