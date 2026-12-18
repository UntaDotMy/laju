# Bounded UTF-8 append/copy without a heap — experimental Linux evidence

[Laju source](../bootstrap/experiments/utf8-text-buffer.laju) using the existing exact workspace compiler and previously tested [RFC 3629 UTF-8 check](https://www.rfc-editor.org/rfc/rfc3629.html#section-4). This builds on read-only UTF-8 validation and gives a small practical primitive for a later JSON/CSV writer to append literal punctuation or already escaped valid text into its own buffer. It does **not** provide JSON/CSV escaping, normalization, Unicode character counts, variable allocation, line endings, C strings, mmap, generic memory operations, a compiled package/importable standard library, or a public release. Both actual implementations (append and UTF-8 checking) are Laju; Python is only a test oracle.

## ABI

`utf8_append(desc:i32) i32`. The caller provides 20 bytes of immutable metadata in the fixed 131,072-byte experimental workspace. Five little-endian signed i32 fields follow in order: destination base, its already used length, its reserved capacity, source base, and source length. Spans and metadata must be stable and destination writable/exclusively lent for the call. Core returns the new used count on success and does **not** update the metadata; the caller updates its own used length separately after success. Used 0 makes this a copy into the start of a caller-provided destination. No raw pointers, C string scanning, hidden global counters, I/O or heap.

Preflight order and exact negative codes:

- **-1:** the descriptor's 20-byte interval is not wholly inside the workspace; reject before reading it.
- **-2:** invalid destination or source span, negative used, or used larger than capacity. A zero-length span can start at the end of the workspace. Check base and nonnegative length, then compare length to workspace capacity minus base, rather than unchecked endpoint addition.
- **-3:** any nonempty intersection among source, the entire reserved destination (even unused tail), and the descriptor. Empty spans represent no bytes. Adjacent half-open spans are allowed.
- **-4:** source exceeds capacity minus used; subtraction and the eventual used+len occur only after bounds check.
- **-5:** existing used prefix isn't a complete well-formed UTF-8 string (even if appending bytes might otherwise repair it).
- **≤ -6:** source invalid UTF-8. `-result-6` is the relative byte offset of its first malformed sequence. Validation is strict and byte-preserving; valid NUL, BOM, controls, combining marks and noncharacters are allowed and not reinterpreted.

The only core write calls occur after all checks. They copy exactly source length bytes into the suffix at dst+used, never changing source, used prefix, unused destination tail, or metadata. No writes at all on negative results, including overlap or invalid byte late in source. Examples: `kopi` (4 bytes) + `☕` (3) returns 7 with exact fit; capacity 6 fails -4 unchanged. A source slice `41 FF 42` fails -7; an invalid destination prefix fails -5 even when length zero is appended. This is no-partial-write for ordinary calls under these stable checked-workspace assumptions, not atomic against concurrent observers, memory faults, process death, or transfer to an OS sink.

Worst-case O(used+source length) time and O(1) extra space. A later typed String abstraction might retain and enforce the output-valid invariant rather than rechecking on every append; chained validation can be quadratic across many single-byte appends and no performance conclusion is claimed. Against this experimental two-argument/scalar ABI the descriptor exposes a concrete borrow contract without claiming native typed Span/Result support.

## Reproducible evidence

Verification used the pinned native predecessor and [strict UTF-8 source](library-utf8-first-error-proof.md). Three deterministic native Linux x86-64 builds produce the same 7,117-byte ELF with RX and separate bounded non-executable writable workspace. The verifier constructs all descriptor bytes independently, checks disjointness via Python interval sets, decodes both UTF-8 spans with Python strict decoding, updates an independent full bytearray only upon success, and compares exact native emitted statuses and requested byte windows. It checks 47 complete 128 KiB snapshots as well as small suffix/neighbor/source/descriptor windows. Output transport itself was also observed to return 74 on /dev/full; this is the verification wrapper, not any OS behavior of the core.

**3,304 native cases**: 1,666 successes and 1,638 rejections, with 8 invalid descriptors, 8 invalid ranges/used, 5 overlaps, 583 insufficient capacity, 308 invalid output prefixes, and 726 malformed-source offsets. Includes empty, single-byte and multibyte data, note-style CSV/JSON append chains, all 256 octets at four UTF-8 positions, exact fills, late errors close to workspace bounds, near-max returned counts, signed integer extremes, source/destination and metadata boundary canaries, and 2,200 seeded alternates. The second native replay produced byte-identical evidence. Independent verification compared 12,885 further outcomes and 126 full-workspace snapshots. This source-only branch provides neither tests on Windows nor performance evidence.

| Item | SHA-256 |
|---|---|
| Workspace compiler source | `cc84b17bf2e6a19a6389df1ebdd44200f23fa358177c3a5f77bf4b370b8be0f7` |
| Workspace compiler binary | `808c84ee1862a8e292ea7d5cc709049aa88e150192f2ec57a75cc62e7727f7fe` |
| Exact UTF-8 core source | `f352b3d46313f703561f3d486aee76b76adf21b51dc2083435cae0c3daaef4c2` |
| Text buffer module | `434a32d688390c14126e7c50ddd6991e0a8e4d135fef710aa706ff2280f85418` |
| Combined real Laju test app source | `d891bcfb2268d49805c794dc764f40b22357a3776ac81dfa8e0223b5b5adc26d` |
| Test app native ELF | `8a6cde3392afd47ab9677e84f00253c41628ac71b19ed51a28d14aef65d9767a` |
| Exact input frame bytes | `b417f3821daa34e977d676fb187feff8ed3ed1028aeb94e03ffa04b3530dd1d9` |
| Exact native observation bytes | `3130d906bb7b0351435996a781d12970438d337713d2b235584e00a6567bbe5c` |
