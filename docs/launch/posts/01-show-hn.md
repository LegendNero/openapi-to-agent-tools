# Show HN

**Title:** Show HN: o2t – OpenAPI to Agent tools with governance lint (MCP/OpenAI)

**URL (optional):** https://github.com/LegendNero/openapi-to-agent-tools

**Text:**

```text
Hi HN,

I built o2t because wiring enterprise OpenAPI into Agents usually stops at “function schema”, then production DELETE/payment tools get called without confirmation or review.

o2t:

1. Imports OpenAPI 3.0/3.1 (YAML/JSON)
2. Emits ToolDrafts with risk_level / side_effect / idempotency / confirmation
3. Lints missing descriptions, weak schemas, write ops (CI-friendly --fail-on)
4. Exports platform, OpenAI, LangChain, and MCP formats

Defaults: offline, no telemetry, Apache-2.0. Commercial control plane (publish ACL, budgets) is intentionally out of scope for the OSS tip.

Install (macOS Intel + Apple Silicon auto-detect):
  curl -fsSL https://raw.githubusercontent.com/LegendNero/openapi-to-agent-tools/main/scripts/install.sh | bash

Repo: https://github.com/LegendNero/openapi-to-agent-tools

Would love feedback on the naming algorithm and lint rules for real-world messy specs.
```
