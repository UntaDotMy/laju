# Executable compiler slice

Status: implemented in Laju source, not yet executed by a compiler stage.
No seed artifact exists, so this document is not evidence that the slice
compiles a program today.

## Pipeline

```text
source bytes
  -> lexer tokens with spans
  -> arena syntax tree with spans
  -> name resolution and exact type checking
  -> typed LIR v1 basic blocks
  -> native code generation
  -> object writing and linking
```

The parser builds expression, statement, type, parameter, and function
arenas. Child lists use first-child and next-sibling links. It parses
function items, parameters, return types, blocks, bindings, assignment,
returns, branches, loops, calls, indexing, field access, casts, literals,
and precedence-climbing binary expressions. Unsupported constructs produce
diagnostics instead of being skipped as success.

Missing-semicolon recovery reports `LAJU-E101` once at the following token
and does not consume that token. The following statement is parsed normally,
which prevents a cascade in the diagnostic contract case.

## Checker slice

The checker resolves lexical bindings with stable definition identifiers,
allows nested shadowing, rejects duplicate names in one scope, and checks:

- Undefined names (`LAJU-E201`)
- Duplicate names (`LAJU-E202`)
- Assignment to immutable bindings (`LAJU-E203`)
- Exact type and return mismatches (`LAJU-E204`)
- Call arity (`LAJU-E205`)
- Non-boolean conditions (`LAJU-E207`)
- Invalid operands (`LAJU-E208`)
- Missing or invalid `fn main() i32` entry point
- Integer literals outside the expected `i32` range

There is no implicit numeric conversion. Integer literals adopt an
unambiguous expected numeric type. Any error prevents executable output.

Ownership, borrowing, definite initialization, move and use-after-move,
bounds proof, generic instantiation, aggregate layout checking, and module
resolution remain later layers. Their absence is a limitation, not a claim
that programs using those features are accepted safely.

## LIR slice

LIR v1 uses typed SSA values, basic blocks, explicit terminators, explicit
stack slots for mutable locals, signedness-explicit division and shifts,
explicit casts, memory operations, bounds checks, calls, branches, switch,
trap, and return. Lowering covers scalar expressions, bindings, assignment
to named locals, calls, branches, loops, break, continue, and returns.

The validator rejects missing terminators, invalid targets, duplicate SSA
definitions, and operands used before definition in block order. A later
dominance pass may accept a value defined in a dominating predecessor; it
must never accept a use with no definition.

## Acceptance boundary

The diagnostic cases remain written, not executed, until a pinned seed or
compiler stage runs them in continuous integration. The seed and exit42
contract is specified in [seed-manifest.md](seed-manifest.md). Library and
benchmark claims remain governed by [library.md](library.md) and
[benchmarks.md](benchmarks.md).
