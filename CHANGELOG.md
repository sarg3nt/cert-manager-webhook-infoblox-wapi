# Cert Manager Webhook Infoblox Wapi Release Notes

## [4.0.0](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/compare/v3.0.11...v4.0.0) (2026-12-22)


### ⚠ BREAKING CHANGES

* **security:** Platform credentials are configured under infoblox.credentials (existingSecret, hostPath or volume) and require infoblox.host; secretVolume.hostPath moved to infoblox.credentials.hostPath.path, the file must be readable by UID 65534, and the chart no longer creates it. Namespaced Issuers can no longer use getUserFromVolume unless cert-manager runs with --issuer-ambient-credentials. TLS verification of the Infoblox server is on by default, so grids with a self-signed or internal-CA certificate need infoblox.caBundle. Issuers cannot override pinned host, port, version, view or (with platform credentials) sslVerify. The NetworkPolicy values changed and require Infoblox and API server CIDRs. The image entrypoint no longer passes -v=4. See docs/upgrading-to-v4.md for step-by-step migration.

### 🐛 Bug Fixes

* **security:** keep platform Infoblox credentials away from namespaced Issuers ([e895444](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/e8954447178028350dc90f0be4de118aa87f58ef))


### 📚 Documentation

* document 4.0 credential model, TLS setup and upgrade path ([2a59a74](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/2a59a74bc731204d495ecb6234549a00905b65bd))
* name Pod Security Admission explicitly and show how to enforce it ([b2f8343](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/b2f83430db6919ea722ee04060a7bf10656bc4df))
* **testing:** fix markdownlint findings and drop curl -k from troubleshooting ([20b33b8](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/20b33b85300004bb6b2797424d27f87adf1b8498))

## [3.0.11](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/compare/v3.0.10...v3.0.11) (2026-12-16)


### 🐛 Bug Fixes

* **lint:** migrate to k8s.io/apiextensions-api for JSON type ([4d9305f](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/4d9305f63eeee8b23943df9b8b4a9d4616e146f4))


### 🧹 Maintenance

* align Go toolchain on 1.27.3 across go.mod, CI and mise ([8602b38](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/8602b382de4252211de67fd876ca32dac812357b))
* **deps:** update Go dependencies (k8s v0.38, cert-manager v1.21.3, Go 1.27.3) ([135e396](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/135e39605282fa35a84607c03f46b1c68236e4a1))
* **deps:** update Go dependencies to latest compatible versions ([9a51df2](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/9a51df235acf1e3d3b9c9dcb30985d6cf29f4bdb))
* **release:** sync Release Please manifest and chart to 3.0.10 ([2b0a2bf](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/2b0a2bfddb99b82ec44f61849f868b42e527b103))
* **release:** sync Release Please manifest and chart to 3.0.10 ([f074050](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/f074050507a09d0cea9514dd87681986fa2209de))

## [3.0.9](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/compare/v3.0.8...v3.0.9) (2026-11-12)


### 🧹 Maintenance

* **release:** sync Release Please manifest and chart to 3.0.8 ([63454f7](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/63454f7c76dc12b339cc382fb10de8c4128173ff))
* **release:** sync Release Please manifest and chart to 3.0.8 ([8d72345](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/8d72345613559df0192835903873638957bff5e9))

## [3.0.6](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/compare/v3.0.5...v3.0.6) (2026-09-24)


### 🐛 Bug Fixes

* **chart:** set APIService port from service.port ([1291ea5](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/1291ea532e8a34fb4d401ecdf2cc5b61373d9ca6))

## [3.0.5](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/compare/v3.0.4...v3.0.5) (2026-09-22)


### 🐛 Bug Fixes

* **chart:** remove stray diff markers from values.yaml service comment ([1214245](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/1214245c147c46c9ca0077b08ea7ac6847701ac4))
* **devcontainer:** macOS startup failures in dev.sh and initialize_command ([503d8f9](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/503d8f9331bb445a55239c454f5ebe85c1b35d71))
* **devcontainer:** macOS startup failures in dev.sh and initialize_command ([0d80b14](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/0d80b140ff478b08fbb021a19a3a2a14459e3c18))
* **release:** open PR to sync Release Please after monthly releases ([8c8c24c](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/8c8c24c6e766385fbda5406482808f73d71f93bc))
* **release:** sync Release Please with monthly releases ([772df8f](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/772df8f2d92a23d4e62a1f0c534146be4d72e9ed))
* **release:** sync release-please manifest to v3.0.4 ([8b2645f](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/8b2645fac46c429688c7ba57dd23f61b41eeab2e))


### 🧹 Maintenance

* **deps:** consolidate open Dependabot Go module updates ([7f49dfe](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/7f49dfe99c35a8c2b2b90d5465ab389fc01277d7))
* **deps:** consolidate open Dependabot Go module updates ([068c531](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/068c5313d641b892ae49d0622820f4e51005a282))

## [3.0.2](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/compare/v3.0.1...v3.0.2) (2026-06-22)


### 🐛 Bug Fixes

* **ci:** consolidate release pipeline to remove duplicated mechanisms ([72f9f9e](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/72f9f9eb36c0023eb9b6f12d2b5904af732408fe))
* **ci:** consolidate release pipeline to remove duplicated mechanisms ([ca2173b](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/ca2173b5d37dab08139bc19508d7303d548956cb))

## [3.0.1](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/compare/v3.0.0...v3.0.1) (2026-06-22)


### 🐛 Bug Fixes

* force generic updater for Chart.yaml so appVersion bumps and annotations persist ([a6c0513](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/a6c051374c56e4b4bb76cf00de278e15232bbf09))
* force generic updater for Chart.yaml so appVersion bumps and annotations persist ([d5dc4ec](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/d5dc4ecb4253b98c7873cf79e6380ef81f7197f2))
* point release-please at .release-please-config.json and publish chart 3.0.0 ([81bd68d](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/81bd68dae0fdc8d54192c76526c363ccb8af30b0))
* read .release-please-config.json and publish chart 3.0.0 ([5d37cef](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/5d37cef5c7d155c3254aecf2c5e820e3c7655c77))
* run release-please in manifest mode so chart bumps apply ([e29dd71](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/e29dd71530fddd9978cff68916aa607cc13a3e4c))
* run release-please in manifest mode so chart bumps apply ([0675278](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/06752784e233f31a4e80e82cbaf76df7f03cdf19))

## [3.0.0](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/compare/v1.13.1...v3.0.0) (2026-06-22)


### Miscellaneous Chores

* release 3.0.0 ([178e127](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/178e127a577e1270a8113dc96169ece568b7410d))

## [1.13.1](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/compare/v1.13.0...v1.13.1) (2026-06-22)


### Bug Fixes

* **ci:** allow api.deps.dev egress and submit base-branch snapshot ([889273b](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/889273b663668f77be18439bf425c79e0c858199))
* **ci:** allow githubusercontent egress in Dependency Review job ([de6df83](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/de6df83eaac9ebe6e47848247ea2b8e3f5def9ec))
* **ci:** allow release-assets.githubusercontent.com egress in Test job ([0e05594](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/0e05594a9d18f5a30829e2c068c6c2c0e5ebe167))
* **ci:** retry dependency-review on missing snapshot warnings ([68d5495](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/68d5495a76c720fd9d15d4516d61fbf1b9d60182))
* **ci:** submit Go dependency snapshot for PR head commit ([d35dd04](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/d35dd04b31e0ffbc3c4ac060fed1e188ca7d44aa))
* **deps:** bump controller-runtime to v0.24.1 for k8s 0.36 compat ([8582b24](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/8582b245bb9a18e16eb1f5be2bdd50587c5ebb81))
* **deps:** bump controller-runtime to v0.24.1 for k8s 0.36 compatibility ([991d1b1](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/991d1b1978a0001edcb277f9479b3b3994af5206))
* **dns:** prevent unnecessary deletion of existing TXT records ([0e6b67e](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/0e6b67ea7ee82e5f0d39e03c41f89eae8c22d119))
* **dns:** prevent unnecessary deletion of existing TXT records ([6ce2c04](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/6ce2c048ebc25c077faba75ee30c3a3f94f9c21f))

## [1.13.0](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/compare/v1.12.0...v1.13.0) (2025-12-23)


### Features

* Add CI workflow for Go project with linting, testing, and Docker build ([8a3d0ed](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/8a3d0ed4235bfdea23883828689041fb17af4852))
* add commit message guidelines and release process documentation ([985e46b](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/985e46bfa84190d707da0e03353d34330491a4d1))
* Add golangci-lint configuration file for enhanced linting ([8a3d0ed](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/8a3d0ed4235bfdea23883828689041fb17af4852))
* Add Helm workflow for linting and testing Helm charts ([8a3d0ed](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/8a3d0ed4235bfdea23883828689041fb17af4852))
* Add ShellCheck workflow for shell script linting ([8a3d0ed](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/8a3d0ed4235bfdea23883828689041fb17af4852))
* Add workflow to deploy Helm charts on PR close ([8a3d0ed](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/8a3d0ed4235bfdea23883828689041fb17af4852))


### Bug Fixes

* Update main_test.go to skip integration tests if TEST_ZONE_NAME is not set and enable conformance tests ([8a3d0ed](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/8a3d0ed4235bfdea23883828689041fb17af4852))

## [1.12.0](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/compare/v1.11.0...v1.12.0) (2025-12-23)


### Features

* Add CI workflow for Go project with linting, testing, and Docker build ([8a3d0ed](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/8a3d0ed4235bfdea23883828689041fb17af4852))
* add commit message guidelines and release process documentation ([985e46b](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/985e46bfa84190d707da0e03353d34330491a4d1))
* Add golangci-lint configuration file for enhanced linting ([8a3d0ed](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/8a3d0ed4235bfdea23883828689041fb17af4852))
* Add Helm workflow for linting and testing Helm charts ([8a3d0ed](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/8a3d0ed4235bfdea23883828689041fb17af4852))
* Add ShellCheck workflow for shell script linting ([8a3d0ed](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/8a3d0ed4235bfdea23883828689041fb17af4852))
* Add workflow to deploy Helm charts on PR close ([8a3d0ed](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/8a3d0ed4235bfdea23883828689041fb17af4852))


### Bug Fixes

* Update main_test.go to skip integration tests if TEST_ZONE_NAME is not set and enable conformance tests ([8a3d0ed](https://github.com/sarg3nt/cert-manager-webhook-infoblox-wapi/commit/8a3d0ed4235bfdea23883828689041fb17af4852))

## v1.6.0

### Release Summary

-  First release of this fork of https://github.com/luisico/cert-manager-webhook-infoblox-wapi
-  Add ability to pass Infoblox username and password via a Volume Mount from the host OS file system.  
   In some use cases this can be more secure or preferred than using a secret from Kubernetes.
   See the [README.md](README.md#hostpath-volume-mount) for instructions.
-  Update many package dependencies.
-  Added OpenSSF Scorecard, CodeQL, Trivy, Weekly builds and Dependabot as Github Actions.
-  Improved [README.md](README.md) substantially.

### Dependency Changes

- Upgraded Go 1.16 to 1.23.2
- Upgraded Alpine 3.14 to 3.20
- Upgraded github.com/infobloxopen/infoblox-go-client/v2 v2.0.0 to v2.7.0
- Upgraded github.com/jetstack/cert-manager v1.5.4 to github.com/cert-manager/cert-manager v1.13.3
- Upgraded k8s.io/apiextensions-apiserver v0.21.3 to v0.28.1
- Upgraded k8s.io/apimachinery v0.21.3 to v0.28.1
- Upgraded k8s.io/client-go v0.21.3 to v0.28.1

## v1.7.0 

- Add zone, ttl and useTtl as options to the plugin by @sarg3nt in #3
  NOTE: zone is not currently documented as it may be read only in Infoblox. Not sure if this is a problem with our environment or truly not writable in the Infoblox API. We will test more and update as needed.
- Improve Dockerfile to reduce image size.  No longer contains Alpine OS, just the Go binary and ca-certificates.


## V1.8.0

- Improved logging.
- Troubleshooting for init failures.

## v1.9.0

- Update package dependencies.
- Upgraded Go 1.23.2 to 1.24.2
- Various updates to k8s API dependencies.
