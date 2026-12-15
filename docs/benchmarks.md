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
