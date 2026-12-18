# Source-bound i32 conditional values, isolated Stage 0 successor

This [experimental Linux x86-64 compiler](../bootstrap/experiments/typed-conditional-compiler.laju)
derives from the [scalar-main profile](stage0-scalar-main.md). A separately
verified compaction of its emission and packaging reduced the working
compiler from 64,698 to 61,790 bytes without changing any of 184 earlier
target outputs. The conditional-value successor retains those exact outputs.
It is built twice by the unchanged workspace-enabled Stage 0 from
stdin. No helper-slot, workspace, seed, source or ELF cap is widened.

## Implemented grammar and native behavior

An i32 value position may use one complete
`if local OP local { scalar_expression } else { scalar_expression }`
in a declaration, mutable assignment, or return, in main or ordinary
helper bodies. The operands of the signed `< > <= >= == !=`
comparison must be already-initialized i32 locals. Both nonempty
arms are parsed, scoped and type-checked through the existing scalar
value IR; no arm runs during compilation. No statement blocks,
nested conditional expressions or surrounding postfix arithmetic
are admitted. The existing restrictions on calls and nominal
record paths are unchanged.

The existing signed guard lowering selects the false arm. The true
arm's verified forward `rel32` join skips the false arm. Both paths
place their i32 in the existing accumulator, and the ordinary
store or function-return path uses that result. The join must be
strictly forward and at most the typed body tail; the guard must
target a real cell before the tail. The selected arm alone performs
its source-defined calls and checked i32 arithmetic. An invalid
or unsealed arm causes whole-program rejection before stdout.

## Offline verification

Verification used the unchanged [workspace source patch](../bootstrap/experiments/stage0-byte-workspace.patch),
Linux x86-64, GNU binutils, and independent C oracles. Two clean builds
reproduced the same compiler and kept all 184 earlier native outputs
byte-for-byte, including cross-page R-- data and NX stack. Private seed,
harness, observer and binaries are not included. All 43 previously atomic failures still reject.
The candidate source is 53,165 bytes; two fresh binaries match
at 63,162 bytes with the same 64 non-main helper slots.

New verification includes 27 GNU complete-image and independent C
references, 17 atomic malformed/unsupported cases, and one
whole-image GNU and ctypes-checked real record case. It includes
both outcomes of all six signed relations, MIN/MAX, field-backed
stdio, true and false runtime branch with the *same* executable,
skipped versus taken overflow (with a cancellation witness),
actual helper args/status, while-loop assignments and an exact
80-cell target. The [public record fixture](../tests/workspace/conditional-value.laju) returns 43 on stdin
`31 06`, 133 on `06 31`, 90 on equality, and also handles EOF.
The ordinary scalar targets do not consume the provided input.

## Actual next own-source boundary

The full candidate source tokenizes to 22,043 tokens; all 65
declarations and 86 child rows match the independent seed-built
LDT1 (SHA
`462ae0865e3103d94247b0357e162c370cd09d7ee7b2b51fe9bea383c033f45e`).
Its source-bound collect prelude is still admitted. The real
compiler still rejects its own source (status 65, empty stdout and
stderr). The private cursor observer now stops *inside* the
conditional guard, at token 21,815, byte 52,544 and length 1: the
literal `0` in `if size>=0 {store32(126016,size)} else {0}`.
Thus a literal guard operand is the next observed blocker. The
visible first arm also contains a direct literal call argument,
which this profile does not yet support; that arm is not reached
by the actual own-source cursor and is not claimed as an observed
next-step traversal. The private observer is not a product artifact.

This is a bounded compiler grammar gate, not full Stage 1, a
production release, or operating-system/platform qualification.
