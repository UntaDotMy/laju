# Stage 0 seed specification

Stage 0 is the auditable seed that makes self-hosting possible. It is a
machine-code artifact that reads a defined subset of Laju source and
emits native machine code directly. It is not a wrapper around another
compiler, assembler, linker, or backend, and no source in another
programming language is added to this repository to produce it.

## Status

No stage 0 artifact exists yet. Until one is published with the records
below, the compiler modules in this repository cannot be executed, no
test result is claimed, and no self-hosting claim is made. Repository
audits prove only that implementation source is Laju and that required
documentation is present.

## First target

- Host and target: Linux x86-64, ELF64 executable output.
- A stage 0 for this target proves the bootstrap path for this target
  only. Windows and macOS support require their own target slices,
  application binary interfaces, executable formats, and test results.

## Supported subset

Stage 0 must accept exactly the bootstrap subset it documents, and
reject everything else with a diagnostic rather than miscompiling it:

- Modules, `pub` items, and functions with explicit parameter and
  return types
- `let`, `var`, assignment, `if`/`else`, `while`, `for`, `return`,
  `break`, and `continue`
- Integers, booleans, bytes, strings, arrays, and slices
- Structs and enums with pattern matching
- Calls, casts, references, and raw pointers inside explicit unsafe
  code
- Explicit allocation and the minimum file, argument, environment, and
  process interfaces needed by the compiler driver

Generics, macros, asynchronous code, dynamic dispatch, and the full
borrow checker are outside the stage 0 subset.

## Publication record

Every published stage 0 artifact records all of the following before it
is used to build stage 1:

| Field | Requirement |
| --- | --- |
| Version | Immutable version identifier; artifacts are never replaced in place |
| Target | Host and target triple the artifact runs on and emits for |
| SHA-256 | Hash of the exact artifact bytes |
| Subset | The documented Laju subset the artifact accepts |
| Byte audit | How the artifact bytes were inspected and what they were checked against |
| Provenance | How the artifact was produced, in enough detail to audit the claim that no external compiler or backend is wrapped |
| Verification | Commands and expected outputs proving the artifact builds stage 1 from the pinned Laju source |

## Exit gate

Stage 0 is complete when it builds stage 1 from Laju source, stage 1
builds stage 2, stage 2 builds stage 3, stage 2 and stage 3 are
byte-identical in the documented reproducible-build environment, and
the resulting compiler passes the full test suite on the claimed
target. Byte equality alone does not prove semantic correctness; the
test suite and benchmark qualification in [benchmarks.md](benchmarks.md)
remain separate gates.


## Stage model reconciliation

The authoritative chain is audited temporary Seed A, then Stage0 built by
Seed A, then Stage1 built by Stage0, then Stage2 built by Stage1. Stage1 and
Stage2 must be byte-identical, with repeated clean chains and CI without
Seed A before retirement. Older wording that called the seed itself Stage0
or required Stage2 and Stage3 identity is superseded by this reconciliation
and by `docs/seed-manifest.md`.
