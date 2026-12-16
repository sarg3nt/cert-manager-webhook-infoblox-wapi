<!--cspell:ignore mycompany dvcm Gracia sarg  -->
# Cert Manager Webhook for InfoBlox WAPI

[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/badge)](https://scorecard.dev/viewer/?uri=github.com/sarg3nt/cert-manager-webhook-infoblox-wapi)
[![CI](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/actions/workflows/ci.yml/badge.svg)](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/actions/workflows/ci.yml)
[![Helm](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/actions/workflows/helm.yml/badge.svg)](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/actions/workflows/helm.yml)
[![CodeQL](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/actions/workflows/codeql.yml/badge.svg)](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/actions/workflows/codeql.yml)
[![Trivy](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/actions/workflows/trivy.yml/badge.svg)](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/actions/workflows/trivy.yml)
[![Scorecard Analyzer](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/actions/workflows/scorecard.yml/badge.svg)](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/actions/workflows/scorecard.yml)  
[![Release](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/actions/workflows/release.yml/badge.svg)](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/actions/workflows/release.yml)
[![Monthly Release](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/actions/workflows/release-monthly.yml/badge.svg)](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/actions/workflows/release-monthly.yml)
[![Dependency Review](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/actions/workflows/dependency-review.yml/badge.svg)](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/actions/workflows/dependency-review.yml)
[![Dependabot Updates](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/actions/workflows/dependabot/dependabot-updates/badge.svg)](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/actions/workflows/dependabot/dependabot-updates)

An InfoBlox WAPI webhook for cert-manager.

This project provides a custom [ACME DNS01 Challenge Provider](https://cert-manager.io/docs/configuration/acme/dns01) as a webhook for [Cert Manager](https://cert-manager.io/). This webhook integrates Cert Manager with InfoBlox WAPI via its REST API. You can learn more about WAPI in this [PDF](https://www.infoblox.com/wp-content/uploads/infoblox-deployment-infoblox-rest-api.pdf).

This implementation is based on the [infoblox-go-client](https://github.com/infobloxopen/infoblox-go-client) library.

This project is a fork of <https://github.com/luisico/cert-manager-webhook-infoblox-wapi>, which was forked from
<https://github.com/cert-manager/webhook-example>.

> [!IMPORTANT]
> **Version 4.0.0 is a security release with breaking changes.** In 3.x and earlier, anyone who could create a namespaced `Issuer` could make the webhook send the platform's Infoblox credentials to a server of their choice. Version 4 closes this and changes how credentials and TLS are configured. If you are upgrading from 3.x, follow [Upgrading to 4.0](docs/upgrading-to-v4.md) before you upgrade.

- [Requirements](#requirements)
- [How Credentials Work](#how-credentials-work)
- [Installation](#installation)
  - [1. Install Cert Manager](#1-install-cert-manager)
  - [2. Create the Infoblox Credentials Secret](#2-create-the-infoblox-credentials-secret)
  - [3. Make Sure the Webhook Can Trust Infoblox](#3-make-sure-the-webhook-can-trust-infoblox)
  - [4. Install the Webhook](#4-install-the-webhook)
  - [5. Create Issuers](#5-create-issuers)
  - [Values](#values)
  - [OpenShift](#openshift)
- [Infoblox Credentials](#infoblox-credentials)
  - [Platform Credentials](#platform-credentials)
  - [Per-Issuer Secret Credentials](#per-issuer-secret-credentials)
- [Issuer Examples](#issuer-examples)
  - [ClusterIssuer Using Platform Credentials](#clusterissuer-using-platform-credentials)
  - [ClusterIssuer Using a Secret](#clusterissuer-using-a-secret)
  - [Namespaced Issuer Using the Team's Own Secret](#namespaced-issuer-using-the-teams-own-secret)
  - [Issuer Webhook Configuration Options](#issuer-webhook-configuration-options)
- [Creating Certificates](#creating-certificates)
  - [Manually](#manually)
  - [Ingress Annotations](#ingress-annotations)
  - [Setting a Default Issuer](#setting-a-default-issuer)
- [Further Documentation](#further-documentation)
- [Building](#building)
- [Contributions](#contributions)
- [License](#license)
- [Author](#author)

## Requirements

- InfoBlox GRID installation with WAPI 2.5 or above
- Helm v3
- Kubernetes 1.21+
- cert-manager 1.5+

> [!NOTE]
> Other versions might work, but have not been tested.

## How Credentials Work

The webhook needs an Infoblox account that can create and delete TXT records. It can get one in two ways:

- **Platform credentials** (recommended for a platform-managed setup). The operator who installs the chart mounts one Infoblox account into the webhook (from a Kubernetes Secret, a secrets manager through the Secrets Store CSI driver, or a file on the nodes) and pins the Infoblox host in the chart values. Only `ClusterIssuer`s can use these credentials, and the webhook only ever sends them to the pinned host.
- **Per-issuer Secret credentials.** Each `Issuer` or `ClusterIssuer` references its own Secret with `usernameSecretRef` and `passwordSecretRef`. The webhook reads the Secret from the Issuer's own namespace (or from cert-manager's cluster resource namespace for a `ClusterIssuer`), so a team can only use credentials it already owns.

Settings in the chart values (`infoblox.*`) are controlled by the operator. Settings in an Issuer's `config` are controlled by whoever can create the Issuer and are treated as untrusted. See the [security model](docs/security-model.md) for the details and a recommended multi-tenant setup.

## Installation

There are five steps:

1. [Install Cert Manager](#1-install-cert-manager)
2. [Create the Infoblox credentials Secret](#2-create-the-infoblox-credentials-secret)
3. [Make sure the webhook can trust Infoblox](#3-make-sure-the-webhook-can-trust-infoblox)
4. [Install the webhook](#4-install-the-webhook) (this plugin)
5. [Create Issuers](#5-create-issuers)

### 1. Install Cert Manager

Follow the [instructions](https://cert-manager.io/docs/installation/) to install Cert Manager.

### 2. Create the Infoblox Credentials Secret

For platform credentials, create the Secret in the namespace you will install the webhook into (`cert-manager` in these examples):

```sh
kubectl -n cert-manager create secret generic infoblox-credentials \
  --from-literal=username='YOUR_INFOBLOX_USER' \
  --from-literal=password='YOUR_INFOBLOX_PASSWORD'
```

To keep the credentials out of Kubernetes Secrets, or to keep using a file on the nodes, see [Platform Credentials](#platform-credentials). For per-issuer Secret credentials, see [Per-Issuer Secret Credentials](#per-issuer-secret-credentials).

### 3. Make Sure the Webhook Can Trust Infoblox

Since 4.0.0 the webhook verifies the Infoblox server's TLS certificate by default. If your grid's certificate comes from a public CA, there is nothing to do. If it is self-signed or issued by an internal CA, give the webhook that CA. [Infoblox TLS Certificates](docs/infoblox-tls.md) walks through each case, including using cert-manager and trust-manager to manage the CA bundle and the grid's certificate.

Check what the grid presents with:

```sh
openssl s_client -connect infoblox.mycompany.com:443 -servername infoblox.mycompany.com -showcerts </dev/null
```

### 4. Install the Webhook

At a minimum, set `groupName` to your own group name. For a platform-managed install also pin the Infoblox host and point the chart at the credentials Secret. Save this as `cert-manager-infoblox-values.yaml`:

```yaml
groupName: acme.mycompany.com

infoblox:
  host: infoblox.mycompany.com
  view: default
  credentials:
    existingSecret: infoblox-credentials
  # Only needed if the grid's certificate is not from a public CA.
  # caBundle:
  #   configMap:
  #     name: infoblox-ca

# Recommended: restrict where the webhook can connect.
# networkPolicy:
#   enabled: true
#   infobloxCIDRs: [10.20.30.40/32]
#   apiServer:
#     cidrs: [192.168.1.10/32]
```

Docker images are stored in GitHub's [ghcr.io](https://ghcr.io) registry, at [ghcr.io/sarg3nt/cert-manager-webhook-infoblox-wapi](https://ghcr.io/sarg3nt/cert-manager-webhook-infoblox-wapi).

Install from the public Helm chart:

```sh
helm repo add cert-manager-webhook-infoblox-wapi https://sarg3nt.github.io/cert-manager-webhook-infoblox-wapi
helm -n cert-manager install \
  cert-manager-webhook \
  cert-manager-webhook-infoblox-wapi/cert-manager-webhook-infoblox-wapi \
  -f cert-manager-infoblox-values.yaml
```

Or, from a checkout of this repository:

```sh
helm -n cert-manager install cert-manager-webhook charts/cert-manager-webhook-infoblox-wapi -f cert-manager-infoblox-values.yaml
```

The chart refuses to render settings that are unsafe or no longer supported (for example the moved `secretVolume.hostPath`, or platform credentials without `infoblox.host`) and explains what to change.

### 5. Create Issuers

See [Issuer Examples](#issuer-examples).

### Values

See [values.yaml](./charts/cert-manager-webhook-infoblox-wapi/values.yaml) for every value and its explanation.

| Name                                   | Description                                                                                                           | Default                                              |
| -------------------------------------- | --------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------- |
| groupName                              | API group for the webhook. Must be unique; use your own domain. Issuers reference it in `webhook.groupName`.          | `acme.mycompany.com`                                 |
| certManager.namespace                  | Namespace where cert-manager is deployed.                                                                             | `cert-manager`                                       |
| certManager.serviceAccountName         | Service account name of cert-manager.                                                                                 | `cert-manager`                                       |
| infoblox.host                          | Pins the Infoblox grid host, port and WAPI version for every challenge. Required with platform credentials.           | `""`                                                 |
| infoblox.port                          | Infoblox port. Used only when `infoblox.host` is set.                                                                 | `443`                                                |
| infoblox.wapiVersion                   | WAPI version. Used only when `infoblox.host` is set.                                                                  | `2.10`                                               |
| infoblox.view                          | Pins the DNS view for every challenge.                                                                                | `""`                                                 |
| infoblox.sslVerify                     | Verify the Infoblox TLS certificate.                                                                                  | `true`                                               |
| infoblox.caBundle.configMap.name / key | ConfigMap holding a PEM CA bundle for the Infoblox connection.                                                        | `""` / `ca.crt`                                      |
| infoblox.caBundle.secret.name / key    | Secret holding a PEM CA bundle (alternative to the ConfigMap).                                                        | `""` / `ca.crt`                                      |
| infoblox.credentials.existingSecret    | Secret in the release namespace with the platform credentials.                                                        | `""`                                                 |
| infoblox.credentials.usernameKey       | Key of the username in that Secret.                                                                                   | `username`                                           |
| infoblox.credentials.passwordKey       | Key of the password in that Secret.                                                                                   | `password`                                           |
| infoblox.credentials.hostPath.path     | File or directory on the nodes with the platform credentials. Read [hostPath](docs/security-model.md#hostpath) first. | `""`                                                 |
| infoblox.credentials.hostPath.type     | `File` (a 3.x `creds.json`) or `Directory` (`username`/`password` files or `creds.json`).                             | `File`                                               |
| infoblox.credentials.volume            | Any other volume source with the platform credentials, for example the Secrets Store CSI driver.                      | `{}`                                                 |
| networkPolicy.enabled                  | Create a NetworkPolicy limiting traffic to the Infoblox grid, the API server and DNS. Recommended.                    | `false`                                              |
| networkPolicy.infobloxCIDRs            | Infoblox grid CIDRs. Required when the NetworkPolicy is enabled.                                                      | `[]`                                                 |
| networkPolicy.apiServer.cidrs          | Kubernetes API server endpoint CIDRs. Required when the NetworkPolicy is enabled.                                     | `[]`                                                 |
| networkPolicy.apiServer.ports          | API server ports.                                                                                                     | `[443, 6443]`                                        |
| networkPolicy.dnsPeers                 | Peers allowed for DNS.                                                                                                | any namespace                                        |
| networkPolicy.ingressFrom              | Peers allowed to reach the webhook port. Empty allows any source.                                                     | `[]`                                                 |
| networkPolicy.egressRules              | Extra egress rules.                                                                                                   | `[]`                                                 |
| logLevel                               | Webhook log verbosity (klog `--v`).                                                                                   | `2`                                                  |
| image.repository                       | Image repository.                                                                                                     | `ghcr.io/sarg3nt/cert-manager-webhook-infoblox-wapi` |
| image.tag                              | Image tag.                                                                                                            | chart `appVersion`                                   |
| image.digest                           | Image digest; takes precedence over the tag.                                                                          | `""`                                                 |
| image.pullPolicy                       | Image pull policy.                                                                                                    | `IfNotPresent`                                       |
| rootCACertificate.duration             | Duration of the webhook's own root CA certificate.                                                                    | `43800h`                                             |
| servingCertificate.duration            | Duration of the webhook's serving certificate.                                                                        | `8760h`                                              |
| service.type                           | Service type.                                                                                                         | `ClusterIP`                                          |
| service.port                           | Webhook HTTPS port (Service and container). Use 1024 or higher on OpenShift.                                          | `443`                                                |
| podAnnotations                         | Annotations to add to the pod.                                                                                        | `{}`                                                 |
| podSecurityContext                     | Pod-level security context. See [OpenShift](#openshift).                                                              | see values.yaml                                      |
| containerSecurityContext               | Container-level security context.                                                                                     | see values.yaml                                      |
| resources                              | Container resources.                                                                                                  | requests 25m/64Mi, limit 256Mi                       |
| nodeSelector                           | Node selector.                                                                                                        | `{}`                                                 |
| tolerations                            | Tolerations.                                                                                                          | `[]`                                                 |
| affinity                               | Affinity.                                                                                                             | `{}`                                                 |
| topologySpreadConstraints              | Topology spread constraints.                                                                                          | `[]`                                                 |
| podDisruptionBudget.enabled            | Create a PodDisruptionBudget.                                                                                         | `false`                                              |
| tests.image.*                          | Image for `helm test`, pinned by digest.                                                                              | `curlimages/curl` 8.20.0                             |
| nameOverride                           | Partially override the chart name.                                                                                    | `""`                                                 |
| fullnameOverride                       | Fully override the chart full name.                                                                                   | `""`                                                 |
| secretVolume.hostPath                  | **Moved in 4.0.0** to `infoblox.credentials.hostPath.path`. Setting it fails the install.                             | `""`                                                 |

### OpenShift

On OpenShift, pod UIDs are automatically assigned from the namespace's UID range, so the hardcoded `runAsUser`, `runAsGroup`, and `fsGroup` values in the default `podSecurityContext` will conflict with the namespace's Security Context Constraints (SCC). Additionally, `seccompProfile` may not be supported depending on the SCC in use.

To deploy on OpenShift, override `podSecurityContext` in your values file to null out the fields that OpenShift manages:

```yaml
podSecurityContext:
  runAsNonRoot: true
  runAsUser: null
  runAsGroup: null
  fsGroup: null
  seccompProfile: null
```

If you prefer to disable the pod-level security context entirely and rely solely on the SCC:

```yaml
podSecurityContext: null
```

> [!NOTE]
> Setting `podSecurityContext: {}` (empty map) will not disable the security context — Helm merges empty maps with the chart defaults, leaving all fields in place. You must use `null` to remove individual fields or the whole object.

The default `containerSecurityContext` (`allowPrivilegeEscalation: false`, `readOnlyRootFilesystem: true`, `capabilities.drop: [ALL]`) is compatible with OpenShift's built-in `restricted-v2` SCC and does not normally need to be changed. If you are using a more permissive SCC and prefer no container-level restrictions, set:

```yaml
containerSecurityContext: null
```

Also set `service.port` to 1024 or higher (for example `8443`), because the pod cannot bind privileged ports. A platform credentials Secret is mounted with mode `0440`, which OpenShift's assigned group can read. A `hostPath` source needs an SCC that allows host paths, such as `hostmount-anyuid`.

## Infoblox Credentials

The Infoblox account needs permission to create and delete TXT records in the zones you issue certificates for, and nothing more. Give it the smallest set of permissions Infoblox allows.

### Platform Credentials

The operator mounts one Infoblox account into the webhook pod and pins the host. Set `infoblox.host` and exactly one of these sources under `infoblox.credentials`:

| Source           | Use when                                                                                                                     | Chart values                                                                                                           |
| ---------------- | ---------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------- |
| `existingSecret` | A Kubernetes Secret is acceptable (simplest)                                                                                 | `existingSecret: infoblox-credentials`                                                                                 |
| `volume`         | Credentials must not be stored as a Kubernetes Secret: use the Secrets Store CSI driver with Vault or a cloud secret manager | `volume: {csi: {driver: secrets-store.csi.k8s.io, readOnly: true, volumeAttributes: {secretProviderClass: infoblox}}}` |
| `hostPath`       | You already manage a credentials file on the nodes, and you control who can mount host paths                                 | `hostPath: {path: /etc/infoblox/creds.json, type: File}`                                                               |

For example, with a Secret (see [step 2](#2-create-the-infoblox-credentials-secret)):

```yaml
infoblox:
  host: infoblox.mycompany.com
  credentials:
    existingSecret: infoblox-credentials
```

The mounted directory must contain either `username` and `password` files, or a `creds.json` file in the 3.x format:

```json
{"username": "infoblox-user", "password": "infoblox-password"}
```

With `hostPath`, `type: File` mounts a single `creds.json` file and `type: Directory` mounts a directory. The chart never creates the path, and the file must be readable by the webhook user (UID 65534 by default).

> [!WARNING]
> A credentials file on the nodes can be read by anyone who can create a pod that mounts host paths, which in a cluster without Pod Security Admission enforcement (the successor to PodSecurityPolicy) or an equivalent policy includes every user who can create pods in any namespace. Read [Where Platform Credentials Live](docs/security-model.md#where-platform-credentials-live) and work through its checklist before you use `hostPath`.

A `ClusterIssuer` uses the platform credentials by setting `getUserFromVolume: true`, whatever the source.

The webhook refuses to use platform credentials when:

- the challenge comes from a namespaced `Issuer`. cert-manager tells the webhook whether "ambient" credentials are allowed for each challenge: by default they are allowed for `ClusterIssuer`s and not for `Issuer`s. If every namespace in your cluster belongs to the same trusted team, you can run cert-manager with `--issuer-ambient-credentials` to allow namespaced Issuers too. Do not do this in a cluster shared between teams.
- the Issuer names a different host, port or WAPI version than the chart pins.
- the Issuer sets `sslVerify` to something other than the chart value.

### Per-Issuer Secret Credentials

An Issuer can instead reference a Secret with `usernameSecretRef` and `passwordSecretRef`. The webhook reads it from:

- the Issuer's namespace, for a namespaced `Issuer`
- cert-manager's cluster resource namespace (`cert-manager` by default), for a `ClusterIssuer`

The webhook needs permission to read that Secret. Grant it per Secret, in the Secret's namespace. Replace the service account name if you set `nameOverride` or `fullnameOverride`:

```yaml
apiVersion: v1
kind: Secret
metadata:
  name: infoblox-credentials
  namespace: cert-manager
type: Opaque
stringData:
  username: YOUR_INFOBLOX_USER
  password: YOUR_INFOBLOX_PASSWORD
---
apiVersion: rbac.authorization.k8s.io/v1
kind: Role
metadata:
  name: webhook-infoblox-wapi:secret-reader
  namespace: cert-manager
rules:
  - apiGroups: [""]
    resources:
      - secrets
    resourceNames:
      - infoblox-credentials
    verbs:
      - get
---
apiVersion: rbac.authorization.k8s.io/v1
kind: RoleBinding
metadata:
  name: webhook-infoblox-wapi:secret-reader
  namespace: cert-manager
roleRef:
  apiGroup: rbac.authorization.k8s.io
  kind: Role
  name: webhook-infoblox-wapi:secret-reader
subjects:
  - apiGroup: ""
    kind: ServiceAccount
    name: cert-manager-webhook-infoblox-wapi
    namespace: cert-manager
```

> [!TIP]
> Do not give the webhook a ClusterRole that reads every Secret. A Role per Secret keeps each team's credentials readable only where they are meant to be used.

## Issuer Examples

An issuer is how cert-manager requests a certificate, and how the ACME server checks that you control the domain. The part that uses this webhook is the `webhook` section; everything under `config` is specific to this webhook (see [Issuer Webhook Configuration Options](#issuer-webhook-configuration-options)).

See [Cert Manager Issuers](https://cert-manager.io/docs/concepts/issuer/) in the cert-manager documentation for more information. There are two kinds of issuers:

- `Issuer` is for a specific namespace.
- `ClusterIssuer` is for an entire cluster and is most often used.

### ClusterIssuer Using Platform Credentials

The recommended setup when the platform team owns the Infoblox account. Host and view come from the chart values, so they are left out here:

```yaml
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: letsencrypt-production
spec:
  acme:
    email: your.email@example.com
    server: https://acme-v02.api.letsencrypt.org/directory
    privateKeySecretRef:
      name: letsencrypt-account-key
    solvers:
      - dns01:
          webhook:
            # groupName must match the groupName you set in the Helm chart.
            groupName: acme.mycompany.com
            solverName: infoblox-wapi
            config:
              getUserFromVolume: true
```

### ClusterIssuer Using a Secret

Uses the Secret and RBAC from [Per-Issuer Secret Credentials](#per-issuer-secret-credentials). This one uses the Let's Encrypt staging server:

```yaml
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: letsencrypt-staging
spec:
  acme:
    email: your.email@example.com
    server: https://acme-staging-v02.api.letsencrypt.org/directory
    privateKeySecretRef:
      name: letsencrypt-account-key
    solvers:
      - dns01:
          webhook:
            groupName: acme.mycompany.com
            solverName: infoblox-wapi
            config:
              # Leave host and view out if the chart pins them.
              host: infoblox.mycompany.com
              view: "InfoBlox View"
              usernameSecretRef:
                name: infoblox-credentials
                key: username
              passwordSecretRef:
                name: infoblox-credentials
                key: password
```

### Namespaced Issuer Using the Team's Own Secret

A namespaced `Issuer` must bring its own Infoblox credentials. The Secret and its Role and RoleBinding live in the team's namespace (`team-a` here):

```yaml
apiVersion: cert-manager.io/v1
kind: Issuer
metadata:
  name: letsencrypt-production
  namespace: team-a
spec:
  acme:
    email: your.email@example.com
    server: https://acme-v02.api.letsencrypt.org/directory
    privateKeySecretRef:
      name: letsencrypt-account-key
    solvers:
      - dns01:
          webhook:
            groupName: acme.mycompany.com
            solverName: infoblox-wapi
            config:
              usernameSecretRef:
                name: infoblox-credentials
                key: username
              passwordSecretRef:
                name: infoblox-credentials
                key: password
```

> [!NOTE]
> You can create more than one `ClusterIssuer`, for example one for Let's Encrypt staging and one for production, and choose which one to use when you create a certificate or annotate an ingress.

### Issuer Webhook Configuration Options

These are the options under `config`. When the chart pins a value (`infoblox.host`, `infoblox.view`), the Issuer may leave it out or repeat the same value, but a different value makes the challenge fail.

| Option                | Description                                                                                                                    | Default                    |
| --------------------- | ------------------------------------------------------------------------------------------------------------------------------ | -------------------------- |
| `host`                | FQDN or IP address of the Infoblox server. Required unless the chart sets `infoblox.host`.                                     | chart `infoblox.host`      |
| `port`                | Infoblox port.                                                                                                                 | `443`                      |
| `version`             | WAPI version.                                                                                                                  | `2.10`                     |
| `view`                | DNS view to create TXT records in.                                                                                             | chart `infoblox.view`      |
| `usernameSecretRef`   | Secret key with the Infoblox username. Use together with `passwordSecretRef`.                                                  | none                       |
| `passwordSecretRef`   | Secret key with the Infoblox password.                                                                                         | none                       |
| `getUserFromVolume`   | Use the platform credentials. `ClusterIssuer` only, and only when the chart sets `infoblox.credentials`. Not with secret refs. | `false`                    |
| `sslVerify`           | Verify the Infoblox TLS certificate. With `getUserFromVolume` it must match the chart value.                                   | chart `infoblox.sslVerify` |
| `httpRequestTimeout`  | HTTP request timeout, in seconds.                                                                                              | `60`                       |
| `httpPoolConnections` | Maximum connections to the Infoblox server.                                                                                    | `10`                       |
| `ttl`                 | TTL of the TXT record, in seconds. Only applied when `useTtl` is `true`.                                                       | `300`                      |
| `useTtl`              | Set the TTL on the TXT record. When `false`, the zone's default TTL applies.                                                   | `false`                    |

## Creating Certificates

You can create certificates either manually or via Ingress Annotations.

### Manually

Create a certificate, for example:

```yaml
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: infoblox-wapi-test
  namespace: cert-manager
spec:
  commonName: example.com
  dnsNames:
    - example.com
  issuerRef:
    # The name of the issuer created above.
    name: letsencrypt-production
    kind: ClusterIssuer
  secretName: infoblox-wapi-test-tls
```

### Ingress Annotations

If you are using an ingress controller, you can add an annotation and cert-manager will create a certificate for you.
See: [Cert Manager Annotated Ingress resource](https://cert-manager.io/docs/usage/ingress/)

```yaml
apiVersion: networking.k8s.io/v1
kind: Ingress
metadata:
  annotations:
    # Use the default issuer:
    kubernetes.io/tls-acme: "true"
    # OR Use a specific issuer:
    cert-manager.io/cluster-issuer: letsencrypt-staging
# Rest of normal ingress config goes here.
```

> [!NOTE]
> To use `kubernetes.io/tls-acme: "true"`, a `defaultIssuerName` must be set.
> See: [Setting a Default Issuer](#setting-a-default-issuer)

### Setting a Default Issuer

When deploying the cert-manager Helm chart you can set a default issuer with the following config:

```yaml
ingressShim:
  defaultIssuerName: "letsencrypt-production"
```

Once this is done you can use the `kubernetes.io/tls-acme: "true"` annotation and the default issuer will be used.

## Further Documentation

- [Upgrading to 4.0](docs/upgrading-to-v4.md): step-by-step migration from 3.x.
- [Infoblox TLS Certificates](docs/infoblox-tls.md): making the webhook trust the grid, with cert-manager and trust-manager.
- [Security Model](docs/security-model.md): what operators and Issuer authors control, and a recommended multi-tenant setup.
- [Testing Guide](docs/TESTING.md) and [Testing PR Images on a Cluster](docs/testing-pr-images.md).

## Building

1. If you've made any changes to `go.mod`, run `go mod tidy`
1. Update the `Makefile` with a new `IMAGE_TAG` if necessary.
1. Run `make build`.  This will use `go` to build the project.
1. Run `make build-container`.  A new Docker container will be generated and tagged as:  
   `$(IMAGE_NAME):$(IMAGE_TAG)-$(GIT_BRANCH)` as given in the `Makefile`
1. Run `make push-container`. This will push the above tagged image to the repo defined in the `IMAGE_NAME`

Pull requests also get a published test image automatically; see [Testing PR Images on a Cluster](docs/testing-pr-images.md).

## Contributions

We welcome contributions to this project! Please follow these guidelines:

### Commit Message Convention

This project uses [Conventional Commits](https://www.conventionalcommits.org/) for automated semantic versioning and changelog generation. All commits should follow this format:

```text
<type>[optional scope]: <description>

[optional body]

[optional footer(s)]
```

Commit types:

- `feat:` - A new feature (triggers **minor** version bump)
- `fix:` - A bug fix (triggers **patch** version bump)
- `docs:` - Documentation only changes
- `style:` - Code style changes (formatting, missing semi-colons, etc.)
- `refactor:` - Code changes that neither fix a bug nor add a feature
- `perf:` - Performance improvements
- `test:` - Adding or updating tests
- `chore:` - Maintenance tasks, dependency updates
- `ci:` - CI/CD configuration changes
- `build:` - Build system or external dependency changes
- `revert:` - Reverting a previous commit

Breaking changes:

- Add `!` after the type (e.g., `feat!:`) or include `BREAKING CHANGE:` in the footer to trigger a **major** version bump

Examples:

```text
feat: add support for custom DNS zones
fix: resolve timeout issue in webhook validation
docs: improve installation instructions
chore: update Go dependencies to 1.25.5
feat!: change API endpoint structure
fix(helm): correct service port configuration
```

### Release Process

This project uses [Release Please](https://github.com/googleapis/release-please) for automated releases:

1. When commits are pushed to `main`, Release Please analyzes commit messages
2. It creates/updates a "Release PR" with the changelog and version bump
3. When the Release PR is merged, it automatically:
   - Creates a GitHub release with the changelog
   - Creates a git tag
   - Triggers the Docker image build and push
   - Updates the Helm chart version

### Pull Request Guidelines

- PR titles should also follow the Conventional Commits format
- Keep changes focused and atomic
- Update documentation as needed
- Ensure all CI checks pass

For more details, see [.github/commit-instructions.md](.github/commit-instructions.md).

## License

This project inherits the Apache 2.0 license from <https://github.com/cert-manager/webhook-example>.

Modifications to files are listed in [NOTICE](./NOTICE).

## Author

Luis Gracia while at [The Rockefeller University](http://www.rockefeller.edu), taken over by Dave Sargent:

- dave [at] sarg3.net
- GitHub at [sarg3nt](https://github.com/sarg3nt)
