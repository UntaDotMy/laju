# Bounded JSON scalar array state machine — experimental Linux proof

[The Laju array writer](../bootstrap/experiments/json-array-writer.laju) implements one top-level JSON array of typed signed-i32 values and raw UTF-8 strings, with explicit begin, append and end operations. Automated separator handling and exact sizing reuse the previously pinned [string](library-json-string-writer-proof.md) and [signed integer](library-json-i32-proof.md) writers. A value such as raw string `true` is emitted as a JSON string, not accepted as arbitrary JSON token text. This proof does not add object writing, nesting, floats, boolean/null, i64, generic DOM, allocation, file or network I/O, importable public API, Windows execution or a release. [RFC 8259 §5–§7](https://www.rfc-editor.org/rfc/rfc8259.html#section-5) is the format reference.

## Stateful borrow

The mutable operation descriptor is a stable, exclusively lent 28-byte workspace record of signed little-endian i32 values. Offsets 0/4/8/12/16 hold destination base, used bytes, capacity, string source base, string source length. Offsets 20/24 hold phase and element count. All reserve/pointers are checked as scalar workspace offsets without unchecked endpoint formation. The first five fields retain the tested buffer/token writer layout. Set initial phase/used/count to zero; destination offset/capacity do not move between operations. Caller may set the two source fields for an add-string call. String input is borrowed, not transformed in place, and the entire reserved destination, metadata, and nonempty source must be disjoint.

- `json_array_begin(desc)`: valid fresh phase only; writes `[`, sets open phase 1, returns used 1. Capacity must fit even an empty `[]`.
- `json_array_add_i32(desc,value)`: accepts a signed i32; `json_array_add_string(desc)` reads the described raw strict UTF-8 sequence. Both require an open valid prefix; append the correct scalar token, insert a comma only after a previous element, increase count and used, and return new used. Both reserve one byte for closing before writing a separator or updating state.
- `json_array_end(desc)`: verifies open state and appends `]`, sets phase 2 closed, and returns total length. An empty begin/end gives `[]`. No second end or append to closed state. A failed append leaves the array open, with previous valid prefix and enough room to close. The incomplete prefix is not a publishable JSON document until end succeeds.

Failure precedence: **-1** descriptor out of bounds; **-2** destination span out of domain; **-3** descriptor/full destination intersection; **-5** phase/used/count/content inconsistency (except fresh capacity); on string append, **-2** invalid source interval, **-3** source intersects metadata/destination, or **<=-6** encoding negative of (first malformed source byte offset + 6). Finally **-4** insufficient exact capacity, including automatic comma and reserved closer. Negative results make **no** state, source, destination, or unrelated byte writes. Writes after preflight touch only their exact destination suffix and changed metadata fields. This is per-operation checked-memory behavior, not rollback of earlier successful operations, concurrency safety, process crash tolerance, or atomic publication through an OS stream.

## Validation and cost

An existing open prefix is reparsed rather than trusted: literal `[`, strict Unicode JSON string tokens or minimal in-range i32 decimal (`-0`/leading zeros are not accepted), comma structure without trailing comma, and exact observed element count. A complete array or generic preencoded/nested JSON token does not qualify as open state. A caller who overwrites public workspace bytes with a different *grammatically valid* prefix and consistent count could make it pass; this tool proves grammar and bounds, not provenance/tamper detection. It does not assume a seal, parser trust, immutability of outside state, or concurrent exclusivity guaranteed by the compiler. During each call the buffer/descriptor must still be stable against concurrent changes.

No heap or recursion in the array state machine; prior string token scan is itself bounded, and integer bound check protects the negative accumulator before every multiplication. Space O(1), time O(used + new token bytes) per append; repeated tiny appends can be quadratic because used prefix is rechecked. Only a future genuinely sealed/private or compiler-enforced exclusive buffer can safely remove the scan. No optimization or timing claim. An object follow-on needs a separate phase/key policy, atomic capacity checks for comma + escaped key + colon + value (and closer), and an explicit duplicate-key policy; this array does not imply those exist.

## Native proof and replay

Verification used the exact experimental predecessor and reviewed Laju source helpers. Combined input contains 64 functions including the native witness entry. The verifier rebuilds the native x86-64 ELF byte-identically three times, checks ELF identity and RX/non-executable zero-file RW boundaries, and compares real native results and memory against an independent Python JSONDecoder/parser plus JSON writer and state-byte reference. It decodes all completed native arrays again, not only host predictions. Replay was repeated with byte-identical evidence.

**3,060 native operations:** 1,637 successful, 1,423 failed (25 invalid descriptor, 9 bad span, 5 overlap, 575 capacity, 99 invalid state, 710 malformed new string); **162** actual completed arrays independently decoded; **77** full 128 KiB memory canary observations; 125 generated sessions, exact/tiny/large capacity cases, INT_MIN/MAX, all-octet UTF-8 positions, wrong phase/used/count, handcrafted corrupted prefixes, source overlap, and exact preservation on failure. The verified actual example is:

```json
[-2147483648,"kopi ☕\n\"",0,"",2147483647]
```

| Artifact | SHA-256 |
|---|---|
| Existing workspace compiler executable | `808c84ee1862a8e292ea7d5cc709049aa88e150192f2ec57a75cc62e7727f7fe` |
| New array state module | `cb17d98069d9b63e7532821257c915fbff98f395719d09fa4a191d0552de50a0` |
| Combined native Laju witness source | `d45290636d60c11018db9f273291667bdf78a07a1b5bb5676c014a311d09af2f` |
| Witness ELF 24,534 B | `8f8a367811f8533281bf85c0118fbce2fbe1209449b0a629e714a543c5bbf5f9` |
| Exact array example | `0f902e9caecf7c042ee0f2e36c0ac06a04bf8db4c98212007b83a7488b5767c4` |
| Exact framed input | `2f7fa2026e6cda506e21a4bb789c5c741743881b093dc472b502ae2e1dac548c` |
| Observed native output | `9a050d208bf0561732c6876dba8fc13a2b3f6007ebf234ecb2c780e3f2523ca3` |

Independent review added 4,034 byte/status checks, including 361 whole-workspace snapshots and 236 completed arrays. This source-only proof includes neither the native witness nor the local harness. A supported typed API, package/import evidence and native target qualification remain follow-on work.
