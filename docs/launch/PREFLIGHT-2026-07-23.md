# Preflight checklist — 2026-07-23

Status: **PASS** (automated)

| Check | Result |
|-------|--------|
| Public repo HTTP 200 | ✅ |
| Visibility public | ✅ |
| Description + topics | ✅ |
| Release v0.1.0 assets (darwin arm64/amd64, linux arm64/amd64, windows amd64) | ✅ |
| install.sh → darwin/arm64 native binary | ✅ `o2t version 0.1.0` |
| Petstore import/lint/export openai+mcp | ✅ 5 tools |
| Payments high/critical tips | ✅ 3 high + 1 critical |
| Messy-spec lint findings | ✅ warnings present |
| EN README / ZH README / install.sh links | ✅ HTTP 200 |
| `delete.pet` confirmation=required | ✅ |

## Links to paste in posts

- Repo: https://github.com/LegendNero/openapi-to-agent-tools
- Release: https://github.com/LegendNero/openapi-to-agent-tools/releases/tag/v0.1.0
- ZH README: https://github.com/LegendNero/openapi-to-agent-tools/blob/main/README.zh-CN.md
- Install: `curl -fsSL https://raw.githubusercontent.com/LegendNero/openapi-to-agent-tools/main/scripts/install.sh | bash`

## Verified demo commands

```bash
curl -fsSL https://raw.githubusercontent.com/LegendNero/openapi-to-agent-tools/main/scripts/install.sh | bash
# or clone + use examples from repo
o2t import --spec examples/payments-write/openapi.yaml --out ./tools-pay
o2t lint ./tools-pay
```

## Screenshot sources (local preflight run)

Generated under `/tmp/o2t-preflight/shots/` on the author machine:

- `import-payments.txt` — best social proof (high/critical risk)
- `lint-payments.txt`
- `import-petstore.txt` / `lint-petstore.txt`
- `delete.pet.yaml` — confirmation: required
