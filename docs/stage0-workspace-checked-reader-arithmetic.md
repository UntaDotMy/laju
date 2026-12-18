# Checked i32 expressions over typed readonly record calls

The pinned workspace Stage 0 compiles [this Laju source](../bootstrap/experiments/typed-arithmetic-compiler.laju) into an experimental compiler. That compiler parses a complete nominal record unit, validates
`main`'s real record initializer and native reader bodies, and can now
lower an actual result expression:

```laju
struct Input { padding: u8, x: i32, y: i32, z: i32 }
fn first(obj: &Input) i32 { return obj.x; }
fn middle(r: &Input) i32 { return r.y; }
fn last(part: &Input) i32 { return part.z; }
fn main() i32 {
    let packet: Input = Input {
        z: std::read_stdin_byte(), padding: 128,
        y: 7, x: std::read_stdin_byte()
    };
    return first(&packet) - middle(&packet) - last(&packet);
}
```

The program feeds real bytes into `z` then `x` and computes
`(x - y) - z` from the actual returned register values, not from
initializer literals or host-side evaluation. Byte 6 followed by byte 49
in this example produces exit 36. Only the Linux x86-64 target is tested.

## Boundaries and code generation

- The return grammar is 1–16 direct calls of the already checked readonly
  i32 reader subset, joined by binary `+` / `-` at one precedence level
  and associated left-to-right. Every call must borrow the same active
  local record with compatible nominal `&Record` signature. The caller
  cannot use an unknown, mutable, shadowed or wrong-result function or
  name a different actual argument. No arbitrary literals inside the
  expression, general operators, parentheses, joins, or mutable
  statements are added.
- The parsed body creates ordered typed rows in workspace
  `[126624,126688)`. Each row stores a bounded resolved reader slot and
  operator, after checking formal and result metadata retained from exact
  LDT1 rows. This is the input to code generation, not another metadata
  report, and does not overlap the up-to-32-member input plan, native code
  stash, or declaration rows. The lowering emits direct relocated CALLs
  with the System V pointer argument and keeps the signed accumulator in
  callee-saved R15D. The emitted ADD/SUB is followed immediately by JO to
  an overflow status of 101, so canceled later terms don't mask earlier
  overflow. Only a final i32 in [0,255] becomes a normal Linux exit code;
  all other results also use 101.
- There are independent fixed bounds on expression plan, staging, forward
  branch displacements, record size and I/O count. The compiler validates
  every term and the end of the body before repurposing dead source bytes
  for ELF emission. Old single-call programs take their identical old
  code paths, dynamic or static. Record input initializers are evaluated
  fully in original source order before calls. The arithmetic mode skips
  the read loop if the checked input plan is empty.
- The composition preserves the frozen base; small bracket and byte-copy
  helpers are inlined to fit 64 total source functions including main.
  The next general step is replacing reader-only operands with unified
  typed values (locals, expression results and field accesses) and
  replacing the fixed linear expression tape with common blocks and
  explicit terminators. Mutable local/record/slab writes and branches
  would let a successor use the same validation and emission strategy
  for its own source-processing functions.

This is one runnable expression profile; it is not a self-hosting or
production compiler. No workflow or release behavior changes.

## Offline verification

The Linux x86-64 replay used approved local tooling, GNU binutils and a
private harness. It pins canonical development commit
`3cf259d98b3ecdc274068739521e0242530ca0a2`, the
[workspace source patch](../bootstrap/experiments/stage0-byte-workspace.patch)
and the [prior typed runtime profile](stage0-workspace-runtime-typed-elf.md).
Only reviewed Laju source is distributed; no builder, harness or binaries
are included.

Both fresh producers are 39,339 bytes, SHA-256
`c5219a7002171fe79152d5624b5030daf5303a64e75430012c4d050b39acb271`.
GNU independently checks all executable text, relocations and overflow
target; ctypes checks the full literal and read order before any emitted
ELF is executed. Result: 36 exact arithmetic ELFs, 432 real native
executions, 16 direct original canonical signed arithmetic witnesses,
77 byte-identical earlier ELFs, and 19 no-output malformed/type/cap
rejections. Covers both signed overflow directions for both operators,
overflow before later cancellation, sign cancellation to a valid result,
left association, live stdin, EOF, 16 terms and exact read consumption.
Instruction semantics: [Intel x86-64 Instruction Set Reference](https://cdrdv2-public.intel.com/843829/325383-sdm-vol-2abcd-dec-24.pdf).
