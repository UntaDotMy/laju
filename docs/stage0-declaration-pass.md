# Experimental Stage0 declaration pass

This is a read-only analysis of an immutable source snapshot, with
a transactional output tape. It is **not** the compiler's body parser,
a type checker for expressions or statements, a code generator, or a
self-hosting result. It does not change the frozen Stage0 source or
the seed.

The lexer yields one bounded event at a time. The pass recognizes
scalar fields, record and byte-slice reference parameters, optional
function return types, and visibility. Record declarations appear
before functions. Duplicate global names and duplicate fields or
parameters are rejected. Primitive type names cannot name a record. Function interiors are lexed and their
braces, parentheses and brackets checked for balance; contents remain
opaque in the declaration-only entry. Current caps:
64 KiB of source, 128 top-level declarations, 32 children per
declaration, 128-byte names, and nested function delimiters to depth
64 including the outer braces. Scratch may be changed on error;
output is not written unless the entire stream is accepted and fits.

## Tape layout

`LDT1` followed by a little-endian u32 declaration count. Each
declaration uses eight little-endian u32 words: kind (1 record, 2
function), name offset and length, source start, opening brace
offset, exclusive declaration end, child count, and return type (0
for none) plus bit 8 for public functions. Each child uses four u32
words: name offset, name length, type tag, and source type offset.
Primitive tags are `u8=1`, `i32=2`, `u32=3`, `usize=4`, `bool=5`.
Byte-slice references are 6 read-only or 7 mutable. Record reference
tags start at 16, with two tags per preceding record in source order
(read-only first). The source, scratch and output must be disjoint.
The tape is experimental and not a public ABI.

## Evidence and next gate

Two Linux builds of the experimental pass returned the same bytes
for the exact 50,622-byte historical canonical Stage0 source pinned in
commit `3cf259d98b3ecdc274068739521e0242530ca0a2`. The source SHA-256
starts `302be15f48df4662`. Its 5,000-byte tape has two record definitions
and 60 function headers; the sole public function is
`compile_standalone`. There is no program `main`. An independent
lexical span oracle matched the metadata. Another 194 valid bounded
fixtures and 634 malformed or truncated inputs were checked, and
14 direct native ABI cases verified exact output boundaries.

Beyond the single leaf experiment below, required work includes
full typed records and slices, forward-call IDs and fixups, recursive call graphs, and
an exported compiler module plus real byte transport. Independently
qualify the normal bootstrap artifacts and compare repeat builds from
pinned inputs. The tape is not a compiler binary, a reproducible
Stage1 result, or a provenance attestation.

See [LLVM's separation of lexical analysis, parsing and code generation](https://llvm.org/docs/tutorial/MyFirstLanguageFrontend/index.html),
[Reproducible Builds](https://reproducible-builds.org/docs/definition/)
and [SLSA Build provenance](https://slsa.dev/spec/v1.2/build-provenance).

## Experimental first lowered body

A separate `compile_peek_leaf` entry first checks the same complete
unit and its declaration tape. It then recognizes the exact checked
byte-accessor body shape of the historical canonical `peek` function.
Parameter names and cursor field offset come from validated metadata,
not hard-coded source or record offsets. The prototype calculates
natural alignment for its five scalar field tags; that layout is part
of this isolated x86-64 profile, not a general Laju record ABI.

Only the verified shape emits a 24-byte SysV x86-64 leaf. It returns an
unsigned byte for an in-bounds cursor, returns zero when the cursor
equals the length, and traps for a larger cursor. The host caller must
supply a live slice and a compatible read-only record. This is raw leaf
code, not an ELF or a standalone command. Other function bodies remain
opaque. The ordinary `compile_standalone` hook still produces the same
declaration tape, not an executable.

The exact canonical input and five generated record-layout variants
were exercised natively on Linux: 1,548 expected return values, 12
upper-bound traps, and 149 invalid or truncated inputs with no emitted
bytes. Independent review checked 96 more layouts, 1,632 CPU returns,
33 traps and 166 malformed cases. This is one function emitted from the
verified unit, not self-hosting or runnable Stage1.

## Experimental whitespace and comment leaf

A separate `compile_space_leaf` entry lowers the canonical scanner's
`space` idiom from the same declaration metadata. It recognizes a
bounded shape, not general statements or loops. The slice and mutable
record references are checked against the declaration tape. The
generated Linux x86-64 code gets its cursor field offset and seven
byte-test literals from the supplied source.

The 98-byte leaf consumes the declared whitespace and line-comment
patterns. It leaves a nonmatching byte, a final unpaired comment marker,
or an already-out-of-range cursor at its current logical position.
A caller must supply a live byte slice and an exclusive compatible
record. Callers can't execute the output as an ELF or standalone
program. The two older entries still return the identical declaration
tape and `peek` leaf; this is not Stage1 or a self-host test.

The isolated prototype passed 22,832 native calls against a separate
scanner model and 622 input rejection cases. The runtime test maps a
guard page at the end of each input. Independent review also tested
14 protected-boundary calls with two mixed-record layouts.
Checks include final-marker, EOF comment, CR/LF and tabs, changed
literal bytes, renamed bindings, and a cursor at a nonzero record
offset. Rejected inputs do not produce executable bytes.

## Experimental linked scanner

The separate `compile_scanner_closure` entry checks the complete
declaration stream and lowers four unchanged canonical bodies:
`peek`, `space`, `take` and `expect`. Each lowerer recognizes only its
bounded source pattern. It checks the relevant scalar/slice/record
types and uses the input's actual record field offsets and allowed
byte-test literals. Unsupported bodies are not compiled. The general
declaration entry still produces the same `LDT1` tape.

The two callers emit private typed fragment records. The layout pass
checks that each private fixup names the exact expected declaration,
that its designated instruction is a direct call with a zero
placeholder, and that the displacement fits. It resolves all three
calls before committing output. Code is ordered by declarations, not
dependency order. The test harness compares the entire emitted code
section to an independent GNU assembler reference before executing it.

The output is a 304-byte `SCL1` packet: little-endian magic and text
length, four triples of declaration ID, entry offset and code size
in `peek/space/take/expect` role order, then 248 bytes of SysV x86-64
text. Entry offsets are relative to the text start. This is not a
standalone executable or a public binary interface. The source,
scratch and output are disjoint; host callers must provide valid
slices and correctly laid out records with the required ownership.

For the unchanged canonical input SHA-256 `302be15f48df4662bcae473435897c08f62b5af1a774e5ded990eb9f8cf09bfd`, the packet SHA-256
is `8cc9ca42f907cf446cd1e94ca22ac4292588211cbc674cc42659e005793b27bc`.
The displacement words are −125, −168 and −106 in caller/fixup order.
Reversing only the four declarations changes them to +66, +145
and +20 without changing scanner behavior.

The independently replayed Linux tests passed 95,140 differential
calls across both layout orders, 96 callee-save register checks, and
12 intentional bounds traps. Thirteen invalid sources, 15 output
boundary cases and 12 malformed internal fixups were checked. Invalid
sources include substituted call targets with the same signature.
This is a four-function experimental closure; it is not general
Laju source compilation, recursive canonical compilation, Windows
native qualification, or a runnable Stage1.

See [Intel CALL](https://intel.github.io/SDM/instruction/CALL.html) and
the [AMD64 calling convention](https://gitlab.com/x86-psABIs/x86-64-ABI/-/raw/master/x86-64-ABI/low-level-sys-info.tex).

## Experimental linked symbol lookup

The separate `compile_lookup_closure` entry lowers the unchanged
canonical `lookup`, `get32` and `same` through the typed declaration
metadata. It validates the supported body patterns and reference
signatures. The program has three direct calls to `get32`, whose
definition follows `lookup` in the original source, and one backward
call to `same`. The resolver checks role IDs and each private fixup
before writing output. Function bodies outside the supported patterns
remain uncompiled.

The 387-byte `SLK1` result contains a little-endian magic and text size,
three triples of declaration ID, entry offset and byte size in
`same/lookup/get32` role order, then 343 bytes of SysV x86-64 text in
declaration order. Entries are relative to text start. This is an
experimental packet, not an ELF or a public ABI. Scratch and output
must be disjoint from the source and each other; runtime slices and
records must be valid for their types.

For the exact canonical source above, the output SHA-256 is
`d0f2e5bcdbebcc75970a07512ad648402f0b631051cf01ea15910215a6054506`.
The four call displacements are +152, +94, −266 and +26. In a
deliberately reordered fixture the displacements are −129, −187,
+56 and −255; the packet SHA-256 is
`6cb5a44e86b42448214e9a27bb73f5b3bbfc6ab895bf2ce1ff971086a7531541`.
Both text layouts matched an independent GNU assembler oracle before
Linux execution. The replay verified 2,936 lookup hits, 1,882 misses,
12 intentional bounds traps and 8 ABI canaries, including the actual
short-circuit ordering. Eighteen invalid sources, 20 output-boundary
cases and 13 malformed private fixups were rejected as expected. The
existing declaration and scanner outputs
remained byte-identical. This is not a general backend, a native
Windows qualification, or a runnable Stage1.

## Reusable scalar-expression subset

`compile_scalar_expr` selects a function by its actual declaration
name and checks its formal and return type from the declaration tape.
It is not tied to specific function names or complete source bodies.
The original canonical `digit` and `letter` use the same parser and
instructions as newly written functions.

The profile accepts one unsigned `u8`, `u32` or `usize` argument,
a Boolean result, and a single return expression. Operands can be
Boolean constants, nested parentheses, or an unsigned comparison
of the formal to a bounded decimal literal. It supports the six
comparison operators and short-circuit `&&` and `||`; conjunction
binds more tightly. It rejects other syntax, signed arithmetic,
additional statements and calls. A branch that won't run still has
to parse and type-check. The depth limit is 16 parentheses, and
the emitted x86-64 leaf is at most 2,048 bytes.

The SysV Linux profile normalizes the low bits for narrow integer
arguments and returns a canonical Boolean. Code is staged in scratch
after the declaration tape and is copied to output only after the
whole body and capacity pass. Buffers must be disjoint. There is no
ELF, loader, function linking, or portable toolchain in this entry.

Independent replay matched 67 complete code images to GNU assembler,
including the two unchanged canonical bodies and 60 generated
expression trees. It verified 11,805 native results, 35 malformed
inputs, 65 successful output-tail canaries and two short-capacity
guards. A separate exact-capacity check emitted 2,048 bytes and
rejected 2,049 with no output. This establishes a reusable Linux
subset, not a compiler that can build Stage1 or a qualified release.

See the [AMD64 argument convention](https://gitlab.com/x86-psABIs/x86-64-ABI/-/raw/master/x86-64-ABI/low-level-sys-info.tex)
and [Intel instruction reference](https://www.intel.com/content/www/us/en/developer/articles/technical/intel-sdm.html).

## Reusable typed guards and returns

The guard-and-return profile selects a declared function, resolves
up to three integer formals by their real names and types, and
lowers up to 16 flat early-return `if` guards followed by a required
final `return`. Conditions and return values are Boolean literals or
typed comparisons. Decimal and hexadecimal literals must fit the
declared comparison type. Formal-to-formal comparisons must use
matching types. The profile selects signed `i32` or unsigned
`u8`, `u32` and `usize` comparison instructions as appropriate.
It does not accept nested statements, general conditions, local
variables or arbitrary expressions. The earlier scalar expression
profile is separate and unchanged.

The original canonical `known_comparison` is one of the full-source
inputs, not a hard-coded name or selector table. On Linux x86-64 its
175-byte leaf matches the GNU assembler oracle (SHA-256
`4198177de92f41d693c0a6568ae386a9bb9f689c61e423094eeadfeecdbea842`).
Independent replay matched 55 complete byte sequences and 21,344
native results, including every canonical selector paired with signed
boundary values. It also verified 32 malformed cases, 54 output-tail
sentinels and two short-capacity rejections.

Output is raw SysV x86-64 leaf code, not an executable file. Validation
and branches are staged before the output is committed. Source,
scratch and output must be disjoint. This is a bounded Linux proof,
not general control flow, a qualified Windows build, or a runnable
Stage1.

## Experimental scalar locals and loops

`compile_scalar_loop` selects a declaration with up to three immutable
`usize` formals and a `usize` return. It supports up to three mutable
`usize` locals declared before statements, assignments, unsigned
comparisons, and checked addition and subtraction. Initializers can
see only formals and earlier locals. Scope and type errors reject.
Its reusable grammar generates forward loop exits and backward jumps
for up to eight levels of nesting. There is no generated runtime
iteration cap. This is a narrow profile, not all Laju statements,
expressions, or loops.

The emitter stages raw Linux SysV x86-64 leaf code in scratch, with
a 2,048-byte output limit, and commits only on success. Source,
selector, scratch and output must be disjoint. A carry or borrow
traps before committing the affected assignment or return value.

Independent replay matched 42 complete GNU assembler code images,
1,346 native results, 105 expected arithmetic traps, 30 invalid
inputs with untouched output, 42 successful output canaries and two
short capacities. A separate test ran 200,000 iterations with no
injected limit. The 82-byte summation fixture was appended to the
unchanged canonical compiler source; it is a synthetic function,
not proof that the compiler's own loop bodies are handled.

The direct concatenation of this profile and the byte-store extension
originally exceeded the frozen development seed code-size limit. The
compact integration below retains both. This is not a general compiler,
a full native toolchain or a Stage1 build.

## Experimental checked byte stores

`compile_byte_stores` selects a declaration with a mutable byte slice,
a `usize` offset and a `u32` value, with no result. It lowers a bounded
list of up to 16 stores. Names, offsets, masks, shifts and ordering are
taken from actual source. The supported shape uses the offset or
offset plus a nonnegative literal, and a value with an optional
constant logical right shift and mask, explicitly cast to `u8`.
It rejects other statement and expression forms.

Each store checks offset addition and the actual slice length before
writing. A trap on a later store intentionally does not roll back
earlier successful stores, matching the unchanged source. In
contrast, malformed compilation or insufficient capacity leaves
the destination code buffer untouched. Source, selector, scratch
and output must be disjoint. Runtime slices must name live writable
memory. This is Linux SysV x86-64 raw leaf output, not a binary
distribution or an arbitrary memory-write compiler.

The unchanged canonical `put32` generated 118 bytes, SHA-256
`ddeebb23fdd02101df2e5c2d9120f791e06628b8a25fab94a11475985716a9df`.
Independent replay matched seven complete GNU assembler images,
14,045 native state checks, 48 unchanged-source seed comparisons,
9 expected guard-page traps, and 293 rejected units. Four output
sentinels verified compile-time atomicity. No self-hosting, benchmark,
or cross-platform qualification follows.

## Compact combined development profile

Directly concatenating the reviewed branch, loop and byte-store source
failed with the unchanged development seed's `code limit`. To keep the
profiles in one source unit without raising that limit, six static
instruction templates now store 567 fixed bytes as short literal hex
chunks. One private Laju helper decodes them into the same previously
checked destinations. Existing dynamic immediates, field offsets and
fixups still follow the existing code paths. No public entry was
removed or reordered, and the seed was not changed. The hex strings
are source constants, not externally supplied machine-code input.

The Linux x86-64 default development executable is 248,730 bytes.
A separate private dispatcher build is 252,260 bytes; two builds
matched. That one dispatcher exercised 14 outputs and 14 malformed
paths against the prior split baselines, including both declaration
orders for scanner and lookup. All six original profile suites
still passed. The larger test-only scanner and lookup sentinel
wrappers were replayed with unrelated code omitted from those
wrappers only; the combined source and dispatcher were not trimmed.

This combines the reviewed experimental profiles, not the full Laju
compiler. Neither generated executable nor the private build tool is
part of this branch. The totals are development artifact sizes, not a
release or a speed benchmark. Canonical Stage1, Windows-host and phone
qualification remain separate work.

## Bounded typed recursion from source

`compile_recursive_unit` reads a small Laju source unit, not hand-packed
code or external relocations. There may be 1 to 32 named `i32(i32)`
functions. Each accepts one signed comparison guard with a literal
return, followed by returning a direct call with the formal minus a
typed literal. The resolver checks actual declared names, scopes and
signatures; a positional or hard-coded name convention is not used.
It accepts forward calls, backward calls, and self-calls. Unsupported
bodies or declarations reject.

The `RCF1` packet contains a 16-byte header, a 12-byte entry per
declaration, and a 38-byte text block per function, in source order.
It is not an ELF or standalone program. Checked signed subtraction
traps before a call if it overflows. Private layout records resolve
the direct call from the next instruction; all bodies and targets
must pass before writing output. Source, scratch and output must be
disjoint. Runtime termination and stack depth are not proven.

Independent Linux x86-64 replay matched six whole GNU assembler/linker
images, 805 finite native results and 19 expected overflow traps.
It verified 153 rejected inputs and three output canaries. The
unchanged canonical declaration output still matches exactly. The
development unit fits the original seed limit without changing the
seed: 259,803-byte default ELF and 260,010-byte test dispatcher.
These are private build measurements, not downloadable binaries.

This verifies a bounded *source* subset, separate from fixed binary
fixture relocation. It does not compile the canonical compiler's
recursive components, prove general Laju recursion, or qualify
Stage1, other platforms, or a production release.
