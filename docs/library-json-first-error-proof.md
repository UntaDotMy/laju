# Bounded JSON validation in Laju — experimental Linux proof

The [bounded structural validator](../bootstrap/experiments/json-first-error.laju)
is written in Laju and reuses the [strict UTF-8 core](library-utf8-first-error-proof.md).
It follows a scoped [RFC 8259](https://www.rfc-editor.org/rfc/rfc8259.html)
profile. It is not JSON serialization, a decoded value tree, streaming JSON,
a standard-library import, a supported Windows module, or a benchmark.

## Interface and limits
`json_first_error(base:i32,size:i32) i32` reads a stable caller-owned contiguous byte span from the experimental workspace. The workspace capacity is **131,072 bytes (128 KiB)** in the exact compiler. Out-of-domain arguments (negative, offset outside workspace or size greater than capacity minus base) return **-2** without read/write. Return **-1** for a valid complete text. Otherwise return the relative byte offset of the first syntax/policy problem; **size** represents unexpected end. A zero-length slice is a legal borrow but invalid JSON, returning 0. The function accepts no trailing data other than ASCII space, CR, LF, and TAB. Any JSON value may be top-level. Examples: `[1,]` -> 3; `1e+` -> 3; `{}` -> -1.

Grammar and explicit profile:
- Accept strings, numbers, booleans, null, arrays and objects. Reject comments, single quotes, trailing commas, bare keys, NaN/Infinity, a leading BOM, raw control characters in a string, and invalid UTF-8. U+FEFF within a string is a valid scalar, not stripped. Reuses `utf8_step` from the original exact, exhaustive UTF-8 proof for unescaped non-ASCII bytes. For any malformed UTF-8 sequence, the error offset is its lead byte (or a stray continuation itself). Escape/hex failures normally point at the failing character; ill-paired UTF-16 escapes point at the initiating backslash.
- `\uXXXX` accepts case-insensitive hex and requires an adjacent escaped low surrogate after a high surrogate; unpaired high or low surrogates fail. This is a deliberately stricter Unicode-scalar profile than the literal ABNF allowance in [§8.2](https://www.rfc-editor.org/rfc/rfc8259.html#section-8.2).
- Duplicate member names are accepted syntactically, including differently escaped spellings of the same name. No map exists, no first/last-wins semantics are imposed, and uniqueness is not checked; consumers needing unique names must implement it at decode/application level (see [§4](https://www.rfc-editor.org/rfc/rfc8259.html#section-4)).
- Numbers are grammar-only: optional minus, zero or an integer without leading zeros, optionally a fractional part with at least one digit and/or a signed exponent with at least one digit. No conversion, magnitude or precision enforcement, no silent rounding. `1e9999999` and a long valid integer are accepted as syntax, not as usable representable numeric values. This is not parity with default Rust `serde_json::Value`, whose [number conversion can reject out-of-range values](https://docs.rs/serde_json/latest/src/serde_json/de.rs.html) and whose [object deserialization produces a map](https://docs.rs/serde_json/latest/src/serde_json/value/de.rs.html) rather than a mere sequence check. Its validating text path similarly [checks surrogate pairs](https://docs.rs/serde_json/latest/src/serde_json/read.rs.html), but the Rust library was not run or claimed equivalent.
- At most **30 simultaneously open arrays/objects**; a 31st opener is flagged at its byte. No separate status for this policy failure. The cap and deeper size guarantees are implementation-specific, per [§9](https://www.rfc-editor.org/rfc/rfc8259.html#section-9). It is not Rust's depth limit.

The bounded one-pass state machine uses a sentinel and one type bit per open container in a checked signed i32. It rejects a stack at or above 2^30 before the push arithmetic, without recursion. The core makes no workspace writes, copies, persistent mutations, or allocations. A helper may read a byte a constant number of times, but cannot inspect outside the borrowed span; worst-case O(n) time/O(1) extra space, including the packed stack. Raw witness has a separate input collection layer that buffers incoming bytes, which is not a streaming validator. Byte offsets and validity do not claim grapheme or decoded-string processing, arbitrary-long input, parse recovery, or field indexes.

## Verification
Offline verification used the pinned source-built workspace compiler and exact UTF-8 source. Three native ELF witnesses rebuilt identically three times. ELF checks cover separate RX and non-executable RW workspace mappings; this witness does not explicitly mark the process stack via a GNU_STACK header. Python stdlib oracle decodes UTF-8 strictly and uses `json.loads` with explicitly profiled duplicate retention, non-finite rejection, number lexeme acceptance without conversion, no surrogate characters, and the same independently counted container depth. Its acceptance is compared on broad data, while position expectations are specified independently in 37 exact fixtures; not a claim of one-to-one error-position parity with Python. Mirror consumer compares every source byte and sentinels around the borrowed range against a separate copy after the call on 400 frames.

**104,159 observations:** 73,505 valid; 30,594 invalid JSON/profile; 60 invalid slice arguments. Exercises all 65,536 escaped UTF-16 units, 15,360 pair variants, short number and punctuation strings exhaustively over chosen alphabets, Unicode/control bytes, structural truncation, near-boundary ranges and splits, 8,000 generated standard-library documents/mutations, 128 KiB exact capacity, and offset/depth/immutability cases. Eight raw CLI checks exercise exit/offset, oversize and actual read/write errors. The [stdin witness](../tests/workspace/json-first-error-stdin.laju) uses code 0 for valid input, 65 plus ASCII offset when invalid, 66 for oversized input, and 74 for returned I/O errors. Default SIGPIPE behavior is unchanged. Batch transports are trusted test harnesses only. A second local replay produced byte-identical evidence JSON.

| Artifact | SHA-256 |
|---|---|
| Native workspace compiler binary | `808c84ee1862a8e292ea7d5cc709049aa88e150192f2ec57a75cc62e7727f7fe` |
| Native workspace compiler source | `cc84b17bf2e6a19a6389df1ebdd44200f23fa358177c3a5f77bf4b370b8be0f7` |
| Reused UTF-8 source | `f352b3d46313f703561f3d486aee76b76adf21b51dc2083435cae0c3daaef4c2` |
| JSON module source | `6494b23a8050e414d69455721ea7e6bc766cbb6d63dbd10464187845a992db47` |
| Raw witness source | `50802172d4998f1dc797bc245676af58ace25153d911089cb32e21dbbd6fedb9` |
| Raw witness binary (9,238 B) | `50ce715f296b1c19a27b52e836b68163dc5e121d1a0d8c61858bc00356f8ffba` |
| Batch witness binary (10,348 B) | `6e74c42529381b08cfee0622a739fafa759d33dc8649af7385600ed20bf52306` |
| Mirror witness binary (10,740 B) | `b084af77a982667c3601f17ca52a32f71ccd0d37eb151c2db11cae8476a78eba` |
| Batch wire/observation digests | `bea7af3f06e59cd11d81d7ec013c8cb169166d0a366425f3a80c0563e443b24c` / `be7fb87f9420a220df3229c6e2eacef39b03df0eb184bad30ff46c650ca4e1b1` |

An independent verifier also checked 35,340 exact status/offset cases and 8,892 byte-mirror observations. No private seed, ELF, test adapter or benchmark dataset is included.

Next steps: native cross-target runtime and public typed-slice/error ABI, direct JSON string/writer and value/token APIs, independent Rust/Python-backed application corpus, and actual release qualification. This does not establish JSON library or ecosystem parity.
