# SBV1: isolated typed scalar frontend and validating ELF backend

**Scoped Linux x86-64 bootstrap evidence, not self-hosting.** The frozen workspace-enabled Stage 0 builds the
[Laju frontend](../bootstrap/experiments/scalar-sbv1-frontend.laju) and
[Laju backend](../bootstrap/experiments/scalar-sbv1-backend.laju) directly
from source with the existing per-program construction limit. The
[previous first-literal compiler](stage0-first-literal-call.md) remains unchanged. This proof is a separate pair
of programs; it is not the default compiler or a substitute that
silently drops other known syntax.

| Stage | Source size | Stage 0 generated ELF size |
|---|---:|---:|
| Laju source frontend | 42,255 B | 49,640 B |
| Laju sealed-wire ELF backend | 13,985 B | 18,982 B |
| Earlier combined first-literal producer (reference only) | 53,555 B | 64,713 B |

The two separate ELF images sum to 68,622 bytes, but neither crosses
the same per-program 64,768-byte maximum. This is legitimate
architectural headroom, not a claim that a combined image shrank.
The frontend implements a gated scalar projection (ordinary i32,
locals and assignments, signed comparisons, guarded statements and
while, checked ±, statically resolved earlier ordinary helper calls).
One first literal actual with a previously bound optional second
slot remains admitted. This profile deliberately excludes record
declarations/state/borrow paths and inline conditional values,
including in local initializers. The declaring frontend verifies
scope, mutability, and lookup against actual source declarations.

## Wire version and admitted layout

Little-endian, exact EOF and no implicit padding:

1. 16-byte header: four magic bytes `SBV1`, u32 version exactly 1,
   u32 body count 1–17 (entry plus at most 16 ordinary helpers),
   u32 total IR cell count between body count and 1,000.
2. Body count ×16-byte descriptors, main then helper source order:
   u32 arity (main 0; helper 0–2), u32 local slots (including formals,
   max16), u32 cell count 1–80, u32 start cell ordinal. Ordinals
   must partition the exact contiguous cell stream in that order.
   Actual maximum wire length is 8,288 bytes (16 + 17×16 + 1,000×8).
3. Cells are `tag32, operand32`, with only admitted typed operations.
   Metadata has no raw pointer, native instruction, user-selected
   relocation, address, padding, or native ABI field. Raw i32 bits
   exist only for literals. Distinct immutable/mutable declaration
   tags bind the next slot in a straight-line prefix, then an
   assignment must target a previously bound mutable slot.
   Formals start initialized and immutable. Four-bit paired slot
   indices replace the earlier three-bit encoding. A signed guard
   encodes source slots or one immediate and a bounded forward row,
   backwards loops must return to a paired earlier guard, and an
   earlier declared callee ordinal plus its exact arity identifies
   the call. A disjoint bit-20 extended call tag carries one raw
   first-arg i32, not a guard or embedded address.

The Laju backend validates the entire wire unit before touching stdout.
It accepts any wire that satisfies this format and its checks; it does
not authenticate the frontend or verify every source-level provenance
rule. Arbitrary raw code and structurally invalid packets are not inputs. It checks loads/calls against the
initialized prefix, mutability on stores, accumulator definition
and consumption, exact per-body and global caps, forward ranges
and complete statement-entry boundaries for branch/jump targets.
Backedges require the earlier corresponding guard and its matching
exit row. Descriptor and packet lengths are capped before
multiplication; raw signed payloads are read in two unsigned halves.
This follows the same principle as the [LLVM well-formed verifier and
dominance rule](https://llvm.org/docs/LangRef.html#well-formedness)
and the [WebAssembly reference validation algorithm's initialization
and control tracking](https://webassembly.github.io/function-references/core/bikeshed/index.html#validation-algorithm),
not either one's actual encoding.

Output uses existing fixed instruction cells and Linux x86-64
signed selection, checked arithmetic, and SysV frame/call discipline.
A main with ≤8 slots still has a 48-byte frame; helper ≤8 still
32 bytes. Wider main/helper frame allocations and helper epilogues
use the same computed 16-byte alignment. With 16 slots the actual
entry/helper frames are 80/64 bytes, including scalar base16 in
main; genuine high slots are passed as either argument and used in
a signed guard. RX-only code, ignored PT_NULL, and non-executable
stack remain exact for tested old compatible programs.

## Independently verified evidence

Verification (Linux x86-64, unchanged
[bootstrap workspace patch](../bootstrap/experiments/stage0-byte-workspace.patch),
GNU binutils and independent C oracle) rebuilt both frozen stages
twice in distinct clean directories. No private seed, replay harness,
typed-wire files or executables are included. For each accepted test, it
requires the *actual source-authored frontend's bytes* to equal an
independent typed wire model. The backend consumes those actual
bytes; the host neither formats the production IR nor chooses
native code. The *complete* returned ELF is then compared to a
GNU-assembled text plus independently serialized ELF header before
any native execution. An independent C model is run as a separate
semantic reference; readelf checks RX/load and NX stack.
The prior exact first-literal compiler is also rebuilt for gated
common-profile comparison and wider-scope refusal.

- 31 full native checks: all 14 old compatible outputs byte-identical,
  17 genuinely new 9–16-slot programs; exact 80-cell/16-helper success,
  executable spanning several pages while remaining RX, earlier
  nested calls, mixed immediate/local calls, high-slot arguments,
  signed minima/maxima, two comparison encodings and paired loops.
- 40 malformed/foreign binary packets and ten unsupported/malformed
  source cases reject with status 65 and empty stdout/stderr.
  Included are oversized input counters, malformed version/schema,
  invalid slots, uninitialized accumulator/local, mutable tag
  misuse, edges into expression interiors, unsafe callee encoding,
  wrong arity and 17-slot/17-helper/81-cell inputs.
- [Nine-slot example](../tests/workspace/staged-nine-slots.laju): actual source SHA
  `3ef533a6bade2a0abef6d6a30b3e64d77159618e0bb91e4d7e5d08bc9cda4d9c`,
  actual wire
  `7f157731401d67c1d88371b730a698382b8abbd03434e5a80340644950504f69`,
  exact GNU-verified native ELF
  `ab34a33622bb285cd1fe2e7766047f335d71668307d35b0293c14bc758349a36`,
  native status 78. Wire declares (main slots9, helper slots2).

## What remains before self-hosting

Both exact stage sources and the earlier first-literal compiler still
fail source intake of this gated profile without a wire output.
The immutable seed builds the bootstrap workspace frontend/backend
generation; that does **not** make the new pipeline self-hosted. A
future genuine Stage 1 must accept the exact two implementation
sources, including their scalar conditional expressions and reviewed
bounded workspace/I/O semantics, independently emit real successor
frontend and backend binaries, then use those produced binaries to
compile both sources again in clean environments. Only a defined
repeatable fixed point (e.g. exact canonical Stage 2 and Stage 3
artifacts under pinned inputs) supports a self-hosting claim. A pipe
that invokes the seed per stage or asks the host to generate IR does
not count. No Windows, web, phone, compiler bootstrap fixed point,
or production-release claim is made here.
