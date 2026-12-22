# Library plan

The library is written in Laju and split into two tiers. `core` is
allocation-free and usable without an operating system. `std` adds
allocation and platform interfaces. Every public API documents its
allocation behaviour, ownership, error behaviour, platform support,
and complexity where those properties affect performance or
correctness. No API hides allocation, blocking, or failure.

## Status

`src/std/core.laju` contains `Option`, `Result`, slices, integer helpers,
explicit allocator and layout contracts, checked arithmetic, and a
deterministic checksum primitive. `src/std/io.laju` contains I/O error,
open-mode, seek, and platform-code contracts. These definitions are not yet
executed by a compiler stage and do not establish library parity. The tiers
below are the implementation plan and acceptance contract; a module is
claimed only when its tests pass on a claimed target. Library quality
is measured by the correctness and benchmark gates in
[benchmarks.md](benchmarks.md), not by module count.

## First real-project library profile

Treat Rust as a behavior and quality reference, not a package-count
target. The first useful profile should cover building and installing a
small real project on **both Linux x86-64 and Windows x64** through the
documented toolchain. Each item below is a target, not a claim of current
support. A standalone native prototype may prove an algorithm, but only
an import built by the release compiler and exercised by a real program
qualifies a library API.

| Priority | Usable floor | Evidence before marking available |
| --- | --- | --- |
| Files and paths | Open/read/write/close, path handling and basic metadata | Native tests on both systems for missing paths, short I/O, errors, file versus directory and non-ASCII path examples; document platform differences and overwrite policy. |
| UTF-8 text | Allocation-free validation and scalar iteration over bytes | Match the [UTF-8 validity rules](https://www.rfc-editor.org/info/rfc3629); verify empty, truncated, overlong, surrogate and out-of-range encodings with a distinct oracle. Naming Unicode normalization or grapheme support requires separate tests. |
| Collections | Slice utilities, growable vector and string/buffer construction | Verify empty input, bounds, growth, allocation failure and mutation rules. Report allocator and time/space cost. |
| JSON and CSV | Read/write JSON and a named CSV dialect usable by a real data tool | Test malformed input, round trips and large/boundary fixtures. Document JSON number, depth and duplicate-key policy using [RFC 8259](https://www.rfc-editor.org/info/rfc8259); document quoting, newline and header behavior relative to [RFC 4180](https://www.rfc-editor.org/info/rfc4180). Do not pass a restricted CSV proof off as a full-format implementation. |

Run the inventory data tool through the candidate's documented build
and install flow. Match a pinned Rust implementation on the same
accepted inputs, output bytes and error cases before comparing speed,
memory and output size under the [benchmark protocol](benchmarks.md).
When Rust users would rely on a third-party crate for equivalent
behavior, pin and identify that dependency rather than treating its
features as part of Rust `std`.

Networking, HTTP/TLS, concurrency and a wider package catalogue come
after these foundations. Keep the standard library, local Jalin
dependencies and any later public registry distinct in the support
documentation. A provisional parser, hash routine, platform stub or
separate test harness is not a packaged cross-platform library.

## Creating a new output without replacing an existing file

Use `OpenMode::CreateNew` when an existing output must survive a collision.
The [I/O module](../src/std/io.laju) currently classifies the request only.
The predicates take enum values, run in constant time and perform no I/O or allocation.

| Mode | `open_mode_writes` | `open_mode_requires_absent` |
| --- | --- | --- |
| `Read` | false | false |
| `Write`, `Append`, `ReadWrite` | true | false |
| `CreateNew` | true | true |

For an otherwise permitted open of an existing ordinary file, the adapter
must return `IoError::AlreadyExists` without a writable handle. Preserve
the native code in `IoErrorInfo.platform_code`: `ERROR_FILE_EXISTS` (80)
on Windows or `EEXIST` on Linux. `is_retryable` returns false for this
collision. The caller can choose a new destination or report the conflict.

The [mode fixture](../tests/io-create-new.laju) expects exit 0. Codes 1–5
identify a write classification mismatch, 6–10 an absence requirement
mismatch, and 11–13 a retry classification mismatch. File creation needs
a separate native test once the file adapter is available.

**Native acceptance gate, not yet run.** Use the same inputs on native Windows
x64 and Linux x86-64. In a fresh test-owned directory on a local filesystem,
create an empty `Ruang Kopi` subdirectory before the first open. Use the path
components `Ruang Kopi` and `café-📦.txt` (U+00E9 for the accented character and
U+1F4E6 for the box). Do not change the name or content between systems.

1. Open the absent file with `CreateNew`, write the four bytes
   `4c 00 0a 7f`, then close. Reopen for reading, verify the exact bytes, and
   close the reader.
2. With both handles closed and without deleting the file, try `CreateNew`
   again. Expect `AlreadyExists`, no writable handle, and the same four bytes
   and length afterward.
3. Using an independent native observation, record the entries in `Ruang Kopi`
   and confirm the expected name, not a substituted or split path.

The Windows adapter should use the wide path and `CREATE_NEW` disposition of
[CreateFileW](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-createfilew).
On Linux the corresponding exclusive-create operation is
[`open` with `O_CREAT | O_EXCL`](https://pubs.opengroup.org/onlinepubs/9799919799/functions/open.html).
Do not probe existence and then open for writing in a second step. This gate
qualifies creating an ordinary file, not atomic publication of a completed
build, durability after power loss, arbitrary path encodings, or a release
benchmark.

## Tier 0: core (no allocation, no operating system)

Required by the compiler itself, so this tier lands first:

- Primitive integer, boolean, character, and floating-point operations
  with defined overflow behaviour per operation (checked, wrapping,
  saturating, or trapping, named in the API).
- `Option<T>`, `Result<T, E>`, slices, arrays, and string slices with
  bounds checks removed only under compiler proof.
- Memory operations: copy, move, fill, compare, alignment arithmetic.
- Formatting primitives that write into caller-owned buffers.
- Panic handling with source location and no unwinding across foreign
  boundaries.
- Hashing and ordering traits or their equivalent abstraction.

## Tier 1: allocation and collections

- An explicit allocator interface; every allocating operation takes or
  documents its allocator.
- Growable vector, string builder, hash map, and set with documented
  growth policy, hash-flooding resistance, and iteration order
  guarantees.
- Sorting, searching, and iterator adapters with complexity contracts.
- Reference-counted and arena allocation as library types, not
  language defaults.

## Tier 2: platform

- Files, paths, directories, and metadata with `Result`-based errors
  that preserve the platform error code.
- Arguments, environment, process spawn and wait, exit status.
- Time: monotonic clock, wall clock, durations, sleeping.
- Threads, mutexes, channels, and atomic operations with documented
  memory ordering.
- Networking: TCP, UDP, DNS resolution, and non-blocking readiness.
- Terminal input and output, including colour capability detection.

## Tier 3: data formats and text

- JSON parsing and writing, newline-delimited JSON, CSV.
- Regular expressions with linear-time guarantees for the supported
  syntax, or an explicit statement of where backtracking can occur.
- Unicode: UTF-8 validation, scalar iteration, case folding, and
  grapheme segmentation, each with a pinned Unicode version.
- Compression interfaces with pinned algorithm versions.
- Hashing and checksums for data integrity; cryptographic primitives
  only with published test vectors and constant-time requirements.

## Acceptance rules

- Each module ships with unit tests, edge-case tests (empty input,
  boundary values, invalid UTF-8, interrupted operations), and a
  documented complexity contract before it is listed as available.
- Equivalent-workload correctness against established libraries is
  required before any comparative claim: same input, verified same
  output, then timing, memory, and size under the benchmark protocol.
- A module that cannot state its allocation and error behaviour does
  not enter `std`.
- Platform-specific behaviour is named per target. An API that exists
  on one target and not another is a compile-time absence, never a
  silent runtime stub.
