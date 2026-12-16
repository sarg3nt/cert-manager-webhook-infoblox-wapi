# Security Model

This page describes who controls what in the webhook, what it protects, and how to configure it for a cluster shared by several teams. See also [Upgrading to 4.0](upgrading-to-v4.md) and [Infoblox TLS Certificates](infoblox-tls.md).

- [Trust Boundaries](#trust-boundaries)
- [What the Webhook Enforces](#what-the-webhook-enforces)
- [What It Does Not Protect Against](#what-it-does-not-protect-against)
- [Recommended Multi-Tenant Setup](#recommended-multi-tenant-setup)
- [Container and Pod Hardening](#container-and-pod-hardening)
- [Reporting a Vulnerability](#reporting-a-vulnerability)

## Trust Boundaries

| Who                                  | Controls                                                                                  | Trusted?                                  |
| ------------------------------------ | ----------------------------------------------------------------------------------------- | ----------------------------------------- |
| Operator who installs the Helm chart | Chart values: `infoblox.*`, the platform credentials Secret, the CA bundle, NetworkPolicy | Yes                                       |
| cert-manager                         | Calls the webhook, and tells it per challenge whether ambient credentials are allowed     | Yes                                       |
| Authors of `ClusterIssuer`s          | A ClusterIssuer's `config`                                                                | Yes: cluster-scoped, normally admins only |
| Authors of namespaced `Issuer`s      | An Issuer's `config` and the Certificates in their namespace                              | No                                        |

The webhook treats everything in an Issuer's `config` as untrusted input. In particular, a namespaced Issuer must never be able to use credentials it could not read itself, and must never be able to send any credentials somewhere the operator did not intend.

## What the Webhook Enforces

**Platform credentials stay with the platform.** The credentials in `infoblox.credentials.existingSecret` are only used when:

- cert-manager sets `allowAmbientCredentials` on the challenge. cert-manager does this for `ClusterIssuer`s by default (`--cluster-issuer-ambient-credentials=true`) and not for namespaced `Issuer`s (`--issuer-ambient-credentials=false`). This is the same rule cert-manager's built-in DNS providers use for ambient cloud credentials.
- the connection goes to the host, port and WAPI version pinned in `infoblox.host`, `infoblox.port` and `infoblox.wapiVersion`. The chart will not render platform credentials without a pinned host.
- TLS verification is as set in `infoblox.sslVerify`; an Issuer cannot weaken it.

**Secret credentials stay in their namespace.** `usernameSecretRef` and `passwordSecretRef` are resolved in the namespace cert-manager passes with the challenge: the Issuer's own namespace, or cert-manager's cluster resource namespace for a ClusterIssuer. The webhook can only read Secrets it has been granted with a Role, one Secret at a time.

**Pinned values win.** When `infoblox.host` or `infoblox.view` is set, Issuers may leave the value out or repeat it, but a different value fails the challenge. The error does not reveal the pinned value.

**Connection values are validated.** Host must be a host name or IP address, port a TCP port, and version a WAPI version such as `2.10`, so an Issuer cannot inject a path, user info or query string into the WAPI URL.

**TLS fails closed.** Verification is on by default. If a CA bundle is configured but cannot be read or contains no certificates, the webhook refuses to connect. (The underlying Infoblox client library would otherwise fall back to an unverified connection.)

**Credentials are not logged.** Neither the username nor the password appears in the webhook's logs.

## What It Does Not Protect Against

- **RBAC on the webhook's API group.** The webhook is an aggregated API under `groupName`. Anyone who can `create` resources in that API group can call the webhook directly and claim that ambient credentials are allowed. The chart grants this only to cert-manager's service account. Do not grant it to anyone else, and check that no aggregated or wildcard ClusterRole does:

  ```sh
  kubectl auth can-i create infoblox-wapi.acme.mycompany.com --as=system:serviceaccount:team-a:default
  kubectl get clusterroles -o json | jq -r '.items[] | select(any(.rules[]?; (.apiGroups // [] | index("*") or index("acme.mycompany.com")) and (.verbs | index("create") or index("*")))) | .metadata.name'
  ```

  Replace `acme.mycompany.com` with your `groupName`. Expect cluster administrator roles and the chart's `domain-solver` role in the output.

- **What a ClusterIssuer can certify.** Any namespace can request a certificate from a ClusterIssuer for any name the Infoblox account can create TXT records for. That is how ClusterIssuers work in cert-manager. Limit which names each namespace may request with a policy tool such as [approver-policy](https://cert-manager.io/docs/policy/approval/approver-policy/), and give the Infoblox account write access only to the zones you issue certificates for.

- **Unpinned hosts with Secret credentials.** If you do not set `infoblox.host`, an Issuer that uses its own Secret credentials can point the webhook at any HTTPS host the webhook pod can reach. It can only send its own credentials, but errors from that host are shown in the Challenge status, which lets an Issuer author probe services reachable from the webhook. Pin the host, or enable the NetworkPolicy.

- **`--issuer-ambient-credentials`.** If you run cert-manager with this flag, every namespaced Issuer can use the platform credentials (still only against the pinned host). Only do this when every namespace is trusted.

## Recommended Multi-Tenant Setup

1. Create a dedicated Infoblox account that can only create and delete TXT records in the zones you issue certificates for.
2. Store it in a Secret in the webhook's namespace and set `infoblox.credentials.existingSecret`.
3. Pin the grid with `infoblox.host`, and the view with `infoblox.view`.
4. Keep `infoblox.sslVerify: true` and provide a CA bundle if the grid's certificate is not public ([Infoblox TLS Certificates](infoblox-tls.md)).
5. Enable the NetworkPolicy with your grid and API server CIDRs.
6. Offer teams one or more `ClusterIssuer`s with `getUserFromVolume: true`, and use approver-policy to control which names each namespace may request.
7. Leave cert-manager's `--issuer-ambient-credentials` off.
8. Teams that need their own Infoblox account use a namespaced Issuer with their own Secret, Role and RoleBinding.

```yaml
groupName: acme.mycompany.com
infoblox:
  host: infoblox.mycompany.com
  view: default
  sslVerify: true
  caBundle:
    configMap:
      name: infoblox-ca
  credentials:
    existingSecret: infoblox-credentials
networkPolicy:
  enabled: true
  infobloxCIDRs:
    - 10.20.30.40/32
  apiServer:
    cidrs:
      - 192.168.1.10/32
```

## Container and Pod Hardening

The chart and image apply these by default:

- The image is built `FROM scratch` with a static binary, from a digest-pinned Go image. The public CA roots come from that pinned image rather than a download at build time.
- The image and the pod run as UID and GID 65534 (`runAsNonRoot`), with a read-only root file system, no privilege escalation, all capabilities dropped and the `RuntimeDefault` seccomp profile. The pod meets the Kubernetes `restricted` Pod Security Standard.
- Credentials come from a Secret mounted read-only with mode `0440`; nothing is read from the node's file system.
- The webhook's serving certificate is issued by cert-manager, and the API server trusts it through CA injection (no `insecureSkipTLSVerify`).
- The webhook's service account can only read the API server's authentication ConfigMap, delegate authentication and authorization, and read flow-control settings. It cannot read Secrets unless you grant it per Secret.
- Resource requests and a memory limit are set. `enableServiceLinks` is off.
- The `helm test` pod uses an image pinned by digest, verifies the webhook's certificate, and runs with the same security contexts as the webhook.
- Optionally, the image can be pinned by digest with `image.digest`, and the NetworkPolicy limits outbound traffic to DNS, the API server and the Infoblox grid.

## Reporting a Vulnerability

See [SECURITY.md](../SECURITY.md).
