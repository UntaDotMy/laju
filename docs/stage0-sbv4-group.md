# SBV4: bounded parenthesized conditional in a typed scalar expression

The [experimental frontend](../bootstrap/experiments/scalar-sbv4-frontend.laju)
and [validating backend](../bootstrap/experiments/scalar-sbv4-backend.laju)
extend the [typed product profile](stage0-sbv3-product.md) for Linux x86-64. The
unchanged frozen workspace-enabled Stage 0 builds both actual Laju
programs from stdin: 49,506 / 24,474 byte source into 58,466 / 32,666
byte executable ELF. Neither the upstream 64 helper ceiling nor
the existing staged 16 helpers + main, 16 slots, 80 cells/body,
1,000 cells/unit or 32 KiB target caps have changed.

## Bounded syntax, wire, validation, native order

A parenthesized single conditional `(if local cmp local_or_i32
{ linear_i32 } else { linear_i32 })` may be a whole result, an
additive term, or the **first** atom of a product. It may occur in
either arm of one enclosing top-level conditional value. Outer
expressions can hold multiple independent groups sequentially.
The group arms admit prior straight-line i32 atoms/calls and checked
addition/subtraction, but no product, nested group, nested choice,
statements or bindings. General `(expression)`, group after a
prior factor, computed comparison operands, recursive calls and
unchecked arithmetic are not added. Source parentheses are balanced
with real token boundaries before inserting a product prefix, so
introducing `*` after the group does not shift already-bound
conditional targets or change evaluation order.

SBV4 adds exact `SBV4`/4 framing. The backend also accepts the exact
original SBV1/1, SBV2/2 and SBV3/3 pairs, under their original
feature validation. Group begins with tag72, mode, and a bounded
end ordinal; tag80 must appear exactly at that ordinal with
matching mode. Its immediately following inner choice has two
nonempty i32 arms and its join must land at *this* group end.
Both arms read the same initialized slots and validate even if
untaken. The group and any enclosing product must each begin and
exit at a complete expression boundary. Only the selected branch
executes; its result (R15d) returns to the outer expression with
its prior mode (new value, checked addition or subtraction).
Existing V3 products retain multiplication precedence and factor
effect order. The backend marks the inner guard, arms, choice
join, group end, and compound product's group entry as typed
interiors, so neither unrelated forward targets nor backedges can
enter them. Complete statement entry conditions outside the
group retain the previous proof. A supposed group using a
partially live value with the wrong mode is rejected.

A separate per-frame group temporary protects a pending outer sum
from the group result and is disjoint from the existing product
temporary. Main uses its reserved stack prefix; helper prologues
and epilogues mutually respect validated frame feature flags,
allocating aligned extra bytes only for bodies that actually
require these features. No changes to old frame size/target
bytes. The native design follows the existing
[x86-64 SysV callee-saved R15 and stack-alignment ABI](https://gitlab.com/x86-psABIs/x86-64-ABI/-/blob/master/x86-64-ABI/low-level-sys-info.tex);
short-circuit reasoning matches the conditional evaluation rule
in [WG14 §6.5.15](https://www.open-std.org/jtc1/sc22/wg14/www/docs/n1570.pdf#page=118),
not the C grammar or encoding.

## Offline verification

Linux x86-64 tests used the existing
[bootstrap workspace patch](../bootstrap/experiments/stage0-byte-workspace.patch),
GNU binutils and a separately compiled checked C model. Both stages were
built twice from clean inputs. This source-only proof contains no private
seed, generated executable, typed tape, observer or harness. Each actual source-produced typed wire equals an
independent Python model. Each positive native ELF must be byte
equal to an independent GNU assembler/header oracle before it is
executed; a separately checked, explicitly sequenced C model
provides semantics.

- 88 entire prior SBV1–V3 images are byte-for-byte identical across
  old wires and source re-emitted SBV4 wires. All 159 earlier tested
  malformed packets still exit 65 with empty output.
- 21 new full classified-wire/GNU/C exact native fixtures cover
  direct and noninitial additive use, first factor and outer
  multiplication, checks for overflow in both positions, an earlier
  helper with 16-local frame and both temporaries, ordinary helper
  and signed guard order, exact 80-cell success, and one real loop
  taking both group choices within one native run. The
  [included example](../tests/workspace/staged-conditional-group.laju)
  exits 32; its full native SHA-256 is
  `4c0a669ec6dbd64b93a8887cf517b9b948b53314f458fec33990a62eaff4ba5f`.
- 45 malformed wire packets and 15 malformed source cases reject
  atomically. They include wrong end, nested forbidden operators,
  bad scope, lead mode mismatch, unsafe input used even in an
  untaken arm, unrelated branch/backedge into group guard/arm,
  product interior or live group end, and incorrect version.

## Exact measured source frontier

A private memory-only cursor probe and an independent native LDT1
oracle recorded the observed stopping points. Ordinary compiler
executions return 65, empty stdout and stderr.

- The **exact prior SBV3 backend source** fits stock 16-helper
  admission and now accepts the real `+(if` structure following
  `373+37*read32(126656)+`. It stops precisely at the unbound
  **computed comparison left operand** `read32`, token 7,934,
  byte 19,158, length six. The grouped value is uncommitted;
  two locals and 12 draft rows exist. Full independent LDT1 matches
  all 8,090 tokens, 17 declarations and 26 child rows.
- **Exact SBV4 frontend** (20,956 tokens, 65 declarations and
  87 children) has 64 helpers and fails the unchanged 16-helper
  level. **Exact SBV4 backend** (10,163 tokens, 21 declarations
  and 34 children) likewise has 20 helpers. Both declaration
  sets match independent LDT1 before that real production stop.
- The *optional private diagnostic only*
  probe opens the classification cap
  in an in-memory copy with a packager that cannot emit a target.
  In that isolated counterfactual, the exact V4 backend reaches the
  same computed operand `read32` (token 10,007, byte 24,071);
  exact frontend reaches `std` in the first
  `std::write_stdout_byte_buffered(ws_read(at))` (token 20,887,
  byte 49,306 after 9 locals and 44 draft rows). The stock frontend
  does not reach those points on its own exact sources. It still
  rejects both and emits no typed wire.

Descriptor and target ceilings remain distinct. A 64-helper
future frontend would require 65 externally validated body
descriptors and 64×20 native descriptor bytes, a safe relocated IR
base at or after 34,048, and no more than 938 32-byte total cells
under the same 32 KiB output cap with that many helper prologues.
Actual complete body rows are not available, so there is no evidence
of a full Stage 1, a Stage 2/3 fixed point, or a release outside the
tested Linux x86-64 profile. The default compiler and CI scripts
are unchanged.
