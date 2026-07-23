# Export formats

```bash
o2t export --in ./tools --format <fmt> --out ./export
```

| Format | Output |
|--------|--------|
| `platform` | ToolDraft YAML + `_manifest.json` |
| `openai` | `tools.json` (function tools) + `governance.json` |
| `langchain` | `tools.json` + `README_LANGCHAIN.md` |
| `mcp` | `tools.json` with `inputSchema` |

OpenAI function entry shape:

```json
{
  "type": "function",
  "function": {
    "name": "list.pets",
    "description": "...",
    "parameters": { "type": "object", "properties": {} }
  }
}
```
