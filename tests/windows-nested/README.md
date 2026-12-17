# Experimental PE64 nested calls

The fixtures consume runtime bytes. `chain19.laju` actually executes
nineteen user-helper calls (twenty function records with main).
`nested-expression.laju` exercises both pending arithmetic values and
nested arguments around calls.

| Source | Sample input bytes (hex) | Output bytes (hex), exit 0 | Generated PE SHA-256 |
| --- | --- | --- | --- |
| `chain19.laju` | `00`, `18`, `dc` | `12`, `2a`, `ee` | `5101cb2cec412f5e06159d7829e2c074794ecc8fdebfa313ee6278693d09514f` |
| `nested-expression.laju` | `00`, `05`, `1d` | `15`, `3d`, `fd` | `8ff8c21da6f920010250836bcf7cd4ea939bbbbdac46d6c914d0a56599033987` |

Inputs `ee` for the chain and `1e` for the nested expression exceed the
valid byte result and exit 101 with no stdout. All stderr is empty.
