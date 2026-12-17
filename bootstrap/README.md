# Standalone bootstrap experiment

This non-release prototype is a source-owned, direct Linux x86-64 emitter.
It does not build itself, is not the Seed A artifact, is not pinned, and has
no executable host driver. It does not satisfy seed qualification or the
existing byte-exact exit42 gate.

`compile_standalone` accepts one source buffer and two non-aliasing, caller-owned
mutable buffers. On success it returns the byte length of an ELF64 executable.
On rejection or insufficient space it returns -1 without changing the output
buffer. The scratch buffer may change. No I/O, hidden allocation, system
assembler, linker, libc, or external compiler is part of the implementation.

The experimental grammar is deliberately narrower than frozen Laju v1:
up to 64 named zero-argument `i32` helper functions, each with a single return
expression, followed by `fn main() i32 { return expression; }`. Expressions can
contain decimal literals, calls to previously declared helpers, parentheses,
and left-associative addition, subtraction, and multiplication with ordinary
precedence. Forward calls, recursive calls, and trailing items are rejected.
ASCII whitespace and line comments are recognized. Input and scratch are each
bounded at 64 KiB and nested parentheses at depth 32. The first 768 scratch
bytes are the symbol table; the remaining space holds the staged ELF.

A main return expression made only of decimal literals, parentheses and the
supported arithmetic rejects a known, non-overflowing result outside 0–255
at compile time. With no helper functions, a valid bare literal emits the compact,
historical 132-byte ELF for any status 0–255. That layout retains the historical
`e_shentsize=64` despite there being no section table and `p_paddr=0x4000` despite
`p_vaddr=0x400000`. Linux uses the virtual address for this userspace load.
General expressions use normal code generation and a runtime status check.
Helper-call results are not folded. Signed overflow in an intermediate
operation or a runtime exit value outside 0–255 traps with status 101. An
expression such as `20 + 22` exits 42 but is not claimed to match the 132-byte
literal layout.

## Development verification

- `tests/exit42.laju`: the 132 emitted bytes matched the documented fixture, with
  SHA-256 `de7c40a2373b1f7e6c4a42113cea1a4c3d2f19aabd9ce559cb535c70e0453179`.
- `tests/canary/return41.laju`: emitted native ELF exited 41.
- `arithmetic-calls.laju` and `main-expression.laju`: exited 37, including a
  helper call with a pending left operand on the evaluation stack.
- `overflow.laju`: exited 101 for signed multiplication overflow.
- `forward-call.laju` and `out-of-range-exit.laju`: rejected without writing output.
- `constant-exit-too-high.laju` and `constant-exit-negative.laju`: rejected
  without writing output even though the return is not a bare literal.
- `constant-exit-overflow-trap.laju`: compiles and traps with exit 101; the
  final multiplication must not erase overflow in an earlier operation.

The preceding main-expression milestone used an external test-only
source-translation harness that checked 364 deterministic
native ELF executions, including all 256 literal statuses, and 12 rejections
that preserved the output sentinel. Reproduction on Linux x86-64:
`node laju-standalone-main-qa.mjs /path/to/pinned/laju-checkout`. The harness is
not part of the repository, verifies the input hashes, and does not invoke a
Laju compiler. That reproduction is for the previous source revision; its
pinned SHA-256 for `bootstrap/stage0.laju` was:
`b9063e5dffc7987c806956dd956dda68576bb6f450c13fe50a630ea4f133e484`.
For the constant exit-range follow-up, the same test-only translation method
with exact i64 folding arithmetic ran 428 deterministic native ELFs. Each
accepted program's bytes matched the preceding revision's output. All 67
rejections preserved the output sentinel. The 132-byte fixture hash was
unchanged. SHA-256 of the follow-up `bootstrap/stage0.laju`:
`b8794edfcdddf400acd18b34e41ea761202d71cd5ffdedae0a766d21f5d0697a`.

These checks are not seed qualification or acceptance-gate results.

The next executable milestone must implement host argv/read/write/exit and
pin a source-shaped bootstrap input plus an independently auditable Seed A
that actually compiles it. This narrower prototype does not supply that input.
