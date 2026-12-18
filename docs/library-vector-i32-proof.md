# Fixed-capacity caller-owned i32 vector — experimental Linux proof

The Laju library roadmap distinguishes allocation-free core slice utilities from allocator-backed growable collections. [This Laju prototype](../bootstrap/experiments/vector-i32.laju) supplies a small practical **fixed-capacity i32** vector on the already checked experimental byte workspace. It isn't public typed Vec, growing allocation/allocator failure behavior, an array-of-any-type API, move/borrow checking, package/import, Windows qualification or Rust ecosystem parity. Rust's documented [Vec](https://doc.rust-lang.org/std/vec/struct.Vec.html) describes a different growable abstraction. No filesystem, external I/O, linker/network operations or heap use in the collection core.

## Borrow and ABI

Caller provides a **20-byte workspace descriptor**, a disjoint **4-byte result slot**, and **4×capacity byte** backing interval. Five signed little-endian i32 descriptor fields: backing offset, capacity in slots, logical length in slots, result offset, initialization marker. The workspace is 131,072 bytes in the exact private source-built compiler. Aligned native pointer loads aren't used: descriptor and result may be at arbitrary byte offsets with sufficient bounds. All components must remain stable/exclusively lent during each call. The compiler provides only checked scalar workspace read/write, not enforcement of an exclusive borrow. Marker is just a checked structural state, not authentication of provenance, uncaught tampering, deduplication or a concurrency guarantee.

- `vec_i32_init(desc)`: requires length 0 and marker 0 in valid layout. Marks live with `i32V` byte tag, returns 0. Does not zero or access backing values and does not touch the result slot. Rejects repeat init of live metadata. To explicitly recycle, caller provisions fresh metadata.
- `vec_i32_len(desc)`, `vec_i32_capacity(desc)`: read-only, return nonnegative counts or a negative status.
- `vec_i32_push(desc,value)`: writes one i32 to the next free slot and updates length by one after checks. Does not overwrite the result slot. Full rejects without evicting.
- `vec_i32_get(desc,index)`: verifies 0<=index<len, writes only the result slot and returns 0. `vec_i32_pop(desc)`: successful nonempty pop copies the last logical i32 to result and then reduces length by one, returns 0. Popped bytes are **not erased or scrubbed**; they are outside logical length afterward. Zero capacity is supported and is always full/empty; zero-length backing holds no bytes and may start at capacity-end. Neither count accessor interprets an arbitrary byte range as a value.

Statuses: `-1` invalid 20-byte descriptor range; `-2` backing/count/result bounds; `-3` nonempty overlap among complete reserved backing, metadata and result (not just logical prefix); `-4` invalid get index; `-5` full push; `-6` empty pop; `-7` wrong fresh/live state. All public operations first check layout, then init/live state, then operation-specific condition. On any error no change to descriptor, result, occupied bytes or unused backing. Every i32, including MIN and negatives that numerically coincide with status values, can be stored because results and status are separate. Bytes are read/written explicitly little-endian. The write decomposes negative values without negating them using a signed quotient and correction for negative remainder; the read sign-extends the high byte and uses bounded multiplications. Capacity is checked against workspace/4 before forming byte length; each span checks start and available length before forming end. Maximum packing on the current workspace with the required separate 24 metadata/result bytes is 32,762 slots.

Core costs O(1) time and O(1) extra scratch per operation, with explicit user-owned fixed reservation, plus descriptor/result. Mutation is per-call, not atomic against concurrent readers, process signal, or memory fault. Forsaking heap/growth is a deliberate boundary: production Vec requires a typed slice/borrow, allocator policy, growth and failure behavior, element operations and platform qualification.

## Native example

The [native Laju example](../examples/vector-i32-fixed.laju) provisions backing offset 80/capacity 3, metadata offset 32 and unaligned result offset 57. It initializes; checks empty pop; pushes INT_MIN, 0 and INT_MAX; checks full push; reads INT_MIN at index 0; then pops INT_MAX and 0 and verifies the remaining length is 1. Its diagnostic stdout is fifteen **little-endian i32** values; the test decoder checks exact bytes, including MIN and the two negative status results. Stdout is in the witness only.

## Evidence and replay

Verification used the pinned predecessor. The Python model reads each synthetic backing span into a list, models list get/append/pop, and compares native statuses and exact descriptor, result and backing bytes. Two different Laju consumer images, each built byte-identically three times, are verified ELF Linux x86-64 with separate RX/zero-file non-executable RW loading. Two full replays produce byte-identical evidence.

**138,034** native checks: 136,095 successes, 1,939 rejected (43 descriptor, 8 bounds, 6 overlap, 1,151 index, 298 full, 280 empty, 153 phase). Includes **all 65,536 signed i16 values** bit-exactly pushed/popped as i32 values, 549 signed full-width carry/edge operations, 6,239 seeded operations, i32 MIN/MAX, exact maximum layout (32,762 slots), bounds and empty/full/alias rules, and **72** full 128 KiB workspace canaries. Dedicated native demo validates behavior separately and reports actual stdout write failure 74 on /dev/full; the collection does not interact with stdout itself.

| Item | SHA-256 |
|---|---|
| Existing workspace compiler binary | `808c84ee1862a8e292ea7d5cc709049aa88e150192f2ec57a75cc62e7727f7fe` |
| Existing workspace compiler source | `cc84b17bf2e6a19a6389df1ebdd44200f23fa358177c3a5f77bf4b370b8be0f7` |
| New vector module source | `e30fdac08ac9a067a02100a7b13fd58386d5f7023ce0142cab1353033e2d1c4a` |
| Batch ELF 7,719 B | `ec53219ea6853c7c675d14f17efa29039366b1c960f4d4ec5623a96e840f8c0a` |
| Demo ELF 5,682 B | `0c2350f1c0bd816f837a781bbaf6382040fb01fac7913c9a57b3a33f849d3cf4` |
| Exact demo bytes | `81e0286c53cddff67a814d5079427baa00396a4e1ed59256b6706be2acbfc66b` |
| Framed input | `f47f78236d415092b5bcee3c17ab0852bc9faf8e089fa370c190be69d5d603b1` |
| Observed native bytes | `35665c4e1c3b313e89f25a1aa1f28b066ad5cbe51c96df9ea8ad00440cb89193` |

Independent review added 13,504 exact calls, 360 full-workspace snapshots and full-width values, and reproduced both native ELF builds. Future gates: a supported typed ABI and stable public source import, allocation/growth policy, and native target and application qualification. This is a source-only proof, not a benchmark or release.
