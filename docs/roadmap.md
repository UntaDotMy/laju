# Roadmap

Project lead: Joshua. Every phase requires tests, documentation, changelog and benchmark evidence where performance is claimed.

## Phase 0: scaffold, current

- Public repo, research, architecture, RFCs, changelog.
- Lexer, parser, AST, scalar type checker, interpreter oracle, LLVM IR subset.
- Cross-platform CI for prototype compiler.

## Phase 1: CPU host compiler

- Diagnostics with spans and recovery.
- Typed HIR and MIR CFG.
- Scalar/control-flow subset to LLVM object and platform linker.
- `check`, `build`, `run`, `test`, `fmt` CLI shape.
- Golden tests and fuzzing for lexer/parser.

## Phase 2: memory and data model

- Slices, structs, enums, `match`, `Option`, `Result`.
- Ownership/borrow checker, initialization and bounds analysis.
- FFI, unsafe boundaries, allocator API, minimal `core`/`std`.

## Phase 3: benchmark gate

- Harness against Rust, Clang C/C++ and Zig.
- Cold build, incremental build, runtime, binary size and peak RSS.
- Freeze MIR semantics before any second backend.

## Phase 4: platforms and incremental builds

- Linux x86-64, Windows x86-64, macOS arm64, Linux arm64 CI/artifacts.
- Content-hash cache per module/function.
- Cranelift only if measured LLVM debug/incremental pain justifies it.

## Phase 5: GPU

- Kernel subset, address spaces and synchronization model.
- SPIR-V/Vulkan compute path with explicit upload/dispatch.
- Hardware benchmark matrix before any GPU performance claim.
