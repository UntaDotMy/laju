# ARM64 scalar parameter returns

This narrow backend takes the successful public lexer's token view and the same source
bytes, a selected function index, fresh work arenas, and a word-aligned output buffer
length. It invokes the normal parser, whole-program checker, function lowerer and LIR
validator. It emits a leaf body only for one i32-parameter load returned unchanged in
a scalar i32 function with 1–8 i32 formals. No constant substitution, platform call,
process entry or general register allocator is used; slot zero needs just RET.

Use [functions.laju](functions.laju) as input. Run each index with fresh real work
arenas, LowerState.ok true and next_value zero. Start output with four sentinel bytes
DE AD BE EF. Confirm the prefix survives and verify the complete newly appended bytes.
Each row below is a prospective source fixture, not a completed native test.

| Function indexes | Expected |
| --- | --- |
| 0 | C0 03 5F D6 |
| 1–7 | E0 03 nn 2A C0 03 5F D6 (nn = register number 01–07) |
| 8 (return fourth of eight) | E0 03 03 2A C0 03 5F D6 |
| 9–17 | Refuse, output unchanged: zero arguments, literal instead of parameter, non-i32 formal, ninth formal, wide result, arithmetic, local alias, call, main |
| 18 | Refuse out-of-range function index, output unchanged |

Both [bad-type.laju](bad-type.laju) and [broken-tail.laju](broken-tail.laju) must refuse
even when selecting the valid first function. Also refuse empty or truncated token views,
an early End token, a non-empty diagnostics buffer, reused syntax/LIR arenas and an
unaligned output length. Runtime-value acceptance when a real AArch64 callable object
exists: supply different bit patterns in every argument (including negative i32 values);
compare returned low 32 bits with the selected argument, not with a chosen literal.

This is a token-view-to-body source integration, not a claim the source compiled.
An owner of the genuine immutable token view is still required; manufacturing tokens
in the harness is not a substitute. Do not execute the emitted bytes as a Linux entry
point. No ARM64 object, inventory program, Android JNI library, emulator installation,
APK or performance result is produced by this fixture. Existing main and the prior
constant encoder remain unchanged.
