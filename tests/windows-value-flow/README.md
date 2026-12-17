# Grouped arithmetic and lazy i32 conditional tests

`calculator-overflow.laju` and `calculator-digit.laju` use the unchanged
arithmetic helper definitions from the published calculator. Their small
drivers read a byte and test chosen numeric boundaries. `lazy-divisor.laju`
uses computed branches to prove dormant divisions do not trap.

| Source | Selected input to stdout (hex) | Generated PE SHA-256 |
| --- | --- | --- |
| `calculator-overflow.laju` | `00→00`, `01→00`, `02→01`, `03→01`, `04→00` | `4911ce6a45a9bfe1636176100ce0e9ca9b5bc4fb437b3f81ab191b5188cf78ec` |
| `calculator-digit.laju` | `37→00`, `38→01`, `39→00`, `3b→01` | `d36257a955e6eebc40e1e7b68c8f2dccb37cd15ecac2b112b7ed0eafde0ce79e` |
| `lazy-divisor.laju` | `00→2a`, `01→09`, `03→03` | `53a81a83f5daa265f95459b21965f652b24a1357ba6eb3f56a0f21743001188c` |

All listed cases exit 0 and write no stderr.
See [the experimental contract](../../bootstrap/PE64-experiment.md).
