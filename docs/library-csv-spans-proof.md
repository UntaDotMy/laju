# Read-only bounded CSV record and field spans — experimental Linux proof

The [Laju library plan](library.md) separates CSV from text and JSON. Prior Linux inventory accepted only a specific SKU/delta grammar; this new native Laju source handles general quoted records in the documented dialect below. [RFC 4180 §2–3](https://www.rfc-editor.org/rfc/rfc4180.html#section-2) is the primary reference; this is a **named bounded profile**, not universal CSV compatibility or a full CSV package.

## Chosen dialect

- Comma delimiter, double quotes only when the first byte of the field is a quote, two consecutive quotes inside a quoted field encode one quote. Unquoted quotes and anything between a closing quote and its delimiter/line ending/EOF are invalid. Spaces and tab are retained, never trimmed.
- Outside quotes, CRLF and LF are accepted as record terminators. A bare CR, including CR at EOF, is invalid. Inside quotes, raw CR, LF and CRLF are all accepted and preserved as content. The final record terminator is optional.
- Empty input means zero records; a blank terminated record is one empty field. Consecutive delimiters and a terminal comma explicitly represent empty fields. One trailing record terminator is not an additional empty record. Explicit `""` represents an empty quoted field. Python `csv.reader` treats a physical blank line as zero fields; the independent oracle deliberately normalizes this case.
- Exact UTF-8 scalar sequences; the pre-existing verified UTF-8 helper checks each non-ASCII sequence. No BOM stripping or normalization; U+FEFF can be literal field data, and is not treated as a header or silently removed. ASCII TAB is accepted; other ASCII C0 controls (apart from permitted CR/LF) and DEL are rejected. Non-ASCII scalar values are not subject to field-content filtering.
- A possible header is parsed exactly like data. No automatic header detection, names, uniqueness, numeric conversions or transformations. The complete-document API requires that all records match the first one's field count. Standalone record scanning intentionally does not enforce cross-record shape.
- Maximum **255 fields per record** (error points at the comma that would begin field 256). The workspace has **131,072 bytes**; no lower independent record/field byte cap in this dialect. The whole snapshot is bounded, not a streaming chunk parser. Borrowing a suffix at a nonzero base reduces its maximum allowed span. Compare `size <= cap-base` only after validating base; avoid overflow on i32-extreme bounds.

## Native interfaces

`csv_next_record(base,size) -> i32`: `-1` means empty slice/no record, `-2` means failed borrow validation, and a value <= -3 represents `-(relative_error_byte+3)`. A nonnegative result packs `consumed_bytes*256+field_count`. Consumed bytes include LF/CRLF when present. The caller may advance by consumed bytes and iterate. The width is packed only after the entire current record is syntactically valid. Both count and cursor are local scalars; no partial caller buffer or earlier-record output is mutated.

`csv_next_field(base,size) -> i32`: `-2` for invalid borrow, <= -3 uses the same error encoding, and a nonnegative result packs `raw_length*8+quoted_flag+separator_kind`. The quoted flag is 4 for quoted fields, 0 otherwise. Separator codes 0/1/2/3 mean EOF/comma/LF/CRLF with lengths 0/1/1/2 bytes. Raw bytes start at the provided base and include enclosing/doubled quotes if quoted. Caller accesses original bytes and may decode them after record validation; the core does not allocate/copy/unescape. A zero-length field at EOF returns 0, whereas an independent empty record slice returns -1. Example: `"a",b\n` gives first token raw length 3, flag 4, separator 1; the whole record consumes 6 bytes and contains 2 fields.

`csv_first_error(base,size) -> i32`: `-1` valid, `-2` failed borrow, else relative error byte (including size for premature EOF). Syntax/malformed UTF-8 in the current record prevails over inconsistent field count; for a valid record whose count mismatches, the result points to its first byte. All API offsets are UTF-8 byte positions, not Unicode code point indexes or line numbers. No borrowed inputs or outputs are mutated. O(n) worst-case time per scan over the visited bytes, O(1) additional state, no heap, recursion, OS intrinsics, shared metadata or unbounded lookahead. Validating a record then revisiting its fields is at most two passes across it. The demonstrator's input collection and test drivers are intentionally separate.

## Replay and evidence

## Linux verification

The [Laju module](../bootstrap/experiments/csv-spans.laju) uses the [strict UTF-8 core](library-utf8-first-error-proof.md). A pinned native Linux workspace compiler reproduced the [stdin witness](../tests/workspace/csv-stdin.laju) and a separate batch witness byte for byte. The verification covered 17,578 framed assertions and eight raw CLI tests. A separate review checked 52,703 additional exact record, field and document results, plus full-workspace immutability and real pipe boundaries. The CLI returns 65 plus the first error offset for malformed input, 66 for oversized input, or 74 for returned I/O errors; a closed stdout pipe can terminate via SIGPIPE.

This witness is not a published standard-library interface, writer, streaming decoder, supported Windows module or performance measurement. The repository contains the source-only proof, not the compiler, executables or local test adapters.
