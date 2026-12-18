# Source-built Jalin core proof: canonical plan and checked byte snapshots

The [native Linux x86-64 Laju experiment](../bootstrap/experiments/jalin-check-input.laju)
parses the [bounded manifest subset](jalin-native-manifest-proof.md), stages the original canonical plan, and verifies
SHA-256 over the canonical plan and four already-admitted opaque byte
snapshots. No runtime helper, crypto library, host parser, host hash,
or fixed manifest/digest result is used. The existing Jalin launcher,
locked-project compiler, old parser and streaming SHA are unchanged.
This is not an installer, build, lockfile verifier, or end-to-end
native Jalin. This source-only proof does not include generated inputs,
a toolchain, launcher, test adapters or binaries.

For verification, the existing manifest parser and digest implementations
were composed under the unchanged workspace compiler. Only the native
Laju executable computes the plan and digest comparisons at runtime.
The core has no path, file-open, package, or compiler execution API.

## Exact bytes-only frame

All sizes are unsigned 24-bit little-endian byte counts. SHA values
are 32 raw bytes ordered exactly as a standard SHA-256 digest, not
ASCII hex. One complete version-1 frame is admitted; records have
implicit fixed slots, not tags:

| Input field | Representation and bound |
| --- | --- |
| Version | Four ASCII bytes JCI1 |
| Manifest | Size in 1..4,096, followed by exactly that many bytes |
| Canonical plan expectation | 32 bytes for the normalized plan, not for raw manifest bytes |
| Root source snapshot | Size in 1..65,536, then expected digest, then exactly size snapshot bytes |
| First dependency source snapshot | Same; dependency in first ASCII-sorted manifest-name slot |
| Second dependency source snapshot | Same; dependency in second ASCII-sorted manifest-name slot |
| Compiler snapshot | Size in 1..262,144, then expected digest, then exactly size opaque bytes |
| Start of second frame or trailer | Never allowed; next read must give EOF |

The absolute largest valid frame is 463,027 bytes. Manifest acceptance
is unchanged from the old restricted plan engine (not general TOML).
The canonical plan stays in the workspace; hash comparison does not
publish any digest. Only after all four snapshots and the plan hash
match and the reader observes EOF can stdout carry ASCII JCO1, the
u24le length of the plan, and the exact original plan bytes (at most 894).
There is no partial success frame on invalid syntax, repeated manifest
paths, bad size, truncation, digest mismatch, trailing data or returned
read errors. Earlier rejected sections terminate processing; the reader
does not promise to drain the rest of a rejected frame. After a valid
response begins writing, this is an ordinary Unix stream and cannot
guarantee atomic delivery through a failing output or signal.

| Status | Meaning within this interface |
| --- | --- |
| 0 | Success frame emitted |
| 65 | Unsupported manifest/framing or out-of-range size, including premature EOF |
| 66 | Repeated manifest path strings (same existing ordering) |
| 67 | Digest comparison failed |
| 74 | Returned input or output failure |
| 70–72 | Internal SHA state, capacity and phase guards retained, not successful empty frames |

This protocol does **not** authenticate who supplies expected digests.
Before using it as one piece of a native driver, a trusted caller must
admit the snapshots, select roles against the actual canonical lock
and module identities, supply independently trusted expected values
including compiler identity, and preserve the same snapshots for
later use. If the caller substitutes both a digest and its bytes, the
new pair may pass. The core neither parses the existing lockfile, nor
proves or checks a path, fd, file identity, timestamp, declared module
header, package, compiler signature, graph, emitted artifact, seal,
authorization or subsequent launch. The old host remains responsible
for all that it previously did, including checking the executable it
really invokes. No signed packages, constant-time, FIPS validation,
new platform, throughput, memory-profile or release claims.

## Composition and workspace

The composition uses the pinned manifest proof (source SHA-256
`4767b8f8010557d7b3c35a96ad3ef36be6e350a3424e0b629cf3c2022b4a0bc0`),
which compiles to the same parser as the whitespace-normalized
[repository example](../bootstrap/experiments/jalin-manifest-plan.laju).
Its other input is the [streaming digest proof](jalin-native-sha256-proof.md)
(source SHA-256 `263690bc88d1ce55652a6a0a139691e6e90f17b0073c1f9c692be033515bc0d9`).
The combiner pins both and replaces the two standalone transports
with this one frame entry. It removes redundant small wrappers,
shares signed-i32 little-endian word access, merges two equivalent
delimiter scans with one bounded packed argument, and inlines the
same SHA expressions. The SHA-256 round constants/algorithm, padding,
total/phase guards and pending-byte state remain. Each snapshot is
streamed once, forward, in chunks of at most 64 bytes. Only the
manifest is staged whole; its grammar checks and rendering are as before.
Plan SHA is produced by reading exactly the staged canonical bytes,
not by trusting the frame sender's plan or checking the raw manifest.
The same workspace compiler needed no cap changes or seed modifications:
64 named helpers plus main, 26,657 source bytes, 23,416-byte native output.
A 65th otherwise harmless helper actually returns 65 and no ELF.

The source-level arena is 131,072 bytes inside the actual ELF's
147,456-byte RW/non-executable zero-fill load, which also contains
the compiler's buffered-stdio memory. RX code is separate. Workspace
offsets below are half-open; the starting runtime address is unchanged.

| Range | Purpose |
| --- | --- |
| [0,4096), [4096,4124), [4608,4683) | Original manifest, role table, and spellings |
| [8185,8192), [8192,9086) | Success prefix, written only after EOF; original staged plan |
| [16384,16448), [16448,16512) | SHA incoming and pending 64-byte blocks |
| [16512,16513), [16516,16521) | SHA phase, then 4-byte count and used byte |
| [17000,17032), [17032,17036) | Current expected digest, then count or version bytes |
| [65536,66080), [66080,66660), [66672,66704) | Original SHA constants/state/schedule; arithmetic tables; finalized digest |

Canonical plan staging and the digest state do not overlap the input
or one another. After a complete read of a count, its whole u24le value
is decoded without signed overflow, then checked against its role cap
before doing a content read or computing a chunk range. Arithmetic
over source spans remains positive and within signed i32. No input
value reaches a pointer, code image or syscall descriptor. The
buffered transport retries a returned EINTR, distinguishes real EOF
from other negative read results, and requires no FIFO/device/file
path inside the native process. A slow stream that leaves its writer
open can block while waiting for bytes or EOF; no deadline is claimed.

## Replay evidence

- Two native rebuilds equal the pinned output exactly; the pinned
  combiner regenerates exact source. Actual RX/RW program header checks.
- Two exact prior project fixtures use the real plan, all three pinned
  module snapshots, and opaque 67,144- or 243,632-byte compiler/facade
  bytes. Neither compiler/facade is executed by that check.
- 661 manifest parity cases against both the earlier exact native
  parser and existing host oracle: 162 accepted and 499 rejected,
  including variant names/paths, sorted uppercase/lowercase
  dependencies, LF/CRLF, duplicate paths and near-limit mutation.
- The 463,027-byte absolute maximum frame includes a 4,096-byte legal
  manifest whose plan is exactly 894 bytes, three 65,536-byte sources,
  and one 262,144-byte artifact. Each role rejects zero, cap+one and
  large u24 counts, with no stdout.
- 128 nonempty official CAVP SHA-256 messages, and 24 full-oracle
  differential size/boundary fixtures. The existing standalone SHA
  has empty-input coverage; JCI1 deliberately rejects empty snapshots.
- 24 selected corrupted expectations/payloads, 340 valid-prefix
  truncations, eight wrong-magic/trailing-frame cases. Where the same
  snapshot and caller expectation are both deliberately exchanged,
  the successful comparison illustrates the role-authentication limit.
- Three physical pipes, 561 separately drained writes with no early
  stdout before EOF, including a late trailer. Separate private
  read-failure tests covered finite interruption and failure in the
  required EOF read as well as earlier reads. Closed input and output
  descriptors separately return 74.
- Six entry-only canary invocations check 19 adjacent/gap bytes
  before any response (including the largest frame and last-record
  failures). None of the canary or fault code is in the native program.

Primary references: [NIST FIPS 180-4](https://csrc.nist.gov/pubs/fips/180-4/upd1/final),
[NIST CAVP secure-hash vectors](https://csrc.nist.gov/projects/cryptographic-algorithm-validation-program/secure-hashing),
[ELF program loading](https://gabi.xinuos.com/v42/elf/07-pheader.html).
Independent review of both the underlying streaming engine and this
composition is required before any contemplated switch. That switch
is outside this proof.
