# Numeric inventory: bounded append-only radix index

This candidate replaces the private sorted-table path with a compressed
binary radix trie over i32 keys. It uses the same native Laju stdin CLI,
signed integer parser, numeric row semantics and checked decimal
formatter as the earlier [inventory sample](numeric-inventory-example.md). The middle owner-scoped sorted-table experiment retained the same contract.
The input reader and output logic in [main.laju](../examples/numeric-inventory-trie/main.laju) are the exact original source. The reusable ordered-table source is untouched; it is no longer
a build input because this application doesn't call it. This proof is
not a general public trie or standard library API.

A deferred sort/group would need a proven earliest-error merge across
record order, distinct-cap updates and per-key cumulative overflow.
Here records still parse, check and apply strictly in input order.
Inserting a missing ID may return cap status 66; replacing an existing
one at full capacity is allowed and checked for i32 overflow. Input byte
capacity and read status precede parsing as before. Malformed row
syntax/status dominates only in the same circumstances as before.
No intermediate result is published. Sorting is achieved by traversing
the completed index after the fold, not by reordering updates.

## Deterministic layout and invariants

The usual bitwise sign-flip transform on 32-bit keys orders signed i32
by unsigned prefix. Rather than relying on bitwise lowering or i64, the
stage computes the sign bit first and then the low 31 bits using safe
i32 arithmetic, a pinned positive power-of-two table and division.
For same-sign distinct keys, binary search finds the first unequal
prefix using five or fewer prefix tests. A branch carries the depth of
that critical bit; on any downward path bit depth strictly increases.
This is the standard compressed-binary-trie idea; see [Bernstein's
crit-bit tree description](https://cr.yp.to/critbit.html).

| Byte range | Purpose |
| --- | --- |
| [0,8) | Root ref and active leaf count |
| [32,52), [52,60) | Existing formatting and number slots |
| [64,8256) | 1,024 append-only 8-byte leaves (i32 key/value) |
| [8256,32832) | Existing fixed 24,576-byte complete output stage |
| [32832,45108) | 1,023 append-only 12-byte branches (depth/0-child/1-child) |
| [45120,45248), [45248,45376) | Powers of two and 32 pending DFS branch refs |
| [65536,131072) | Existing complete input region, not written by fold/stage |

Refs are one-based signed integers: 0 empty, positive index branch,
negative index leaf. No pointers refer to host memory. With n live
leaves there are exactly n−1 live branches unless n=0. For the first
insertion, only a leaf is made and root changes from 0 to −1. Existing
keys retain the original leaf slot; checking and writing a total never
changes trie structure. A new leaf compares with the leaf reached from
root along the key's bits. Its first differing prefix defines a branch
above the old subtree at the only eligible edge. Child 0 precedes
child 1 in signed order, and the subtree remains wholly on the opposite
side from the new leaf. The replacement edge, at most one existing
parent's child field, is the only structural edit to live slots.
Insertion initializes the leaf and branch first and commits count last.
A cap or checked arithmetic rejection touches no index bytes.

The bounded iterative traversal checks refs before dereferencing in the
staging path, requires exactly n leaves and n−1 branches, checks stack
grows no deeper than 32, and rejects any non-increasing leaf key.
Nonempty prefixes and depth increase are invariant of the insertion
and are independently verified from the native memory snapshots, not
taken as public-table corruption guarantees. There is no allocator,
recursion, deletion, concurrency contract, external mutation, or
validation of an arbitrary caller-supplied trie representation.

## Operation counts, not measured performance

For B input bytes, R records, K distinct IDs and W=32, the owner path
does ordered lookups plus O(K²) worst-case sorted tail movement. The new
path looks up in at most W branch steps per record; on a missing ID,
it adds a first-difference O(log W) search and at most W steps to the
attachment point. Output traversal takes O(K). Total source work is
O(B+R·W+K·(W+log W)). Exact quantities below come from an independently
implemented Python model of the reviewed source algorithms using the
same frozen inputs. A "new branch" is one fixed 12-byte node, not one
machine store. Starting and sending the app costs work not counted here.

| Frozen synthetic workload | Prior sorted pair shifts → new | New lookup branch steps | New insertion depth checks | New prefix tests | New leaves / branches |
| --- | ---: | ---: | ---: | ---: | ---: |
| Mixed 4,096 rows | 66,473 → 0 | 37,720 | 3,713 | 2,300 | 512 / 511 |
| Descending 4,096 rows | 523,776 → 0 | 37,106 | 4,640 | 4,603 | 1,024 / 1,023 |

The maximum lookup depth actually used on these cases is 10 and 11;
the special ladder of signed/power-of-two keys reaches all 32 native
levels. The index trades array moves for different memory access and
arithmetic. Counts do not estimate elapsed time, CPU, RSS or relative
speed. On the same pinned native compiler, exact ELF file size is
19,150 bytes, versus 19,042 for the preceding owned sorted table
(+108 bytes). This change includes the new private index and omission
of the unused public ordered-table module, not an identical link input.
Both still use the same fixed 128 KiB workspace and native nonexec
buffered I/O state. No package/installed footprint claim.

## Verification

The candidate passes all 2,818 inherited native probes and clean exact
Linux ELF rebuilds. There are 1,710 more exact owner/pruned-trie/
independent-Python comparisons including both frozen realistic/descending
fixtures, signed-endpoint path depth, late competing faults, row/byte
cap precedence, shuffled rows and checked sums. A separate native
wrapper checks 1,609 sequential snapshots of all live and unused index
state, with 74 rejected updates (2 caps, 72 overflows) unchanged byte
for byte. It verifies one leaf per signed key, insertion-order leaf slots unchanged,
valid/increasing branch depth, the exact crit-bit splits, parent/link
invariants, and reachable counts against an independent oracle. The
wrapper checks 295,622 verbatim input bytes over 12 success/failure
cases without trusting the regular CLI's output digest for identity.
All tests use synthetic data. Reports replay byte-identically on this
host. Rebuilds occurred on one Linux x86-64 host, not on Windows. Independent review reproduced the exact build, preserved all 1,650 earlier independent application outcomes, and checked 1,439 additional index snapshots. No new Rust comparisons or timing, Windows qualification or production deployment.

## Source composition

The exact concatenation is the [vector byte helpers](../bootstrap/experiments/vector-i32.laju), [UTF‑8 validator](../bootstrap/experiments/utf8-first-error.laju), [UTF‑8 text buffer](../bootstrap/experiments/utf8-text-buffer.laju), [canonical i32 formatter](../bootstrap/experiments/json-i32-writer.laju), [index](../examples/numeric-inventory-trie/inventory-index.laju), [fold](../examples/numeric-inventory-trie/inventory-fold.laju), [output stage](../examples/numeric-inventory-trie/inventory-stage.laju), and [entry](../examples/numeric-inventory-trie/main.laju), in that order. Its SHA-256 is `b33318606433d84a260fbfc45de5c06fad223ffb56776c05d82959e676a70e10`. The experimental Linux ELF SHA-256 is `4c329aea1fbb6f4857e23d985e86c4341173c84beeb55cb9ed5eb6a10c8dbcfc`; only source is included here, not the compiler or local test harness.
