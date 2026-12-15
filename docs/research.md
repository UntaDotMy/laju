# Research

This document records public evidence used to set Laju's design and benchmark targets. Project-reported numbers are labelled as claims until they are reproduced with pinned versions, inputs, flags, and raw results.

## Main findings

1. **There is no single fastest language for every workload.** Runtime speed depends on semantics, optimizer quality, libraries, allocator, target processor, memory layout, parallelism, and program design.
2. **Compile time and runtime optimization conflict.** A compiler optimized only for maximum runtime speed can be slow and memory-heavy; a compiler optimized only for build speed can leave runtime performance unused. Laju therefore measures clean builds, incremental builds, runtime, memory, and executable size as separate gates.
3. **Native code generation is a large engineering surface.** Instruction selection, register allocation, calling conventions, relocations, object formats, linkers, debug data, and unwind metadata must be correct per target. Owning this stack gives control over compile time and output size, but each target requires direct tests.
4. **Libraries decide many real workloads.** Search, JSON, compression, filesystem traversal, Unicode, networking, and text processing depend as much on library algorithms and data structures as on language syntax.
5. **GPU execution is not ordinary CPU code.** Address spaces, synchronization, memory residency, dispatch, and driver interfaces require a separate kernel model and hardware evidence.

## Blood

Two unrelated public projects use the name Blood, so benchmark reports must identify the exact project and version.

### anomalyco/blood

The public repository describes Blood as a safe systems language with ownership, typed effects and capabilities, a self-hosting compiler, and native command-line tools: <https://github.com/anomalyco/blood>. Its tools include `bgrep`, `bfd`, `bdu`, `bjq`, and `bawk`.

The project reports large speed and memory advantages for several tools. For example, the `bgrep` page reports warm median results on an M5 Max system against ripgrep 16.0.0, including 21.50 ms versus 24.81 ms for a literal search, 19.63 ms versus 35.19 ms for file listing, and 5.51 ms versus 17.97 ms for compressed search: <https://blood-lang.org/bgrep>. The same page reports smaller stripped binaries and lower memory in several workloads, while also reporting losses in some public-suite cases and higher memory for sorted output.

These are useful targets, not independent proof. At the time of review, the public repository did not provide the complete compiler and standard-library source needed to reproduce compile-time and library claims from source. Laju benchmark reports must therefore pin Blood tool versions and hashes, verify output equivalence, and separate tool performance from compiler and library performance.

### jkindrix/blood

A separate research compiler also named Blood explores algebraic effects, generational memory safety, multiple dispatch, and content-addressed builds: <https://github.com/jkindrix/blood>. It is not the source of the `bgrep`, `bfd`, `bjq`, or `bawk` tool claims and must not be used as evidence for them.

## Established native languages

The Computer Language Benchmarks Game shows that C, C++, and Rust runtime results are often close, while build time and memory vary substantially by workload: <https://benchmarksgame-team.pages.debian.net/benchmarksgame/fastest/rust-gpp.html>. In that dataset, some programs favour C++, some favour Rust, and several are effectively tied. This supports workload-specific gates rather than a universal speed claim.

Laju's benchmark opponents therefore include:

- Blood tools where a pinned public binary or reproducible build is available
- Rust for runtime, memory, executable size, compile time, and library comparisons
- C and C++ for mature native optimization and small executables
- Zig for compile time, cross-compilation, explicit allocation, and toolchain size
- Incumbent tools such as ripgrep, fd, jq/jaq, and awk implementations for application workloads

## Bootstrap research

Full-source bootstrap research shows that a tiny auditable seed can build a chain of assemblers and compilers, but some seed executable and operating-system loader remain necessary. Laju's stage model and provenance rules are documented in [bootstrap.md](bootstrap.md).

## Design consequences

- Laju owns its frontend, intermediate representation, native code generators, object writers, and linker.
- The first target is a complete vertical slice rather than broad but untested platform claims.
- The core library is allocation-free; allocation and platform effects are explicit.
- Benchmark gates cover compile time, runtime, peak memory, executable size, libraries, and cross-platform correctness together.
- Comparative claims are limited to the exact workloads and targets that pass those gates.
