# Experimental source-derived patch_branch → put32

The unchanged full canonical Stage 0 unit is parsed via LDT1. The selected
`patch_branch` and actual `put32` are independently lowered from their
bodies and linked in the same invocation. The test wrapper selects names;
no canonical function name, record/member offset, guard literal, or fixed
store routine is embedded in the patch compiler. The callee is produced by
the earlier typed byte-store lowerer, yielding the same canonical 118-byte
leaf rather than a substitute or seed fixture.

## Supported shape

A void caller has ordered types (`&mut record`, `&mut [u8]`, `usize`,
`usize`). The nominal record, all scalar field offsets, and actual formal
bindings come from the declaration tape. The bounded body shape is:

1. Test one record boolean field and return if set.
2. Test 1–16 unsigned comparisons joined by short-circuit OR, then set a
   selected record bool field and return if any match. A comparison can
   use usize formals, usize fields, slice length or typed literals.
   Its left side optionally subtracts two such terms with checked borrow.
3. Bind an i32 value to two separately checked signed subtractions:
   `(formal as i32) - (formal as i32) - nonnegative_i32_literal`.
4. Call the selected typed byte-store function with the actual mutable
   slice formal, a selected usize formal and the local i32 cast to u32.

This recognizes the canonical seven ordered guards, including
`slot > build.next` **before** the checked `build.next - slot`. Earlier
true comparisons jump directly to the flag/return arm. Malformed or
unsupported signature, readonly record/slice, unknown member, wrong
binding, and formal/local shadowing of the selected callee are rejected.
Other body forms are deliberately outside this prototype.

The explicit usize casts use low 32 bits interpreted as signed, not a
range check. Each signed subtraction traps at its own point even when
the combined mathematical expression would fit. The final same-width
i32-to-u32 cast keeps the bits. The SysV caller aligns the stack before
its E8 call; the selected `put32` ABI takes buffer pointer, length, slot,
and the displacement's u32 bits. The callee checks each offset and
writes in source order, with earlier one-byte writes preserved if a later
store traps. Real canonical guards already precheck all four store bytes
for a valid backing slice. The mutable record and slice must be backed by
valid, nonoverlapping memory; the generated function does not detect aliasing.
Partial stores are tested using other accepted
bodies with intentionally narrower checks.

PBL1 is a 16-byte little-endian header: magic, u32 guard count, u32 caller
size, and u32 callee size, followed by both raw functions. The caller
checks each generated disjoint branch/call placeholder and resolves it
to the generated reject arm or actual appended callee entry. Scratch
changes during validation; disjoint output is committed only on success.
This packet is not a general object format or executable.

## Evidence and scope

The shipped split source exposes `compile_patch_branch_chain` for a source
unit, the caller and byte-store declaration selectors, and separate
scratch and output buffers. The replay uses a Linux x86-64 native state
harness and GNU assembler oracle. No test harness, seed or binary ships here.

The harness pins the exact record profile, combined declaration/store
source, canonical source and unchanged development seed. It extracts the
byte-identical store lowerer and its four transitive declaration helpers
from the pinned combined source, then composes them with the record
profile and new additive patch part. This is a split profile, with no
changes to the seed or prior codecs. Its source SHA-256 is
`7e03c6638e0595dd2e2e55b8bfa399dc8f72a6e30f381bd250435a584fa5b065`;
the canonical adapter ELF is 144,043 bytes. The canonical PBL1 packet
SHA-256 is `bfc9da5b593475cd1dfd91b526d0f907a8837e5c0afb7a20cdb00575a9a77846`
and contains 201 caller bytes plus 118 callee bytes after the header.

Observed on one Linux x86-64 worker: **19 exact GNU assembler pairs,
1,513 normal native ABI/state outcomes, 228 precise SIGILL outcomes,
51 traps preserving earlier stores, 38 compile-atomic rejections,
18 success-tail checks, and two short-buffer checks**. Tests isolate all
seven canonical guard decisions, early return, exact end and sentinel
state. A lazily mapped >4 GiB slice (physical accesses confined to a
small prefix) exercises high-width canonical inputs, including successful
low32 truncations and signed overflow under genuine bounds. Additional
fixtures check both subtraction stages independently, right-hand
short-circuit safety and real put32 partial writes. The harness links
only exact assembler-oracle output and verifies C record offsets as well
as stack/register restoration. No Windows, whole compiler, Stage 1,
bootstrap, benchmark or production readiness claim is made.

References: [AMD64 SysV ABI calling and layout conventions](https://gitlab.com/x86-psABIs/x86-64-ABI/-/blob/master/x86-64-ABI/low-level-sys-info.tex)
and [Intel instruction-set reference](https://www.intel.com/content/www/us/en/developer/articles/technical/intel-sdm.html).
