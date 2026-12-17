# Integer token and inference cases

These fixtures define frontend behavior for a future native compiler stage.
Audit CI does not execute them. Checks of mechanically translated routines
do not establish parser-to-native execution or qualified bootstrap.

| Fixture | Expected frontend outcome |
| --- | --- |
| `accepted.laju` | No diagnostics: digit separators and zero remain valid; decimal and hex i64 maxima are representable; both i32-min spellings and an ordinary double minus check. |
| `rejected-parser.laju` | Eight parse diagnostics: E102 on `0X___`, E211 on the large array length, E102 on `0x`, E211 on the decimal and hex oversized literal tokens, E102 on `123oops`, E107 on `12u8`, and E211 on the oversized positive magnitude of the last expression. No successful compilation. |
| `rejected-inference.laju` | Five E211 checker diagnostics: the two positive magnitudes, the `2147483649` token, and the outer minus of each attempt to negate i32 minimum. |

E102 is the current parser's unexpected-token code; E107 is unsupported
construct. The experimental AST does not represent the type suffix: attached
recognized decimal suffixes are rejected rather than silently discarded.
Hexadecimal suffixes remain outside this lexer/parser slice. This does not
change the frozen language specification. The zero a parser returns after
an error is for recovery only; the parser error and source span are retained
for both literal expressions and array lengths.

The parsed magnitude is still at most i64 max, so spelling i64 minimum as a
negative expression and parsing the full unsigned 64-bit range are not
supported. The explicit i32-min frontend exception does not add support for
narrow negative typing, explicit suffix widths, or arithmetic and native
lowering that preserve all widths and signedness.
