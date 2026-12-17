# Roadmap

## 1. Bootstrap subset

- Freeze the minimum language subset needed to write the compiler.
- Lexer for identifiers, keywords, integers, strings, comments, and symbols: implemented in Laju, awaiting execution by a compiler stage.
- Parser structure validation for function headers and blocks: implemented in Laju; full syntax-tree construction into arenas is next.
- Checker layer rejecting duplicate functions, unresolved indices, and missing `main`: implemented in Laju; name resolution, full type checking, ownership, and borrowing follow.
- Define core types, slices, strings, arrays, structs, enums, results, and explicit allocation.
- Golden tests for valid programs, invalid programs, and diagnostics: diagnostic contract cases with stable codes are in `tests/diagnostics/` (see `tests/README.md`); they are written, not yet executed, and run as soon as a pinned stage can build them. Name resolution and full type checking must satisfy this contract, including exact diagnostic codes with no cascading errors.

## 2. Native vertical slice

- Lower the bootstrap subset to LIR.
- Generate x86-64 machine code directly.
- Write ELF objects and executables: the first vertical slice (constant exit status, byte-exact 132-byte ELF64 executable with golden bytes and SHA-256) is implemented in Laju source and specified in [vertical-slice.md](vertical-slice.md); execution by a compiler stage waits for the pinned seed.
- Implement the minimum runtime and platform interface for Linux x86-64.
- Compile and run examples, tests, and benchmark programs.

## 3. Self-hosting

- Publish the stage 0 seed artifact with version, target, SHA-256, supported subset, byte audit, and provenance as specified in [stage0.md](stage0.md). This is the prerequisite for executing any compiler module or test.
- Build stage 1 from Laju source with the pinned seed.
- Build stage 2 with stage 1 and stage 3 with stage 2.
- Require byte-identical stage 2 and stage 3 outputs in the reproducible-build environment.
- Publish seed provenance, hashes, and verification instructions.

## 4. Language and libraries

- Complete ownership and borrowing checks.
- Add generics, pattern matching, traits or an equivalent abstraction mechanism, and foreign-function interfaces.
- Build allocation-free `core` and practical `std` libraries in the tiers and under the acceptance rules in [library.md](library.md).
- Add formatter, test runner, package files, deterministic lockfiles, and incremental compilation.

## 5. Targets

- First release: Linux x86-64 and Windows x64.
- Later target work: Linux AArch64. macOS AArch64 is deferred and out of first release scope.

Each supported target requires native code generation, object writing, linking, runtime support, library tests, and benchmark results before support is claimed.

## 6. Benchmark qualification

- Publish reproducible suites against Blood tools, Rust, C, C++, Zig, and incumbent application tools.
- Qualify compile time, runtime, peak memory, executable size, library correctness, and cross-platform behaviour under [benchmarks.md](benchmarks.md).
- Limit every public claim to the workloads and targets that pass.

## 7. GPU

- Define the kernel subset, address spaces, synchronization, and host/device data movement.
- Implement native GPU code generation and runtime dispatch.
- Publish hardware benchmarks before making GPU performance claims.


## Stage model reconciliation

The authoritative chain is audited temporary Seed A, then Stage0 built by
Seed A, then Stage1 built by Stage0, then Stage2 built by Stage1. Stage1 and
Stage2 must be byte-identical, with repeated clean chains and CI without
Seed A before retirement. Older wording that called the seed itself Stage0
or required Stage2 and Stage3 identity is superseded by this reconciliation
and by `docs/seed-manifest.md`.
