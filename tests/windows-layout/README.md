# Experimental PE text sizing

These inputs stress the same computed Windows subset with repeated
ordinary source operations. Each input goes through the compiler;
there is no preset binary or filename dispatch in the compiler.

| Source | Machine code bytes | Total PE bytes | Exit | Stdout hex |
| --- | ---: | ---: | ---: | --- |
| `large-exit.laju` | 704 | 3584 | 36 | empty |
| `paged-stdout.laju` | 4348 | 7168 | 0 | `df` |

The PE hashes are respectively
`473ce447d199762f76949bc22b6976ec56e6e54c5df443aab366873d954a5198`
and `c8222a50be9bb25c6d064b1545060fb9f088b71969d6da179e43727c67947beb`.
Required stderr for both is empty. See [the bootstrap experiment](../../bootstrap/PE64-experiment.md).
