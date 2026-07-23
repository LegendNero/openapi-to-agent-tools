# Security Policy

## Supported versions

| Version | Supported |
|---------|-----------|
| 0.1.x   | yes       |

## Reporting a vulnerability

Please email security reports privately to the repository maintainers (GitHub Security Advisories preferred when the repo is public).

Do not open public issues for undisclosed vulnerabilities.

## Scope notes

- `o2t` is an offline converter by default. Remote `--spec` URLs are fetched with size and timeout limits.
- The tool does not execute generated tools against live APIs in v0.1.
- Do not commit secrets into OpenAPI examples or CI logs.
