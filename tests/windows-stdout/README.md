# Experimental Windows stdout fixtures

These are source inputs for the opt-in PE stdout pilot. The tests compare
raw bytes, including NUL and 0xff, and expect no stderr.

| Source | Stdout hex | Exit | Generated PE SHA-256 |
| --- | --- | --- | --- |
| `stdout-a.laju` | `41` | 0 | `fd0cd30ba51ae02a333e2bc11bbeb20bff50dd61603b584236a211dbf752a202` |
| `stdout-zero.laju` | `00` | 0 | `ab9a0a385411e71ca3d917e425501ad3c7594e12eb455e0b0b61a474258bd1f6` |
| `stdout-ff.laju` | `ff` | 0 | `3a83dafb17226d13866284c16b42002115675b410de34c4b717dfd980a811fa9` |
| `stdout-range.laju` | empty | 101 | `d753160e862228100482c8d6d6c484fec2a34a387c9ec98fdd1546d9b9342567` |

See [the bootstrap experiment](../../bootstrap/PE64-experiment.md).
