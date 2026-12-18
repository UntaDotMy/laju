# Complete LDT1 produced by the workspace compiler generation

The frozen development seed first builds the reviewed experimental workspace
variant of the unchanged canonical Stage0 source. That actual executable
then compiles the [full declaration table program](../bootstrap/experiments/full-declaration-table.laju).
The resulting runtime reads a source unit and emits full LDT1 metadata,
including every parameter and record field row. It is a metadata producer,
not an executable-code compiler or a canonical Stage 1.

The lexer code is unchanged from the frozen ASCII-safe
[declaration inventory](../bootstrap/experiments/declaration-inventory.laju) (SHA-256
e8e0c77afcdaf19ac6b71a96b375e43f979cfa888ce9261549127856d56c46c8).
Canonical name/type binding, structural body bounds, duplicate checks,
and scalar grammar limits are inherited. This stage records parameter
and field types and source spans; it does not validate function body
semantics or compare against a broad language specification.

| Artifact | Bytes | SHA-256 |
|---|---:|---|
| Canonical source input | 50622 | 302be15f48df4662bcae473435897c08f62b5af1a774e5ded990eb9f8cf09bfd |
| Authored full-table scalar source | 20479 | cf08421e2e294d234536f421815c6bdf24e22f2c6a41350fc732c760da1a7cc9 |
| Actual workspace-produced full-table ELF | 17931 | 7b567a5517fdcb8a43cdfe9255068d0ca56f9abca6f6dc45eaee7b2648c0319c |
| Complete canonical LDT1 | 5000 | b3f6aedda9d94154cd570b1fe25713755b8ced9088d684e5476bcce2d039c0fe |

## Workspace and output safety

The parser first validates **all** source tokens, typed headers and
structural function bodies. It records up to 128 32-byte headers at their
prior fixed locations. It then sums the exact child-row byte requirement
and chooses one contiguous, non-overlapping arena: either the unused
tail of the source reserve, [actual source length,65536), or the unused
tail beyond the last **live** token and before fixed scratch at 126016.
There is no fallback into live source, live tokens, parser scratch or header
rows. If neither gap fits the full payload, it rejects before stdout.
Thus this bounded implementation can reject a dense structurally valid
input accepted by the less constrained reference LDT1 adapter.

While stdout is unopened, the immutable source/token stream is rewalked.
At most 32 children of the current declaration are staged as
16-byte records in [126192,126704), a fixed 512-byte working block.
The rewalk compares every byte of its rebuilt header with a saved 32-byte
copy, checks each copy against the preflighted arena limit, and verifies
both the final token cursor and the final child-byte cursor. The chosen
arena holds every finished child record. Only then does the emitter
stream an 8-byte LDT1 header and interleaved 32-byte declaration and
16-byte child records. No parser, semantic validator or allocator runs
after the first emitted byte. Source/structure/arena rejects exit 65
with empty stdout; a genuine I/O failure has its separate status.

Canonical uses 3,008 child bytes in unused source reserve
[50622,53630), safely below the token tape at 65536. The full output has
62 exact declaration headers and 188 exact child rows. Each child records
the name start/length, resolved type code and type spelling offset.
Primitive IDs, immutable/mutable slice IDs and prior nominal record
references byte-match the independent pinned LDT1 oracle.

## Offline verification

Linux x86-64 verification used exact canonical development commit
`3cf259d98b3ecdc274068739521e0242530ca0a2`, the
[workspace source patch](../bootstrap/experiments/stage0-byte-workspace.patch)
and the previous declaration pass. The approved development builder,
replay harness and generated binaries are not distributed with this change.

The replay pins all sources and the frozen seed, applies only the reviewed
experimental workspace patch in fresh directories, builds two byte-exact
native full-table executables, and builds the original LDT1 oracle
separately from its exact pinned lexical/declaration definitions.
The workspace binary has its real RX and RW/non-executable load segments.
Observed on one Linux x86-64 worker: **107 complete byte-for-byte LDT1
matches**, including all canonical records and parameter lists and the
authored inventory's own 61 declaration headers; **148 atomic matching
lexical/declaration rejections**; and **five atomic arena/token-specific
rejections independently accepted by the reference**. Deliberate boundary
checks include an exact 16-byte source gap, a minimal 20-byte token gap
for one 16-byte row, the exact 512-byte per-record scratch case, one-byte
short source gaps, insufficient packed-token slack, fully occupied
source/tape with zero children, and one token above the cap.

Next actual compiler step: connect these emitted stable typed signatures
to reachable native body/code generation with named record/slice layouts
and typed arguments, rather than declaring success at metadata emission.
The canonical compiler still rejects its own struct-led source. No
Windows, Web, mobile, code-generation, release, bootstrap or self-hosting
claim is made.

Design reference: [LLVM Language Reference, function declarations and types](https://www.llvm.org/docs/LangRef.html).
