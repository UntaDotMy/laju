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
