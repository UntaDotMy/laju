# Windows keypad calculator v2 verification candidate

This isolated verification branch contains a calculator engine and key
reducer written in Laju. The Win32 application shell only transports
keyboard/button events, updates native controls and applies per-monitor
fonts. Parsing, arithmetic, precedence, contextual percent, range and
other errors, formatting and key state live in Laju.

The calculator supports six fixed decimal places, arithmetic truncated
toward zero at the displayed scale, and symmetric range
[-999,999.999999, +999,999.999999]. With pending addition or subtraction,
percent uses the value before the last operator as its base (200 + 10%
is 220, 200 − 10% is 180). Otherwise percent divides the active operand
by 100 (200 × 10% is 20, and standalone 10% is 0.1). The modeless
dialog uses two native edit controls, 20 native buttons, keyboard
navigation/entry, system colors and a prominent default Equals button.
Runtime typography distinguishes expression, result and operators at
the current Windows DPI. This is a fixed dialog design, not unrestricted
resize, history, or full Windows release support.

The same inert dialog template has SHA-256
\`d5b42a701b392351c1b6dd84b54f34c92eb4eb5b09c808b07e93803f14312826\`.
The private guarded development seed compiled the exact concatenation of
[eval.laju](../examples/windows-keypad-calculator/eval.laju), one newline,
and [keys.laju](../examples/windows-keypad-calculator/keys.laju): source
SHA-256 \`9e45da3a7673cde26f388346f65ba66d7a4268cf0d1ae3b7177ed2b498c4cd1f\`.
The source-generated 29,203-byte Laju core is entered via a narrow
integer-only ABI bridge in the scratch application shell; the emitted
35,328-byte PE has SHA-256
\`ce504f96b9a611a2b6528c814d42e555fb5c7a6e91ac0a278732fcdf8cf835b7\`.
The workflow includes only the application fixture, not the temporary
seed, shell source/packer, Rust baseline, or a Windows compiler.

The native acceptance requires the exact fixture to open a visible
Windows x64 dialog, find all 20 controls, pass 58 shared trace results,
64 independent seeded decimal cases, Windows numpad and Enter message
dispatch, and close cleanly. A saved screenshot contains only the
calculator with synthetic 1 ÷ 7 = 0.142857. The job executes the
application; it does not recompile it. Existing console and smoke-only
proofs are unchanged. Until both apps actually run the paired native
suite and a comparable toolchain is available, no visual-parity,
build/runtime, RAM or package comparison follows from this verification.
