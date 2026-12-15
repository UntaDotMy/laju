# Architecture

Project lead: Joshua. Status: prototype scaffold.

```text
source
  -> lexer
  -> parser / AST
  -> name resolution + typed HIR
  -> MIR CFG
  -> ownership/borrow, initialization and bounds checks
  -> monomorphization
  -> LLVM IR
  -> object file
  -> platform linker
```

## Principles

- Laju owns grammar and semantics; no transpilation to C or Rust.
- MIR is the stable boundary between language semantics and backends. LLVM IR is not Laju's language IR.
- No GC, no hidden allocation, no hidden control flow.
- Explicit allocator, alignment, unsafe and FFI boundaries.
- Small core, optional stdlib. `core` must not require allocation.
- Deterministic builds, content-hash incremental cache, lockfile.
- Documentation, changelog, tests and benchmark evidence are Definition of Done.

## Current prototype

Implemented in Go for bootstrap speed and cross-platform CI:

- `internal/lexer`: tokens with line/column.
- `internal/parser`: recursive-descent parser.
- `internal/ast`: functions, statements and expressions.
- `internal/checker`: scalar static types, immutable `let`, mutable `var`, calls and control flow.
- `internal/interp`: correctness oracle only.
- `internal/codegen`: scalar LLVM IR subset.

Not implemented yet: HIR/MIR modules, ownership/borrow checker, slices, structs/enums, generics, modules/packages, object emission, linker driver, stdlib, formatter, LSP, GPU.

## CPU backend

LLVM first for debug and release with different optimization levels. First prove one host target, then Linux x86-64, Windows x86-64, macOS arm64 and Linux arm64 in CI. Cross-platform is claimed only for targets with green CI, ABI tests and artifacts.

Cranelift is a later fast-debug candidate if measurements show LLVM `-O0` plus incremental caching is inadequate.

## GPU backend

Later phase: kernel subset -> typed GPU HIR/MIR -> SPIR-V -> Vulkan compute dispatch. Upload, synchronization and memory residency are explicit. CUDA/PTX and Metal require separate hardware evidence.

## Incremental compilation

Cache key must include compiler version, target, flags, stdlib, dependency hashes and generic instantiations. Start with parse/type cache per module, then codegen cache per function. Interface changes invalidate transitive users.

## Package/build

Planned `laju.toml`, `laju.lock`, and CLI `check`, `build`, `run`, `test`, `fmt`. Start with path dependencies and deterministic lockfile. No registry or arbitrary build scripts before module/ABI stability.
