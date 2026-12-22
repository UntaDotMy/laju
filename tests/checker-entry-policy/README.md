# Opt-in entry policy for test source units

`check_program` still checks an ordinary program and requires `main`.
`check_discovered_test_unit` uses the same full checker, permitting only
the absence of the executable entry. If `main` exists, both APIs still
check its signature and body. Both diagnose duplicate names, unresolved
names/calls, invalid operands, and type/range errors with the same rows
and spans. No test registration, manifest grammar, host identity, tool
entry point, or Laju execution is added by this checker API.

The ordinary [Laju checker and entry contract](../../src/compiler/checker.laju)
is the compatibility baseline. The named use case is a future test
runner's source unit, not a change to the executable rules. For comparison,
the [Rust reference](https://doc.rust-lang.org/reference/crates-and-source-files.html)
also distinguishes executable entries from library crates; its rules are
not used by this Laju checker.

Use `stage_entry_policy_view` in [checks.laju](checks.laju) with actual source
bytes and a fresh lexer arena to stage an exactly sized token view. End
its write borrow. Each check uses that view and fresh work/storage;
it re-lexes, checks every token row including EOF, parses strictly, then
calls both real public checker paths on the same AST. Populate the expected
non-entry diagnostic rows with `error_diagnostic` and the spans below.
Each row must agree on code, severity, span and catalogue IDs. Byte spans
are half-open. Where listed, ordinary `MissingMain` is at [0,0) and
the indicated zero-based row index; the other rows match opt-in exactly.

Use the LF bytes from Git for these spans. For example,
`git cat-file blob HEAD:tests/checker-entry-policy/no-main-duplicate.laju`
places the second `test_same` at byte 36. A checkout converted to CRLF
puts it at byte 37. Supply the same bytes to staging and checking.

| Input | Ordinary MissingMain row | Opt-in diagnostics |
| --- | --- | --- |
| `no-main-body.laju` | 0 | None |
| `ordinary-main.laju` | Absent | None |
| `no-main-not-a-case.laju` | 0 | None |
| `no-main-missing-name.laju` | 0 | `UndefinedName` at [25,32) |
| `no-main-calls-main.laju` | 0 | `UndefinedName` at [34,38) |
| `no-main-duplicate.laju` | 1 | `DuplicateName` at [36,45) |
| `no-main-out-of-range.laju` | 0 | `IntegerOutOfRange` at [36,46) |
| `main-with-parameter.laju` | Absent | `InvalidMainSignature` at [3,7) |
| `main-wrong-return-type.laju` | Absent | `InvalidMainSignature` at [3,7) |
| `main-wrong-body.laju` | Absent | `TypeMismatch` at [23,27) |

The parameterized `test_with_parameter` demonstrates that this is a
checker policy, not a case-selection rule. The future checked discovery
still has to validate which declarations are runnable test cases.
Changing a staged token to the wrong source/geometry must refuse the
fixture before parsing; a parser diagnostic is never a case pass.

These are prospective Laju fixtures. No accepted public compiler ran
them. This patch has no dependency on private seed, hosted bridge,
LIR changes, a release workflow or the separate opt-in manifest draft.
