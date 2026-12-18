# Bounded Laju typed record unit to callable Linux code

This additive profile consumes a complete Laju source unit containing
the scalar record declarations followed by typed readonly field-return
functions. It reuses the real LDT1 lexer/declaration scan, record formal
binding and lexeme checks from the pinned dependency-closed record-body
profile related to the full declaration pass. All existing material
stays unchanged. Neither record names nor fields are built into this
compiler profile.

~~~laju
struct Header { kind:u8, stamp:usize, code:i32, alive:bool }
fn read(h:&Header) i32 { return h.code; }
~~~

The minimal demonstrated ABI has field offsets 0, 8, 16, 20, and size
24, alignment 8. A checked text image was linked as a Linux SysV AMD64
callable. Reading `Header.code` from a valid record containing -2026
really returned -2026. Record/function declarations and field names can
be renamed or reordered; resolution uses the declaration metadata,
not the above example.

## Profile and actual phases

1. The existing LDT1 frontend lexes the whole source, checks declaration
   identity and types, and identifies function body spans by balancing
   tokens. It does not type-check the member expression at this point.
2. **ABI phase:** materialize every record's scalar field widths, aligned
   offsets, padded size, and maximum alignment before compiling any
   function body. The supported fields are u8/bool (1 byte), i32/u32
   (4 bytes), and usize (8 bytes), under the Linux AMD64 profile.
3. **Body phase:** each function borrows one readonly nominal record and
   returns a single field of the exact declared scalar result type. The
   compiler binds the formal, resolves the field name in that specific
   record's previously emitted ABI table, checks all body tokens, and
   lowers a bounded 8-byte leaf. RDI holds the record pointer. u8/bool
   load with zero extension; i32 and u32 preserve the low 32 bits and
   caller-declared signedness; usize uses a full 64-bit RAX load.
4. All metadata and instruction text are staged in private scratch.
   Output goes to the caller only when every function and record passes.

There are no calls, casts, arbitrary pointers, integer arithmetic,
mutations, slice access, or record-by-value parameters. The ABI expects
the caller to pass a valid readonly object with the declared layout and
valid field values. Invalid memory is not made safe by this proof.

Bounds are 1–16 records, 1–16 functions, 128 total fields, at most 32
fields in one record, and the existing 65,536-byte source bound. The
maximum valid LDT1 tape is 3,336 bytes and the maximum HCL1 result is
2,840 bytes. Thus 6,176 scratch bytes cover the valid worst case,
excluding the separate source and output. Short buffers reject without
changing output; scratch may change.

## HCL1 data and validation

The 24-byte little-endian header is magic HCL1, record count, function
count, field count, section offset of text, and text length. Then come:

- 20-byte record rows: LDT declaration ID, padded size, alignment, first
  field ordinal, field count.
- 16-byte field rows: source name start/length, scalar type ID, offset.
- 20-byte function rows: declaration ID, record ordinal, return type ID,
  text-relative byte offset and code size.
- Raw SysV text, with one 8-byte entry per function.

The packet is not an ELF or OS executable. In the proof, the verifier
resolves entry rows and links the exact independently verified text into
a native C test harness. No unsupported or rejected input is executed.

Sixteen whole-unit LDT1 results matched the original full declaration
compiler, and each complete code image matched independent GNU as/ld.
Independent C sizeof/alignof/offsetof and guard pages verified **5,312**
native read-only calls including signed and high-bit values, same-named
members of different types in two records, offset 248, reordered layouts,
and the maximum record/function/field counts. **140** invalid units
reject with empty output. Four canaries check unchanged output on a late
bad member type, insufficient output and scratch, and successful output
tail preservation. Rebuilding the closed producer produces identical
bytes on this host.

## Stage0 boundary

The exact bare canonical Stage0 accepts a minimal main and produces a
program that exits 42. Putting only a leading `struct Header` before the
same accepted main returns 65 with no binary. The exact typed record
input and this profile's full source likewise return 65/no bytes.
This is an input grammar boundary, not a failure of the new layout
algorithm. The current bare Stage0 did not build this producer.

The unchanged development seed builds the closed profile's private
adapter to **82,254 bytes** (82,134 text/data after its 120-byte header).
It rejects the full combined declaration/recursive base plus the same
extension at its unchanged 262,144-byte code limit; it emits no ELF.
Separating already-reviewed dependencies avoids the private seed cap,
but does not solve the bare Stage0 record grammar blocker. The next
bootstrap step needs verified record and borrow/member syntax in the
actual Stage0 compiler, or a genuinely equivalent scalar-state front
end proved under that compiler. Host extraction or changing a seed cap
would not count as self-hosting.

The shipped closed source exposes `compile_header_unit`. Verification
used an approved private development seed and Linux replay harness. The
input and destination buffers must be separate; no builder, harness,
generated producer or code packet is included in this change.

- Closed source: `2c4cf51c27cef13cb3ecf7f260a1560aa5bbb45cf59f1b6d8cd5e7eceb2150a3`
- Full source: `4d316fa4685e4f98fe65601d5e9711377aa51f84d7e3892906d6a3da41762707`
- New extension: `a596ce409eaadcd343ae83d45d57f715491a41aa0d4ff9b99dbcaf1b2c414641`
- Integrated closed source: `b6fd6c128d1e389bed6b7a8dbadcb24f815306da481493b73c5513ef64e1ed64`
- Bare canonical Stage0: `5f8cd918fa611bc5917f4a9dab5119ad05fcccf0227e735fdfdb0cf3e37dc803`
- Minimal HCL1: `70d60190d87e3aab6a840b7a4e32bea8d302a5075fe5d533a0ecf6ec0da20237`

References: [AMD64 SysV layout and calling conventions](https://gitlab.com/x86-psABIs/x86-64-ABI/-/raw/master/x86-64-ABI/low-level-sys-info.tex)
and [Intel instruction reference](https://www.intel.com/content/www/us/en/developer/articles/technical/intel-sdm.html).
