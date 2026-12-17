# Three-module chain smoke inputs

The fixed project entry `src/main.laju` imports `src/a/b.laju`.
That middle module calls `src/z.laju`. The C development driver opens
the three files separately; Laju computes the keys and generates ELF.
Changing only the returned number in `src/z.laju` changes the native
exit code. The included fixture returns 73.

See the [experimental source profile](../../docs/three-module-chain-experiment.md).
The fixture is not a test of the public compiler or Windows.
