# o2t Tool Definition Specification (v0.1)

Status: Frozen for v0.1  
Date: 2026-07-23  
CLI: `o2t`  
License: Apache-2.0

## 1. Scope

This document freezes:

1. ToolDraft document shape (`apiVersion: agent.tools/v1`)
2. Deterministic naming algorithm
3. Lint rule codes and severities
4. CLI exit codes
5. On-disk layout for import/export

Breaking changes require a major version bump of both CLI and `apiVersion`.

## 2. ToolDraft

### 2.1 Document envelope

```yaml
apiVersion: agent.tools/v1
kind: ToolDraft
metadata:
  name: string                 # required, unique within import
  version: string              # default 0.1.0
  source:
    type: openapi              # fixed for import path
    spec_hash: string          # sha256 of normalized raw bytes
    operation_id: string       # may be empty
    method: string             # upper-case HTTP method
    path: string               # OpenAPI path template
    spec_title: string
    spec_version: string
spec:
  description: string
  input_schema: object         # JSON Schema subset (type object)
  output_schema: object
  risk_level: low|medium|high|critical
  side_effect: none|read|write|delete|execute
  idempotency: safe|idempotent|non_idempotent|unknown
  confirmation: never|recommended|required
  timeout_ms: integer
  retry_policy:
    max_attempts: integer
    retryable_errors: [string]
  permissions: [string]
  data_classification:
    input: unknown|public|internal|confidential|restricted
    output: unknown|public|internal|confidential|restricted
  cost_tags:
    category: string
  annotations:
    generated_by: string       # e.g. o2t@0.1.0
    warnings: [string]
    governance_reasons: [string]
    deprecated: boolean        # optional
```

### 2.2 File layout after `o2t import`

```text
<out>/
  _manifest.json
  <tool-name>.yaml   # or .json when --format json
```

`_manifest.json` fields:

```json
{
  "generated_by": "o2t@0.1.0",
  "spec_hash": "sha256:...",
  "spec_title": "...",
  "tool_count": 18,
  "tools": [{"name": "...", "method": "GET", "path": "...", "risk_level": "low"}]
}
```

## 3. Naming algorithm (deterministic)

Given one operation `(method, path, operationId)`:

1. If `operationId` is non-empty after trim:
   - Replace `/` and spaces with `_`
   - Split camelCase / PascalCase boundaries (`listPets` → `list_Pets`)
   - Split on non-alphanumeric (keep `_` then split snake to dots)
   - Lowercase tokens
   - Join with `.` → candidate (`get_customer` → `get.customer`, `listPets` → `list.pets`)
2. Else candidate = `{method_lower}.{path_slug}` where path_slug is path with `{param}` → `param`, `/` → `.`, strip leading/trailing dots; **underscores in param names are preserved** (`customer_id` stays `customer_id`).
3. Sanitize: only `[a-z0-9._]`, collapse consecutive `.`, trim edges, max 64 chars (truncate with care to keep uniqueness).
4. Within one import run, if name already used, append `.` + first 6 hex chars of `sha256(method + " " + path)` (lowercase).
5. If still colliding (extremely rare), append `.` + incrementing integer.

Same input bytes + same algorithm version always produce the same names.

## 4. Governance heuristics

| Signal | risk_level | side_effect | idempotency | confirmation |
|---|---|---|---|---|
| GET / HEAD / OPTIONS | low | read (none for OPTIONS) | safe | never |
| PUT / PATCH | medium | write | idempotent | recommended |
| POST | medium | write | non_idempotent | recommended |
| DELETE | high | delete | idempotent | required |
| path matches `(?i)admin|payment|transfer|execute|command|refund|charge` | raise one level (cap critical) | — | — | raise (never→recommended, recommended→required) |

All applied reasons are listed in `annotations.governance_reasons`.

Defaults:

- `timeout_ms`: 3000
- `retry_policy.max_attempts`: 2 for safe/idempotent reads; 1 for non_idempotent writes
- `cost_tags.category`: `api_read` if side_effect is none/read else `api_write`

## 5. Lint rules (v0.1)

| Code | Severity | Condition |
|---|---|---|
| `MISSING_DESCRIPTION` | warning | description empty or only method+path fallback shorter than 12 chars of useful text and original op had no summary/description |
| `WEAK_SCHEMA` | warning | input/output missing type, or object with only additionalProperties and no properties |
| `WRITE_WITHOUT_CONFIRMATION` | warning | side_effect in write/delete/execute and confirmation=never |
| `DELETE_HIGH_RISK` | warning | side_effect=delete and risk_level not high/critical |
| `EMPTY_OUTPUT_SCHEMA` | warning | output_schema empty or generic `{type:object}` without properties and warning was annotated |
| `NAME_TOO_LONG` | error | name length > 64 |
| `NAME_INVALID` | error | name does not match `^[a-z0-9][a-z0-9._]*$` |
| `MISSING_OPERATION_ID` | info | Only with `o2t lint --check-operation-id`: an OpenAPI source has an absent or blank `operation_id`, so naming falls back to the HTTP method and path. |
| `WRITE_OPERATION` | info | side_effect is write/delete/execute |

## 6. CLI exit codes

| Code | Meaning |
|---:|---|
| 0 | success |
| 1 | generic error |
| 2 | spec parse / load failure |
| 3 | lint fail-on threshold reached |
| 4 | export failure |

## 7. Export shapes

### 7.1 platform

ToolDraft files (yaml or json).

### 7.2 openai

`tools.json` array of:

```json
{
  "type": "function",
  "function": {
    "name": "...",
    "description": "...",
    "parameters": { }
  }
}
```

Companion `governance.json` maps name → governance fields.

### 7.3 langchain

`tools.json` array of `{name, description, parameters}`.  
`README_LANGCHAIN.md` with minimal load snippet.

### 7.4 mcp

`tools.json` array of `{name, description, inputSchema}`.

## 8. Non-goals (v0.1)

- Login / push / live try against production
- Full JSON Schema draft validation of nested allOf/oneOf edge cases beyond kin-openapi resolution
- GraphQL / gRPC
- Telemetry by default
