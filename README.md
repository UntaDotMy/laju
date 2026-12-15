# Laju

Laju is an experimental systems programming language led by Joshua for Nasri's company.

Goal: cross-platform native performance, very fast and light compilation, less code, easy to understand, direct CPU/GPU/RAM control, and no hidden wrappers.

Honest status: **prototype frontend only**. Laju does not yet beat Rust, C, C++ or Zig. Those are benchmark targets, not claims. Joshua's verdict is GO for the compiler scaffold and HOLD for performance claims, two simultaneous backends, and GPU in v1.

## Prototype today

- Lexer, recursive-descent parser, AST and static type checker.
- `let` immutable bindings and `var` mutable bindings.
- Scalar functions, calls, `if`/`else`, `while`, arithmetic, comparisons and booleans.
- Interpreter correctness oracle for prototype tests.
- Scalar LLVM IR emission for the CPU subset.
- Cross-platform CI for the Go-hosted prototype compiler.

The interpreter is not the native backend. LLVM IR emission is the first native path; object emission, linking, ownership/borrow checking, slices, stdlib, packages and GPU are later phases.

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

## Run the prototype

Requires Go 1.23 or newer for the bootstrap compiler.

```sh
go test ./...
go run ./cmd/laju check examples/fib.laju
go run ./cmd/laju run examples/fib.laju
go run ./cmd/laju emit-llvm examples/fib.laju
```

## Documentation

- [Research](docs/research.md)
- [Architecture](docs/architecture.md)
- [Language](docs/language.md)
- [Roadmap](docs/roadmap.md)
- [Benchmarks](docs/benchmarks.md)
- [Changelog](CHANGELOG.md)
- [RFCs](rfcs/README.md)

Project lead: Joshua. Owner: Nasri. Documentation department owns registry, changelog and release documentation gates.
