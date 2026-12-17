# Windows keypad calculator: initial native parity checkpoint

This verification branch contains an independent, Laju-written calculator
engine and key reducer. Its native Win32 keypad shell only transports
keyboard/button events and renders the two strings produced by Laju. The
application performs decimal parsing, arithmetic, precedence, all bounds,
error selection, clear/sign/backspace and formatting in Laju.

This checkpoint uses three exact fixed decimal places, truncation toward
zero, symmetric range [-2147483.647, +2147483.647] and postfix percent
(current operand divided by 100). In particular, 200 + 10 % is 200.1,
not 220, in this explicit intermediate contract. It is not the final
polished calculator contract or a performance comparison.

The shared native dialog template's SHA-256 is
`d5b42a701b392351c1b6dd84b54f34c92eb4eb5b09c808b07e93803f14312826`.
Both expression and result are real Win32 Edit controls; the 20
standard buttons use Unicode labels and the message loop handles
native keyboard messages. The source-built Laju app contains the
unchanged inert template, no Rust source, no test-vector lookup or cached
expression answers.

The private, guarded development seed compiled the exact concatenation of
[eval.laju](../examples/windows-keypad-calculator/eval.laju), one newline,
and [keys.laju](../examples/windows-keypad-calculator/keys.laju): source
SHA-256 `cd6808715484682a65c7250e12c40afcd02a27676670afd2ef6dff8630941cd3`.
The generated 28,314-byte Laju core is entered through an explicit
integer-only ABI bridge in the scratch application shell. The exact
33,792-byte emitted application PE fixture has SHA-256
`ab6ed79ec010ce8ae9d940d440796835344101246246f90d2293fb2edf253d73`.
The verification workflow exposes only the application fixture. It does
not ship the temporary seed, shell source/packer, or a Windows compiler,
and it does not replace the existing console or small GUI smoke paths.
This development core has no general cross-ABI SEH support, release
mitigation or bootstrap qualification claim.

The separate native job checks the real Windows window, the 20 key
controls, 39 shared calculator sequences, 64 independent seeded cases,
Win32 numpad/Enter message dispatch and close. A screenshot, when saved,
is only that calculator's window, with synthetic inputs. The Windows
rerun executes the application; it does not recompile from a public
toolchain. No build/runtime, RAM, or package comparison with Rust
follows from this checkpoint.
