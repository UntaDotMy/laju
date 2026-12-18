# Experimental workspace-built typed local and guarded body lowering

The exact workspace-enabled Stage 0 builds the [typed body compiler](../bootstrap/experiments/typed-body-compiler.laju), which can
compile a second Laju program with a readonly nominal-reader call, ordinary
i32 values, and typed local state. The guarded sample takes two real stdin
bytes into independent record fields, initializes `let`s and a `var`,
performs one signed guarded mutable assignment and one unguarded assignment,
and returns the actual computed Linux status:

```laju
struct Data { x: i32, y: i32, pad: u8 }
fn first(d:&Data) i32 { return d.x; }
fn right(src:&Data) i32 { return src.y; }

fn main() i32 {
    let data: Data = Data {
        y: std::read_stdin_byte(), pad: 95, x: std::read_stdin_byte()
    };
    let limit: i32 = 80;
    let base: i32 = first(&data) - 1;
    var total: i32 = base + right(&data);
    if total > limit { total = total - limit; }
    total = total + base;
    return total;
}
```

For bytes 06 31 hexadecimal it exits 102 (false guard); for 28 45 it
exits 96 (true guard). Inputs are consumed in source initializer order,
so `y` is read before `x`. The sample is 4,116 bytes with SHA-256
`372329425178569b8b3cfca45005a75c973020cae4dd2064852a5f6643cfe5a8`.

## Reusable body plan

- After the already supported source record literal, main may declare up
  to eight scalar locals via explicit `let/var NAME:i32 = expression;`.
  Each binding has an exact source token and slot protected by its
  mutability. A declaration is not in scope in its own initializer.
  Duplicate names, record-binding name collisions, unknown identifiers,
  mutation of `let`, and global calls shadowed by a scalar local fail.
  Only previously bound locals can be loaded or assigned. A declaration
  cannot appear after the statement phase begins. Identifier rules are
  provisional; this profile permits a primitive spelling such as `i32`
  as a local name. This is not canonical name-grammar parity.
- Following the declaration prefix: mutable-local assignments; guarded
  single assignments of the form `if local CMP local { var = expr; }`;
  and one final return. All six signed relations are supported. Expressions
  are left-associated checked i32 `+` / `-` using literals, a local, or a
  source-selected readonly i32 reader call. No else, loops, nested scope
  or parenthesized arithmetic is claimed. Body operands and if/store
  targets are dispatched by compact typed rows, not by author fixture names
  or host-selected constants.
- The body IR stores up to 80 eight-byte rows in a validated child-arena
  tail. Rows select a direct reader slot, local slot load, signed i32
  literal, checked add/subtract, local store, or signed condition with a
  forward IR successor. Only after validating the whole body and exact
  end, the compiler moves rows to the dead source area at 8192 using
  overlap-safe copying; output staging at the dead low source prefix is
  disjoint. Source and token reserve tails, code and symbol staging are
  separate before finalization.
- Linux SysV operand, stack, record-borrow and frame semantics are native.
  Local words are distinct from the ABI record and scratch byte. A false
  signed guard jumps over the entire write RHS, so skipped arithmetic
  cannot overflow. Eager i32 overflow and final invalid status trap 101.
  The executable uses RX text with a separate read-only literal/I/O plan,
  and non-executable stack. Invalid source returns 65 with no output.
  A sink write failure returns 74.

The new profile deliberately uses one common typed body emitter rather than
the earlier specialized encodings. Earlier source, outputs and compiler
artifacts were not altered. The previous one-call compile-time status
shortcut is not carried into this general body path; out-of-range results
are handled by the emitted guard. This is separate local evidence, not a
claim of Stage 1 self-hosting or production readiness.

## Offline verification and first structural blocker

Linux x86-64 replay used an approved local seed, GNU binutils and a private
harness. Inputs pin canonical development commit
`3cf259d98b3ecdc274068739521e0242530ca0a2`, the
[workspace source patch](../bootstrap/experiments/stage0-byte-workspace.patch)
and the [prior arithmetic profile](stage0-workspace-checked-reader-arithmetic.md).
Only the authored Laju compiler source is shipped here, not the seed,
scripts, test harness or generated binaries.

The replay twice builds the exact pinned workspace compiler in empty
working directories, and rebuilds this 42,495-byte producer from Laju
source through that compiler. Its SHA-256 is
`fc7246b2741b1217943bd6854c74423dc205da24bf94423eb03c1bac994fa103`.
Independent GNU assembly checks all startup, branch, call, local/constant
operand and overflow bytes; ctypes checks exact data bytes before native
execution. Result: 34 whole ELF layouts, 646 real Linux runs using pipe,
file, EOF and error, 34 atomic negatives, eight local slots, 80-row IR edge,
and nine matching scenarios against a separate scalar formulation compiled
by the exact original compiler. Exact 65,536-byte source and both overlap
directions of final IR staging are covered by the sample. Instructions:
[Intel x86-64 Instruction Set Reference](https://cdrdv2-public.intel.com/843829/325383-sdm-vol-2abcd-dec-24.pdf).

This producer is already at the original scalar Stage 0 limit of 64
non-main helpers, although 46,083 source bytes is below the 65,536-byte
cap. Scaling should share the typed value/slot/block model across
ordinary helper bodies and promote guard successors to explicit basic
blocks with checked backedges. Add multi-parameter calling, write-through
mutable records, and bounds-checked slice/workspace operands before
expecting to compile the real source-processing helpers. Further
function-specific templates would not address that gap.
