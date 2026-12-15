# RFC 0003: Backend strategy

Status: accepted by Joshua, 16 December 2026.

LLVM is the first native CPU backend. MIR is the stable language/backend boundary. Cranelift is deferred until LLVM debug/incremental measurements justify it. SPIR-V/Vulkan compute is a later GPU phase. CUDA/PTX and Metal require hardware evidence.
