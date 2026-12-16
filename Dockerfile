# Use make to manually build the container.
# https://hub.docker.com/_/golang/
#
# The build stage is pinned to the native BUILDPLATFORM and cross-compiles to the
# requested TARGETOS/TARGETARCH. Because the webhook is a static CGO_ENABLED=0
# binary, cross-compilation produces identical output to a native build while
# running the Go toolchain at full native speed. This avoids emulating the whole
# Go build under QEMU for non-amd64 platforms (e.g. linux/arm64), which is
# extremely slow for a dependency tree this size.
FROM --platform=$BUILDPLATFORM golang:1.27.3@sha256:e519d3b0a5b285e5aa53ab9eef02bc6bbb9cb04608389b743a136a9ce75f0d1e AS build_deps

LABEL org.opencontainers.image.source=https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi

RUN apt-get update && apt-get install -y --no-install-recommends git && rm -rf /var/lib/apt/lists/*

WORKDIR /workspace

COPY go.mod .
COPY go.sum .

RUN go mod download

FROM build_deps AS build

# Provided automatically by buildx for the platform currently being built.
ARG TARGETOS
ARG TARGETARCH

COPY . .
# go.mod / go.sum are committed and verified tidy in CI, so do not run
# `go mod tidy` here -- it would re-resolve the module graph (and hit the
# network) on every image build. Cross-compile straight to the target platform.
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -o webhook -ldflags '-w -extldflags "-static"' .

FROM scratch
LABEL org.opencontainers.image.source="https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi"
LABEL org.opencontainers.image.description="cert-manager Infoblox WAPI Webhook"
LABEL org.opencontainers.image.licenses="Apache-2.0"
# Public CA roots, used when the Infoblox server has a publicly trusted
# certificate. Taken from the digest-pinned build image (Debian's
# ca-certificates package) rather than downloaded at build time, so the trust
# store is fixed by the pinned digest above.
COPY --from=build_deps /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/ca-certificates.crt
COPY --from=build /workspace/webhook /webhook
USER 65534:65534

# Log verbosity is set with --v by the Helm chart (value: logLevel).
ENTRYPOINT ["/webhook"]
