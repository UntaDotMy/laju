# SBV2 conditional values: isolated typed staged milestone

The [new frontend](../bootstrap/experiments/scalar-sbv2-frontend.laju)
and [validating backend](../bootstrap/experiments/scalar-sbv2-backend.laju)
are experimental Linux x86-64 successors to
[the typed scalar staging boundary](stage0-sbv1-pipeline.md). It builds both actual
Laju stages twice through the unchanged workspace-enabled Stage 0.
The source frontend is 43,459 bytes / 51,025-byte generated ELF;
the independent wire-consuming backend is 16,642 bytes / 22,228-byte
ELF. The hard seed/Stage 0 caps, stage wire size/descriptor/slot/cell
caps, the previous first-literal compiler, and existing CI scripts
are unchanged.

## Packet contract and verifier

The frontend emits `SBV2` plus exact version word 2. The new backend
accepts the exact pairs `SBV1`/1 and `SBV2`/2; unknown or mixed
pairs fail. V1 rows and caps are unchanged. A narrowed i32 value
position admits `if local CMP local_or_i32 { expr } else { expr }`
in a binding, mutation or return. Arms use existing straight-line
typed scalar values, checked addition/subtraction and existing
earlier bound helper calls. Nested conditional expressions, arm
statements/bindings, multiplication, and surrounding expression
operators remain out of scope. The frontend rejects both an
ill-formed selected arm and an ill-formed untaken arm.

Each conditional uses the same eight-byte row width:

- Value guard `G` has the disjoint bit-21 class. Subtract 2097152
  before decoding a checked old guard opcode, bounded lhs/rhs slot
  or raw literal, and false-start `F`. This class cannot alias an
  extended ordinary call (bit20) or extended literal guard.
- `J=F-1` must be the unique forward join tag 24 at the end of the
  true arm. Its ordinal `M` is strictly beyond the start of the
  false arm and at most the typed body tail. The true interval
  `G+1..J` and the false interval `F..M` are both nonempty,
  with the upper end excluded.
- Both arm validators independently start with no accumulator value,
  use only the *same* initialized prefix, and require exactly one
  resulting signed i32 (first atom sets R15d, later atoms are checked
  arithmetic). They reject stores, bindings, nested guards/jumps,
  malformed call tags/ordinals or uninitialized inputs. A verified
  value flows from exactly one of the two arm result paths into one
  consumer: the immediately following existing binding/mutation or
  the typed function-return tail. The existing consumer validates
  declaration ordering, mutability, and slot bounds.
- The value guard cannot enter while a prior expression is live.
  During verification arm/join interiors are non-entry points;
  the real consumer requires a live merged value, so ordinary
  statement/loop edges cannot transfer directly into it. Forward
  ordinal shapes are checked against the recorded containing body
  before any emission. This preserves initialization dominance:
  neither arm introduces or changes a local, and old statement
  flow cannot skip initialization.

The emitted executable uses the prior signed compare/Jcc and a
forward JMP to skip the other arm. Only the selected arm executes,
and its checked arithmetic/call order is preserved. This narrow
value provenance follows the general ideas of typed block results
in [WebAssembly validation](https://webassembly.github.io/multi-value/core/appendix/algorithm.html)
and predecessor-associated merge values in
[LLVM's phi instruction](https://llvm.org/docs/LangRef.html#phi-instruction),
not either specification's wire encoding.

## Offline verification

Linux x86-64 verification used the unchanged
[bootstrap workspace patch](../bootstrap/experiments/stage0-byte-workspace.patch),
GNU binutils and an independent C reference. Two clean upstream builds
yielded identical stages. This source-only proof contains no seed,
replay tools, observer, staged binary input or executable. For each positive source, the actual Laju
frontend packet matches an independent typed wire model; the
backend consumes *that* packet, and its full native ELF matches
the independent GNU assembler/header oracle before execution.
A separate checked C reference also returns the expected status.

- All 31 unchanged v1 compatible packets produce identical whole
  native images with the v2 backend; recompiling those sources to
  v2 packets preserves the exact target bytes. The 37 previous
  malformed v1 packets tested against both versions remain atomic.
- 28 new full wire/native/C cases cover both signed comparison
  outcomes, literal/slot RHS, initializer/mutation/return, an
  80-cell join to the return tail, real earlier helper calls and
  register order, 16 higher slots, plus discarded versus selected
  checked overflow. The [loop fixture](../tests/workspace/staged-conditional.laju)
  takes both arms during the same native run and exits 6. It is independently checked, not a
  host-selected expression or handpicked instruction output.
- 56 malformed v2 wire tests and 18 malformed/unsupported source
  inputs fail atomically, including cross-version pairs, forged
  guards/joins, use of uninitialized locals and definition/mutation
  within an untaken arm, consumer corruption and external
  statement edges aimed at either arm, the join or the consumer.

## Exact measured implementation-source frontier

A private cursor observer and a separately built LDT1 declaration
oracle located the failure without modifying either published stage. Production
frontend executions on all listed implementation sources produce
no packet and no diagnostic output, status 65.

- The **exact SBV2 backend source**, 16,642 bytes with 6,858 tokens,
  17 declarations (16 helpers and main) and 25 children, admits the
  relevant signed conditional guard and reads the first two true
  arm atoms. It stops at `*` in
  `if rows>0 {373+37*read32(126656)+(if ...)`, token 6,694 and byte
  16,219 (length one). Two initialized locals and seven draft rows
  exist; no conditional value has been completed. The actual
  frozen SBV1 backend likewise reaches its same `*` at token
  5,525, byte 13,562. Both exact LDT rows match the independent
  oracle. The nested `if`, parenthesized operands, and other
  visible suffix syntax are not claimed reached.
- The **exact SBV2 frontend source** first fails at stock descriptor
  admission: it has 63 ordinary helpers (64 declarations,
  85 children, 18,296 tokens), while the staged profile allows 16.
  No cap was changed to hide this boundary. The private observer
  never reaches its replaced packager.

## Separate bounds assessment (no expansion implemented)

The wire frontend and backend each have per-producer headroom
(≤13,743/42,540 bytes under 64,768), but the target ELF profile's
independent 32,768-byte output limit stays. Merely allowing the
frontend's 63 helpers would need a 64-body wire descriptor plane
(1,024 wire bytes instead of 272), and a safe 64×20 = 1,280-byte
native descriptor interval instead of 320, moving relocated IR
start from 33,088 to at least 34,048. At 1,000 cells the resulting
relocated region would end at 42,048, within workspace, but target
capacity is tighter: with 63 helpers and fixed 32-byte cells,
`373+37*63+32*rows<=32768` gives at most 939 rows even before
any future sections. The actual exact sources cannot yet be
lowered fully, so their complete row counts and target bytes are
not measured or asserted. A later stage must validate both plane
bounds separately before emitting.

The actual syntax blocker is checked precedence-aware
multiplication on the backend path; meaningful further closure
also needs nested expressions and source-native workspace/I/O
support. The two Stage 0-produced parts do not currently compile
either exact own implementation into successor binaries. No
fixed point, whole source bootstrap, platform other than tested
Linux x86-64, or production-release claim is made.
