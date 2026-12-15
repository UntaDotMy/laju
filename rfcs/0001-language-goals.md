# RFC 0001: Language goals and non-goals

Status: Accepted

## Goals

- Cross-platform native performance
- Fast clean and incremental compilation
- Small executables and low memory use
- Less code for common systems tasks without hiding allocation or control flow
- Syntax and semantics that remain easy to understand
- Explicit CPU, memory-layout, platform, and unsafe boundaries
- A practical core and standard library
- Self-hosted compiler, runtime, libraries, tests, examples, and benchmarks
- Performance claims proven by reproducible benchmarks

## Non-goals for the initial release

- GPU programming
- A public package registry
- Arbitrary build scripts
- A broad macro system
- Dynamic dispatch as the default abstraction
- Claims of superiority on workloads that have not passed the benchmark gates
