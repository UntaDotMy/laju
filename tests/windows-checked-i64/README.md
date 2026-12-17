# Checked signed i64 expressions in the experimental Win64 PE profile

A helper in this slice has an explicit `i64` result and up to two
`i64` parameters. It uses literals, parameter loads, previously
declared `i64` helpers, grouping, signed comparisons, unary minus,
and addition and subtraction. A body can have successive
`if <comparison> { return <value>; }` guards and needs a terminal
return. An ordinary `i32` function can compare both sides at full width
when the left expression starts with an unshadowed new `i64` helper call.
The old `() -> i64` literal helper and its original direct-literal
comparison retain their exact emitted bytes.

Operations remain full-width through parameter homes, intermediate
spills, arguments in RCX/RDX, and the result in RAX. Operand comparisons
use signed branch conditions. Signed overflow in add, subtract or
negation triggers the experimental profile's deterministic exit 101,
before any later operator can cancel it. The minimum negative literal
is parsed directly, never constructed by negating an out-of-range
positive number. Intermediate expressions and nested calls have
non-overlapping QWORD spills; the caller's shadow space, stack
alignment, record-depth cap, and generated unwind records still apply.
See the
[Microsoft x64 calling convention](https://learn.microsoft.com/en-us/cpp/build/x64-calling-convention)
and [Intel instruction set reference](https://www.intel.com/content/www/us/en/developer/articles/technical/intel-sdm.html).
This implements checked arithmetic for this profile only. It changes
neither the frozen seed contract nor the semantics of existing modes.

| Fixture | Expected result |
| --- | --- |
| `timestamp-window.laju` | Signed, above-32-bit timestamp interval and guards, exit 42 |
| `staged-calls.laju` | Nested mixed-value QWORD arguments with live i32 locals, exit 42 |
| `compare-boundaries.laju` | Signed minimum/maximum and full-width conditions, exit 42 |
| `overflow-add.laju`, `overflow-sub.laju`, `overflow-negate.laju` | Executed signed overflow exits 101 |
| `invalid-literal.laju`, `invalid-i32-coercion.laju`, `invalid-i64-exit.laju` | Reject without publishing a PE |

Local Linux x86-64 execution with a restricted Win64-ABI exit adapter
passed 5,379 source-dependent cases, including 1,472 independent
checked add/subtract cases, 3,840 signed comparisons, and actual
non-calculator timestamp input variations. The tests decoded unwind
records for nested calls and the 232/248-byte frame boundaries.
Twenty-five invalid sources were rejected. The pinned console
calculator PE and 74 earlier fixture outcomes remained byte-identical.
Direct API sentinel tests confirmed no output changes on invalid source
or insufficient scratch. This is not a native Windows OS run of this
revision, a released bootstrap, or a speed comparison.

The GUI evaluator's unmodified standalone `magnitude` helper now runs
with the preceding supported definitions. Its earlier `check` helper
still needs the mixed signed scalar and mutable-record ABI, a checked
record assignment, and combined signed Boolean conditions. The full
unmodified GUI unit still rejects; there is no new mixed signature,
mutable borrow, general i64 local storage, unsafe FFI, multiply or divide.
