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

## Toolchain commands

**Laju** is the language. **`lajuc`** is the direct compiler driver.
**Jalin** (`jalin`) is the project tool. It reads the project manifest
and lockfile, resolves configured dependencies, and invokes a selected,
pinned `lajuc` to build. The compiler does not discover the project,
change the lockfile, or fetch dependencies on its own.

The planned command surface separates direct compiler inputs from a
project build:

```text
lajuc main.laju -o app
jalin lock
jalin build
```

The former compiles an explicit source entry with an explicit output;
the latter commands work from a project directory. Updating a lockfile
is explicit: `jalin build` verifies the lock and must not silently change
it. These are proposed toolchain interfaces, not install instructions or
a claim that a public release exists.

## Packages

The planned package files are `laju.toml` and `laju.lock`. Initial package support is limited to path dependencies and deterministic lockfiles. A public registry and arbitrary build scripts are deferred until module, application binary interface, and reproducibility rules are stable.

## Current implementation

The repository contains Laju modules for tokens with source spans, a lexer,
an arena parser with recoverable diagnostics, structured diagnostic codes,
name resolution and exact type checking for the executable slice, typed
LIR v1 basic blocks with SSA validation, lowering for scalar expressions,
bindings, calls, branches, loops, and returns, x86-64 and AArch64
instruction encoders, an ELF64 writer, linker input validation, a byte-exact
ELF64 executable writer for the first vertical slice, and core and
standard-library definitions. The slice boundary is specified in
[execution-slice.md](execution-slice.md), and the seed contract is specified
in [seed-manifest.md](seed-manifest.md).

These modules are not yet a distributable compiler: no seed executable
exists, ownership and borrowing checks are not implemented, and no target
can yet compile and run a program end to end. Continuous integration audits
source, documentation, diagnostic contract presence, and the golden-byte
digest; it does not execute the compiler. The diagnostic cases remain
written, not executed, until a pinned compiler stage runs them.
