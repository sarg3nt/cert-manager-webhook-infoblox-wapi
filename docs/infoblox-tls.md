# Infoblox TLS Certificates

Since 4.0.0 the webhook verifies the certificate the Infoblox grid presents before it sends credentials. This page explains how to make that work for your grid. It is part of the [upgrade to 4.0](upgrading-to-v4.md); the reasons are in the [security model](security-model.md).

- [Why Verification Matters](#why-verification-matters)
- [Step 1: Look at the Grid's Certificate](#step-1-look-at-the-grids-certificate)
- [Step 2: Choose an Option](#step-2-choose-an-option)
- [Option A: Publicly Trusted Certificate](#option-a-publicly-trusted-certificate)
- [Option B: Provide the CA Bundle Yourself](#option-b-provide-the-ca-bundle-yourself)
- [Option C: Let trust-manager Maintain the CA Bundle](#option-c-let-trust-manager-maintain-the-ca-bundle)
- [Option D: Issue the Grid's Certificate With cert-manager](#option-d-issue-the-grids-certificate-with-cert-manager)
- [Temporarily Turning Verification Off](#temporarily-turning-verification-off)
- [Rotating the CA or the Grid Certificate](#rotating-the-ca-or-the-grid-certificate)
- [Troubleshooting](#troubleshooting)

## Why Verification Matters

The webhook sends the Infoblox username and password with every WAPI request (HTTP Basic authentication). If it does not verify the server's certificate, anyone who can intercept or redirect that traffic, for example with a DNS or ARP spoofing attack on the network path, can read the credentials. In 3.x verification was off unless each Issuer turned it on. In 4.0 it is on unless the operator turns it off.

## Step 1: Look at the Grid's Certificate

Run this from a machine that reaches the grid the same way the cluster does. Use the exact host name you will put in `infoblox.host`:

```sh
openssl s_client -connect infoblox.mycompany.com:443 -servername infoblox.mycompany.com -showcerts </dev/null 2>/dev/null \
  | openssl x509 -noout -subject -issuer -ext subjectAltName -dates
```

Note:

- **issuer**: the CA that signed the certificate. If `subject` and `issuer` are the same, the certificate is self-signed.
- **subjectAltName**: the names the certificate is valid for. `infoblox.host` must be one of them. If you connect by IP address, the IP must be listed as an `IP Address` entry.
- **notAfter**: when it expires.

To check whether the system's public roots already trust it:

```sh
openssl s_client -connect infoblox.mycompany.com:443 -servername infoblox.mycompany.com -verify_return_error </dev/null
```

`Verify return code: 0 (ok)` means a public CA issued it (Option A).

## Step 2: Choose an Option

| Your grid's certificate                              | Option                                                                                                                                                       |
| ---------------------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| Issued by a public CA                                | [A](#option-a-publicly-trusted-certificate): nothing to do                                                                                                   |
| Issued by your internal CA, and you have the CA cert | [B](#option-b-provide-the-ca-bundle-yourself) or [C](#option-c-let-trust-manager-maintain-the-ca-bundle)                                                     |
| Self-signed (the NIOS default)                       | [D](#option-d-issue-the-grids-certificate-with-cert-manager) (recommended) or [B](#option-b-provide-the-ca-bundle-yourself) with the self-signed certificate |
| Wrong name, or expired                               | [D](#option-d-issue-the-grids-certificate-with-cert-manager), or reissue it with your usual CA and then B or C                                               |

Options C and D use cert-manager, which you already run for this webhook, and trust-manager, a companion project from the cert-manager maintainers.

## Option A: Publicly Trusted Certificate

The webhook image contains the public CA roots from the digest-pinned build image. Keep the defaults:

```yaml
infoblox:
  host: infoblox.mycompany.com
  sslVerify: true
```

## Option B: Provide the CA Bundle Yourself

1. Get the CA certificate (PEM) that signed the grid's certificate. For a self-signed grid certificate, use the grid certificate itself:

   ```sh
   openssl s_client -connect infoblox.mycompany.com:443 -servername infoblox.mycompany.com -showcerts </dev/null 2>/dev/null \
     | openssl x509 -outform PEM > infoblox-ca.crt
   ```

   Check the fingerprint against the one shown in the Infoblox Grid Manager before you trust it, so you are not trusting an attacker's certificate.

   A self-signed certificate only works if its names include `infoblox.host`. The certificate NIOS generates by default usually does not, which is why Option D is recommended for self-signed grids.

2. Create a ConfigMap in the webhook's namespace:

   ```sh
   kubectl -n cert-manager create configmap infoblox-ca --from-file=ca.crt=infoblox-ca.crt
   ```

3. Point the chart at it:

   ```yaml
   infoblox:
     host: infoblox.mycompany.com
     caBundle:
       configMap:
         name: infoblox-ca
         key: ca.crt
   ```

The bundle **replaces** the public roots for the Infoblox connection. If Issuers that use their own Secret credentials connect to other hosts with public certificates, include the public roots too (Option C does this with `useDefaultCAs`). A Secret works in place of a ConfigMap: set `infoblox.caBundle.secret.name` instead.

The webhook checks the bundle at startup and on every challenge. If it cannot read the file or finds no certificates in it, it refuses to connect; it never falls back to an unverified connection.

## Option C: Let trust-manager Maintain the CA Bundle

[trust-manager](https://cert-manager.io/docs/trust/trust-manager/) builds CA bundles from Secrets, ConfigMaps and the public roots, and keeps a copy up to date in the namespaces you choose. Use it when your internal CA is already stored in the cluster, or when you want rotation handled for you.

1. Install trust-manager into the cert-manager namespace:

   ```sh
   helm repo add jetstack https://charts.jetstack.io --force-update
   helm upgrade --install trust-manager jetstack/trust-manager -n cert-manager --wait
   ```

2. Put your CA certificate in the trust namespace (`cert-manager` by default). Skip this if it is already there, for example as the `ca.crt` or `tls.crt` key of a cert-manager CA Secret:

   ```sh
   kubectl -n cert-manager create secret generic internal-root-ca --from-file=ca.crt=infoblox-ca.crt
   ```

3. Create a `Bundle`. trust-manager writes it to a ConfigMap with the same name in every namespace the selector matches:

   ```yaml
   apiVersion: trust.cert-manager.io/v1alpha1
   kind: Bundle
   metadata:
     name: infoblox-ca
   spec:
     sources:
       - secret:
           name: internal-root-ca
           key: ca.crt
       # Uncomment to also trust the public roots, for Issuers that connect
       # to other hosts with public certificates.
       # - useDefaultCAs: true
     target:
       configMap:
         key: ca.crt
       namespaceSelector:
         matchLabels:
           kubernetes.io/metadata.name: cert-manager
   ```

4. Point the chart at the generated ConfigMap:

   ```yaml
   infoblox:
     host: infoblox.mycompany.com
     caBundle:
       configMap:
         name: infoblox-ca
         key: ca.crt
   ```

> [!NOTE]
> The `Bundle` API shown is `trust.cert-manager.io/v1alpha1`. Newer trust-manager releases may offer a successor resource; check the trust-manager documentation for the version you install.

## Option D: Issue the Grid's Certificate With cert-manager

If the grid uses its default self-signed certificate, or a certificate with the wrong name, you can use cert-manager to sign a proper one from an internal CA. The grid generates its own key and a certificate signing request (CSR); cert-manager signs the CSR; you upload the signed certificate to the grid. The private key never leaves Infoblox.

### D1: Create an Internal CA (Skip If You Have One)

If you already have a cert-manager `ClusterIssuer` for an internal CA (CA, Vault, or similar issuer), use it and skip to D2. Otherwise, create a small CA with cert-manager:

```yaml
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: selfsigned-bootstrap
spec:
  selfSigned: {}
---
apiVersion: cert-manager.io/v1
kind: Certificate
metadata:
  name: internal-root-ca
  namespace: cert-manager
spec:
  isCA: true
  commonName: Internal Infoblox Root CA
  secretName: internal-root-ca
  duration: 87600h # 10 years
  privateKey:
    algorithm: ECDSA
    size: 256
  issuerRef:
    name: selfsigned-bootstrap
    kind: ClusterIssuer
---
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: internal-ca
spec:
  ca:
    secretName: internal-root-ca
```

The CA's private key is in the `internal-root-ca` Secret. Anyone who can read it can issue certificates your webhook trusts, so keep read access to the `cert-manager` namespace's Secrets limited.

### D2: Create a CSR on the Grid

In the Infoblox Grid Manager, select the Grid Master (and any member the webhook connects to) and create a certificate signing request for the HTTPS certificate. In most NIOS versions this is under **Grid > Grid Manager > Members**, then **Certificates > HTTPS Cert > Create Signing Request**; menu names vary by version.

Fill in:

- Common name: the host name you put in `infoblox.host`
- Subject alternative names: the same host name, plus any other names or IP addresses clients use

Download the CSR (for example `infoblox.csr`).

### D3: Sign the CSR With cert-manager

Create a `CertificateRequest` that carries the CSR:

```sh
cat <<EOF | kubectl apply -f -
apiVersion: cert-manager.io/v1
kind: CertificateRequest
metadata:
  name: infoblox-grid
  namespace: cert-manager
spec:
  request: $(base64 < infoblox.csr | tr -d '\n')
  duration: 8760h # 1 year
  usages:
    - server auth
    - digital signature
    - key encipherment
  issuerRef:
    name: internal-ca
    kind: ClusterIssuer
    group: cert-manager.io
EOF
```

cert-manager approves requests automatically unless you run an approval policy such as approver-policy; in that case approve it (`cmctl approve -n cert-manager infoblox-grid`). Then wait for it and save the certificate and the CA:

```sh
kubectl -n cert-manager wait certificaterequest/infoblox-grid --for=condition=Ready --timeout=2m
kubectl -n cert-manager get certificaterequest infoblox-grid -o jsonpath='{.status.certificate}' | base64 -d > infoblox.crt
kubectl -n cert-manager get certificaterequest infoblox-grid -o jsonpath='{.status.ca}' | base64 -d > infoblox-ca.crt
openssl x509 -in infoblox.crt -noout -subject -issuer -ext subjectAltName -dates
```

### D4: Upload the Certificate to the Grid

In the Grid Manager, upload `infoblox.crt` for the member you created the CSR on (**Certificates > HTTPS Cert > Upload Certificate** in most versions). The grid's web service restarts with the new certificate. Repeat D2 to D4 for each member the webhook talks to.

### D5: Trust the CA

Give the webhook `infoblox-ca.crt` with [Option B](#option-b-provide-the-ca-bundle-yourself), or with [Option C](#option-c-let-trust-manager-maintain-the-ca-bundle) using the `internal-root-ca` Secret as the source (key `ca.crt`).

### D6: Plan the Renewal

cert-manager does not renew a `CertificateRequest`, and the grid's certificate must be uploaded again before it expires. Put the expiry date (`notAfter`) in your calendar, and repeat D2 to D4 a few weeks before it. Delete the old `CertificateRequest` first, or use a new name.

> [!TIP]
> A public ACME certificate (for example from Let's Encrypt, issued through this webhook) also works for the grid, but those certificates last 90 days or less, so they are only practical if you automate the upload to the grid.

## Temporarily Turning Verification Off

If you have to upgrade before the grid's certificate is sorted out, you can turn verification off for the whole webhook:

```yaml
infoblox:
  sslVerify: false
```

The chart prints a warning and the webhook logs one at startup. While it is off, the Infoblox credentials can be intercepted on the network path. Turn it back on as soon as possible. Issuers cannot turn verification off for the platform credentials themselves.

## Rotating the CA or the Grid Certificate

The webhook reads the CA bundle on every challenge, and Kubernetes updates mounted ConfigMaps and Secrets in place, so changes take effect without a restart (after the kubelet sync, usually a minute or two).

To rotate without failed challenges:

1. Add the new CA to the bundle next to the old one (a PEM bundle can hold several certificates). With trust-manager, add a second source.
2. Wait for the ConfigMap to update.
3. Install the grid certificate signed by the new CA.
4. Remove the old CA from the bundle.

## Troubleshooting

| Error in the Challenge or the webhook log                                               | Cause and fix                                                                                                                                       |
| --------------------------------------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------- |
| `x509: certificate signed by unknown authority`                                         | The bundle does not contain the CA that signed the grid's certificate, or no bundle is set for an internal CA. Check Step 1 and the bundle content. |
| `x509: certificate is valid for a.example.com, not b.example.com`                       | `infoblox.host` is not in the certificate's subject alternative names. Use a listed name, or reissue the certificate.                               |
| `x509: cannot validate certificate for 10.0.0.5 because it doesn't contain any IP SANs` | You connect by IP. Use the host name, or add the IP to the certificate.                                                                             |
| `x509: certificate has expired or is not yet valid`                                     | Renew the grid's certificate, and check the clock on the nodes.                                                                                     |
| `cannot read Infoblox CA bundle ...`                                                    | The ConfigMap or Secret, or its key, does not exist. Check `infoblox.caBundle`.                                                                     |
| `Infoblox CA bundle ... contains no PEM certificates`                                   | The file is not PEM. Convert DER with `openssl x509 -inform DER -in ca.der -out ca.crt`.                                                            |

To see exactly what the webhook will be checking against, print the subject of every certificate in the bundle:

```sh
kubectl -n cert-manager get configmap infoblox-ca -o jsonpath='{.data.ca\.crt}' \
  | awk '/BEGIN CERTIFICATE/{n++} {print > ("cert-" n ".pem")}'
for f in cert-*.pem; do openssl x509 -in "$f" -noout -subject -enddate; done
```
