# Benchmarks

No comparative performance claim is made until the relevant gate in this document passes with published methodology and raw results.

## First production release benchmark gate

**Do not publish the first production release until the exact release candidate has a verified, repeatable benchmark baseline against Rust on both Linux x86-64 and Windows x64.** A missing platform, unverified output, missing required metric, or inability to rebuild and run the candidate on its documented host/target blocks release. This is a gate to collect trustworthy evidence, not a requirement to beat Rust. The existing [winning gates](#winning-gates) govern claims of superiority separately. If a comparison is within noise, record no winner and do not hide it or convert it to a claim.

### Required real programs

| Workload | Required coverage | Acceptance before measuring |
| --- | --- | --- |
| Inventory CSV validator and movement summary (non-GUI) | Native Linux x86-64 and Windows x64. Use synthetic but realistic inventory movement inputs and the same frozen versioned corpus for Laju and Rust. | Match the supported CSV dialect, delimiters and limits, output bytes, error output, and exit status. Verify representative, large and boundary inputs plus malformed data, overflow/range, EOF and file/pipe I/O where claimed. Both implementations have to do the same validation and work. |
| Real desktop calculator (GUI) | Required on Windows x64 for the first-release evidence, even if the calculator is not shipped as part of the toolchain. Run both candidates on the same Windows host. Test other hosts if a GUI comparison or GUI support is claimed there. | Match layout and visible states under the same theme, DPI, font, and window state; verify keypad, keyboard/edit behavior, displayed expressions/results, decimal/percentage behavior, and errors. Capture and compare window images for distinct states before timing. Do not replace the GUI with a CLI or compare an incomplete or visually different app. |

Freeze each program's functional contract, fixture bytes/digests, invariants, build inputs, and measurement plan before selecting or tuning a winner. Add other workloads for claims not covered by these two. A checksum microbenchmark cannot replace application workloads.

The [INV-CSV corpus candidate](../benchmarks/inventory-csv/README.md) pins synthetic named-file
inputs for independent review. It is separate from the persistent inventory app workflow.

### Qualified release build versus preliminary evidence

Run both arms natively on the same host, target, and OS for a given comparison. Compare the proposed release configuration and installation/build flow to a pinned Rust release configuration doing equivalent work. The actual flags need not have identical spellings; record versions and hashes, exact flags, optimization/debug settings, linkage, dependencies, and build commands. For each arm verify a rebuild from the reviewed source and record the digest of the executable actually run. Distinguish the compiler or package build, building the benchmark app, and running that app.

A Linux-to-Windows cross-compiled PE or a pinned prebuilt development fixture can establish limited target or app behavior when actually run, but is **not** evidence for native Windows compiler/build cost. A fixture copied into the output directory is not compilation. Shared CI can supply functional evidence or preliminary timing, never a qualified performance run by itself. If a platform-native clock, profiler or observer is used, disclose its role and overhead; it must not implement the measured workload. Keep results tied to their exact artifact, build type, host, target and workload; do not transfer numbers to a corrected executable or a different build.

The bounded inventory CSV guard is a preliminary workload. Its earlier Linux path used synthetic file-backed stdin; a later experimental Linux path opens a named file and uses the same deliberately restricted CSV dialect. Neither establishes unrestricted CSV or every file API. A Windows cross-build alone does not qualify native execution. Before promotion, pin the contract and both implementations, prove native byte-for-byte functional parity on both OSes, then measure the approved source builds. The [console calculator proof](dual-platform-calculator-proof.md) likewise demonstrates correctness for specific experiments, not production benchmarks or a desktop GUI qualification.

### What to measure and report

| Measurement | Required breakdown |
| --- | --- |
| Build wall time | Measure from the documented build invocation to the completed verified app artifact, including the compiler, build tool and linker as applicable. Separate clean (empty project output/cache), edited warm rebuild (same behavior-preserving edit on both arms, with equivalent scope), and unchanged warm no-op. Label OS page-cache state and dependency preparation explicitly; an empty project directory does not imply a cold machine. Note a full rebuild if the build system does not reuse work. |
| Build inputs and outputs | Count authored application source files, other inputs/assets, and units actually compiled, with dependency and toolchain data distinguished. Count and size retained output/cache paths after each build; report new/changed counts for the rebuild and no-op. Identify transient files separately if observed, hard links/duplicate paths, and logical versus allocated bytes. A directory's file count is not the number of source files compiled. |
| Build memory | Measure the peak of the build process tree including driver, compiler, linker and relevant child processes. On Linux use a dedicated cgroup and report its charged memory peak (can include file cache/kernel memory), or a separately labeled documented tree metric; on Windows a Job Object can report peak committed job memory for assigned processes; this is not peak resident RAM. State instrument and scope; a sampled sum of working sets can double-count shared pages and miss brief peaks. Never present a single PID or the largest waited-for child's RSS as the whole build tree. Missing valid tree evidence blocks this gate. |
| Application runtime and memory | Separate launch-to-ready, runtime/throughput on the fixed workload, and the GUI interaction endpoint where relevant. State whether startup includes process launch/I/O, and whether a UI timing includes harness message dispatch or waits for a visible painted update. Record application peak RSS on Linux or working set on Windows and, for GUI, idle as well as workload memory; keep Windows private commit separate from resident memory and account for any required helpers explicitly. Do not compare unlike memory counters across OSes. |
| Deliverable size | Record standalone executable bytes, compressed distribution bytes, and complete installed application footprint including required runtime dependencies. Report compiler/toolchain installation separately. Note stripped/debug, static/dynamic, packaging and compression settings; do not substitute app size for installed size. Label units (bytes and, if useful, KiB/MiB). |

The Linux [kernel memory controller guide](https://docs.kernel.org/admin-guide/cgroup-v2.html#memory-interface-files) defines memory.peak for a cgroup and descendants. [GNU Time](https://www.gnu.org/software/time/manual/time.pdf#page=6) and [Linux getrusage](https://man7.org/linux/man-pages/man2/getrusage.2.html) document single-process maximum RSS and the largest-child caveat; they do not replace a build-tree measurement. The [Win32 process memory guide](https://learn.microsoft.com/en-us/windows/win32/psapi/process-memory-usage-information), [extended process counters](https://learn.microsoft.com/en-us/windows/win32/api/psapi/ns-psapi-process_memory_counters_ex), and [Job Object limits/counters](https://learn.microsoft.com/en-us/windows/win32/api/winnt/ns-winnt-jobobject_extended_limit_information) distinguish working set, private commit and job accounting.

### Engineering targets against Rust

Aim first for at most half the median clean and edited-rebuild wall
time of the matched Rust project build (a 2x speedup), without degrading
verified runtime performance. Then optimize measured runtime, memory,
and package size separately on the real application workloads. This
is a development target, not an observed result or a new release
gate. An unchanged build is reported separately; a cheap no-op cannot
stand in for a fast clean build or a real edit.

Once both documented toolchains are runnable, compare the full
`jalin build` workflow, including its `lajuc` and linker work, to
the equivalent `cargo build` invocation. A separate direct-compiler
experiment may compare `lajuc` and `rustc` when both perform
equivalent work; its results do not count as a project-build win.
Verify output equivalence, include both distributions and the absolute
time saved, and report each target and workload separately. Keep any
runtime, memory or size loss visible even when the build is faster.

See the [comparison record template](benchmark-result-record.md) for a reproducible result, including measurements that did not yield a decision.

Use the [release run record](release-benchmark-run.md) for the fixed case IDs,
read-only input preflight and evidence bundle that accompany the comparison.

### Fair execution and result review

- Keep host, OS and target, CPU/memory, power and thermal conditions, storage and file I/O mode, permissions, dependencies and input/output rules fixed. Pick a stable benchmark host per OS. Do not pool or normalize Linux and Windows into a winner.
- After warm-ups, run the existing [repetition policy](#protocol) in balanced randomized pairs, with both orderings represented and repeated block structure. Run same-binary A/A controls for each relevant workload/metric to establish noise. Keep raw individual paired samples, observed spread, median, p95 and a stated confidence interval; predeclare the treatment of failed/outlier runs. Do not silently delete inconvenient samples. Correctness failures block the arm, not just its single timing sample.
- Store commands, configuration and flags, source/fixture/artifact hashes, cache conditions, sample order, results, failure notes and independent review links with the exact release candidate. Publish the methodology and comparable raw synthetic results alongside the release notes. Use the [Google Benchmark user guide](https://google.github.io/benchmark/user_guide.html) for repetition/interleaving and [SPEC CPU 2026 reporting rules](https://www.spec.org/cpu2026/docs/runrules.html) as a model for transparent configuration, not as a claim that Laju uses or complies with those benchmark suites.
- Count source separately from performance. Report reviewed formatted lines (with and without blanks/comments) and authored file counts for equivalent features, with the formatter/count convention. Separate generated code, dependencies, manifests, fixtures and test harnesses on both sides. Show representative paired snippets and review readability of input/validation, errors and working behavior. Fewer lines/files alone are not evidence that code is easier to understand.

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

The first pinned kernel contract, not a measured baseline, is the integer checksum workload in `benchmarks/checksum.laju`: a loop, a branch, and a function call with a verified checksum. It measures compile time, runtime, peak memory, and executable size under the protocol above once a compiler stage can build it. One kernel is a baseline, not proof of a general win, and no runtime claim is made if the vertical slice cannot yet run it.

## Claim language

Reports must state the exact opponent, version, workload, target, and margin. A result on one program does not prove that Laju is faster, smaller, or lighter for all programs. Averages must not hide a main-workload regression.

## Harness contract

The benchmark harness is written in Laju and is part of the measured
toolchain, not an external script. Until a compiler stage can build
it, this section is the contract the harness must satisfy; no harness
result is claimed before then.

- Each workload declares its input, its expected output checksum, and
  the dimensions it measures. A run whose output checksum differs
  from the expected value is a correctness failure. Keep the raw record
  and mark it invalid. Do not average it or qualify the comparison until
  both arms pass correctness.
- Opponents are interleaved or randomized in order so thermal drift
  and cache state affect every arm. All runs of one arm followed by
  all runs of another is not a valid comparison.
- Warm-up runs are discarded and reported separately from measured
  runs. Cold-cache and warm-cache conditions are separate results.
- Every comparison first measures an A/A noise floor: the same binary
  measured against itself. A claimed difference must exceed the noise
  floor, with a confidence interval that supports the claimed margin.
  A difference inside the noise floor is reported as **inconclusive**, not
  as equivalence. An equivalence claim requires a predeclared equivalence
  margin and a suitable confidence interval wholly inside that margin.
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
