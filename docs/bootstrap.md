# Bootstrap

Laju is designed to be self-hosted: the compiler source is Laju, and a released Laju compiler builds the next Laju compiler.

## Bootstrap reality

A compiler cannot appear from an empty machine with no executable seed, no machine code, and no operating-system loader. Even full-source bootstrap systems begin with a small auditable seed and then build increasingly capable tools from source. The GNU Guix full-source bootstrap reduced its seed to a tiny hex program and built a chain of assemblers and compilers from there: <https://guix.gnu.org/eo/blog/2023/the-full-source-bootstrap-building-from-source-all-the-way-down/>.

The stage0 approach similarly starts from a small seed, rebuilds the lowest tools, verifies hashes, and then builds higher-level compilers: <https://github.com/oriansj/stage0-posix>.

Laju therefore distinguishes three things:

1. **Repository source:** compiler, runtime, libraries, tests, examples, and benchmarks are Laju.
2. **Seed executable:** a pinned binary outside the repository, recorded by version, source provenance, target, and cryptographic hash.
3. **Self-hosting proof:** successive compiler stages built from the same Laju source produce the same deterministic result.

The stage 0 artifact specification, publication record, and exit gate are defined in [stage0.md](stage0.md). No stage 0 artifact exists yet, so no compiler stage can be built or tested until one is published with its hash and provenance record.

## Stage model

- **Stage 0:** auditable seed executable outside the repository.
- **Stage 1:** seed builds the Laju compiler from Laju source.
- **Stage 2:** stage 1 rebuilds the same compiler source.
- **Stage 3:** stage 2 rebuilds the same compiler source again.

The self-hosting gate passes when stage 2 and stage 3 are byte-identical under the documented reproducible-build environment, pass the full test suite, and compile the benchmark and library suites without another implementation language in the repository.

## Bootstrap subset

The first self-hosted compiler uses a deliberately small subset:

- Modules and functions
- Integers, booleans, bytes, strings, arrays, and slices
- Structs and enums
- `let`, `var`, assignment, `if`/`else`, `while`, `for`, and `return`
- Calls, casts, references, raw pointers inside unsafe code, and foreign-function declarations
- Explicit allocation and file, argument, environment, and process interfaces

Generics, macros, asynchronous code, dynamic dispatch, and the full borrow checker are not required for the first compiler stage and must not block it.

## Provenance rules

- Seed binaries are never committed as unexplained blobs.
- Every seed records version, target, hash, build inputs, and verification procedure.
- Normal development builds use the previous Laju release once self-hosting is proven.
- A change to seed provenance requires documentation and changelog updates.
- Self-hosted means the repository implementation is Laju and the stage gate passes; it does not mean the first executable appeared without a seed.


## Stage model reconciliation

The authoritative chain is audited temporary Seed A, then Stage0 built by
Seed A, then Stage1 built by Stage0, then Stage2 built by Stage1. Stage1 and
Stage2 must be byte-identical, with repeated clean chains and CI without
Seed A before retirement. Older wording that called the seed itself Stage0
or required Stage2 and Stage3 identity is superseded by this reconciliation
and by `docs/seed-manifest.md`.
