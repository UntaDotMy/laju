# Benchmark policy

No benchmark result exists yet. This document defines the gate before measurement.

## Baselines

- Rust `-C opt-level=3`
- Clang C and C++ `-O3`
- Zig `ReleaseFast`
- Laju release

Same algorithm, input, machine, output correctness and target CPU features.

## Metrics, reported separately

- Cold build time
- Incremental build time
- Runtime
- Stripped binary size
- Peak RSS
- Compiler binary/toolchain size

Pin compiler versions and CPU. Repeat at least 30 times. Report confidence intervals and geomean. Include application suites and microbenchmarks, not only best cases.

## Joshua gate for v1

- Correctness full pass.
- Runtime geomean no more than 5% slower than the fastest baseline.
- No case more than 20% slower without a recorded cause.
- Claim “faster” only when improvement is at least 5% and the confidence interval excludes a tie.
- Compile-time target is set after equivalent project sizes are measured; “blazing fast” without data is not a gate.
