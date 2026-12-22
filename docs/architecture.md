# Architecture

The intended Laju toolchain owns its complete compiler pipeline:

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

The intended checker responsibilities include:

- Immutable `let` and mutable `var` bindings
- Move ownership and reference exclusivity
- Definite initialization
- Slice bounds rules
- Explicit unsafe and foreign-function boundaries
- Target-specific application binary interface rules

The current [checker](../src/compiler/checker.laju) is scoped to the
executable subset. The broader ownership, borrowing, initialization and
bounds analyses are not claimed for it.

## Intermediate representation

LIR is Laju's typed low-level intermediate representation. It represents control flow, calls, memory operations, arithmetic, branches, and returns without depending on an external compiler backend.

The intended optimization passes operate on LIR and must preserve observable behaviour. Planned passes include constant folding, dead-code elimination, inlining under a measured budget, bounds-check elimination with proof, scalar replacement, and target-specific instruction selection.

### Unreachable-function elimination

Validate the full source unit, including bodies that may later be omitted,
before selecting code to publish. For a closed executable, start from its
entry and every other externally reachable root, including exports and
callbacks, then follow resolved references. Preserve every possible target
of an indirect or address-taken reference, and defer pruning if those
targets cannot be bounded soundly. For example, a [Win32 dialog procedure](https://learn.microsoft.com/en-us/windows/win32/api/winuser/nc-winuser-dlgproc)
is supplied to the OS as a callback, so a call-only walk from the image
entry is insufficient. [Microsoft's linker documentation](https://learn.microsoft.com/en-us/cpp/build/reference/opt-optimizations)
is a reference for packaged code/data elimination, not evidence that
Laju uses that linker or implements its optimizations.

Before making an optimization available, require a pinned reproducible
compiler, independent checks of all affected references and load/unwind
metadata, exact observable behavior and diagnostics, and rollback to
the unoptimized baseline. Use real workloads and report executable size
separately from compiler size, build cost, runtime and installed size
under the [benchmark policy](benchmarks.md). A smaller experimental
executable is not a supported target or a speed result.

## Native code generation

Native code generators are written in Laju. The first vertical slice targets Linux x86-64. The first release scope includes Linux x86-64 and Windows x64; neither is yet a supported public toolchain. Other CPU/OS pairs require separate native qualification. Desktop macOS remains deferred. See [platform evidence](platform-support.md).

Each backend is responsible for:

- Instruction selection and encoding
- Register allocation and spilling
- Stack layout and calling conventions
- Relocations and symbol references
- Position-independent code where required
- Debug and unwind metadata where the platform requires it

For a constant `i32` return, the [AArch64 encoder](../src/compiler/codegen_arm64.laju)
uses `MOVZ` for the low 16 bits and `MOVK` when the upper half is nonzero.
Including `RET`, the body occupies 8 bytes for 0 through 65,535 and 12 bytes
for every other `i32`. Use the emitted length for layout. The
[byte fixture](../tests/arm64-return-i32/README.md) covers both forms.

## Object files and linking

Object writers and linker components are written in Laju. Planned formats
are ELF for Linux, COFF/PE for Windows, and Mach-O for macOS. The current
[linker input validation](../src/compiler/linker.laju) checks parts of the
format and entry contract. Section layout, symbol and relocation
resolution, library/import handling and writing a general executable
are planned stages, not a supported general linker.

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

These repository modules are not yet a distributable toolchain. The
bounded [console calculator profile](dual-platform-calculator-proof.md)
and [two-module source example](two-module-call-proof.md) provide scoped
native evidence, not validation of the main compiler entry or complete
ownership/borrowing support. There is no published, accepted bootstrap
seed or reproducible public installation. The [formal bootstrap and
self-hosting gates](seed-manifest.md) are separate from native experiments.

Ordinary continuous integration audits source, documentation, diagnostic
contracts, and golden bytes; it does not build and run a qualified
compiler. Do not infer diagnostics coverage beyond the exact executed
profile or promote a passing platform audit to a native toolchain test.
