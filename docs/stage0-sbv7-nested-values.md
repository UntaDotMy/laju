# SBV7: a nested conditional as the whole value of an outer arm

The [experimental frontend](../bootstrap/experiments/scalar-sbv7-frontend.laju)
and [validating backend](../bootstrap/experiments/scalar-sbv7-backend.laju)
extend the [computed-guard profile](stage0-sbv6-computed-guard.md) on Linux
x86-64. They are not a self-hosted release compiler.
The real frozen workspace-enabled upstream builds each stage twice, without
changing the seed, source/arena limits, 64 helpers, 16 slots, 80 rows per
body, 1,000 total wire rows, or 32 KiB target maximum. SBV7 upstream
images are 60,195 bytes (frontend; 4,573 of 64,768 bytes remaining) and
35,922 bytes (backend). The frontend still uses all 64 allowed upstream
helper declarations. Neither upstream image size is a measure of a
successor compiling its own source.

## Admitted shape

Each arm of an outer conditional value can be exactly one bare inner
conditional value, unparenthesized. At most two bare conditional regions
are live along any path. A nested value is the whole arm, not an additive
operand; this does not permit more bare nesting, arbitrary parentheses,
statements or new declarations within a value arm, or a condition that
makes arbitrary calls. Both inner outcomes yield one i32; leaf expressions
may use previously supported checked linear/arithmetic product terms and
typed local/ordinary helper/literal operands. An independently preexisting
parenthesized-group choice still uses its older linear-arm grammar and
dedicated spill. No library, std I/O, raw memory or platform feature
was added. Scratch slot 126732 is reused by materialization, so the
frontend initializes the inner bare lexical product-mode cell explicitly,
separately from the preserved grouped condition mode.

SBV7/7 introduces no native opcode and no new control row encodings.
Its verifier recognizes the existing value guard and matching forward join
inside an outer arm only if it is the arm's first expression, the entire
inner region ends exactly at the outer arm boundary, and the nested
value is proved from both arms. Existing V1-V6 packets keep their original
version-specific checks. Legacy source regenerates identical descriptor
and body bytes after the eight-byte header; legacy native images are
bit-for-bit unchanged whether using their original envelope or V7.

For each value guard, the false target bounds the required true-arm join
(tag 24). The join must be forward, each arm is nonempty, and a nested
join's end must equal its enclosing arm's exclusive boundary. The nested
choice proves one i32 result from each path, with the same initialized
slot prefix before the guard. The existing structural verifier
marks nested entry, computed call/compare pair where present, all
value-producing inner rows, and joins nonentry. The outer result
consumer is already marked accumulator-live (or is the verified
body tail). Ordinary guards/backedges must target non-live,
non-interior cells, so they cannot bypass either guard or enter
either live partial region. There is no direct raw branch address.
A selected path takes exactly the existing signed compare and one branch;
both arms are checked, but no arithmetic or helper effect from the
untaken arm is executed. Selected overflow remains the same checked
trap. The typed merge borrows the concept of a result proved from
every predecessor, not the syntax or implementation of
[LLVM phi](https://llvm.org/docs/LangRef.html#phi-instruction) or
[WebAssembly typed if/else](https://webassembly.github.io/spec/core/bikeshed/index.html#valid-if).

## Offline verification

Linux x86-64 checks used the unchanged
[bootstrap workspace patch](../bootstrap/experiments/stage0-byte-workspace.patch),
GNU binutils and an independent C reference. Both exact stages rebuilt
in two clean directories. Tests checked native compiler output against the
independent typed-wire model and whole GNU assembly/ELF before any
generated target is made executable. It runs a separate GNU C checked
reference and native status and checks the target readelf headers.

- 153 earlier complete V1-V6 ELF images remain byte-identical, including
  the existing 64-helper, 938-row, 32,757-byte boundary image. 274 older
  malformed packets and 21 older malformed source specimens still reject.
- 39 additional typed-source, wire, exact GNU image, separate C, and
  real native runtime checks cover nested regions in either or both outer
  arms, signed min/max, chosen/untaken comparison and arithmetic traps,
  product order, signed helpers, and V1-V6 compatibility. The one
  [native loop fixture](../tests/workspace/staged-nested-conditional.laju)
  executes all four paths and returns 42. No seed, generated binary,
  packet, observer or replay tool is included.
- 74 more malformed V7 packets and 24 malformed source inputs reject
  with status 65 and empty stdout/stderr. These include foreign ordinary
  forward/back branches into each inner call/compare, true/false entry,
  live join/consumer; wrong bounds, arm types, early/escaped joins,
  body-scope changes, older-version nesting, and unsupported depth.

## Current exact compiler-source frontier

A separate private cursor probe preserves stock admission and checks
whole LDT1 output against an independent declaration oracle.
It uses a memory-only cursor observer whose package stub is unreachable
in these tests; separate stock frontend executions all reject with 65
and zero stdout/stderr. No override is used to get past a phase.

| Exact input | Tokens / LDT decls + children | First unsupported stock token | Draft locals / IR rows |
| --- | --- | --- | --- |
| SBV7 backend | 11,213 / 23 + 37 | `std` at token 11,144, byte 26,797 | 6 / 41 |
| SBV6 backend | 11,103 / 23 + 37 | `std` at token 11,034, byte 26,542 | 6 / 41 |
| SBV7 frontend | 21,497 / 65 + 89 | `std` at token 21,428, byte 50,615 | 9 / 44 |
| SBV6 frontend | 21,321 / 65 + 89 | `std` at token 21,252, byte 50,215 | 9 / 44 |

The old backend frontier was the inner `if` in `var code ...`;
SBV7 now accepts that full initializer on the exact source and proceeds
through the next local declarations and initial output-loop guard.
Both exact paths now stop on
`status=std::write_stdout_byte_buffered(ws_read(at));`. A genuine
successor needs typed bootstrap stdio/workspace intrinsics and a
separate valid writable zero-fill segment, rather than an ELF fixture,
an arbitrary callback, or a dummy successful function. Main is checked
before helper bodies, so these measurements do not imply the remaining
definition bodies/ABI, helper count, or target byte budget can close.
No self-host fixed point, production release, non-Linux target, package,
is claimed. The default compiler and CI scripts are unchanged.
