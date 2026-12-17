# Benchmarks

No comparative performance claim is made until the relevant gate in this document passes with published methodology and raw results.

## Opponents

Benchmark suites compare Laju with the strongest relevant opponent for each workload:

- Blood tools, pinned by version and hash, where available
- Rust
- C
- C++
- Zig
- Incumbent application tools for search, filesystem traversal, JSON, text processing, and similar workloads

Compiler comparisons require reproducible builds. If an opponent compiler or library cannot be built from pinned public source, its published numbers may be used as targets but not as a verified compiler baseline.

## Workloads

Suites cover:

- Small, medium, and large clean builds
- Incremental builds after interface and implementation changes
- Startup and short command-line tasks
- Text search, regular expressions, compressed input, and directory traversal
- JSON and newline-delimited JSON processing
- Logs, aggregation, sorting, hashing, and collections
- String, slice, Unicode, filesystem, process, and networking library operations
- Allocation-heavy and allocation-free programs
- CPU kernels with scalar and vectorizable loops

Equivalent programs must perform equivalent work, use equivalent input, and produce verified equivalent output.

## Protocol

Every published result records:

- Machine, processor, memory, operating system, power mode, and target
- Compiler and tool versions, commits, and hashes
- Source code, flags, allocator, linkage, and library versions
- Input data and output checksums
- Clean-cache and warm-cache conditions separately
- At least 15 measured repetitions after warm-up
- Randomized opponent order where practical
- Median, 95th percentile, confidence interval, wall time, throughput, peak resident memory, and executable size
- Scripts, raw samples, and logs needed to reproduce the result

Ordinary continuous-integration timing is a smoke signal only. Performance gates require a stable benchmark machine.

## Winning gates

A general claim that Laju wins requires every applicable dimension below to pass. A failure limits the claim to the specific workload and dimension that passed.

| Dimension | Gate |
| --- | --- |
| Compile time | Geometric mean clean and incremental build time at least 10% lower than the best opponent across equivalent project sizes; no main workload more than 5% slower |
| Runtime | Geometric mean at least 15% faster than the best opponent; every main workload ties or wins |
| Blood tool comparison | At least 5% faster than the pinned Blood tool on the same input with equivalent output |
| Peak memory | Geometric mean peak resident memory at least 15% lower than the best opponent; no main workload uses more than 5% more |
| Executable size | Stripped executable plus required runtime dependencies at least 10% smaller than the best opponent for the same target and linkage model |
| Libraries | 100% of mandatory correctness tests pass for equivalent JSON, regular-expression, compression, filesystem, networking, Unicode, collection, and text suites |
| Cross-platform | Build and mandatory tests pass on every claimed target; performance claims apply only to targets meeting the thresholds |

Static and dynamic linking are reported separately. Library size, build time, runtime, and memory are included in the relevant measurements.

## First baseline

The first measured baseline is the integer checksum kernel in `benchmarks/checksum.laju`: a loop, a branch, and a function call with a verified checksum. It measures compile time, runtime, peak memory, and executable size under the protocol above once a compiler stage can build it. One kernel is a baseline, not proof of a general win, and no runtime claim is made if the vertical slice cannot yet run it.

## Claim language

Reports must state the exact opponent, version, workload, target, and margin. A result on one program does not prove that Laju is faster, smaller, or lighter for all programs. Averages must not hide a main-workload regression.

## Harness contract

The benchmark harness is written in Laju and is part of the measured
toolchain, not an external script. Until a compiler stage can build
it, this section is the contract the harness must satisfy; no harness
result is claimed before then.

- Each workload declares its input, its expected output checksum, and
  the dimensions it measures. A run whose output checksum differs
  from the expected value is a correctness failure and its timing is
  discarded, never averaged in.
- Opponents are interleaved or randomized in order so thermal drift
  and cache state affect every arm. All runs of one arm followed by
  all runs of another is not a valid comparison.
- Warm-up runs are discarded and reported separately from measured
  runs. Cold-cache and warm-cache conditions are separate results.
- Every comparison first measures an A/A noise floor: the same binary
  measured against itself. A claimed difference must exceed the noise
  floor and the confidence interval of the ratio of medians; a
  difference inside the noise floor is reported as a tie.
- Results are recorded as distributions: raw samples, median, 95th
  percentile, and a confidence interval. A single run is never a
  result.
- Each result record carries machine, processor, memory, operating
  system, power mode, target, compiler and tool versions with hashes,
  source revision, flags, allocator, linkage, input checksum, output
  checksum, repetition count, and the raw samples, in a form another
  machine can re-run.
- Continuous-integration timing is a smoke signal for gross
  regressions only. Winning gates are evaluated on a stable benchmark
  machine, never on shared runners.

The first pinned workload is `benchmarks/checksum.laju` with seed 1
and count 100000. Its expected checksum is 16998, and the program
exits non-zero if the computed value differs, so output verification
cannot be skipped by the harness. The intermediate arithmetic stays
inside `i32` range for this input, which the workload documents so
equivalent implementations in opponent languages perform identical
work.

The sorting kernel in `benchmarks/sort.laju` sorts eight fixed values and
verifies checksum 52035 before reporting success. It is a second pinned
workload contract, not a measured result.
