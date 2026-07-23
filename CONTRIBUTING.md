# Contributing

Thanks for helping improve `openapi-to-agent-tools` (`o2t`).

## Welcome contributions

- Bug fixes and clearer error messages
- Lint rules with tests and SPEC updates
- Example OpenAPI fixtures
- Docs / quickstart improvements
- Export format fixes aligned with SPEC.md

## Out of scope for this OSS repo

- Multi-tenant control plane, budget hard limits, SSO
- Login / push to commercial SaaS (placeholders only)
- Full API gateway or model routing

Please discuss large design changes in an issue before large PRs.

## Development

```bash
go test ./...
go build -o bin/o2t ./cmd/o2t
# monorepo checkout: cd tools/openapi-to-agent-tools first
```

Naming and ToolDraft fields are frozen in `SPEC.md`. Breaking changes need a major version bump.

Good first issues: new lint rules (with tests), example specs, export-format docs.
