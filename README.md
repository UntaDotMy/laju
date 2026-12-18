# Laju

Laju is an experimental systems programming language designed for native performance, fast compilation, small executables, low memory use, and code that remains easy to read.

The compiler, runtime, core library, standard library, tests, and benchmarks in this repository are written in Laju. The compiler uses its own frontend, typed intermediate representation, native code generators, object writers, and linker.

## Design goals

- Native executables for Linux x86-64 and Windows x64 are the initial release targets. macOS is deferred.
- Fast clean and incremental compilation with a small toolchain.
- Predictable runtime performance without garbage collection or hidden allocation.
- Explicit ownership, borrowing, allocation, alignment, and unsafe boundaries.
- A compact core library and a practical standard library for files, processes, networking, text, collections, time, and concurrency.
- Direct control of CPU, memory layout, and platform interfaces where the target allows it.
- Measured performance claims only. Speed, memory, executable size, compile time, and library quality are benchmarked against established native languages and tools before any comparative claim is made.

## Current status

Laju is in early development. The repository contains the initial language specification, compiler modules including a byte-exact ELF64 executable writer for the first vertical slice, core-library definitions, examples, tests with pinned expected results, benchmark definitions with a harness contract, and design documents. A distributable self-hosted compiler release is not available yet.

Supported targets, performance results, and library coverage will be listed only after reproducible tests and benchmarks pass on each target.

## Toolchain names

**Laju** is the language, **`lajuc`** is the planned compiler command,
and **Jalin** (`jalin`) is the planned project build and dependency tool.
See the [command design](docs/architecture.md#toolchain-commands) for the
distinction. Neither command is currently a public release.

## Example

```laju
fn fib(n: i32) i32 {
    if n < 2 {
        return n;
    }
    return fib(n - 1) + fib(n - 2);
}

fn main() i32 {
    let answer: i32 = fib(10);
    return answer;
}
```

## Repository layout

| Path | Contents |
| --- | --- |
| `src/compiler/` | Lexer, parser, checker, intermediate representation, native code generators, object writers, and linker |
| `src/std/` | Core and standard library |
| `examples/` | Small Laju programs |
| `tests/` | Language and compiler tests |
| `benchmarks/` | Benchmark programs and methodology |
| `docs/` | Language, architecture, bootstrap, research, roadmap, and benchmark documentation |
| `rfcs/` | Design proposals and accepted design records |

## Documentation

Start with the [documentation index](docs/README.md), [first source tutorial](docs/start-here.md), or [A–Z coverage and status matrix](docs/documentation-coverage.md). The [platform table](docs/platform-support.md) separates native experiments, cross-target evidence, and public support.

See [Contributing](CONTRIBUTING.md), [development and release gates](docs/release-gates.md), [RFCs](rfcs/README.md), and the [changelog](CHANGELOG.md) for changes and evidence.

## License

Laju is available under the [MIT License](LICENSE).
