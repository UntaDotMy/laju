# Source-derived signed literal RHS guards

The [literal-guard compiler](../bootstrap/experiments/typed-literal-guard-compiler.laju)
adds a bounded signed-literal comparison to the
[conditional-value profile](stage0-conditional-value.md). The same
frozen seed and workspace-enabled Stage 0 build this 53,789-byte
source into a 64,586-byte compiler. It uses the original 64 helpers,
unchanged workspace, and unchanged compiler limits. It also
simplifies equivalent single-pass emitter selectors, necessary to
fit the new code under the original construction ceiling.

Existing local-left i32 comparisons can now take one checked signed
decimal or hex literal on the right. This applies to conditional
values, guarded statements, and while comparisons, including inside
ordinary helpers. Valid range is -2147483648 to 2147483647. Existing
literal policy stays unchanged: no digit separators, unsigned
suffixes, binary spelling, arbitrary expression operands, or
literal-left comparisons. Local/local branch target images do not
change. Literal bytes and metadata use distinct words, so negative
bit patterns need no unsafe signed read32 conversion. The seal
validates the inverse signed opcode, the marker, the bound left
slot, and forward/back edge bounds. The new native comparator uses
i32 CMP immediate and keeps the existing REL32 and fixed-width slots.

## Exact tests

Two clean builds used the unchanged
[workspace source patch](../bootstrap/experiments/stage0-byte-workspace.patch)
and verified emitted code with GNU binutils and an independent C
reference. The private seed, harness, observer and binaries are not
included. All 212 previous valid programs retain their
complete exact ELF bytes, including cross-page read-only data and
the no-record paths. All 43 older negatives and 16 of the 17
conditional negatives still reject; the one intentional difference
is the explicit newly supported `if x<0 {1} else {2}` syntax. This
adds 41 full GNU image and checked C model cases, one dynamic
record/stdin fixture that reaches both branches in the same ELF,
and 19 new malformed, scope, and out-of-range rejects with status 65
and no output. Tests cover all six signed relations at extrema,
i32 MIN in decimal and hex, forward conditional joins and loop
backedges, both body instruction widths and actual helper frames.

The [native example](../tests/workspace/literal-guard.laju) gives status
57 for stdin 31 06, 84 for 06 31, and 14 for EOF, without changing
the inherited read ordering.

## Next observed own-source blocker and remaining room

Complete own-source lexical and declaration intake agrees exactly
with the independent seed-built LDT1: 22,289 tokens, 65 declarations,
86 children, SHA
`afdad6f9dd8c9145a80f22e431a46a1c84d151afe3b2beb2d6219690a96a0671`.
The cursor now gets past `if size>=0 {`, emits the third draft IR
cell (the signed guard), and stops at the first call actual
`126016` in `store32(126016,size)`, token 22,065, offset 53,179,
length six. The normal compiler rejects without emitting anything.
Only a separate private stderr observer discloses the cursor.

The frozen Stage 0 scratch ceiling (65,536) and 768-byte output
offset bound a producer ELF to at most 64,768 bytes. At 64,586 bytes
this leaves an upper bound of 182 bytes, not room for a new stable
call-operand descriptor, constant encoding/validation, two-register
operand selection and independent checks. The literal actual
extension is not included. More semantics-preserving space recovery
or a measured staged source design is needed; no cap raised. No
self-host, production or additional platform claim.
