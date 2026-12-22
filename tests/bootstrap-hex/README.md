# Standalone Stage 0 hexadecimal integers (source fixture)

Compile this fixture in one unit with the exact candidate `bootstrap/stage0.laju`.
Supply the check function with disjoint mutable buffers: 4,096 scratch bytes and
two 1,024-byte outputs. Zero is success. Compare all returned bytes to equivalent
decimal controls; for the exit-42 pair also check the 132-byte length and key
instruction bytes. Before release, compare its complete ELF digest against the
historical reference in [the build evidence](../../docs/stage0-linux-build-evidence.md).
Success is compiler-only; no generated ELF need be run. Reject cases must return
-1 and leave the whole output unchanged. The fixture has not been compiled or run.

Handles only bare 0x/0X positive magnitudes through 2147483647 (including zero).
Decimal behavior is unchanged; hex separators, suffixes and wraparound are not
accepted by this standalone subset. Main's independent exit range stays 0..255;
a larger magnitude can participate in an expression yielding a valid status.
This does not add u32 typing, ref/slice operations, record support or self-hosting.
It does not change the ordinary compiler's lexer or parser. Use the separate
typed frontend and its own tests for claims about the full language.
