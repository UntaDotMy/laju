# Bootstrap

Laju is designed to be self-hosted: the compiler source is Laju, and a released Laju compiler builds the next Laju compiler.

## Bootstrap reality

A compiler cannot appear from an empty machine with no executable seed, no machine code, and no operating-system loader. Even full-source bootstrap systems begin with a small auditable seed and then build increasingly capable tools from source. The GNU Guix full-source bootstrap reduced its seed to a tiny hex program and built a chain of assemblers and compilers from there: <https://guix.gnu.org/eo/blog/2023/the-full-source-bootstrap-building-from-source-all-the-way-down/>.

The stage0 approach similarly starts from a small seed, rebuilds the lowest tools, verifies hashes, and then builds higher-level compilers: <https://github.com/oriansj/stage0-posix>.

Laju therefore distinguishes three things:

1. **Repository source:** compiler, runtime, libraries, tests, examples, and benchmarks are Laju.
2. **Seed executable:** a pinned binary outside the repository, recorded by version, source provenance, target, and cryptographic hash.
3. **Self-hosting proof:** successive compiler stages built from the same Laju source produce the same deterministic result.

The Stage 0 artifact specification and release gate are in
[stage0.md](stage0.md) and [seed-manifest.md](seed-manifest.md). No
qualified public binary has been released. A development compiler has
been built from the complete Stage 0 source on Linux and has emitted
programs that run; see [the Linux build evidence](stage0-linux-build-evidence.md).
The formal published-artifact and exit-42 gates remain open; local results
do not qualify the seed, the release, or self-hosting.
The [hosted buffer boundary](stage0-hosted-buffer.md) describes how an
already-capable predecessor can call the unmodified Linux source core
and what still blocks a native check of that adapter.

## Stage model

- **Seed A:** audited temporary executable used to start the chain.
- **Stage 0:** the compiler built by Seed A from pinned Laju source.
- **Stage 1:** the next compiler built by Stage 0 from Laju compiler source.
- **Stage 2:** Stage 1 builds that same compiler source again.

Self-hosting requires repeatable clean chains, byte-identical Stage 1 and
Stage 2 artifacts and the CI gates in [seed-manifest.md](seed-manifest.md).
The Linux development compiler described above does not yet accept its own
source and does not meet that gate.

## Shared frontend bootstrap milestone

The existing lexer and arena parser are Laju source, but the shared
entry point does not yet run them as a pipeline. The Linux Stage 0
build above and standalone lexer experiments are separate evidence.
This is a development milestone, not an install or build guide.

1. First build the unchanged [token module](../src/compiler/token.laju)
   with the [token span fixture](../tests/shared-frontend/token-span.laju)
   using a pinned compiler. `token_end` returns the exclusive byte offset
   `start + len`. The fixture expects `2` for the first keyword, `22` for
   the identifier at byte 17 and `22` for the empty end token at byte 22.
   Run the resulting program and require exit status `0`. Status `1`, `2`
   or `3` identifies the first mismatching case in that order. This step
   tests the token module in isolation; its execution remains pending.
2. Then connect the existing [lexer](../src/compiler/lexer.laju) to the
   [parser](../src/compiler/parser.laju) over the same source bytes. To
   build these modules unchanged, the build must resolve their imports
   and support the actual `Vec` arenas, `Result` values, and typed token
   slices at their interfaces. From a clean, pinned build, pass the
   lexer's real token output to the parser for an ordinary fixture such
   as [exit42](../tests/exit42.laju). Check the enclosing function and
   return nodes, their source anchors, and the end-of-input token.
   A hand-built token list or a separate recognizer does not close
   this gate.

Passing this milestone would verify only the shared frontend for the
tested inputs. It would not change the frozen Stage 0 subset, verify
lowering or code generation, or establish self-hosting.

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
