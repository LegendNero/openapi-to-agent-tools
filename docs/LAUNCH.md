# Launch kit (v0.1.0)

Copy-paste assets for public launch. Do not invent metrics.

## One-liner

> OpenAPI → Agent tools with risk, confirmation, and lint — offline, Apache-2.0.

## Short pitch (Twitter / X / LinkedIn)

```text
Shipped o2t: turn any OpenAPI 3.x into Agent-ready tools in one CLI.

Not just name+schema — risk_level, side_effect, confirmation drafts + lint for messy enterprise specs.
Export: OpenAI functions · LangChain · MCP · platform ToolDraft.

Offline. No login. Apache-2.0.

https://github.com/LegendNero/openapi-to-agent-tools

o2t import --spec openapi.yaml --out ./tools && o2t lint ./tools
```

## Hacker News (Show HN)

**Title:** Show HN: o2t – OpenAPI to Agent tools with governance lint (MCP/OpenAI)

**Body:**

```text
Hi HN,

I built o2t because wiring enterprise OpenAPI into Agents usually stops at “function schema”, then production DELETE/payment tools get called without confirmation or review.

o2t:

1. Imports OpenAPI 3.0/3.1 (YAML/JSON)
2. Emits ToolDrafts with risk_level / side_effect / idempotency / confirmation
3. Lints missing descriptions, weak schemas, write ops (CI-friendly --fail-on)
4. Exports platform, OpenAI, LangChain, and MCP formats

Defaults: offline, no telemetry, Apache-2.0. Commercial control plane (publish ACL, budgets) is intentionally out of scope for the OSS tip.

Repo: https://github.com/LegendNero/openapi-to-agent-tools

Would love feedback on the naming algorithm and lint rules for real-world messy specs.
```

## Reddit (r/LocalLLaMA / r/golang / r/mcp)

```text
Title: o2t – OpenAPI → MCP / OpenAI tools with risk + confirmation drafts

Body:
If you expose REST APIs to local agents, raw OpenAPI→tool dumps are dangerous.

o2t generates tool defs with governance fields and a lint command:

  o2t import --spec api.yaml --out ./tools
  o2t lint ./tools
  o2t export --in ./tools --format mcp --out ./mcp

OSS, offline, Apache-2.0:
https://github.com/LegendNero/openapi-to-agent-tools
```

## 中文（掘金 / 即刻 / 技术群）

```text
开源了 o2t：把 OpenAPI 3.x 一键转成 Agent Tool，并自动草稿风险等级 / 副作用 / 是否需确认，还带 lint。

- 导出 OpenAI function / LangChain / MCP
- 默认离线、无登录、无埋点
- Apache-2.0

仓库：https://github.com/LegendNero/openapi-to-agent-tools

o2t import --spec openapi.yaml --out ./tools && o2t lint ./tools
```

## Suggested topics (GitHub)

`openapi` `openapi3` `agent` `llm` `mcp` `openai` `langchain` `tool-calling` `cli` `golang` `governance`

## Screenshot checklist

1. Terminal: import petstore risk summary  
2. Terminal: lint messy-spec findings  
3. Snippet of `delete.pet.yaml` with `confirmation: required`  
4. `export/openai/tools.json` head  

## Day-1 ops

- [ ] Public repo description + website empty or product landing  
- [ ] Topics set  
- [ ] Release v0.1.0 with binaries  
- [ ] Pin README demo to release tag  
- [ ] Watch Issues; label `good first issue` for lint rule PRs  
