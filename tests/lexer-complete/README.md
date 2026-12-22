# Complete token append

`lex_complete` uses the same scanner as `lex`. Its first pass validates
the same immutable source without calling `push`. Its second pass starts
only after validation and appends the genuine token rows, including one
End row. On any **lexical** `Err` no caller row or logical length changes,
even if the error follows a valid token prefix in the current input.

This is an opt-in producer guarantee, not allocator or panic recovery.
A successful result is the total initialized vector length. The new
window starts at the old logical length; its byte and line coordinates
are relative to this invocation's source, not earlier stacked units.
There is no shrink, allocation rollback, raw length setter, typed slice
view, parser adapter, or symbol/element conversion. The compatibility
`lex` still does one scan and appends as it goes. The opt-in costs at most
two scans of that source; no additional *token pushes* occur in validation.
As a design comparison only, [Rust's vector contract](https://doc.rust-lang.org/std/vec/struct.Vec.html)
distinguishes initialized length from allocated capacity. This change
does not assume a Rust or Laju `truncate` implementation.

## Prospective Laju fixtures

The tests call both real lexer APIs with distinct caller-owned vectors.
They require an admitted runtime for those vectors. None has run.

Read the fixture bytes directly from Git, for example with
`git cat-file blob HEAD:tests/exit42.laju` in a binary-safe host. The
expected byte positions use LF endings. Converting the file to CRLF
changes its length from 33 to 36 and shifts the second line by one byte.
The same rule applies to all error spans in the table below.

- [The unchanged exit42 source](../exit42.laju): `check_exit42` expects
  all 11 complete tokens and compares all five fields, including End
  at byte 33 (line 4, column 1).
- Empty bytes: `check_end_only`, line 1, column 1, exactly one End.
- `trivia-only.laju`: `check_end_only`, line 4, column 1, exactly one End.
- `check_prefixed_success` starts with real exit42 tokens and appends
  either exit42 (11 new rows) or the empty/trivia-only unit (one new row).
  All earlier rows and the final End geometry must match the legacy
  scanner. A vector containing multiple source windows is not one
  parser input.
- `check_no_new_rows` on each failure below. Also run
  `check_late_failure_and_retry` for all three late failures with real
  exit42 tokens as the prior prefix and retry. The old path still appends
  partial rows; the new one must leave the prior prefix byte-for-field
  identical and retry cleanly.

| Input | Error class tag | Emitter span start | Span length |
|---|---:|---:|---:|
| `bad-first-byte.laju` | 0 | 0 | 1 |
| `late-bad-byte.laju` | 0 | 29 | 1 |
| `late-open-string.laju` | 1 | 23 | 11 |
| `late-open-comment.laju` | 2 | 29 | 12 |

Error tags in the fixture are 0 for UnexpectedByte, 1 for
UnterminatedString, and 2 for UnterminatedComment. The unchanged lexer
anchors an unterminated block comment's span at the opener and stops
before the last byte when no closing pair exists; the fixture pins
that inherited span, not a new diagnostic policy.
