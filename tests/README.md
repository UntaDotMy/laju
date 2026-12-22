# Tests

Test programs are written in Laju. Until the seed and first self-hosted
stage exist, these programs define expected behaviour and are audited as
Laju source; they are not yet executed by continuous integration, and no
pass result is claimed for them.

| Program | Expected exit code |
| --- | --- |
| `exit42.laju` | 42 |
| [Token spans](shared-frontend/token-span.laju) with the [token module](../docs/bootstrap.md#shared-frontend-bootstrap-milestone) | 0 |
| `arithmetic.laju` | 0 |
| `fib.laju` | 55 |
| `while.laju` | 0 |
| [`io-create-new.laju`](io-create-new.laju) with the `io` module | 0 (source contract for mode/error classification only) |

## Diagnostic contract cases

The cases in `diagnostics/` are the acceptance contract for the frontend:
name resolution, type checking, and diagnostic codes. Each case is a Laju
source file plus the exact outcome the frontend must produce. Tests assert
diagnostic codes, not prose, so wording can improve without breaking the
contract. Diagnostic codes are stable once published; a code is never
reused for a different error.

Status: **written, not yet executed.** There is no seed compiler binary, so
these cases cannot run today. The parser and checker source implement the
codes and recovery contract, but source presence is not execution evidence.
They become acceptance evidence only when a pinned
compiler stage runs them in continuous integration on each claimed target.
No case in this table is reported as passing before that.

| Case | File | Expected |
| --- | --- | --- |
| Undefined name | `diagnostics/undefined-name.laju` | 1 error, LAJU-E201 |
| Duplicate name in scope | `diagnostics/duplicate-name.laju` | 1 error, LAJU-E202 |
| Assign to `let` | `diagnostics/assign-to-let.laju` | 1 error, LAJU-E203 |
| Type mismatch in `let` | `diagnostics/type-mismatch.laju` | 1 error, LAJU-E204 |
| Return type mismatch | `diagnostics/return-mismatch.laju` | 1 error, LAJU-E204 |
| Wrong call arity | `diagnostics/wrong-arity.laju` | 1 error, LAJU-E205 |
| Condition not `bool` | `diagnostics/condition-not-bool.laju` | 1 error, LAJU-E207 |
| Invalid operands | `diagnostics/invalid-operands.laju` | 1 error, LAJU-E208 |
| Unterminated string | `diagnostics/unterminated-string.laju` | 1 error, LAJU-E002 |
| Missing semicolon, recovery | `diagnostics/missing-semicolon.laju` | LAJU-E101, parser recovers, no cascade |
| Operator precedence | `diagnostics/precedence.laju` | 0 errors; the root of `1 + 2 * 3` is `+` with right child `*` |
| Shadowing in nested block | `diagnostics/shadowing.laju` | 0 errors |

Valid-program cases complete the contract: bootstrap-subset programs in
`../examples/` must check with 0 errors once a compiler stage exists.
Future-subset sketches are labelled as such and are not valid-program
evidence for the bootstrap slice. Cross-file name resolution is required
only from the module milestone.

Deep-test additions for the first executable milestone: empty file, file
with only comments, CRLF line endings, tab indentation, very long
identifier, integer at the `i32` boundary, nested blocks 100 deep,
unterminated block, invalid UTF-8 byte, and a generated 100k-line file for
compile-time and peak-memory measurement against the gates in
`../docs/benchmarks.md`.

## Vertical slice golden bytes

`exit42.laju` is the first native vertical slice. Its complete
132-byte Linux x86-64 ELF64 executable form, including the SHA-256 of
the golden bytes, is specified in `../docs/vertical-slice.md`. The
golden byte sequence has been verified outside the repository to load
and exit with status 42; it has not yet been produced by a Laju
compiler stage, and that distinction is part of the record. The first
executable acceptance test, once a pinned seed exists, is byte
equality between the Laju implementation output and the golden bytes,
followed by exit status 42 on Linux x86-64.

The [persistent inventory acceptance fixture](inventory-workflow/README.md)
uses the same two synthetic data sets for Android, web and native CLI. Its
source/data contract is not an application execution result.
