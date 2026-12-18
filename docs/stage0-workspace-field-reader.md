# Workspace-built readonly record body, experimental Linux x86-64 gate

The workspace-enabled Stage 0 executable compiles this compiler **from Laju
source**. The resulting compiler accepts a separate Laju unit on stdin,
materializes its actual declaration header and child rows, resolves typed
readonly receiver/member names against those rows, and writes real native
function bodies to stdout. HCL1, GNU tools and C are independent test
oracles only; they are not used by the workspace-built compiler.

```laju
struct Snapshot { kind: u8, sequence: usize, delta: i32 }
fn read(s: &Snapshot) i32 { return s.delta; }
```

This example writes `8b 87 10 00 00 00 90 c3` (load the i32 field at
offset 16 through RDI, then return with the value in EAX). Each successful
unit writes one eight-byte Linux x86-64 System V leaf per input function,
in source declaration order, with no ELF or descriptor wrapper. The
caller supplies a live, correctly typed record; there is no null-pointer
check for a source reference. The canonical full compiler is not in this
subset. This is neither general Stage 1 nor production support.

## Source and memory contract

- This profile accepts 1–16 primitive-only nominal records preceding 1–16
  functions, 1–32 fields per record and at most 128 fields in the unit.
  Public reader functions are allowed. Source size cap is 65,536 bytes.
  Names, primitive types, comments, signature and structural syntax use the
  prior exact full LDT1 parser. A function body must have precisely the
  tokens `{ return receiver.field; }` (trivia allowed). Its only formal has
  readonly `&NominalRecord` type; the field must belong to that nominal
  record, match that formal, and match the declared scalar result exactly.
- Child materialization follows a complete validated rewalk. The lowerer
  determines the receiver's record ordinal from the **formal child type**,
  then finds the field by source span and computes native alignment from
  preceding **field child types**. No hard-coded function or field names,
  duplicate metadata format, or seed-provided declaration API is involved.
  Layout uses scalar natural widths and alignments of 1 for u8/bool, 4 for
  i32/u32, and 8 for usize. The load uses the exact declared scalar width.
- Full LDT1 workspace regions and disjoint tail-arena selection are unchanged.
  The new code staging range is `[126736,126864)`, disjoint from the header
  canary `[126704,126736)`, child staging, token/source arena and headers at
  `[126976,131072)`. All bodies are checked before buffered stdout is
  touched. Rejected input returns 65 without an output byte, even after a
  valid earlier function. An output I/O error returns 74; no guarantee can
  retract bytes already accepted by an external stream.
- The source is the exact frozen full LDT1 compiler except its old top
  comment and unused metadata-output routines (`out_word`, `emit_table`,
  old `main`) are excluded. The dedicated leaf profile stays at 64 total
  declarations (including main) without changing the seed or earlier
  compiler. A profile split is warranted by the current bounded language
  implementation; there is no feature claim about the default compiler.

## Offline verification

This change supplies the [Laju reader compiler source](../bootstrap/experiments/readonly-field-compiler.laju).
Verification used canonical development commit
`3cf259d98b3ecdc274068739521e0242530ca0a2`, the
[workspace source patch](../bootstrap/experiments/stage0-byte-workspace.patch),
the full LDT1 source and the independent HCL1 profile. It required an
approved local development builder, a private replay harness, GNU binutils,
C and Python on Linux x86-64. Neither the builder, harness nor generated
artifact is included.

Replay independently recreates the patched compiler in two clean working
directories with empty process environments, builds the new producer
twice through that compiler's stdin/stdout entry point, and requires
byte-identical target executables (21,634 bytes, SHA-256
`f0bffc85ff441ecf37b6dfa13a9b3d63a2c371018c9398d24da86e4a13178ec9`).
`readelf` verifies separate executable/readable and writable/non-executable
load segments. The earlier seed-built HCL1 is regenerated and used only
for differential validation. HCL1 descriptors are independently checked
against C struct layout. Only after equality with both HCL1 and GNU
assembler/linker output are emitted reader bytes linked for a C caller
to execute with read-only data and guard pages. The replay covers
43 units, 310 native bodies, 19,840 native calls, 180 no-output
negative units, exact 65,536-byte sources on both sides of the unit,
wide/zero/exact-end field offsets, and an explicit sink error.

ABI reference: [x86-64 System V psABI, data representation and function
calling sequence](https://gitlab.com/x86-psABIs/x86-64-ABI/-/blob/master/x86-64-ABI/low-level-sys-info.tex).

Pending: general expressions/statements, mutable record bodies, function
calls/linkage, native executable packaging from this workspace-produced
compiler, matching self-hosting stages, and other operating systems.
