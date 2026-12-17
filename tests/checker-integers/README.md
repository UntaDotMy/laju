# Typed integer literal checker cases

These are frontend fixtures for a future native compiler stage. They are
not execution or code generation tests and are not run by audit CI.

| Fixture | Expected from parser and semantic checker |
| --- | --- |
| `in-range.laju` | No diagnostics: decimal and hexadecimal constants, explicitly typed bindings, assignment, return, and call argument. |
| `out-of-range.laju` | Six LAJU-E211 (integer out of range) diagnostics, in order: `32768`, `128`, `2147483648`, `4294967296`, `256`, and `65536`. No cascaded type mismatch. |

This change checks the current `ExprKind::Int(i64)` values against explicit
integer expectations and keeps the expected type even after a range
diagnostic. It does not extend the parser's literal representation. In
source syntax negative numbers are unary expressions; passing a signed
value to the int arm in a translated test does not prove source-level
negative-literal handling. Likewise it does not prove the unsigned range
above signed i64 max, untyped default-literal range checks, or width and
signedness preservation through LIR and native execution.
