# Packed token intake in the actual mutable Laju compiler

The [integrated compiler source](../bootstrap/experiments/packed-mutation-compiler.laju)
uses independently verified two-byte token starts in the Linux mutable
record/body code generator, not just in a metadata command.
It preserves the compiler's exact source lexer; token kinds and lengths
are recomputed from immutable source using a relocated four-slot cache.
The older mutable source and all earlier artifacts remain frozen. A pure
low-byte arithmetic helper was inlined to use exactly 64 non-main helper
slots without altering native programs.

Two clean builds of this 52,221-byte Laju source by the exact workspace
Stage 0 produce a 60,515-byte executable:
3cdf21cfa421f7b39b11e3aa43faca56341ee9bb3e0dfdfb96e5b6325e12b3de.
No frozen seed, source-size limit, or workspace mapping increased.
The regenerated mutable-record demo matches the previous native ELF
byte for byte and independently re-executes the same observed mutation.

## Space and actual own-source outcome

- The unchanged 60,480-byte reserve [65536,126016) holds 30,240 u16
  starts. This compiler's own 21,565 tokens occupy [65536,108666).
  The 32-byte cache [126028,126060) abuts but does not share the cursor
  at [126024,126028); it is separate from child-name slots starting
  126064 and native reader code staging at [126736,126864).
- An audited test-only build of the initial integration parsed all 65 declarations and 86
  child rows of its own 52,221-byte source, materialized them and reached
  cursor 21,565. Child rows first use [52221,53597) in the source
  tail; the additional main/helper plan reserve ends at 54877.
  Padding the source to 65,536 bytes makes its child/IR arena instead
  start at 108666 in the disjoint token tail. Both choices are replayed.
  Its full 3,464-byte LDT1 matches the independent exact streaming oracle:
  969e2f39e4f1f08812af12ad1462e4fa959236801982f139d8917a279d833c2c.
- The first actual code-phase blocker is the second ordinary helper,
  **ws_write**, zero-based declaration 1, name span [72,80).
  This native profile classifies only one ordinary helper; it does not
  reach its own helper-body lowering or emit an ELF. The normal
  executable exits 65 with **empty stdout and stderr**. A separate
  test-only observer records the completed LDT1 and reason on stderr
  while leaving stdout empty. The corrected shipped source still produces
  the same LDT1 bytes with the independent packed inventory and rejects
  its own source without output. The shipped executable has no observer.
  A second small controlled comparison with
  only one helper isolates another next gap: inside that helper an
  otherwise valid bootstrap workspace intrinsic operand is rejected;
  replacing the operand by its scalar formal makes the test compile.
- At exact 65,536 source bytes and one 16-byte declaration child, the
  two 640-byte body-plan reservations make 29,592 tokens the combined
  arena edge; 29,593 passes lexing but has insufficient tail space.
  30,240 tokens still fit the tape and 30,241 fails lexing safely.
  The matching frozen workspace ELF has 147,456 mapped writable bytes,
  including buffered stdio, not a measured RSS.

## Symbol indices and offline verification

The shipped source uses a separate mutability marker at 32,768. Valid
packed indices are at most 30,239, so they cannot alias the marker.
The corrected build preserves all 120 earlier target ELFs. A separate
lexer-backed decoder probe distinguishes mutable and immutable names at
16,400, 17,000 and 30,240 tokens. The full typed body subset does not
accept those dense probe programs; the result is decoder validation,
not full dense native-code generation.

Linux x86-64 verification pins canonical development commit
`3cf259d98b3ecdc274068739521e0242530ca0a2`, the
[workspace source patch](../bootstrap/experiments/stage0-byte-workspace.patch)
and earlier reviewed compiler profiles. The approved development seed,
test harness, observer and binaries are not distributed here.

Linux x86-64 with Python 3, GNU binutils and patch. Replay verifies 120
target pairs across all earlier mutation/helper/loop/body fixtures
byte-for-byte (ordered source+target manifest SHA-256
d71f10f21137da71b07dcf22a2b7813028efa40899fc49ee79be08d16c4346d4),
32 atomic prior failures, and five new GNU/C-gated native runs through the
integrated path. No change to the default compiler or CI. Full declaration
intake is **not self-compilation**. The next gate is a checked multi-helper
function/frame table and reusable bounded workspace intrinsic operands.
