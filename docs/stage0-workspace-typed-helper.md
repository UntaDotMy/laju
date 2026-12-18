# Workspace-built general i32 helper with shared body and loop lowering

The experimental workspace Stage 0 builds the [typed helper compiler](../bootstrap/experiments/typed-helper-compiler.laju),
which can produce a complete Linux ELF from a source-defined ordinary
helper and its caller. The helper can have one or two typed immutable
i32 parameters. Its locals, assignments, signed guards, loops and final
return use the same body parser, typed IR, overflow semantics and native
emitter as main rather than a function-specific template.

```laju
struct Data { x: i32, y: i32, pad: u8 }
fn left(s: &Data) i32 { return s.x; }
fn right(s: &Data) i32 { return s.y; }

fn combine(limit: i32, seed: i32) i32 {
    var index: i32 = 0;
    var total: i32 = seed;
    while index < limit {
        total = total + 1;
        index = index + 1;
    }
    return total;
}

fn main() i32 {
    let d: Data = Data {
        y: std::read_stdin_byte(), x: std::read_stdin_byte(), pad: 2
    };
    let a: i32 = left(&d);
    let b: i32 = right(&d);
    return 2 + combine(a, b) - 1;
}
```

The demo consumes stdin in source order y then x. Bytes 06 31 hex cause
the ordinary helper to run 49 iterations and return 55; its caller adds
and subtracts around the actual result, exiting 56. The independently
verified Linux ELF is 4,116 bytes, SHA-256
`4714e17bc5c13ecf2ddc39750d03b4dd1fa959558ffbfff012eaf19bf66a3e7d`.

## Typed control and ABI

- A full validated unit may contain at most one ordinary helper, selected
  by its actual LDT1 i32 signature, and the existing zero-argument main
  and readonly nominal-reader definitions. The helper name and order
  among functions are source-derived. Its formal child rows establish
  the initial immutable slots. It can return the entire signed i32 range;
  only the final program status is constrained to [0,255]. Arithmetic
  overflow during either body immediately exits 101. Bare helper
  recursion, other helper-to-helper calls, mixed/aggregate parameters,
  and unbound or arbitrary call expressions as arguments are outside
  the profile. Main calls the helper with one or two already-initialized
  i32 local names. Its readonly reader calls are unchanged.
- Main and helper use disjoint validated 80-row IR tapes; their local
  slots and control-flow bounds are independently sealed. The IR scalar
  call row contains ordered local-slot indices, not values or byte
  addresses chosen by the host. The loader copies the main's record to
  the aligned stack before ordered stdin reads. At the generated call
  the caller loads EDI (and ESI for arity two). The independent helper
  frame saves R15, stores parameters to its slots and returns EAX after
  restoring the caller's accumulator. A parsed helper's conditional and
  while successors are local to that function. ELF code/data boundaries
  are validated before any stdout is written. Bytes emit in RX and data
  in R--; the stack is non-executable.
- When no ordinary helper exists, the same earlier 20-byte body cells
  remain byte-identical. An ordinary helper uses 32-byte cells to fit
  two argument loads and a direct CALL followed by checked arithmetic.
  This is a separate isolated compiler; prior outputs and frozen sources
  have not been modified. The inherited primitive/name lexer permits
  some type-spelled identifiers; this proof does not define a final
  identifier grammar.

## Offline verification

Verification on Linux x86-64 used an approved local development seed,
GNU binutils and a private replay harness. Inputs pin canonical
development commit `3cf259d98b3ecdc274068739521e0242530ca0a2`, the
[workspace source patch](../bootstrap/experiments/stage0-byte-workspace.patch)
and [the earlier loop profile](stage0-workspace-typed-loop.md).
The builder, test harness and generated executables are not included.

Two empty-workdir builds through the exact workspace compiler produce
53,279-byte Linux ELFs with SHA-256
`45469e98bce3ed2899a26f7a9e178c0a4a4625ccbc972a45158781de6cb97bde`.
Independent GNU assembly checks complete native text and C layout checks
the literal and input plan before any emitted fixture runs. Verified
30 complete helper ELFs, 570 real pipe/read/EOF/error behaviors, 27 direct
original Laju scalar comparisons, 63 byte-identical prior outputs and
25 atomic negatives. Covers one/two parameters, swapped arguments,
immutable formal rejection, helper overflow/negative or large return,
caller accumulator preservation, helper declaration order, multi-call
main, and exactly 80 helper rows.

## Stage 0 to Stage 1 scope

This proves that source-defined typed functions can share a real native
local/loop IR across more than one body, including a runtime parameter
boundary. It does not compile itself or the canonical compiler. Practical
next boundaries are a generalized function/frame table for multiple
helpers, checked address/slice operands and mutable record stores, then
programs that exercise actual token/source workspace state. At 57,980
source bytes and all 64 non-main helper slots used, the frozen Stage 0
limits favor further reuse or a separately checked staged split, not
more function-specific templates. No workflow or deployment changes. Native target: Linux x86-64 only, using the
[x86-64 System V psABI](https://gitlab.com/x86-psABIs/x86-64-ABI/-/blob/master/x86-64-ABI/low-level-sys-info.tex).
