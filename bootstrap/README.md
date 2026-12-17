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
expression, followed by `fn main() i32 { return helper(); }`. Helper expressions
can contain decimal literals, calls to previously declared helpers, parentheses,
and left-associative addition, subtraction, and multiplication with ordinary
precedence. Forward calls, recursive calls, and trailing items are rejected.
ASCII whitespace and line comments are recognized. Input and scratch are each
bounded at 64 KiB and nested parentheses at depth 32. The first 768 scratch
bytes are the symbol table; the remaining space holds the staged ELF. A signed
arithmetic overflow or an exit value outside 0–255 traps with status 101.

Illustrative acceptance cases (not yet run through this Laju source):

- `arithmetic-calls.laju`: produce a real ELF exiting 37, including a call with
  a pending left operand on the evaluation stack.
- `overflow.laju`: produce an ELF that exits 101 for signed multiplication overflow.
- `forward-call.laju`: reject, preserving prior output unchanged.

The next executable milestone must implement host argv/read/write/exit and
pin a source-shaped bootstrap input plus an independently auditable Seed A
that actually compiles it. This narrower prototype does not supply that input.

Development checks used a temporary source-translation harness, not a Laju
compiler: 102 emitted ELFs ran on Linux x86-64 with expected exit statuses, and
10 rejection cases preserved pre-existing output. These checks do not satisfy
the bootstrap CI gate.
