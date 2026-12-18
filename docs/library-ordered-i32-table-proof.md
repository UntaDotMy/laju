# Deterministic bounded ordered i32→i32 dictionary — experimental Linux

Reusable integer-key table for compiler symbols, graph IDs or similar callers that need a stable sorted flat storage order and explicit update-versus-insert. Prior Laju compiler lookup prototypes target language-specific lexemes/lowering, and the fixed i32 vector isn't a keyed dictionary. This proof is a different foundation, not a faster replacement: old compiler graph and lookup paths are unchanged. It does not add public collection types, graph logic, iteration API, removal, hash/flooding resistance, automatic growth, allocator, OS calls, Windows support or compatibility with Rust HashMap. The [Laju library plan](library.md) distinguishes fixed allocation-free work from growable/allocator-backed collections; comparison of sorted search conventions is available in [Rust slice binary search docs](https://doc.rust-lang.org/std/primitive.slice.html#method.binary_search), but no Rust performance or behavior parity is measured here.

## ABI and observable semantics

The one-to-one table maps any **signed i32** key to an independent **signed i32** value. Minimum, maximum, zero and similar bit patterns all behave as real values; there are no sentinel keys/payloads or hashes. Numeric signed increasing order is used, not bytewise or unsigned order. No collision policy is needed: different full i32 values (even matching low words) are distinct and an identical key means replacement.

Caller lends a 24-byte descriptor holding six little-endian signed i32: backing byte offset, capacity in pairs, occupied pair count, result-slot byte offset, initialization marker, incoming value. Each pair occupies 8 bytes, key then value, with no alignment requirements in the experimental byte workspace. Metadata, complete backing reservation and 4-byte result slot must be mutually disjoint. A zero-capacity span contains no bytes but still needs a valid offset and distinct result slot. The checked 128 KiB workspace permits at most 16,380 reserved pairs with the required metadata and result slot. The caller supplies/updates the incoming value field before upsert and must keep the descriptor and regions stable during each call.

- `i32_table_init(desc)`: requires marker=0 and count=0, valid layout; changes only marker to the i32M format value; returns 0. It does not zero, seed or expose unused pair bytes.
- `i32_table_get(desc,key)`: on exact match, returns 0 and writes only the exact signed value into the separate result slot. Result from a failed get is not present; the old slot bytes remain unchanged. No count or backing mutations.
- `i32_table_upsert(desc,key)`: reads the incoming value from metadata; returns **1** for insertion or **2** for replacement, including replacement with the same value. Existing replacement updates only its value and works when full. New insertion shifts occupied suffix high-to-low, writes the pair, increases count, and leaves result slot and unused cells alone. Negative result makes no writes.

Error codes in validation/comparison priority: **-1** descriptor range, **-2** invalid backing/result/capacity or count, **-3** overlap, **-6** invalid marker/fresh state, **-7** corrupt ordering (duplicate or decreasing), **-4** missing key on get or **-5** full insertion on upsert. Count is checked after the live marker and before used pair scan; layout is checked before any of them. Covering index arithmetic: capacity must be nonnegative and <= workspace_capacity/8 before multiplying by 8, validate against capacity minus base, then bounded indices contribute offsets safely. The movement loop only runs after definite available capacity and writes within the checked full reservation. Status is separate from i32 key/value bits.

## Cost and unsealed metadata

Validate layout and scan every occupied key for strictly increasing order before each live operation. All lookup/insert search then uses a conventional half-open lower bound taking O(log n) comparisons after validation. End-to-end get and replacement are **O(n)** due to validation; insertion is O(n) including physical pair movement. O(1) auxiliary space, no allocation. We do not assume that the marker seals, authenticates, protects ordered content, or that this workspace has language-enforced ownership/concurrency guarantees. An externally replaced valid ordered table still passes as data; no claim about prior provenance. A future supported exclusive owned type might carry the invariant to skip scans; until then there is no such shortcut, and no runtime improvement claim over existing linear compiler tables. Deterministic sorted storage and checked capacity/output semantics are the utility of this proof. Read/writes after preflight only guarantee transactional rejection under stable exclusive call assumptions, not atomic reads by another thread or recovery from process failure.

## Native test and compiler-style example

The native Laju demo assigns stable integer IDs in deliberately unsorted order, looks up a value equal to INT_MIN, updates ID 257 while full, rejects new 513 while full, and verifies backing sorted as `(INT_MIN,7),(1,INT_MIN),(257,14)`. IDs 1, 257 and 513 share low-byte bits but do not alias. The [native demo](../examples/ordered-i32-table.laju) uses the [ordered table source](../bootstrap/experiments/ordered-i32-table.laju) and exact [vector byte helpers](library-vector-i32-proof.md). Its diagnostic stdout is decoded by the verification witness.

Verification rebuilt both Laju consumers three times with the pinned workspace compiler, confirmed identical Linux x86-64 executables with separate RX and non-executable RW mappings, and checked exact outputs and memory against a Python dictionary and signed-order reference. Full evidence replays twice with identical bytes. **12,639** operations (9,910 nonnegative successes, 2,729 failures with unchanged memory); 3,227 insertions, 3,225 replacements; 103 full-workspace snapshots; every permutation of five signed low-alias keys; 2,048 independently checked same-low-word operations; 56 duplicate/decreasing corruption failures; 8,068 seeded operations; maximum packing tested with an almost-complete backward shift then successful full replacement. No performance timing. The demo sink's ordinary output error 74 is in the test wrapper, not the library.

| Item | SHA-256 |
|---|---|
| Existing workspace compiler source | `cc84b17bf2e6a19a6389df1ebdd44200f23fa358177c3a5f77bf4b370b8be0f7` |
| Existing workspace compiler executable | `808c84ee1862a8e292ea7d5cc709049aa88e150192f2ec57a75cc62e7727f7fe` |
| Reused exact bit-preserving vector helpers/source | `e30fdac08ac9a067a02100a7b13fd58386d5f7023ce0142cab1353033e2d1c4a` |
| New ordered table source | `33cff1f8e90bd82de8b4a63a700706863ebdf8fd7cdfda94fe91099870ce0f0e` |
| Batch ELF 11,796 B | `e1b4d1e2603580e9262eab1afa181be0be000c35871e4b6e25a9c946e99641df` |
| Demo ELF 9,957 B | `ab0dc7c415a009dbb0390c74173500dc73f11d7539a48cc85130d81468cd0bcb` |
| Exact native demo output | `506eb1409f5a13630626ecb11a929508d134d971ddb75eca6e813a5daa0df276` |
| Exact framed input | `faffe31577043741de6158d603c4725aa2bd8c40e4d11a82b38ddd9fb5349e95` |
| Exact native observed bytes | `779ec531d165e7f9223d04d21f67bdbcdc4c10bc97198caffdedbd2db61ab03e` |

Independent review added 5,207 exact status and byte checks, including 151 full-workspace snapshots. Next gates: a typed ownership-aware interface, a deterministic iterator, real project integration and native target qualification. This branch contains source only, not a benchmark or product release.
