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

The validator rejects missing terminators, invalid targets, malformed
instruction chains, and duplicate or missing SSA definitions. Within a
block, a definition must precede its use. Across reachable blocks, the
defining block must be on every path from entry to the use, regardless
of block storage order. Unreachable uses still require a real definition
and must respect order within their own block.

The caller supplies a reusable vector of boolean flags. Its peak capacity
in flags is `max(instruction_count, max_result_id_plus_one + 2 * block_count)`;
`max_result_id_plus_one` is zero if there are no results. The first phase
checks instruction ownership; the other phases reuse that storage for
definitions, entry reachability, and reachability with one block omitted.
Cross-block uses may scan the instruction arena to find a definition and
repeat full edge scans when the defining block changes. Consecutive uses
of the same defining block reuse the last bypass map. This is a
memory/time tradeoff, not a compile-speed claim.

[Validator cases](../tests/lir-validation/README.md) document source and
direct-IR fixtures and a development check on a translated validator.
The native Laju fixtures have not run in this pipeline; these checks do
not establish a working end-to-end compiler.

## Constant-return driver

`src/compiler/driver.laju` exposes an in-memory Linux x86-64 entry point.
It reuses caller-provided workspace storage, then lexes, parses, checks
and lowers the input before validating LIR. The ELF writer accepts only
one parameterless `i32` function whose single reachable block returns its
sole integer constant. The checker first verifies that the function is
`main`. Values outside the operating system's `0..=255` exit range fail
instead of truncating. Nonconstant LIR, extra functions and recovered
syntax errors do not produce an executable. An existing output buffer is
never overwritten; failure cannot expose a partially produced output.

This is source-level wiring, not an executable compiler binary. The CLI
still needs host I/O and actual bootstrap; audit CI only checks that the
driver and fixtures are present. The temporary seed, three independent
builds and formal exit42 gate remain unpassed. See the
[Linux CLI boundary](linux-cli-boundary.md) for host I/O and publication.

## Acceptance boundary

The diagnostic cases remain written, not executed, until a pinned seed or
compiler stage runs them in continuous integration. The seed and exit42
contract is specified in [seed-manifest.md](seed-manifest.md). Library and
benchmark claims remain governed by [library.md](library.md) and
[benchmarks.md](benchmarks.md).


## Diagnostic catalogue

Assigned codes are LAJU-E001, E002, E101-E107, E201-E205, and E207-E211.
LAJU-E206 is reserved and unassigned; no diagnostic may use it until a
versioned contract amendment assigns it. E102 expected identifier, E103
expected type, E104 expected expression, E105 unterminated block, E106
unsupported construct, E107 integer out of range, E209 missing main, E210
invalid main signature, and E211 duplicate name. Spans are anchor spans for
the offending token or construct in this slice; full-node span widening is a
tracked follow-up. Parser recovery must always advance or stop, require list
separators, and report qualified paths as unsupported in this slice.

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
