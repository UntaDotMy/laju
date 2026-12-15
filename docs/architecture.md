# Architecture

Laju owns its complete compiler pipeline:

```text
Laju source
  -> lexer
  -> parser and syntax tree
  -> name resolution and type checking
  -> ownership, initialization, and bounds analysis
  -> typed intermediate representation
  -> optimization
  -> native code generation
  -> object writing
  -> linking
  -> executable or library
```

No other programming language is used for the compiler, runtime, libraries, tests, examples, or benchmarks in this repository. Documentation is Markdown and continuous-integration configuration is YAML because those are the formats required by the hosting platform.

## Frontend

The lexer produces tokens with source spans. The parser builds a syntax tree with recoverable diagnostics. Name resolution and type checking produce a typed representation in which every expression, call, field, and generic instantiation has a resolved type.

The checker enforces:

- Immutable `let` and mutable `var` bindings
- Move ownership and reference exclusivity
- Definite initialization
- Slice bounds rules
- Explicit unsafe and foreign-function boundaries
- Target-specific application binary interface rules

## Intermediate representation

LIR is Laju's typed low-level intermediate representation. It represents control flow, calls, memory operations, arithmetic, branches, and returns without depending on an external compiler backend.

Optimization passes operate on LIR and must preserve observable behaviour. Planned passes include constant folding, dead-code elimination, inlining under a measured budget, bounds-check elimination with proof, scalar replacement, and target-specific instruction selection.

## Native code generation

Native code generators are written in Laju. The first vertical slice targets x86-64 Linux. AArch64, Windows x86-64, and macOS AArch64 follow with target-specific instruction selection, register allocation, calling conventions, relocations, debug information, and tests.

Each backend is responsible for:

- Instruction selection and encoding
- Register allocation and spilling
- Stack layout and calling conventions
- Relocations and symbol references
- Position-independent code where required
- Debug and unwind metadata where the platform requires it

## Object files and linking

Object writers and the linker are written in Laju. Planned formats are ELF for Linux, COFF/PE for Windows, and Mach-O for macOS. The linker resolves sections, symbols, relocations, static libraries, dynamic-library imports, entry points, and executable metadata.

Cross-platform support is claimed per target only after the compiler, runtime, libraries, tests, and benchmark suite pass on that target.

## Incremental compilation

Cache keys include compiler version, target, flags, source hashes, library hashes, dependency interfaces, and generic instantiations. Compilation is cached per module first and per function where dependency tracking is precise enough to remain correct.

## Packages

The planned package files are `laju.toml` and `laju.lock`. Initial package support is limited to path dependencies and deterministic lockfiles. A public registry and arbitrary build scripts are deferred until module, application binary interface, and reproducibility rules are stable.

## Current implementation

The repository contains Laju modules for tokens with source spans, a lexer covering identifiers, keywords, integers, strings, comments, and symbols, a structure-validating recursive-descent parser, syntax-tree and diagnostic types, a checker that rejects duplicate functions, unresolved type and expression indices, and programs without `main`, LIR with jump-target validation, x86-64 and AArch64 instruction encoders, an ELF64 header and load-segment writer, linker input validation, a byte-exact ELF64 executable writer composing the header, load segment, and exit sequence for the first vertical slice (see [vertical-slice.md](vertical-slice.md)), and core and standard-library definitions.

These modules define and partially implement the bootstrap subset. They are not yet a distributable compiler: no seed executable exists yet, the parser does not yet build the full syntax tree into arenas, ownership and borrowing checks are not implemented, and no target can yet compile and run a program end to end. Continuous integration currently audits that implementation source is Laju only and that documentation is present; it does not execute the compiler, and no test pass is claimed until a stage can build and run the test programs. The diagnostic contract in `tests/diagnostics/` (see `tests/README.md`) fixes the stable diagnostic codes that name resolution and type checking must emit, with parser recovery and no cascading errors; the current checker layer does not yet emit those codes, and the cases are written, not yet executed.
