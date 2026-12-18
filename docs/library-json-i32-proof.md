# Minimal signed-i32 JSON number in a bounded buffer — experimental Linux

The existing inventory integer output helper emits to stdout; the existing decimal parser consumes text. This is a distinct read/modify/write primitive that appends exactly one minimal base-10 signed-i32 token into a caller-owned UTF-8 destination, with preflight/no write on rejection. [The Laju number writer](../bootstrap/experiments/json-i32-writer.laju) uses the exact experimental workspace compiler. Per [RFC 8259 §6](https://www.rfc-editor.org/rfc/rfc8259.html#section-6), integers emitted here have no leading plus or zeros, no whitespace, no fraction/exponent or quotes; 0 is exactly one byte. Not full document serialization or typed standard-library import; no parsing; no i64, floats, booleans, null, Windows execution, speed or production claim.

## Contract

`json_append_i32(desc:i32,value:i32) i32` reuses the text-buffer's immutable 20-byte workspace descriptor (little-endian i32). It reads destination base, used byte count, and reserved capacity at offsets 0/4/8. The last eight bytes (source fields for the string/text helpers) are untouched and not consulted. Caller may reuse the same descriptor rhythm to write punctuation, strings and signed integers. All 20 bytes must fit and be disjoint from the full reserved destination, not just the written suffix. A stable descriptor and exclusively lent writable destination are required through the call. Workspace capacity remains 131,072; the result is the new used byte count and caller applies it explicitly. Remaining capacity is measured as cap-used only after signed range checks.

Failure order: `-1` invalid descriptor; `-2` invalid destination or used count; `-3` metadata/destination overlap; `-4` insufficient exact decimal capacity; `-5` existing prefix not strict UTF-8. Failure leaves all memory unchanged. Success doesn't alter already-used prefix, anything beyond the appended bytes, or metadata (not even ignored source fields). Existing prefix may be an incomplete JSON syntax fragment; this function validates its UTF-8, not structure. No hidden allocations, writes to file/stdout, OS calls, or recursion in the core. End-to-end witness's buffered stdout is outside the library.

## Signed arithmetic

Use a non-positive magnitude (negate positive inputs, keep zero and negatives), never negate i32::MIN. Determine digits by truncating divisions, and form the initial positive power of ten only while it is <= negative of the quotient by ten. `x/10` never reaches i32::MIN even when x starts there, so negating the quotient is safe and the chosen divisor never exceeds 10^9. With remaining magnitude x<=0, the recurrent truncated quotient is 0..-9; writing `48-digit` is safe, and `digit*place` is between x and zero. Subtract removes only the leading place, without overflow. All capacity checks happen before the first sign or digit write (exact width 1..11). Time O(used) UTF-8 preflight plus bounded O(11) decimal work and O(1) additional memory; repeated append currently revalidates prefix. Atomicity does not cover concurrent observers, process interruption or later sink writes.

## Reproduce / evidence

Verification built both Laju consumers three times, confirmed identical native Linux x86-64 outputs and separate RX/non-executable zero-fill RW, and compared memory and status results against an independent Python decimal and byte-array reference. Each successful native token is decoded with Python JSON and compared byte-for-byte to `str(value)`. A second execution produced byte-identical evidence JSON. Whole-workspace canaries check exact changed/unchanged bytes, including near-capacity output and metadata with intentionally extreme ignored source fields.

**83,566** native integer calls: 76,235 successful tokens; 7,331 failures, all unchanged in observed memory (7 descriptor, 7 span/used, 2 overlap, 5,753 capacity, 1,562 UTF-8 prefix). Includes every signed i16 value as subset, 14,000 seeded int32 cases, INT_MIN/INT_MAX and neighborhoods of every representable decimal power, exact capacity and one less, prefix controls/non-ASCII/invalid UTF-8, signed-address extremes, and 24 full workspace snapshots.

The [native Laju object example](../examples/json-object-writer.laju) produced 65 exact UTF-8 bytes for this combined object with no newline; verified equal to Python encoding/decoding (and actual failed stdout returns 74 in the app wrapper). Punctuation came from bounded text append, keys and note from the prior JSON string writer, and all three numbers from this writer:

```json
{"min":-2147483648,"max":2147483647,"zero":0,"note":"kopi ☕\n"}
```

| Item | SHA-256 |
|---|---|
| Existing workspace compiler | `808c84ee1862a8e292ea7d5cc709049aa88e150192f2ec57a75cc62e7727f7fe` |
| Reused UTF-8 source | `f352b3d46313f703561f3d486aee76b76adf21b51dc2083435cae0c3daaef4c2` |
| Reused text-buffer source | `434a32d688390c14126e7c50ddd6991e0a8e4d135fef710aa706ff2280f85418` |
| Reused JSON string writer source | `99495e489014b5ff006315b0586d4a51874b23c3bff7f31e175ee306ff9d014e` |
| New number module source | `52079df75e9c9180fa723f5b5d016a6da24ccdbf24e51b145defd051dc7ceb7f` |
| Batch witness ELF, 9,008 B | `7dc17a67754fa301aac30cc45eb5f3c72f79566330542f759a0209302d0a95be` |
| Object witness ELF, 12,041 B | `45b4d1ea1496e685cfb4d84b4d3117eff6920c95a3d977404225d30b15a00887` |
| Exact sample JSON | `be0e01432e236d05e2763944b6951d826ccb5db05174b20d2feb19a5f4060cc5` |
| Exact batch input frames | `7973a3f007e43f21f92d2958f1af73a87c8b225fcd7a13223eb24fc3decc4f6b` |
| Exact native batch observed bytes | `8c29a1c57d8b82fd7c299b79a4bec28b86173fe96b40320b0df278f59eac8fda` |

Independent review added 4,711 exact cases and 399 full-workspace snapshots and reproduced the object output. Next: literal helpers, stateful container writing, a public typed interface and real target qualification. This source-only proof is not a release, Windows test or benchmark.
