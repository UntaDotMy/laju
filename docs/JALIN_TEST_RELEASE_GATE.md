# Jalin release test workflow gate

**Planned, not implemented as a supported public workflow.** `jalin test --release` must select the project’s documented optimized release profile, build all selected test targets and run them. Refuse an unsupported profile instead of accepting the flag and running a development build or prebuilt fixture.

This gate qualifies the release test workflow and any performance claim about it. It does not replace the [first-production-release application benchmarks](benchmarks.md#first-production-release-benchmark-gate) or [release gates](release-gates.md). A speedup is not required to declare a result.

## Match the work before measuring

- Pin the same package selection, dependency boundaries, feature settings and synthetic input corpus. Freeze a case ledger with stable IDs, target, kind, input digest, assertion and expected output/error/exit. Include unit tests for individual behavior and a separate integration target linked through the public package interface or exercising the actual application process. An additional same-file API check is useful, but does not substitute for a separate integration target.
- Verify every ledger case actually completed in both workflows, on both native host targets if claiming both. Match assertions and deterministic fixture stdout/stderr, with any normalization declared in advance. For fixture processes compare exit status exactly. Record each project driver's raw exit status separately: both must report success for a complete passing suite and failure for an assertion, compile failure or incomplete suite. The tools need not use the same numeric failure code or text formatting.
- Test an ordinary intentional assertion failure in both arms before timing. Match the continued execution of the remaining selected targets where possible. Do not count compilation, a cached test report, a filter, a skipped/ignored test or an empty suite as an executed pass. Reconcile expected, executed, passed and failed counts. Benchmark no doctests only when the pinned packages explicitly exclude them on both sides; otherwise measure equivalent doctests separately or report that scope as not comparable.

## Use two release commands

Run the planned `jalin test --release` from the pinned project. Compare it with [`cargo test --release`](https://doc.rust-lang.org/cargo/commands/cargo-test.html) on the pinned equivalent Rust project, not Cargo's default test profile, `--no-run`, or a direct invocation of the test executable. For a locked, offline, single-worker trial, the Rust command can be:

```text
cargo test --release --locked --offline --no-fail-fast --jobs 1 -- --test-threads=1
```

Use equivalent lock policy, offline inputs and declared compile/test parallelism in Jalin. Record the actual command, configuration, [optimization profile](https://doc.rust-lang.org/cargo/reference/profiles.html), debug information, linkage, tool versions, artifact hashes and target settings on both sides. The Rust flag `--no-fail-fast` applies across test executables; it is not permission to skip a selected target. Never compare against a debug build or tune one arm to do less work.

## Time the entire command

Start the wall clock before launching the project driver. Stop only after build work, test execution, all relevant child exits and the test report are complete. Keep the preparation of a scenario and independent result checking outside the timer on both sides. Record planning, compilation/linking and execution separately if the observer can do so without changing the workload; these are not substitutes for total wall time.

| Scenario | Prepare both arms equivalently | Still required on every run |
| --- | --- | --- |
| Clean | Use empty project output and build-cache directories. Install toolchains and prepare pinned dependencies outside timing. Record the OS cache conditions; empty project outputs do not imply a cold machine. | Compile/link the required test targets and run the full ledger. |
| Edited | Restore each arm's same warm baseline. Apply one equivalent source edit that invalidates the corresponding unit and changes a checked result; update the matched expectation without reducing coverage. | Record units actually recompiled, confirm the changed result and run the entire ledger. |
| Unchanged | Restore the completed warm baseline and change no input. Verify which build artifacts were reused or rebuilt. | Run every ledger case again. Build reuse is allowed; test-result reuse is not. |

Benchmark each scenario separately on the same stable host for both arms, per OS and architecture. Record CPU/affinity, memory, storage, OS, power settings and environment. Keep Linux x86-64 and Windows x64 results separate. Shared CI and differently provisioned hosts can check behavior, but cannot qualify the timing.

## Record and review the numbers

Use the [project benchmark protocol](benchmarks.md#protocol) and [result record](benchmark-result-record.md). For this workflow, predeclare at least five untimed warm-up pairs and at least 30 measured pairs per workload, host and scenario, with the two orders balanced and randomized. Use a same-binary A/A control to check observer noise. Keep every raw paired value, order, cache conditions and case result. A correctness failure blocks the comparison; do not hide it as an outlier. Report median and p95 wall times for each arm, absolute time saved, and the median paired `Cargo time / Jalin time` ratio with a 95% paired bootstrap confidence interval. State the bootstrap settings and seed.

Record authored/compiled/generated file counts separately, retained output and cache size, release test executable bytes, and peak memory for the whole process tree with the metric named. Include the exact release-candidate and fixture digests, independent parity review and raw data. Label an unresolved metric or an interval within noise as not measured or inconclusive, as appropriate.

**10x is an engineering target, not a result.** Claim it only for the named workload, scenario and platform if the confidence interval supports at least 10x. Do not generalize one no-change result, a manual prototype, or a passing source audit to a release-workflow win.
