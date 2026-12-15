# Research

Research date: 16 December 2026. Project lead: Joshua.

## Question

Can a new language be cross-platform, native-fast, compile blazingly fast, stay light, use less code, remain easy to understand, and directly use CPU, GPU and RAM without wrappers?

## Findings

1. **No language can honestly promise to beat Rust/C/C++ everywhere before benchmarks.** Runtime speed depends on semantics, optimizer, libraries, target CPU, memory layout and workload. Laju therefore treats winning as a measured gate, not a slogan.
2. **Fast compilation and maximum optimization conflict.** Cranelift is designed for fast code generation and is reported by its project to generate code roughly an order of magnitude faster than an equivalent LLVM system, while generated code may be slower than aggressively optimized LLVM code: http://cranelift.dev
3. **LLVM gives the strongest first native path.** It provides mature instruction selection, vectorization and target support, but the toolchain is large and compile time must be measured. Lazy/on-demand compilation is a known technique to reduce startup and redundant work: https://releases.llvm.org/20.1.0/docs/tutorial/BuildingAJIT3.html
4. **Zig is the compile-time and cross-compilation benchmark to study.** Its model emphasizes explicit allocation, compile-time execution, one toolchain and cross-compilation. Laju must measure against Zig ReleaseFast, not only Rust/C/C++.
5. **GPU is not just another CPU target.** SPIR-V is Khronos' binary intermediate language for graphics shaders and compute kernels used by Vulkan and OpenCL. A SPIR-V program still needs a host application/driver to manage resources and dispatch work: https://mlir.llvm.org/docs/Dialects/SPIR-V/
6. **Direct hardware access still has boundaries.** ABI, OS, drivers, memory layout, synchronization and vendor instruction sets remain real. Laju can expose explicit unsafe/FFI and layout controls; it cannot truthfully promise wrapper-free access to every GPU/CPU/RAM feature on every platform.

## Joshua decision

- GO: Laju frontend, typed HIR, MIR, LLVM host backend, golden tests and benchmark harness.
- HOLD: claims of beating Rust/C/C++, simultaneous Cranelift+LLVM maintenance, and GPU in v1.
- Cranelift later only if LLVM debug/incremental measurements prove a real problem.
- SPIR-V/Vulkan compute later as a separate GPU phase; CUDA/PTX and Metal only with hardware tests and demand.

## Alternatives considered

| Option | Strength | Risk | Decision |
|---|---|---|---|
| Transpile to C/Rust | Fastest demo | Wrapper semantics, compile behaviour inherited | Reject |
| Cranelift first | Fast codegen, simpler backend | Runtime optimization gap, second backend later | Defer |
| LLVM first | Native optimization and targets | Toolchain size/compile time | Accept for v1 |
| Custom backend first | Full control | Years of target/ABI work before language proof | Reject for v1 |
| Interpreter only | Easy prototype | Not native performance | Oracle only |

## Open research

- Ownership/borrow inference without Rust-level complexity.
- Compile-time execution limits that cannot hang builds.
- Incremental cache invalidation for generics and module interfaces.
- Bounds-check elimination proof and unsafe boundaries.
- GPU address spaces, synchronization and host/device data movement.
- Self-hosting threshold: when Laju can compile Laju without slowing development.
