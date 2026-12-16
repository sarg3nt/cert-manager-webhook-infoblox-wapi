# Security Model

This page describes who controls what in the webhook, what it protects, and how to configure it for a cluster shared by several teams. See also [Upgrading to 4.0](upgrading-to-v4.md) and [Infoblox TLS Certificates](infoblox-tls.md).

- [Trust Boundaries](#trust-boundaries)
- [What the Webhook Enforces](#what-the-webhook-enforces)
- [Where Platform Credentials Live](#where-platform-credentials-live)
  - [hostPath](#hostpath)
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

## Where Platform Credentials Live

The rules above decide **who can use** the platform credentials through the webhook. They apply the same way wherever the credentials are stored. Where you store them decides **who can read them directly**, without going through the webhook at all. The chart supports three sources (`infoblox.credentials`):

| Source                                     | Stored where                                                                             | Who can read it directly                                                                                                                                                                                                                                |
| ------------------------------------------ | ---------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `existingSecret` (Kubernetes Secret)       | etcd, and in memory on the node running the webhook                                      | Anyone who can `get`, `list` or `watch` Secrets in the webhook namespace; anyone who can create pods there; anyone with etcd or etcd-backup access unless [encryption at rest](https://kubernetes.io/docs/tasks/administer-cluster/encrypt-data/) is on |
| `volume` with the Secrets Store CSI driver | Your vault (HashiCorp Vault, AWS, Azure, GCP); in memory on the node running the webhook | Whoever your vault's policy allows. The vault usually trusts the pod's service account, so also anyone who can create pods in the webhook namespace using that service account. No Kubernetes Secret exists.                                            |
| `hostPath`                                 | Plain file on the disk of each node you copy it to                                       | See [hostPath](#hostpath): potentially much wider than the other two.                                                                                                                                                                                   |

Common to all three: anyone who can add an ephemeral debug container to the webhook pod (`pods/ephemeralcontainers`), or run commands on its node, can read the mounted credentials. Keep those permissions on the webhook namespace limited to administrators.

If the goal is to keep the credentials out of Kubernetes Secrets, the Secrets Store CSI driver is the recommended choice. hostPath is supported for environments that already manage the file on their nodes, but only if you control who can mount host paths.

### hostPath

A file on a node can be read by anything that can read that node's file system. In practice that means four groups.

**1. People with access to the node.** Anyone who can SSH to it, use a cloud serial console, or run as root on it. Also anyone who can read the node's disk outside Kubernetes: VM snapshots, disk images, node backups, and disks of decommissioned nodes.

**2. Anyone who can create a pod that mounts a host path.** Kubernetes lets any pod mount any host path unless something in the cluster forbids it. The things that can forbid it are:

- **[Pod Security Admission](https://kubernetes.io/docs/concepts/security/pod-security-admission/)** (PSA), the admission controller built into Kubernetes that replaced PodSecurityPolicy (PSP was removed in Kubernetes 1.25; PSA is on by default from 1.25). It applies the [Pod Security Standards](https://kubernetes.io/docs/concepts/security/pod-security-standards/) per namespace, chosen with the `pod-security.kubernetes.io/enforce` label. The `baseline` and `restricted` levels reject `hostPath` volumes; the `privileged` level allows them. A namespace without a `pod-security.kubernetes.io/enforce` label gets the cluster-wide default, and **the default is `privileged`** unless your cluster administrator changed it with an `AdmissionConfiguration`. kubeadm, kind, and many managed clusters ship with that default.
- **A policy engine** such as Kyverno or OPA Gatekeeper, with a policy that denies `hostPath`.
- **On OpenShift, Security Context Constraints.** The default `restricted-v2` SCC denies host paths; only SCCs such as `hostmount-anyuid` and `privileged` allow them.

If none of these applies to a namespace, **anyone who can create pods there can read the file**, and so can anyone who can create something that makes pods: Deployments, Jobs, CronJobs, StatefulSets, DaemonSets. That includes users with the built-in `edit` or `admin` roles in their own namespace: the same users the 4.0 fix protects the credentials from. Such a user can run a pod with a `hostPath` volume pointing at the file, pick the node with `nodeName`, and print the file. The same goes for:

- `kubectl debug node/<node>`, which creates a pod with the node's root file system mounted at `/host`.
- Pods with `privileged: true`, or with `hostPID: true` and enough capabilities to enter the host's namespaces. These can reach the whole host file system without a `hostPath` volume.

**3. Pods that already mount the host's file system.** Many node-level DaemonSets mount large parts of the host. For example:

- Prometheus node-exporter mounts the host root (`/`) at `/host/root`.
- Log shippers mount `/var/log`, and sometimes `/`.
- Backup agents (for example Velero's node agent) mount `/var/lib/kubelet/pods`.
- Security agents, CSI node plugins and CNI agents.

Anyone who can `kubectl exec` into these pods, attach to them, add an ephemeral container to them, or use the kubelet API through `nodes/proxy`, can read the file if its path is inside what they mount. So can anyone who compromises one of them.

**4. Other software on the node** running as root or as the file's owner.

#### Checklist Before Using hostPath

1. **Stop untrusted users from mounting host paths.** Enforce Pod Security Admission `baseline` or `restricted` on every namespace that is not a trusted system namespace, or enforce an equivalent Kyverno or Gatekeeper policy. Label each namespace:

   ```sh
   kubectl label namespace <tenant-namespace> pod-security.kubernetes.io/enforce=baseline
   ```

   Labels only cover namespaces that have them. To cover new namespaces too, set the cluster-wide default with an [`AdmissionConfiguration`](https://kubernetes.io/docs/tasks/configure-pod-container/enforce-standards-admission-controller/) on the API server, or, on managed clusters where you cannot change API server flags, label namespaces when you create them (or use a policy engine). Check the labels with:

   ```sh
   kubectl get namespaces -L pod-security.kubernetes.io/enforce
   ```

   Then check that a tenant really is refused, by asking the API server to admit a test pod as that tenant without creating it:

   ```sh
   kubectl --as=<tenant-user> -n <tenant-namespace> run hostpath-test --image=busybox --dry-run=server \
     --overrides='{"spec":{"volumes":[{"name":"h","hostPath":{"path":"/etc"}}],"containers":[{"name":"hostpath-test","image":"busybox","volumeMounts":[{"name":"h","mountPath":"/h"}]}]}}'
   ```

   The command must fail with a `violates PodSecurity` or policy error.
2. **Keep the webhook in an administrators-only namespace.** The webhook's namespace must itself allow `hostPath` (Pod Security Admission level `privileged`, or no label with the default cluster settings), so nobody else should be able to create pods there.
3. **Put the file only where the webhook runs.** Run the webhook on a few dedicated nodes (`nodeSelector`, `affinity`, `tolerations`) and copy the file only to those nodes, instead of to every node.
4. **Lock down the file.** The webhook runs as UID 65534 by default and Kubernetes does not change ownership of host paths, so:

   ```sh
   sudo install -d -m 0700 -o 65534 -g 65534 /etc/infoblox
   sudo install -m 0400 -o 65534 -g 65534 creds.json /etc/infoblox/creds.json
   ```

   Use `infoblox.credentials.hostPath.type: File` with `path: /etc/infoblox/creds.json`, or `type: Directory` with `path: /etc/infoblox`.
5. **Limit access to node-level DaemonSets.** Restrict `pods/exec`, `pods/attach`, `pods/ephemeralcontainers` in their namespaces, and `nodes/proxy`, to administrators.
6. **Keep the file out of copies of the node.** Exclude it from node backups and images, encrypt node disks, and wipe disks of decommissioned nodes.
7. **Rotate the Infoblox password** when nodes that held the file are rebuilt or retired, and whenever you are unsure who had access.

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
2. Store it in a Secret in the webhook's namespace and set `infoblox.credentials.existingSecret`, or, to keep it out of Kubernetes Secrets, mount it with the Secrets Store CSI driver (`infoblox.credentials.volume`). See [Where Platform Credentials Live](#where-platform-credentials-live).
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
- The image and the pod run as UID and GID 65534 (`runAsNonRoot`), with a read-only root file system, no privilege escalation, all capabilities dropped and the `RuntimeDefault` seccomp profile. The pod meets the Kubernetes `restricted` Pod Security Standard, unless you use a `hostPath` credentials source.
- Platform credentials are mounted read-only (Secrets with mode `0440`). A `hostPath` source must already exist (`type: File` or `Directory`); the chart never creates it.
- The webhook's serving certificate is issued by cert-manager, and the API server trusts it through CA injection (no `insecureSkipTLSVerify`).
- The webhook's service account can only read the API server's authentication ConfigMap, delegate authentication and authorization, and read flow-control settings. It cannot read Secrets unless you grant it per Secret.
- Resource requests and a memory limit are set. `enableServiceLinks` is off.
- The `helm test` pod uses an image pinned by digest, verifies the webhook's certificate, and runs with the same security contexts as the webhook.
- Optionally, the image can be pinned by digest with `image.digest`, and the NetworkPolicy limits outbound traffic to DNS, the API server and the Infoblox grid.

## Reporting a Vulnerability

See [SECURITY.md](../SECURITY.md).
