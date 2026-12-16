# Stage 0 freeze: syntax subset, ABI, LIR, seed manifest

This document freezes the exact contract the stage 0 seed must satisfy.
Changes after this freeze require a new version of this document and a
new seed manifest; silent drift between seed, subset, and compiler
source is a release-blocking defect.

## 1. Frozen syntax subset (bootstrap subset v1)

The seed accepts exactly the following and rejects everything else with
a diagnostic (stable code, span, why, help). No silent miscompilation.

- One module per file. Items: `pub fn`, `fn`, `struct`, `enum`, `const`.
- Functions: explicit parameter types, explicit return type or none.
  No generics, no macros, no async, no closures, no dynamic dispatch.
- Bindings: `let` immutable, `var` mutable, assignment to `var` and to
  fields/indexes of mutable places. Local inference only for integer
  literals with an unambiguous expected type.
- Types: `i8 i16 i32 i64`, `u8 u16 u32 u64`, `usize`, `bool`, `u8`
  slices `&[u8]`, mutable slices `&mut [u8]`, fixed arrays `[T; N]`,
  structs, enums with payloads, `&T`, `&mut T`, raw pointers `*T`
  inside `unsafe` blocks only. No floats in subset v1.
- Control flow: `if`/`else` as statement and expression, `while`,
  `for i in a..b`, `match` on enums and integers, `return`, `break`,
  `continue`. No exceptions; errors are enum values.
- Expressions: integer/bool/string literals, calls, field access,
  index with bounds check, casts `as`, references `&`/`&mut`,
  dereference in `unsafe`, arithmetic `+ - * / %`, comparison,
  short-circuit `&& || !`. Integer overflow traps in debug, wraps only
  via explicit `wrapping_*` library calls.
- Allocation: explicit allocator parameter; no hidden allocation, no
  garbage collector, no reference counting.
- Host interface (Linux x86-64): arguments, environment, file
  read/write, process exit — through documented `std` calls only.

Out of subset v1: generics, traits, macros, async, floats, closures,
pattern guards, string interpolation, modules beyond one file.

## 2. Frozen ABI (Linux x86-64, System V AMD64)

- Integer/pointer arguments: `rdi rsi rdx rcx r8 r9`, then stack.
  Return: `rax` (second word `rdx` for slices: pointer in `rax`,
  length in `rdx`).
- Callee-saved: `rbx rbp r12-r15`. Stack 16-byte aligned before `call`.
- Structs larger than 16 bytes or containing slices pass by hidden
  pointer; enums are tag (`u32`) plus payload, layout documented per
  type in the object writer.
- Entry: `_start` receives `argc`/`argv`/`envp` from the kernel stack,
  calls `main`, exits with `main` return value masked to `0..=255`
  by the kernel. Exit codes outside `0..=255` are rejected at compile
  time when constant.
- No dynamic linking, no interpreter, no libc dependency in subset v1
  output: direct syscalls only.

## 3. Frozen LIR v1

Typed, three-address, basic blocks with explicit terminators. The seed
and stage 1 must agree on these operations; new operations require a
LIR version bump.

- Constants: `ConstI64`, `ConstBool`, `ConstBytes` (rodata reference).
- Locals: `LoadLocal`, `StoreLocal`, `AddrLocal`.
- Arithmetic: `Add Sub Mul Div Rem`, comparisons `CmpEq CmpNe CmpLt
  CmpLe`, bitwise `And Or Xor Shl Shr`.
- Memory: `Load`, `Store`, `BoundsCheck` (trap on failure).
- Control: `Call`, `Return`, `Jump`, `Branch`, `Switch` (enum tag).
- Every block ends with exactly one terminator; jump targets are block
  identifiers validated before code generation.

Note: the current `src/compiler/lir.laju` is a pre-freeze sketch
(stack-style ops, no blocks). Aligning it to LIR v1 is the first
implementation task after this freeze; the sketch is not the contract.

## 4. Seed manifest (required before any stage 1 build)

Every published seed artifact ships a manifest recording:

| Field | Requirement |
| --- | --- |
| `seed_version` | Immutable, never replaced in place |
| `target` | Host and target triple |
| `sha256` | Hash of exact artifact bytes |
| `subset_version` | Bootstrap subset version accepted (v1 above) |
| `lir_version` | LIR version emitted (v1 above) |
| `abi_version` | ABI version targeted (v1 above) |
| `provenance` | How the bytes were produced, auditable |
| `byte_audit` | Inspection method and result |
| `verification` | Commands and expected outputs, including exit42 |

## 5. Exit42 acceptance (first gate)

1. Input `tests/exit42.laju` (`fn main() i32 { return 42; }`).
2. Seed emits exactly the 132 golden bytes in
   [vertical-slice.md](vertical-slice.md), SHA-256
   `de7c40a2373b1f7e6c4a42113cea1a4c3d2f19aabd9ce559cb535c70e0453179`.
3. The emitted file is executable and exits with status 42 on
   Linux x86-64.
4. Any byte difference fails the gate; the manifest verification record
   must show the hash match before stage 1 work begins.

## Status

Frozen as a contract. No seed artifact exists yet, so no execution,
self-hosting, or performance claim is made. Next implementation tasks,
in order: align `lir.laju` to LIR v1, lexer/parser/checker for subset
v1 only, x86-64 codegen for LIR v1, ELF writer reuse, seed manifest
tooling, exit42 gate in CI.

## Amendments after senior review (v1.1)

### Syntax and semantics closure

- Scope is lexical; declarations are visible from their point of
  declaration, except functions and types, which may be forward
  referenced within the module. No shadowing of an outer binding in
  the same function.
- Literals: decimal and `0x` integers with optional type suffix,
  `true`/`false`, byte literals `b'x'`, string literals are `&[u8]`
  in read-only data, array literals `[a, b, c]`.
- Struct construction `Point { x: 1, y: 2 }`, field access `p.x`,
  enum construction `Shape::Circle(r)`, `match` must be exhaustive.
- Indexing `s[i]` bounds-checks and traps on failure; slicing
  `s[a..b]` bounds-checks both ends. Casts are explicit `as` and only
  between integer types, `bool` to integer, and pointer/integer inside
  `unsafe`. `sizeof(T)` and `alignof(T)` are compile-time constants.
- Allocator API: `alloc(allocator, size, align) -> *u8` returns null
  on failure; the caller must check. `free(allocator, ptr, size,
  align)`. No other allocation path exists in subset v1.
- Traps: overflow, division by zero, and bounds failure terminate the
  process with exit status 101 and no unwinding.

### LIR v1 closure

- Values are SSA within a block; mutable locals live in explicit stack
  slots (`AddrLocal`, `Load`, `Store`). Globals are named rodata or
  bss symbols with documented layout.
- Field offsets are computed by the documented layout rules (fields in
  declaration order, natural alignment, tail padding to alignment).
- Casts are explicit LIR ops: `Sext`, `Zext`, `Trunc`. Division and
  shifts are signedness-explicit: `DivS DivU RemS RemU Shl ShrS ShrU`.
- `Trap` is a terminator. `Call` carries the full signature; argument
  and return classification follows the ABI section.

### ABI corrections

- The hidden pointer is for large aggregate **return** values (passed
  as the first argument in `rdi`, shifting other arguments). Large
  aggregate arguments are passed on the stack. Aggregates up to 16
  bytes are classified per eightbyte (integer class only in subset v1,
  since there are no floats) and passed in registers when available.
- Slice return: pointer in `rax`, length in `rdx`. Slice argument:
  pointer and length as two consecutive integer arguments.
- Linux syscalls use `rax` for the number and `rdi rsi rdx r10 r8 r9`
  for arguments, and clobber `rcx` and `r11`. This differs from the
  function ABI and codegen must model it.
- `_start` reads `argc` at `[rsp]`, `argv` at `[rsp+8]`, `envp` after
  the null terminator, aligns the stack, calls `main(argc, argv, envp)`,
  and exits via syscall 60 with the returned status.

### Manifest and gate closure

- The manifest records the full 64-digit SHA-256 and repeatable
  verification commands. The exit42 gate checks file length (132
  bytes), full hash, byte-for-byte diff against the golden sequence,
  and exit status 42. Seed absence keeps the gate unpassed; no claim
  is made until a seed exists and passes.

### Enum layout closure

- Tag is `u32` at offset 0; variant tag values are assigned in
  declaration order starting at 0. No niche optimization in subset v1.
- Payload offset is `align_up(4, max payload alignment)`. Enum
  alignment is `max(4, max payload alignment)`. Enum size is
  `align_up(payload_offset + max payload size, enum alignment)`.
- A unit variant has payload size 0. `sizeof`/`alignof` and aggregate
  ABI classification use exactly these values; padding bytes are
  unspecified and must not be read.

## Amendments after golden-byte audit (v1.2)

### Golden digest correction

The 132 golden bytes and their layout are unchanged. The digest
recorded in v1.1 was incorrect, and the repository audit only searched
for that recorded string instead of recomputing the digest. The
correct SHA-256 of the golden bytes in
[vertical-slice.md](vertical-slice.md) is
`de7c40a2373b1f7e6c4a42113cea1a4c3d2f19aabd9ce559cb535c70e0453179`.
Continuous integration must extract the golden-byte block, require
exactly 264 hexadecimal digits (132 bytes), recompute SHA-256, require
the final 12 bytes to be `b83c000000bf2a0000000f05`, and require the
recomputed digest to match the vertical-slice document, this freeze,
and the CI pin. A grep-only check is not acceptance evidence.

### Semantic checker contract

- Type and value namespaces are separate. Scopes are lexical blocks;
  shadowing is controlled by the frozen scope rules, and every
  resolved name carries a stable definition identifier before type
  checking.
- Types are exact. There is no implicit numeric conversion; casts are
  explicit and follow the frozen cast rules.
- The exit42 slice entry point is exactly `fn main() i32`.
- Definite initialization, move and use-after-move, and borrow
  conflicts are checked before code generation.
- Diagnostics carry a stable code, source span, label, reason, and
  fix guidance where a mechanical fix exists. Recovery must not
  cascade into misleading secondary errors.
- Any error prevents executable output. Warning behaviour and
  deny-warnings behaviour must be explicit in the driver contract.
- Cases under `tests/diagnostics/` remain written, not executed,
  until a pinned seed or compiler stage runs them. Their presence in
  CI is a contract audit, not execution evidence.

### Seed exit42 gate status

The gate remains unpassed. It passes only when a pinned seed exists,
accepts `tests/exit42.laju`, emits exactly the 132 golden bytes with
the corrected digest above, produces an empty byte-for-byte diff, the
emitted file exits with status 42 on Linux x86-64, and the manifest
records version, target, full SHA-256, subset/LIR/ABI versions,
provenance, byte audit, and verification commands. Correcting the
digest does not prove self-hosting, cross-platform support, speed,
memory use, or executable size.

