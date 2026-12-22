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

Choose `lex` for a single scan when the caller can discard partial rows
on a lexical error. Use [`lex_complete`](../tests/lexer-complete/README.md)
when reusing a token buffer across inputs. It scans valid source twice and
preserves the existing rows and length on `LexError`. Save the previous
length and pass only the newly appended rows, including their final `End`,
to the parser. Both APIs return the total initialized length on success.

The parser builds expression, statement, type, parameter, and function
arenas. Child lists use first-child and next-sibling links. It parses
function items, parameters, return types, blocks, bindings, assignment,
returns, branches, loops, calls, indexing, field access, casts, literals,
and precedence-climbing binary expressions. Unsupported constructs produce
diagnostics instead of being skipped as success.

Pass `parse_program` one [complete token window](../tests/parser-token-window/README.md).
It checks the cursor, span bounds, ordering and final `End` before changing
parser state. An invalid window returns `UnexpectedToken` at the end of the
source. The caller still has to pair the tokens with the bytes that produced them.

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
- Missing or invalid `fn main() i32` entry point for executables
- Integer literals outside the expected `i32` range

There is no implicit numeric conversion. Integer literals adopt an
unambiguous expected numeric type. Any error prevents executable output.

Use `check_program` for executables. For a parsed test unit,
`check_discovered_test_unit` suppresses only `MissingMain` (`LAJU-E209`).
Both paths validate the signature and body of any declared `main`. A call
to an undeclared `main` still produces `UndefinedName` (`LAJU-E201`).
The [entry policy fixtures](../tests/checker-entry-policy/README.md) compare
both diagnostic streams. Selecting and running test cases remains separate
work for [Jalin](JALIN_TEST_RELEASE_GATE.md).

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

The validator checks structural SSA availability, not complete operand
compatibility, target ABI, or the correctness of machine instructions.
It rejects invalid targets, terminators, instruction ownership and chains,
and duplicate or missing SSA definitions. Within a block the definition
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
The narrow i32-min typing exception only covers signed i32, not i64-min
magnitude, the full u64 range, or narrow negative literal typing.

At this source-only gate, lowered arithmetic widths must match through
bindings, assignments, binary operands, calls, and returns. Lowering
emits an i32 literal only when it fits, including a direct constant for
signed i32 minimum. The lowerer does not yet carry the checker's
contextual i64 or usize literal type. Where lowered i32 would have to
stand in for one of those types, lowering fails and the caller must
discard partial LIR. Explicit signed i32/i64 casts use distinct extend
and truncate operations; other cross-type casts are rejected in this
slice. Indexing and dereference fail closed pending checked layout and bounds
rather than emitting an unchecked address/load. See the
[width fixtures](../tests/lowering-widths/README.md).

The source entry point still does not run this pipeline. The native
calculator and standalone lexer helper experiments exercise a separate
compiler path, not this entry point and not this exact-head seed gate.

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
