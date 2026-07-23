# Tool Definition

See [../SPEC.md](../SPEC.md) for the frozen v0.1 schema.

## Governance fields (summary)

| Field | Meaning |
|-------|---------|
| `risk_level` | low / medium / high / critical |
| `side_effect` | none / read / write / delete / execute |
| `idempotency` | safe / idempotent / non_idempotent / unknown |
| `confirmation` | never / recommended / required |

Heuristics are explained in `annotations.governance_reasons` so humans and Agents can audit the draft.
