# Two source-defined ordinary helpers and a real cross-helper edge

The pinned workspace Stage 0 builds the [two-helper compiler](../bootstrap/experiments/typed-multi-compiler.laju). Its typed local,
loop, numeric, ordinary-function and mutable-record paths share a native
IR. The additive path now accepts two source-defined scalar i32 helpers
and resolves typed calls both from main and from a later-declared helper
to an earlier one. The older single-helper mutable and scalar modes are
unchanged. This is experimental Linux x86-64 support, not self-hosting.

The [included example](../tests/workspace/two-typed-helpers.laju) compiles to a 4,112-byte ELF. Main reads y then x
from stdin and calls outer(x,y). The real outer helper calls the real
difference(y,x) before adding 50. Input 06 31 hex gives 7, not 93 (the
reversed-argument error) or 50 (a no-call result). Both helpers are
ordinary source functions with immutable i32 parameters, not named
builtins or readonly-record templates.

## Validation and layout

- The declaration pass first resolves up to two general helpers with
  one or two i32 parameters and i32 result. A single previously supported
  nominal mutable-reference helper remains usable. Two ordinary helpers
  must both be scalar, and each call requires already initialized actual
  i32 slots, exact arity and source binding. Recursion, forward calls from
  helpers, duplicate/unknown symbols, unsupported mixed helper signatures
  and helper-to-reader calls are rejected. Source order may place main
  anywhere after record declarations; main can call either helper.
- Per-helper descriptors reuse [126704,126736) after the materialization
  canary is dead. Each holds the declaration row, arity, body size
  and native entry. Main and both helpers use separate 80-row eight-byte
  typed tapes, bounded by a 1,920-byte reserve past child rows. Each body
  is sealed in its own slot frame; resolved call rows pack ordinal plus
  ordered argument slots and are independently checked. Helpers emit in
  reverse declaration order to make earlier-helper calls forward in
  native code. No general signed call-distance assumption is required.
- Native callees get EDI/ESI and their own stack, preserve R15 and return
  full i32 in EAX. Existing checked arithmetic and controlled branch
  lowering apply inside all bodies. The complete code must fit the
  established RX page without colliding with R-- data; the independent
  combined bound fixture fits 113 cells and rejects the next cell
  in that ELF. Existing two-body modes emit exactly the previous bytes.
- The packed symbol index correction is retained: the mutability marker
  is 32,768, higher than all valid token ordinals 0–30,239. A separate
  lexer+symbol lookup probe exercises high indices; the currently
  accepted native source grammar does not generate such large token
  indices with its narrow declaration/body caps.

## Offline verification

Linux x86-64 verification pinned canonical development commit
`3cf259d98b3ecdc274068739521e0242530ca0a2`, the
[workspace source patch](../bootstrap/experiments/stage0-byte-workspace.patch)
and the [packed native compiler](stage0-packed-mutable-compiler.md).
No seed, private test harness, instrumented observer or compiled
executable is included.

Linux x86-64, GNU binutils, Python 3 and patch. Two fresh producer
builds agree exactly: 62,663 bytes, SHA-256
8d2ef6705a3de75c8ec48ed2185a53d54f56364bf1d0dfdbd0da5cddafef4f77.
Independent GNU text and C layout gates preceded all candidate fixture
execution. 25 new complete native ELF oracles; 475 live stream/EOF/error
executions; 27 original scalar-oracle comparisons; 120 byte-identical
earlier ELFs; 20 atomic source negatives and three separately injected
corrupt call rows rejected atomically. Native demo SHA-256:
bb1b00363c35bdee767cf47ac7b85287dd1b0757bd89b65aabf47d0b3130f8a3.

## Remaining own-source boundary

The 53,391-byte producer retains 64 non-main helpers. Its own 22,036
tokens and full 65 declaration / 86 child-row LDT1 materialize and
match the independent streaming oracle. The default compiler then
returns 65 with no output at the third ordinary helper, read16, at
zero-based declaration index 2, name bytes [160,166). A separate
stderr-only test observer records that exact state. This is not
self-compilation.

Adding more handwritten helper slots is not a plausible bootstrap plan
by itself: the current producer uses 62,663 bytes under the fixed
Stage 0 construction budget, and fixed 32-byte cells give this native
profile a tight RX page bound. Next use a scalable descriptor arena and
program/section placement or a compact shared emission format, and add
bounded workspace-intrinsic operands (the separately measured next body
gap). No change to the frozen seed, default compiler or CI.
