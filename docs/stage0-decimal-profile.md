# Source-derived canonical decimal and runnable numeric flow

The unchanged full canonical Stage 0 unit is ingested through LDT1. Its
actual `decimal` body is lowered with the actual `peek` and `digit`
callees. The wrapper chooses the root and predicate declarations, and the
existing peek lowerer selects `peek`. The decimal lowerer does not embed
canonical local names, record offsets, or numeric thresholds. Each callee
is validated and emitted from source, not substituted by a C fixture.

## Supported source and ABI

The root is an i32 function with ordered formals `(&[u8], &mut record)`.
Its profiled body initializes an i32 accumulator, tests
`predicate(peek(slice, record))`, rereads the byte with the second peek,
performs the checked unsigned byte subtraction, and checks the signed
bound using division by a positive i32 literal. It can then set a selected
bool member and return, or do checked i32 multiply/add and advance the
usize cursor with checked addition. It loops back to the first condition.
Names, bounds, initial value, selected fields and arithmetic constants are
source-derived. Both cursor references resolve to the same field. The peek
record type must match the root's nominal record, borrowed immutably by
peek; the selected predicate takes a u8 and returns bool. Formal/local
shadowing of a callee, wrong signatures, and unsupported shape are rejected.
The profile does not implement arbitrary expressions or add runtime fuel.
If alternate source reads a different field in its peek body than the loop
advances, termination is not guaranteed; canonical peek reads that cursor.

SysV AMD64 uses a 40-byte aligned frame for the saved slice, record and
locals. The scanner restores caller-saved peek arguments, calls the real
predicate, and has a checked backward rel32 to its condition. Canonical
peek returns zero at exact end, and traps beyond end. Runtime overflow
preserves earlier cursor advances; compiler rejection leaves the disjoint
output untouched. DCL1 carries magic plus u32 decimal, peek and digit text
sizes, followed by those three linked functions. The boundaries and all
call/backward branch displacements are validated; this is not an ELF or
arbitrary loader.

## Evidence and scope

The shipped split source exposes `compile_decimal_chain` for the source,
root and predicate selectors, with separate scratch and output buffers.
The test run used an independent GNU assembler oracle and a private
native-state test harness; no seed, harness or generated code is shipped.

The split profile appends byte-identical prior peek/scalar definitions
from a pinned declaration adapter to the pinned immediate emission
adapter, then the new decimal part. Both the pinned source unit and the
unchanged seed are required. Source SHA-256 is
`a84858596122bcf1c4c253a9edc26ff56c3c48c642dabb7e531e3195358b2e6b`;
the canonical scanner adapter ELF is 184,927 bytes. Canonical DCL1
SHA-256 is `d2ea25ca97037aa2a6b97b7d1429491055c38c0693e05c3631c30ed14490b17f`,
with 212 decimal, 24 peek and 51 digit text bytes.

Observed on one Linux x86-64 worker: **20 exact GNU assembler scanner
triples, one exact emission pair, 1,437 normal native ABI/state cases,
493 exact SIGILL cases, 150 traps preserving prior cursor advances,
34 compile-atomic rejects, 19 output-tail checks, two short buffers, and
18 direct seed canonical source differentials**. The native guard-page
harness links only assembler-matched text. It includes the 2147483647
boundary, failing next digit, exact/beyond-end cursor, byte/cursor and
signed arithmetic traps, alternate record layouts and reordered
declarations. The direct seed witness separately compiles the unchanged
Build/peek/digit/decimal definitions with a byte-fed test wrapper.

## Runnable compiler-flow witness and remaining closure

A C harness only orchestrates the generated functions. Six numeric source
strings (`0`, `1`, `41`, `42`, `305419896`, `2147483647`) pass
through the actual generated canonical decimal/peek/digit. The actual
generated emit/immediate/emit then produce `mov eax,imm32; ret`
fragments. The harness compares every byte against independently assembled
reference text before linking the fragments. All six resulting native
functions return their original values. Fragment text SHA-256:
`19deb19711c4763b353a5415bc9ff6d52710fd357b0307a34b7c8a96752c057c`.

This is a real compiler component flow, not source lowering of all
canonical `atom` paths. Decimal is on-path for the canonical `atom`
decimal case and the `compile_standalone` exit-status parser. A first
complete source-lowered expression path still needs the actual atom
dispatch and recursive expression bodies, typed calls and branch/stack
state. The real `emit_while` additionally needs `compare_and_branch`
(with expression, comparison and saved operand paths), scanner `word`,
and actual recursive statement/assignment handling in `update_statement`.
The separate `patch_branch → put32` evidence does not close those gaps.
This proves neither full Stage 1 nor production, Windows, mobile or Web
support and is not a benchmark claim.

References: [Intel 64 instruction-set manual](https://www.intel.com/content/www/us/en/developer/articles/technical/intel-sdm.html)
and [AMD64 SysV ABI stack/register calling rules](https://gitlab.com/x86-psABIs/x86-64-ABI/-/blob/master/x86-64-ABI/low-level-sys-info.tex).
