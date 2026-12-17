# Experimental Win64 helper bodies

These fixtures take their inputs from stdin at runtime. The signed
return test checks that a negative result goes through the helper
epilogue to its caller instead of becoming a premature process exit.

| Source | Selected input to stdout (hex) | Generated PE SHA-256 |
| --- | --- | --- |
| `digit-checksum.laju` | `00→00`, `18→08`, `7f→0d`, `ff→0f` | `be041f8cd958ca2ec601df02ec705440a7ce926d5d481f700f3f11e6e6c03a76` |
| `nested-loop.laju` | `04→0b`, `16→fe`; `17` traps with status 101 | `11fe490cdcf7f261e373be89df08baa05b6d3bc657847f0796415c345e8ca1f0` |
| `guard-return.laju` | `00→00`, `01→0f`, `1e→2c`; `ff` traps with status 101 | `44d895858e83da91dbcb4479510ac9d6491690d59486324fb4e07603a1694ce6` |

Successful outputs exit 0. Traps and stderr are silent.
See [the experimental contract](../../bootstrap/PE64-experiment.md).
