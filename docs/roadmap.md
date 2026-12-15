# Roadmap

## 1. Bootstrap subset

- Freeze the minimum language subset needed to write the compiler.
- Complete lexer, parser, diagnostics, name resolution, and type checking.
- Define core types, slices, strings, arrays, structs, enums, results, and explicit allocation.
- Add golden tests for valid programs, invalid programs, and diagnostics.

## 2. Native vertical slice

- Lower the bootstrap subset to LIR.
- Generate x86-64 machine code directly.
- Write ELF objects and executables.
- Implement the minimum runtime and platform interface for Linux x86-64.
- Compile and run examples, tests, and benchmark programs.

## 3. Self-hosting

- Build stage 1 from Laju source with a pinned seed.
- Build stage 2 with stage 1 and stage 3 with stage 2.
- Require byte-identical stage 2 and stage 3 outputs in the reproducible-build environment.
- Publish seed provenance, hashes, and verification instructions.

## 4. Language and libraries

- Complete ownership and borrowing checks.
- Add generics, pattern matching, traits or an equivalent abstraction mechanism, and foreign-function interfaces.
- Build allocation-free `core` and practical `std` libraries.
- Add formatter, test runner, package files, deterministic lockfiles, and incremental compilation.

## 5. Targets

- Linux x86-64
- Linux AArch64
- Windows x86-64
- macOS AArch64

Each target requires native code generation, object writing, linking, runtime support, library tests, and benchmark results before support is claimed.

## 6. Benchmark qualification

- Publish reproducible suites against Blood tools, Rust, C, C++, Zig, and incumbent application tools.
- Qualify compile time, runtime, peak memory, executable size, library correctness, and cross-platform behaviour under [benchmarks.md](benchmarks.md).
- Limit every public claim to the workloads and targets that pass.

## 7. GPU

- Define the kernel subset, address spaces, synchronization, and host/device data movement.
- Implement native GPU code generation and runtime dispatch.
- Publish hardware benchmarks before making GPU performance claims.
