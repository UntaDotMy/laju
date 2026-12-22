# Typed scalar record projections (source gate)

This is an opt-in pre-lowering query over tokens from the public lexer. It
does not change the driver, frozen compiler, LIR format, or backend.
`src/compiler/record_projection.laju` checks the formal's nominal record
and receiver name, its reference mutability, all declared names and scalar
types, and the requested member before exposing an offset. Run it only on
resolved local formals and declarations in a single module; it does not
establish name resolution, lifetime/alias safety, assignment RHS typing or
acceptance of an entire source file. Do not issue loads/stores from this
query alone.

The covered ABI is Linux x86-64: bool 1/1, i32 and u32 4/4, usize 8/8
(size/alignment). Layout follows declaration order and includes tail padding
as required by [the frozen contract](../../docs/freeze-stage0.md). Schemas
are deliberately limited to 1–64 fields; exact names are compared from the
original source. Unknown/nested fields, duplicates, wrong receiver or record
names and writes through a shared reference produce no partial result.

For a future qualified native test host: provide each file's unmodified
bytes and the token slice produced by `lexer::lex` of those same bytes to
the corresponding function in [checks.laju](checks.laju). Each must return 0.
For `check_frozen_build`, read the exact [historical Linux source](../../docs/stage0-linux-build-evidence.md)
with `git cat-file blob 3c13f3116050baba34545a8312febc5cc4d2bb4f`.
Check its 50,622 bytes against the canonical source SHA-256 before lexing.
The test expects `build: &Build` at token indices 106 through 109. Adding
a declaration before `peek` in the current reader moves those indices.

| Source | Entry | Expected checks |
| --- | --- | --- |
| Historical Stage 0 blob above | `check_frozen_build` | 2 shared reads of cursor, exclusive writes to cursor and bad, and 3 refusals |
| `tests/record-projection/ordinary.laju` | `check_ordinary` | 5 projected fields including width, signedness and padding; 4 refusals |
| `tests/record-projection/duplicate.laju` | `check_duplicate` | A duplicate after the matching field invalidates the whole declaration |

All refusals must leave every output member unchanged. The fixture ordinals
are pinned to these inputs; the compiler query neither uses those ordinals
nor contains their record/member names. These source fixtures do not by
themselves run the planner, compile PR 20's host wrapper, qualify a seed,
or measure release performance.
