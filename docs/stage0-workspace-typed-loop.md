# Workspace-built signed while blocks and checked backedges

The experimental workspace-enabled Stage 0 builds the [loop compiler source](../bootstrap/experiments/typed-loop-compiler.laju), extending the validated local body profile with an actual while loop.
The loop condition is reevaluated from live scalar slots and its body uses
the same checked value and store IR as ordinary statements:

```laju
struct Data { x: i32, y: i32, pad: u8 }
fn first(d: &Data) i32 { return d.x; }
fn right(src: &Data) i32 { return src.y; }

fn main() i32 {
    let data: Data = Data {
        y: std::read_stdin_byte(), pad: 95, x: std::read_stdin_byte()
    };
    let limit: i32 = first(&data);
    let one: i32 = 1;
    var index: i32 = 0;
    var total: i32 = right(&data);
    while index < limit {
        total = total + one;
        index = index + one;
    }
    return total;
}
```

The input read order is y then x. For bytes 06 31 hex, the loop
executes 49 times and returns 55. The 4,116-byte fixture digest is
`5912379df7bb6c82c83b522ae42afe676be6210bc075fefb273b78e6102aa322`.

## Lowering and boundaries

- A leading typed local declaration phase (up to eight i32 variables) is
  followed by assignments, if/while blocks and one top-level return.
  Guards compare initialized i32 locals using all six signed relations.
  Nested blocks (up to eight frames) share the same statement parser.
  Blocks may contain assignments and other blocks, but no declarations,
  break/continue, return, or else.
- The 80-row typed body IR uses source-bound operands, stores, signed
  conditional branches and a separate backedge instruction. The parser
  stack retains each condition row. Closing an if patches a forward false
  successor; closing a while additionally appends a backedge to the exact
  condition row. There is no synthetic compiled loop fuel. The finite
  replay programs are separately bounded in the test model.
- Before reusing the dead source area or emitting bytes, the compiler
  checks operand indices, local and reader slots and instruction modes.
  A signed condition jump must point strictly forward into the body; a
  backedge must point backwards to a condition whose false successor
  is exactly the row after that backedge. Fixed 20-byte cells and the row
  bound keep signed rel32 in proven range. Native code uses inverse signed
  conditional rel32, real negative rel32 JMP, ABI-aligned record/local
  storage, and checked ADD/SUB. Early overflow returns status 101 rather
  than allowing another iteration. Valid status-only results are 0–255.
- The block stack uses `[126912,126976)`, disjoint from the live metadata
  rows. The 80 body rows are beyond the allocated child rows and are
  copied from the validated tail after parsing finishes. Inlining the
  one-use startup emitter frees a slot for the new seal, with the unchanged
  scalar Stage 0 cap of 64 helpers. This source is 50,461 bytes. Both
  workspace-built compilers are 46,410 bytes, SHA-256
  `81aa1c03e6af3397142647ef83827f761412d60561044ad7946b2a1abc536e52`.
  Earlier profiles and seed are untouched. All 34 prior body fixture
  outputs stay byte-identical under this additive profile.

## Offline verification and next gate

Linux x86-64 verification used an approved local seed, GNU binutils and a
private replay harness. It pins canonical development commit
`3cf259d98b3ecdc274068739521e0242530ca0a2`, the
[workspace source patch](../bootstrap/experiments/stage0-byte-workspace.patch)
and the [prior typed body profile](stage0-workspace-typed-body.md).
No seed, test harness or generated executable is distributed here.

Replay: 29 whole GNU text/C layout ELF comparisons before execution,
551 real pipe/seekable/EOF/error executions, 36 original scalar compiler
stream comparisons, 34 byte-identical earlier ELFs, 24 atomic invalid
source cases, and six test-only corrupt CFG/operand plans rejected by
the unchanged seal. Includes early signed ADD/SUB overflow, exact 80-row
and eight-frame limits, nesting, empty false loops, signed relational
variants, no-output late failure, and exact maximum source length.

This is a bootstrap gate, not general self-hosting or a finished platform
compiler. Next: reuse this IR for ordinary typed helper bodies (including
parameter storage), then add checked byte/slice storage and mutable record
operations. That needs a helper-cap design decision or compact shared
lowering, not more syntax-specific code. Windows, phone, WebAssembly and
full Stage 1 are not verified.
