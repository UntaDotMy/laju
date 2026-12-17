# Checked plain predicates in the experimental Win64 PE profile

The profile now lowers helpers with a `bool` return and zero, one, or two
explicit `bool`/`u8` parameters. A helper body in this slice is one
`return expression;`. It can call earlier predicates. Decimal literals
are checked for 0–255 and may become `u8` only as a typed call argument or
the right operand of a byte comparison. All six comparisons accept byte
operands; booleans support equality and inequality, not ordering.
`!`, `&&` and `||` require boolean operands and produce canonical booleans.
Ordering binds before equality, then conjunction, then disjunction.
Both operands are type-checked, even if the compiled right operand is
skipped at run time. These operators are not bitwise operations.

The broader condition grammar is used when an ordinary condition starts
unambiguously with a predicate call, boolean literal, or `!`, optionally
in parentheses. The existing `i32`, literal `i64`, and borrowed-byte
comparison paths are preserved. A predicate argument may be a canonical
byte returned by the existing read-only byte helper, including its
actual-length bounds checks. There is no new cast, automatic truthiness,
general boolean storage, public FFI, forward call, or recursion support.
See [read-only byte borrows](../windows-readonly-borrows/README.md) for the
borrow and frame constraints. The internal scalar ABI uses ECX/EDX for
arguments and EAX for the result, with the existing Win64 shadow space,
frame depth cap, and unwind rules.

| Fixture | Expected result |
| --- | --- |
| `verbatim-numeric.laju` | Unmodified byte predicate plus a boundary check, exit 42 |
| `packet-validation.laju` | Non-calculator packet header and status validation, exit 42 |
| `operators-and-calls.laju` | Boolean and byte comparisons, grouped precedence, mixed typed calls, exit 42 |
| `short-circuit-and.laju`, `short-circuit-or.laju` | Deliberate invalid read is skipped, exit 42 |
| `evaluated-bounds-failure.laju` | Same invalid read is evaluated, exit 101 |
| `wrong-argument-type.laju`, `wrong-operand-type.laju`, `eager-type-error.laju` | Reject without emitting a PE |

Local x86-64 tests executed 1,858 generated Win64 ABI cases with a
restricted ExitProcess adapter. The independent oracle included all 256
bytes for the actual GUI engine's unchanged `numeric`, 1,536 comparison
cases, all eight truth-table inputs, and changes to the non-calculator
packet sample. Thirty-two invalid sources rejected. All 65 earlier
fixture outcomes and the pinned console calculator PE remained
byte-identical. Direct API checks found no output changes after an
invalid type or insufficient scratch.

The unchanged GUI evaluator prefix now compiles through `numeric`.
Its next `check` helper needs mixed `i64` and mutable record arguments
and checked signed `i64` expression lowering. The entire GUI source is
not supported by this compiler profile yet. These are local execution
results of generated code, not native Windows OS qualification of this
revision, a released bootstrap or a performance comparison.
