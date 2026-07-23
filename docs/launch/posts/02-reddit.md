# Reddit

## r/LocalLLaMA or r/mcp

**Title:** o2t – OpenAPI → MCP / OpenAI tools with risk + confirmation drafts

**Body:**

```text
If you expose REST APIs to local agents, raw OpenAPI→tool dumps are dangerous (DELETE / payments with no confirmation).

o2t generates tool defs with governance fields + a lint command:

  curl -fsSL https://raw.githubusercontent.com/LegendNero/openapi-to-agent-tools/main/scripts/install.sh | bash
  o2t import --spec api.yaml --out ./tools
  o2t lint ./tools
  o2t export --in ./tools --format mcp --out ./mcp

OSS, offline, Apache-2.0, macOS Intel + Apple Silicon binaries:
https://github.com/LegendNero/openapi-to-agent-tools
```

## r/golang

**Title:** o2t: OpenAPI 3.x → Agent ToolDrafts (Go CLI, offline)

**Body:** same install + repo; emphasize pure Go CLI, Apache-2.0, release binaries.
