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

The validator rejects invalid targets, terminators, instruction ownership and
chains, and duplicate or missing SSA definitions. Within a block the definition
must precede use. A cross-block definition must dominate its reachable use
regardless of block storage order. The
[LIR validator cases](../tests/lir-validation/README.md) document the
development checks and native tests still to run.

## Acceptance boundary

The diagnostic cases remain written, not executed, until a pinned seed or
compiler stage runs them in continuous integration. The seed and exit42
contract is specified in [seed-manifest.md](seed-manifest.md). Library and
benchmark claims remain governed by [library.md](library.md) and
[benchmarks.md](benchmarks.md).


## Diagnostic catalogue

Assigned codes in the implementation are LAJU-E002, E101-E107, E201-E205,
and E207-E211. LAJU-E206 is reserved and unassigned; no diagnostic may use
it until a versioned contract amendment assigns it. E102 unexpected token,
E103 expected symbol, E104 expected identifier, E105 expected type, E106
unterminated block, E107 unsupported construct, E209 missing main, E210
invalid main signature, and E211 integer out of range. Duplicate names use
E202. Spans are anchor spans for the offending token or construct in this
slice; full-node span widening is a tracked follow-up. Parser recovery
must always advance or stop, require list separators, and report qualified
paths as unsupported in this slice.

[Typed integer fixtures](../tests/checker-integers/README.md) cover explicit
integer bounds. [Integer parsing and inference fixtures](../tests/literal-parsing/README.md)
cover the checked signed-i64 magnitude limit, malformed digit tokens,
and bounds for default i32 literals. Attached decimal type suffixes are
not implemented in this parser; they are diagnosed rather than ignored.
The narrow i32-min typing exception does not qualify native lowering
or implement i64-min magnitude, the full u64 range, or narrow negative
literal typing.

## Review fixes in this revision

Nested call arguments are staged before the outer call argument window is
recorded. Terminators are never overwritten. Exhaustive branches that both
return leave an unreachable merge block rather than a false missing return.
Logical `&&` and `||` lower with branches so the right operand is not
evaluated eagerly. Checked types preserve distinct integer widths,
references, slices, arrays, generics, and pointers instead of collapsing
them. Duplicate parameters and `break` or `continue` outside a loop are
rejected. These source fixes remain unexecuted until a pinned seed or stage
exists.
