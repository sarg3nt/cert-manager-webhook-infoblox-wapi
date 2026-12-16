# Security Policy

## Supported Versions

| Version | Supported                                                                                              |
| ------- | ------------------------------------------------------------------------------------------------------ |
| 4.x     | Yes                                                                                                    |
| 3.x     | No. Affected by a credential exposure fixed in 4.0.0; see [Upgrading to 4.0](docs/upgrading-to-v4.md). |
| < 3.0   | No. Affected by the same issue.                                                                        |

- OS and dependency updates are applied monthly. A patch release is cut automatically with a new Docker image.
- A new Helm chart is released with each release, and its `appVersion` is updated automatically.
- You are responsible for upgrading to the new Helm chart.
- Dependabot keeps dependency versions current.

For how the webhook handles credentials and what it protects against, see the [Security Model](docs/security-model.md).

## Reporting a Vulnerability

- Report vulnerabilities privately by email to [security@sarg3.net](mailto:security@sarg3.net). Please do not open a public issue for anything that could put users at risk.
- Low-impact issues with no security risk to users (for example hardening suggestions) can be opened as a GitHub issue.
