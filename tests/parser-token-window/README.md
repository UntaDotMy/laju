# Complete parser token windows

The program parser consumes one already-borrowed slice of token rows from a
single lexer invocation. Check its geometry before looking up a token or
appending AST nodes. A legal window ends with exactly one zero-width End at
the source byte length. Other rows are nonempty, ordered, nonoverlapping and
within the source. Gaps (trivia) are allowed. Subtraction happens only after
checking the start; addition only after checking the length. The existing
caller cursor may start inside a complete window, but not beyond it. This
is one additional linear scan, no allocation, and not a speed claim.

## Prospective tests through the ordinary entry point

Use fresh caller-owned parser/AST/diagnostic state for each case. Source
`unit` means unchanged [exit42](../exit42.laju); byte offsets refer to its
actual length. All views below must come from real lexer output, not
constructed token literals. Do not use unchecked pointer casts to run this
test before ordinary typed window borrowing is available.

| Case | Actual backing data and parser input | Expected |
| --- | --- | --- |
| Full unit | Scan unit once; pass all rows with the same source. | One function, no new diagnostics. |
| Correct suffix | Append two complete scans of unit to the same buffer; pass only the second unit's rows, cursor zero, same source. | Same success. |
| Empty view | Take an empty logical window from the first scan. | Refusal at source end; unchanged arenas. |
| Missing End | Take the first scan excluding only its final row. | Same refusal. |
| Stacked units | Append two full scans; pass the entire buffer, not just the newly appended rows. | Same refusal; first valid function must not be partially committed. |
| Cursor exhausted | Full valid first scan, initial cursor equal to row count. | Same refusal. |
| Shorter source | Pass full genuine scan with source cut before the first token ends. | Same refusal. |
| Longer source | Pass full genuine scan with an extra trailing space in source only. | Same refusal. |
| Empty program | Scan empty bytes once; pass the single genuine End. | Existing grammar still rejects no functions at byte zero. |

Use `check_one_function` for the first two rows and `check_refusal` for
the rest (the last case has the same error from the grammar). `parse_program`
does not re-lex or authenticate a same-length source, verify trivia, token
kinds or line/column coordinates. The lower-level `parse_function` still
requires a previously validated window. This is not a vector-to-slice
implementation, diagnostic recovery change, or claim that Laju ran.
