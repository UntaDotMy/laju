# Windows pilot direct calls

The three tests compile actual helper functions, not embedded programs.

| Source | Examples | PE SHA-256 |
| --- | --- | --- |
| `byte-call.laju` | Input `00/20/7f` gives stdout `01/41/ff`, exit 0; input `80` exits 101 | `ba71b87aa645103d86880aac9fd8f8cf78df66cff963236a3ed1b503ea11043f` |
| `arities.laju` | Three calls of arity 0, 1 and 2, exit 42 | `6f794f4b904d2975be5d1e4b0fc1c4b60a8c6934d8b3140c876fc0f6f79e9713` |
| `helper-overflow.laju` | Input `01` exits 0; input `c8` traps in the helper and exits 101 | `ba5db0fc504c2b249c58e2ccc5a840759fe8e76c0574c57fbf6cf0f3947b45b2` |

All cases expect empty stderr. See [the bootstrap experiment](../../bootstrap/PE64-experiment.md).
