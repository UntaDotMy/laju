# Stage0-to-Stage1 source closure: current blockers

A Stage0-to-Stage1 proof needs Stage0 to compile an explicitly pinned
**successor** compiler from Laju source. It does not require Stage0 to
compile its own implementation. The standalone emitter and its scratch
seed adapter are prototypes, not a qualified chain.

## Exact baseline and first blockers

The maintained base is `12a31506696b42ac1a35750184fd243f47652d08`,
source SHA-256
`39a22b833b6d2382f6212d43d80105accfc60df8fab20bb8c1a4b1e3c5db0303`,
native Linux image SHA-256
`cfbbf3d7f6d8bc86bff2c669877f1917722b7c731b97e76642e696360aa2e598`.
On one Linux worker, the exact native baseline and array follow-up
accepted bare scalar `fn main() i32 { return 42; }` and rejected these
actual source units without output (status 65):

| Source unit | First unsupported construct | Dependencies encountered later |
| --- | --- | --- |
| `src/compiler/main.laju` | `pub enum Stage` at line 7; even `pub fn` is not accepted | `usize`, statement `if`, host driver not wired |
| `src/compiler/lexer.laju` | `use diagnostics::{LexError, Span}` at line 1 | `u8`, `usize`, typed `bool` and short-circuit conditions, borrowed byte slices, `Vec<Token>`, `Result`, typed token records |
| `src/compiler/parser.laju`, `checker.laju`, `lower.laju` | Imports at line 1 | Struct/enum arenas, variant matching, mutable borrows, many-argument calls, generic results/diagnostics, typed LIR |
| `src/compiler/codegen_x64.laju` | `pub fn` at line 4; also `u32` and `&mut Vec<u8>` in that signature | Explicit casts, bit operations, mutable code buffer |
| `src/compiler/object.laju`, `linker.laju` | Imports at lines 4 and 1 | Typed/mutable buffers, aggregate parameters/results, symbol/layout resolution |
| `src/std/core.laju` | `pub enum Option<T>` at line 3 | Generic standard-library types are outside frozen Stage0 v1 |
| Pinned `bootstrap/stage0.laju` | `struct Build` at line 3 | Struct fields, slice parameters, casts, boolean expressions, forward calls, and an exported compile entry instead of standalone main |

Isolated `pub`, imports, enum, struct, generic parameters, borrowed slices,
`u8` and `bool` locals, statement `if`, a three-argument helper, forward
calls, and recursion also rejected. These are grammar/ABI boundaries,
not evidence of later check or code generation for the full modules.
The `src/compiler` sources alone total 172,619 bytes at the pinned tree;
a naïve concatenation exceeds the standalone 64 KiB input bound before
adding a driver. The current `main` reports pipeline shape and does not
invoke the actual pipeline. The existing linker checks formats and entry
presence and returns total text bytes; it is not a complete link path.

## Small successor component proved

`components/tokenize-expr.laju` uses the new bounded `[i32; 32]` buffer to
hold an entire lexeme before writing its token record. The predecessor
rejects this source. The array compiler builds a real 3,457-byte Linux
ELF from it; native executions match a separate scanner across ASCII,
varied streams, exact limits, unknown bytes and I/O errors. It reads
arbitrary stdin, not fixture-specific source names or bytes.
The supported records are ASCII identifiers, decimal integer strings,
and single-character `() + - * / ; =` punctuation; ASCII whitespace
is skipped. It is not a parser, does not handle comments or string
tokens, and does not emit machine code. A token over 32 bytes or an
unknown byte exits 65, retaining completed earlier records but not an
incomplete rejected lexeme. I/O errors exit 74.

For example, piping `sum_2 = (40 + 2);` into the emitted component
produces records `id:sum_2`, `sym:=`, `sym:(`, `int:40`, `sym:+`,
`int:2`, `sym:)` and `sym:;` on separate lines.

## Second-generation follow-on

The later [expression successor](expression-successor.md) uses a bounded
postfix arena and its own x86-64/ELF writer. The host compiler adds typed
conditional update blocks so that the parser can update state naturally.
It progressed from constant-expression programs to local bindings,
assignments, one signed loop, and up to four preceding typed helpers.
The second fixed array in the host compiler lets the successor keep a
symbol table independently of the postfix arena. The emitted local
loads, stores, jumps and direct calls execute natively. Helpers accept
at most two i32 parameters and one terminal return, not the production
module graph. This does not prove a Stage1 build.

## Next implementable sequence

1. Pin the intended one-module successor source before adding broader features.
   The current parser and ELF emitter establish a bounded expression/binding
   pilot. Extend it toward that source, preserving checked spans or token
   records, stable diagnostics, native execution, and exact old exits
   without identifying individual fixtures.
2. Add the smallest frozen primitives this next source actually needs:
   typed `u8`/`usize` and explicit conversion, multiple or caller-owned
   bounded arenas, then slice/reference and wider/forward call ABI.
   Implement exact bound and borrow/ownership checks before code
   generation; add stable diagnostic codes, spans and state-reset
   tests. Package a monomorphic bootstrap unit instead of expecting
   the frozen one-module Seed A to accept unrestricted imports,
   generics and growing vectors as-is.
3. Wire the native source-to-output driver and complete typed
   lowering and byte/object emission against the actual selected
   bootstrap source and frozen subset. Prove the intended successor
   build, then the deterministic multi-stage/independent-workspace
   checks and normal CI without Seed A. Separately follow the existing
   qualified-seed provenance and worker gates. No gate is satisfied by
   this component test alone.
