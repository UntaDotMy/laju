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
