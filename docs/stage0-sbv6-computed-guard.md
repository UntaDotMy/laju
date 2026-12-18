# SBV6: one resolved helper call on the left of a conditional value

The [experimental frontend](../bootstrap/experiments/scalar-sbv6-frontend.laju)
and [validating backend](../bootstrap/experiments/scalar-sbv6-backend.laju)
extend the [wide staged profile](stage0-sbv5-descriptors.md) on Linux x86-64. Both actual Laju stages
are built twice from the same frozen Stage 0 and seed within all
prior limits. No source grammar outside this bounded guard form
is enabled. No workspace, 64-helper, 16-local, 80-row or 32-KiB
native target cap is raised. The V6 frontend upstream binary is
59,805 bytes, backend 35,615 bytes; these are not output from a
self-compiling V6 target.

## Bounded syntax and proof

A signed i32 **conditional value** (including the existing
parenthesized group) may use exactly one resolved ordinary helper call
as its left comparison operand. Main may call any admitted helper;
helper-to-helper calls must still target an earlier source ordinal. The helper uses the
existing zero/one/two-i32 signature and local actuals or the
previously allowed first signed literal. Right operand remains one
initialized local or one signed i32 literal. This does not admit
a computed RHS, a generic lhs expression, computed statement/while
guards, an intrinsic/stdio call, a record borrower, recursive calls,
or a shadowed callee.

Wire accepts exact V1–V5 version/magic pairs with the prior rules,
and exact SBV6/6 for this change. The new bounded tag class
`[6291456,7340032)` is a computed conditional-value compare;
subtract its disjoint marker to obtain the prior compare
metadata. Its reserved lhs slot bits are zero. Each such compare
must immediately follow one verified ordinary CALL with mode=0
and resolved scope/arity/order, not a synthetic constant or
arbitrary arithmetic. A standalone computed compare is illegal
in every version. A source-owned endpoint verifies pair bounds,
then validates both conditional arms with the existing i32
producer and result-consumer proof. The partial native region
(CMP, inner arms, join and its pending consumer) cannot be
entered by unrelated forward or backward edges. In a grouped
choice, even the nested CALL is an interior row. No packet may
choose raw addresses or fixups.

At runtime the old ABI sets the ordinary return in EAX/R15d;
the new compare obtains lhs from R15d and compares against the
typed signed RHS (same inverse Jcc/rel32 cell footprint). See
the CMP instruction in [Intel's architecture manuals](https://www.intel.com/content/www/us/en/developer/articles/technical/intel-sdm.html).
The verified grouped caller has already saved its outer live value,
where required. The guard helper is run once, before its signed
comparison, only if its enclosing choice is taken. Its normal
checked error and overflow behavior is neither masked nor eagerly
evaluated on an untaken enclosing path. Legacy cell layouts are
unchanged.

## Offline verification

Linux x86-64 checks used the unchanged
[bootstrap workspace patch](../bootstrap/experiments/stage0-byte-workspace.patch),
GNU binutils and an independent C model. Both exact stages built twice
in isolation. This source-only proof includes no private seed, test
harness, observer, staged wire or executable. A real Laju frontend's actual wire must match the
independent typed model; the actual validating backend consumes
those produced bytes. Each resulting complete ELF is compared
against GNU assembly/header before native execution. C's checked
reference runs separately; readelf verifies the same RX/PT_NULL/NX
structure.

- 118 previous complete V1–V5 ELF outputs stay byte-identical
  with original packets and freshly issued V6 packets, including
  the exact whole 32,757-byte hard-bound image. Of 234 prior
  malformed packets, 233 remain rejected; the sole delisted
  negative is exactly the now-defined V6 envelope around the
  known valid older wide program, also covered by image comparison.
- 35 new complete typed-wire/GNU/C/native cases, with all signed
  relations and extrema, zero-/one-/two-argument calls, true
  noncommutative native arguments, RHS local/literal, wide limits
  held, and chosen/untaken nested computed helper overflow.
  The [loop fixture](../tests/workspace/staged-computed-conditional.laju)
  takes both outcomes in one native run and exits 42.
- 41 malformed wire and 21 malformed source cases reject
  atomically, including orphan compares, wrong call mode/ordinal,
  malformed reserved field, mixed version, and foreign
  branches into the call/compare/interior or live consumer.

## Actual named source frontier (stock admission unchanged)

A separate private memory-only cursor probe recorded the stopping point;
it keeps the same caps and compares complete LDT1 declarations
with a separately seed-built oracle. Normal production-purpose
compiler invocations on each exact implementation source still
return status 65 and empty stdout/stderr.

- The exact V6 backend source (11,103 tokens / 23 declarations /
  37 children / 22 helpers) and exact V5 backend source
  (10,369 tokens / 22 declarations / 35 children / 21 helpers)
  now parse the actual former `read32(126656)>0` comparison and
  finish the full `cap` initializer. The real body state contains
  three initialized locals and 24 draft IR rows. V6 backend input
  now stops at the unparenthesized inner **`if`** of
  `var code:i32=if cap>0 {if cap<=32768 {package(rows)} ...`,
  token 10,979, byte 26,411, length two. Exact V5 backend stops
  at the same inner keyword, token 10,245 byte 24,656.
- Exact V6 frontend (21,321 tokens / 65 declarations / 89 children /
  all 64 ordinary helpers) still reaches the real `std` intrinsic
  in `std::write_stdout_byte_buffered(ws_read(at))`, token
  21,252, byte 50,215, length three after nine locals and
  44 draft rows. Exact V5 frontend has the same independent
  stock stop confirmed at token 20,897, byte 49,331. Full
  source-body/ELF size for either implementation remains unknown.

These fixtures demonstrate exact source-shape progress, not Stage 2/3
fixed point, production readiness, or a non-Linux release. The default
compiler and CI scripts are unchanged.
