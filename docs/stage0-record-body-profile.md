# Experimental typed record guard and byte-slice writes

The unchanged canonical Stage 0 unit is passed as a whole. Its actual
`emit` function lowers to 62 bytes of Linux SysV AMD64 function text.
No name, field offsets or canonical body are specified in the compiler.
The caller selects a declared function by name; the LDT1 signature resolves
the mutability and record ordinal, and its record fields provide the sizes,
alignments, types, and exact member offsets. The profile has also been
tested on unrelated records and reordered/mixed fields, including offsets
above 127 bytes and a second record with ambiguous field spellings.

## Bounded supported profile

A void function with ordered formal types (`&mut record`, `&mut [u8]`,
`u8`). The nominal record must already be declared and contain only
supported scalar fields. Formal and field names are resolved from the
selected declaration. The body supports up to 16 prefix guards, followed
by 1–32 source-ordered actions:

    guard    := "if" operand comparator operand "{" bool_write "return" ";" "}"
    action   := bool_write
              | record.usize_field "=" operand [ ("+" | "-") operand ] ";"
              | buffer "[" operand "]" "=" u8_formal ";"
    bool_write := record.bool_field "=" ("true" | "false") ";"
    operand  := record.usize_field | buffer.len | unsigned_literal
    comparator := "==" | "!=" | "<" | "<=" | ">" | ">="

The source accepts bounded decimal/hex literals representable as `usize`.
Unsupported casts, incompatible field types, readonly borrows and unknown
names are rejected. No calls, local declarations, arbitrary pointer access,
or nested/else guards are supported. Other bodies in the input pass only
the existing declaration/lexing validation; this proof does not claim to
compile the canonical compiler.

The record is in RDI, buffer pointer/length in RSI/RDX, and byte in CL.
The function assumes valid, disjoint, mutably borrowed record and slice
objects backing those declared ranges. Field layout matches the native
scalar profile (one-byte bool/u8, four-byte i32/u32, eight-byte usize).
A buffer index is checked as unsigned against its slice length before
each store; arithmetic carry/borrow traps before the associated field
store. Earlier writes are not rolled back if a following action traps.
In canonical `emit`, the record's full guard sets `bad` and returns
before the slice access; otherwise the checked byte store happens before
the checked update to `next`. Runtime arithmetic/slice traps are distinct
from compile-time output atomicity: compilation stages bounded output in
scratch and does not mutate the output buffer on any rejection.

## Offline reproduction

The [frozen Linux x86-64 profile source](../bootstrap/stage0-record-body-profile.laju)
is the exact dependency-closed unit independently used below. The
development adapter selects a declared function and passes separate
source, scratch and output buffers. GNU assembly and C were independent
test oracles only. The test harness, private builder, and emitted
binaries are not part of this branch.

Both the pinned compact and recursive source bases are accepted. The
frozen development seed rejects the full additive compact adapter at its
existing generated-code cap (exit 65, no output ELF). The proof therefore
extracts only unchanged required frontend and backend definitions and
appends `record.part.laju`. This dependency-closed source is byte-identical
from the two pinned bases, SHA-256
`2c4cf51c27cef13cb3ecf7f260a1560aa5bbb45cf59f1b6d8cd5e7eceb2150a3`.
Its canonical witness adapter ELF is 69,505 bytes through the actual
`compile-stage0-stdio` command. The cap, seed and old codecs are unchanged.
This is a split profile, not evidence that the unified adapter builds.

Observed on one Linux x86-64 worker: 23 byte-for-byte GNU as matches, 503
successful native guarded-page cases, and 257 exact SIGILL traps rather than
SIGSEGV. The 150 traps after earlier writes assert all earlier mutations and
absence of later mutations. Guard-page record and slice tests also verify
padding and unrelated bytes stay unchanged. All 30 malformed inputs leave
compiler output untouched; 22 valid outputs preserve the output tail; two
short-buffer cases pass. The 62-byte canonical `emit` SHA-256 is
`9be5e1fc56d4ffadec42c3d9200fc4c3bcb682273468a82362053954b57dab9b`.
C independently checks the expected layouts with `offsetof`/`sizeof`
assertions. Only oracle-matched bytes are linked into the native harness.
There is no Windows, whole compiler, self-hosting, release or speed claim.

Primary references: [AMD64 psABI aggregate layout and register calling sequence](https://gitlab.com/x86-psABIs/x86-64-ABI/-/blob/master/x86-64-ABI/low-level-sys-info.tex)
and [Intel instruction-set reference](https://www.intel.com/content/www/us/en/developer/articles/technical/intel-sdm.html).

## Linked ordered byte emissions from actual source

The separate `compile_immediate_chain` entry selects two real source
declarations. It lowers a void caller with a mutable record reference,
a mutable byte slice and a `u32`, and a compatible typed record-body
callee with the same record and slice and a `u8` byte. The caller
contains 1–16 ordered direct calls with the same first two live
borrowed parameters. The last argument selects the low byte from
the word, optionally after a validated constant logical shift in
0–31, with a mask of 255 and an explicit `u8` cast.

Declaration names and argument roles are taken from the source.
Callee names shadowed by any caller formal, incompatible record
ordinals, malformed shifts or casts, or any other body shape reject
before committing output. The three ABI words and low 32 bits of the
word argument are preserved across calls in a 40-byte aligned call
frame. Rel32 fields are checked against exact, zeroed E8 call slots
before patching. Source/selector/scratch/output must be disjoint.

The `ICL1` output is not an executable: its 16-byte little-endian
header holds magic, call count, caller size and callee size, followed
by the two native Linux SysV x86-64 text bodies. In canonical
`immediate → emit`, the caller is 140 bytes and the callee is 62
bytes, with four calls. The 218-byte packet SHA-256 is
`22eecd7fc704acf2b5411de9347fd9454020c609cade01c06278e5fbbc5d46ad`.

Independent replay matched 26 complete GNU assembler pairs and
passed 1,024 native ABI/state cases, 261 expected guard traps, and
130 cases preserving prior source-ordered writes on a later trap.
It rejected 33 malformed cases without changing output, including
all three formal-shadowing cases, plus 25 successful output-tail
checks and two short-buffer cases. This is a separate experimental
profile built with the unchanged development builder, not Stage1
or full Windows or release qualification.

## Linked checked calls from actual source

This split profile reads the entire unchanged canonical Stage 0 source and
uses LDT1 to resolve the selected outer function and both callees. It lowers
the actual `emit_call`, then includes the source-derived `immediate` and
`emit` compiled by the existing exact chain profile. The test wrapper
selects those three names; the lowerer does not embed them, their field
names/offsets, or their byte sequences. This does not invoke a prior private
emit_call fixture, nor substitute an assembler/C routine for an executed
callee. The raw bytes written into the caller's test scratch buffer are
checked as data, never executed.

### Source shape and call order

The smallest implemented typed profile requires a void caller with ordered
(`&mut record`, `&mut [u8]`, `usize`) formals. The chosen compatible
callee signatures share the same nominal record and mutable slice types
and carry `u32` and `u8` respectively. The supported outer source shape is:

1. A boolean binding for a record usize field modulo a positive power of
   two, compared for equality or inequality to zero.
2. A guarded block using that binding with 1–8 ordered literal-byte calls.
3. An i32 binding initialized by a fresh record usize field read plus an
   unsigned literal, cast to i32.
4. Another 1–8 direct literal-byte calls, followed by one u32-callee call
   with the checked signed difference of the target and the i32 binding.
5. A final guarded block with 1–8 literal-byte calls using the same flag.

Names, typed member offsets, numeric constants, call counts, order and actual
bindings are determined from source. All selected names must refer to the
intended declarations: no formal or permitted local binding may shadow a
callee; duplicate locals, mismatched record IDs, readonly borrows, unknown
fields, wrong formal uses and unsupported grammar are rejected. This is a
bounded source shape, not an arbitrary function/body frontend.

The generated Linux SysV AMD64 caller spills record/slice pointers, slice
length and target with a 56-byte aligned stack frame and reloads them before
every call. The padded flag is captured once before the first branch. The
field used to compute the anchor is reread after any prefix writes. The
usize addition checks carry **before** ordinary literal calls, after which
its `as i32` keeps the low 32 bits and interprets them as signed. The
target's `as i32` does the same truncation **after** the ordinary literal
calls. Signed i32 subtraction traps on overflow in either direction,
before entering the u32 callee. The same-width i32-to-u32 cast then
preserves the low bits. Thus high `usize` operands can truncate
successfully, and a representable negative displacement produces
little-endian two's-complement bytes. The native helper traps with SIGILL,
whereas the independent primitive seed witness reports overflow with exit
101 and no output. That witness consumes byte-fed operands at runtime and
returns legal output status/bytes on normal paths: it never uses a negative
process exit code to infer a cast trap. The record and slice must back
their declared ranges without aliasing.

ECL1 is a raw packet: magic, outer call count u32, outer/middle/leaf sizes
u32, inner call count u32, then outer, middle and leaf text. The inner
packet was validated by its producer; that pair retains position-relative
calls when moved as a unit. The outer linker resolves only checked disjoint
E8 placeholders to the two validated entries, with next-RIP-relative
positive offsets. Scratch is bounded; compile failure cannot modify output.
This differs from native source execution: if a later operation traps,
earlier record and buffer changes remain.

### Evidence and scope

The `compile_emit_call_chain` entry takes the Laju source and three
declaration selectors, with separate scratch and output buffers. The Linux
replay used the frozen development builder, a GNU assembler oracle and a
private native state test harness. No development builder, test-harness
binary or generated packet is distributed with this profile.

The source adapter SHA-256 is
`bd2871f9f722d214d8e4fe871aa12dbe248897f4140da14e434f64b97982dd9d`;
its canonical adapter ELF is 174,537 bytes using the unchanged pinned
development seed. The canonical ECL1 packet SHA-256 is
`4c76503a796f1e6796ce5af1a0fb7aaeb28453ae7f933dd24397e0729c63c807`.
It contains 351-byte outer, 140-byte middle and 62-byte leaf text, with
10 outer calls and 4 middle calls.

Fresh Linux replay: 18 full GNU as triple matches, 788 normal native
ABI/state outcomes, 743 exact SIGILL state outcomes, 382 traps retaining
earlier writes, 50 compile-atomic rejects, 17 success-tail canaries, two
short buffers, and 15 runtime-fed seed primitive controls. The native
harness links only assembler-matched code; C independently checks record
layouts and stack/register preservation. Guard-page tests compare the entire
record and actual buffer after each run. The canonical suite includes every
partial buffer prefix, 0–4 for even padding state and 0–12 for odd.
Canonical target 0 and `2^32` both emit `e8 fb ff ff ff`; target
`2^31+10` emits `e8 05 00 00 80` when the cursor starts at zero.
High cursors whose buffers are already full can also truncate successfully.
Unrelated independently anchored fixtures check explicit successful
`0x80000000`, `0xffffffff` and above-`2^32` truncations and preserve the
two preceding bytes on either direction of signed subtraction overflow.
This is one Linux worker's evidence; it is not Windows, full Stage 1,
release or bootstrap evidence.

References: [AMD64 SysV ABI calling convention](https://gitlab.com/x86-psABIs/x86-64-ABI/-/blob/master/x86-64-ABI/low-level-sys-info.tex)
and [Intel CALL rel32 instruction reference](https://www.intel.com/content/www/us/en/developer/articles/technical/intel-sdm.html).
