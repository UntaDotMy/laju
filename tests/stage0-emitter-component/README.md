# Stage 0 emitter component inputs

These fixed sample programs copy their emitter definitions from the
pinned original Stage 0 source identified in the
[experiment notes](../../docs/linux-emitter-component-experiment.md).
They exercise the isolated Stage 0 extension via an actual native
call to the emitter, not the public toolchain.

- `emit-73.laju` exits 73 by reading a byte stored by `emit`.
- `immediate-hex.laju` exits 120, the low byte of `0x12345678`.
- `call-odd.laju` exits 72, the first byte of the padded sequence.

The fixture exit values are illustrations, not the oracle: private
tests checked every relevant byte and neighboring sentinels, limits,
runtime input variation, and previous frozen outputs.
