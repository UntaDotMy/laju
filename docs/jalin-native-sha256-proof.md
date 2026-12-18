# Source-built SHA-256 streaming proof, 256 KiB

The [standalone Linux x86-64 experiment](../bootstrap/experiments/jalin-sha256-stream.laju)
is written in Laju and compiled by the unchanged source-built
workspace compiler. It follows the [native manifest proof](jalin-native-manifest-proof.md)
as a separate building block. It is not Jalin's compiler verifier,
does not open or run a project, and does not claim a performance gain.

The program reads stdin; it writes 32 raw digest bytes only on success.
It has no path argument, network behavior, file output, or host digest
engine. The entire compression arithmetic and constants are retained
from the bounded Laju SHA proof. Only its input staging, schedule
input and finalization protocol change. Tests assert phase/size gates
alongside ordinary hashing, not merely a known final digest.

## Chunk, state and failure contract

- Incoming bytes occupy one 64-byte window; another 64-byte window
  holds the pending SHA block. The existing native runtime may use
  its independent 4 KiB read buffer; this deliberately does **not**
  imply 128 B process memory or a new RAM claim. No whole 256 KiB
  message is retained by the algorithm. On each absorb, count must be
  0–64, the numeric processed total may not exceed **262,144 bytes**
  after the update, and pending count must agree with total mod 64.
  A full pending block is compressed immediately. Empty and
  arbitrarily split internal chunks are permitted.
- One active stream retains its chain, count, and pending bytes
  across kernel reads and logical chunks. Positive short reads are
  accepted, not conflated with EOF. Finalization runs only at actual
  EOF (or an explicit final API call in the test wrapper), adds the
  standard marker, zero padding and big-endian bit length over the
  entire input, then stages 32 bytes. A partial final block past
  55 bytes triggers the second padding block; exact-full blocks
  still require final padding. At the ceiling there are 4,096 data
  blocks plus one padding block.
- The state is uninitialized/active/final/poisoned. Intermediate chaining
  words are private scratch, not a result. A separate final slice is
  written after successful capacity and state checks; the stdout gate
  requires finalized state. An early publication attempt, poisoned
  epoch, invalid final capacity or illegal size emits no digest.
  An explicit reset can retry; it doesn't declare old staged bytes
  valid. There is no claim that an interrupted *successful* stdout
  write is an atomic file commit.
- The hard cap limits data admitted to hashing, not how much an
  external writer may try to send or the runtime may prefetch. No
  oversized data gets hashed or published. Returned statuses: 65
  invalid chunk/total; 70 inconsistent internal stream state; 71
  invalid fixed digest output capacity; 72 not in the correct stream
  phase; and 74 I/O error. The workspace reader's existing EINTR
  loop retries an interrupted read and handles zero as EOF, and
  other negative reads as I/O error. The program has no timeout. A writer that stays open may delay
  detecting a cap-plus-one message until the current input fill
  completes or the writer closes. It emits nothing while waiting.

## Exact test evidence

- All 129 pinned official CAVP SHA-256 byte vectors and both published
  NIST examples pass. In total 184 old-size inputs match all 32 bytes
  of the prior bounded binary; no previous artifact was overwritten.
  74 file oracles independently agree under GNU SHA-256 and OpenSSL
  (and Python SHA-256), before comparing the streaming result.
  Four exact 262,144-byte cases, five over-limit rejects (including
  max+1), and padding boundaries up to 262,144 are checked.
- Both exact local previously over-bound artifacts now hash to their
  actual pins, without copying them to a separate artifact for
  distribution: GDL1 DAG 67,144 bytes (`8f4f7ad9…`), shared façade
  243,632 bytes (`d9c92cb7…`). These inputs were read as data only. These are digest-only offline checks,
  not digest-based execution or a changed compiler-pin path.
- Real local pipes deliver four payloads in 313 drained fragments,
  including a 256 KiB payload. The test waits for each fragment to
  drain before passing another to the child, and observes no stdout
  before the writer sends EOF, then exact digest bytes. A separate
  Laju test entry accepts deliberately varied 0–64-byte framed chunks,
  checks that publication is refused during every active epoch,
  and verifies 13 positive/malformed protocol cases. Frame bytes are
  test metadata and do not enter the digest. Poison canaries verify
  invalid bounds, no stale digest publication, and exact recovery
  on reset with no neighboring slice writes.
- Additional private tests cover actual I/O interruption and failure,
  including late failures after refills. Finite interrupted reads
  retry to an exact digest, while I/O failures and closed stdin return
  74 without emitting bytes. This is not a signal-handling guarantee.
- Unchanged workspace compiler `808c84ee…` reproduced the same native
  12,957-byte ELF twice from the exact 14,916-byte streaming source.

## What remains unswitched

The verified expanded SHA range now fits the two current private
compiler-image lengths, but **Jalin's compiler digest checking remains
the existing unchanged host path**. A stream accepts whatever was
actually read until EOF; its valid hash does not prove a caller read
a complete trusted regular file or the originally admitted inode.
Integration still needs reviewed safe held-descriptor reads, actual file
length/identity checks, an immutable staged-data handoff before using any
digest as a compiler pin, both graph/output hash checks, and existing
no-clobber semantics. No Jalin runtime or deployment was changed.
This is not a CAVP/FIPS certification, release, performance, or
constant-time security claim.

## Verification boundary

Two clean builds produced a 12,957-byte ELF (SHA-256
`316d22e2441582fca25adc9f1a3493f47b4d39005cad0c8cc010d59daebe47c6`).
Independent verification included all official byte vectors, actual
drained-pipe fragments, EOF-gated output, and 201 previous-size exact
digest comparisons. This source-only proof contains no compiler or
generated binaries, test adapters, or private executable inputs.

Primary references: [FIPS 180-4](https://csrc.nist.gov/pubs/fips/180-4/upd1/final),
[NIST CAVP byte vectors](https://csrc.nist.gov/projects/cryptographic-algorithm-validation-program/secure-hashing),
and [Linux read semantics](https://man7.org/linux/man-pages/man2/read.2.html).
