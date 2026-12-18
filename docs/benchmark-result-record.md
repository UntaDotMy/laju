# Benchmark comparison record

Use one record per workload, host, target, and configuration. This form
implements the [benchmark policy](benchmarks.md), not a new release gate.
Keep exploratory findings separate from a qualified [release gate](release-gates.md).
Record **not measured**, **below observer resolution**, or **inconclusive**
explicitly; none means zero or equivalent.

## Contract and environment

- Workload and feature scope, corpus revision and digest, input delivery mode,
  output/error/exit expectations, and independent correctness witness:
- Qualification status: exploratory, or exact release-candidate gate and
  independent reviewer:
- Machine/OS/target, CPU and affinity, memory, power/thermal setting, storage,
  run timestamp, process topology, and project-output vs OS cache states:
- Predeclared sample allocation, random/block scheme and seed, warm-up,
  stopping rule, failure handling, estimand and interval method, noise
  control, minimum practically relevant margin, and endpoint of timing:

## Artifact identity and observations

| Record | Laju | Opponent |
| --- | --- | --- |
| Exact source, toolchain/linker versions, commands, flags, artifact digest | | |
| Dependencies, allocator, target ABI, linkage, stripping and protections | | |
| Correctness (corpus coverage, stdout/stderr/status checks) | | |
| Clean, edit, and no-op build times with spread | | |
| Authored and generated inputs; compiled units; retained and temporary outputs | | |
| Build process-tree memory, metric, and observer resolution | | |
| Application startup, fixed-workload runtime, and peak app memory | | |
| Raw executable bytes, compressed package, installed app including required runtime, then separate toolchain footprint | | |

For a Rust baseline, state whether the command is direct `rustc` or a Cargo
workflow. Pin the [Rust code generation settings](https://doc.rust-lang.org/stable/rustc/codegen-options/)
and, when applicable, the [Cargo profile](https://doc.rust-lang.org/cargo/reference/profiles.html).
`cargo build --release` is a project-flow invocation; a direct compiler
invocation should not be presented as a project build or a no-op measurement.

Count dependencies according to the declared distribution and OS baseline.
Do not add standard system components to one arm but not the other; if the
linkage or protection profile differs, report raw size by profile instead
of claiming equal deliverables. State compressed archive contents and
compression options separately from installed footprint.

## Decision and replay

- For each metric show observed medians and p95, paired absolute difference and
  ratio with stated intervals, A/A noise in comparable units, and either a
  qualified directional result or why no winner is established.
- A metric below resolution is unmeasured for comparison purposes. An observed
  median is descriptive when its uncertainty crosses the no-difference value
  or it does not clear the noise criterion. A repeated workload in the same
  environment is not independent host qualification.
- Preserve order, raw valid and invalid samples with reasons, witness hashes,
  observer and replay instructions, and independent review. Do not treat a
  faster but functionally different binary as a candidate.
- State the next open gate and whether release may proceed. Do not combine
  application-only evidence with an unmeasured compiler, target, or packaging
  result.
