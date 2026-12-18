# SBV3: checked product before sum, separately gated and staged

The [experimental frontend](../bootstrap/experiments/scalar-sbv3-frontend.laju)
and [validating backend](../bootstrap/experiments/scalar-sbv3-backend.laju)
extend the [staged conditional profile](stage0-sbv2-conditional.md) for Linux x86-64.
They use the existing frozen workspace Stage 0 and seed, without changing the 16-helper target/profile cap,
16 scalar locals, 80 IR cells/body, wire descriptor bounds, native
32 KiB ELF cap, or Stage 0 scratch cap. Actual separately built Laju
sources are 44,371 / 19,561 bytes; their two clean executable images
are 52,168 / 26,418 bytes. No generated source is claimed to
self-compile.

## Grammar, typed wire, and runtime order

`sum := product (("+" | "-") product)*`; `product := atom ("*" atom)*`.
Atom means the previously allowed initialized i32 local, signed literal,
or ordinary typed helper call. Products group tighter than additive
operators and both fold from left to right within their level. A
bounded whole conditional value may have products in either arm.
No parenthesized/nested operand, division/remainder, arbitrary
expression actuals, or other new grammar is enabled. This matches
the multiplicative-before-additive distinction documented in
[WG14's C language draft, §6.5.5–6.5.6](https://open-std.org/jtc1/sc22/wg14/www/docs/n1570.pdf#page=110).
Unlike ordinary C, the independent C reference here explicitly
checks all signed arithmetic and explicitly sequences factors.

The distinct magic/version pair is `SBV3`/3. Versions 1 and 2 exact
pairs remain admissible for their original features. Explicit term
rows use begin tag 56 and end tag 64; their matching operand records
whether this term starts a sum or merges by outer add/subtract.
The first verified factor initializes a separate R15 term value;
at least one later factor is a checked multiply (mode 3). Term
interiors cannot contain bindings, stores, choices, raw addresses or
jumps, and are marked unsafe external targets. Both conditional arms
validate their own whole term groups even when runtime does not take
one arm. Every loaded value and helper actual comes from the same
prior initialized-scope proof. Both ordinary and conditional arm
accumulators get exactly one live i32, with explicit merge
validation; unversioned modes, false close modes and crossing an arm
boundary are rejected.

A term that follows an existing partial sum saves that sum in a
separate verified stack temporary and restores it only to perform
the checked ADD/SUB after the product finishes. Main uses its still
reserved pre-local space. A helper reserves/aligned-spills an extra
word iff its verified body uses a product; the prologue and epilogue
agree and no old body frame is changed. The atom is evaluated before
each [signed IMUL and immediate overflow branch](https://cdrdv2-public.intel.com/789581/325383-sdm-vol-2abcd.pdf#page=612).
The emitter keeps 20/32-byte cells and per-call/guard addresses.
Consequently zero factors do not excuse an earlier overflow or
trap in evaluation order, and an unselected conditional arm is
never executed.

## Offline verification

Linux x86-64 verification used the unchanged
[bootstrap workspace patch](../bootstrap/experiments/stage0-byte-workspace.patch),
GNU binutils and an independent checked C model. Both stages rebuilt
twice in clean directories. This repository proof contains neither the
private seed, test harness, observer, typed input bytes nor executables. Actual source-produced wire must
match an independently grouped typed wire model; actual backend
full ELF must match an independently assembled image before
native execution. A separately compiled checked C reference
uses explicit evaluation order.

- 59 previous native source cases (31 SBV1 and 28 SBV2) preserve
  every ELF byte via original and SBV3 packet forms. All 93
  previously rejected malformed typed packets still reject
  atomically through the new backend.
- 29 new native product tests: signed edges/cancellation, correct
  precedence for `373+37*rows`, noncommutative terms, tightly
  measured 80 cells, mixed signed first literal calls/effect
  ordering, high helper frame slots, actual factorial loop and
  both conditional product arms in the same binary. The
  [factorial fixture](../tests/workspace/staged-checked-product.laju)
  returns 120; an equivalent input-13 check traps rather than
  returning a wrapped product. A product-bearing conditional loop reaches both arms
  and exits 4 as checked by both GNU/C and the native run.
- 66 distinct malformed SBV3 probes and 13 source rejects produce
  status 65 and empty stdout/stderr. These cover cross-version
  mismatches, product groups lacking matching start/end/arity,
  bad signed factor results, scope, invalid modes, boundary
  crossing and external edges into product interiors.

## Actual implementation-source boundary, not a claim of a fixed point

A separate private cursor observer and independent LDT1 oracle
locate the failure without changing the two published sources. The normal frontend returns 65 with
empty stdout/stderr for these exact implementation sources.

- On exact SBV3 backend source (8,090 tokens, 17 declarations,
  26 child rows; 16 ordinary helpers), it now consumes
  `373+37*read32(126656)+` and stops precisely at the opening
  `(` of the next term, token 7,932, byte 19,154, length one.
  The exact SBV2 backend source similarly stops at that
  `(`, token 6,700, byte 16,235. The currently failing
  arm is not committed as a complete exact expression.
  Parenthesized/grouped and nested conditional forms in the
  visible suffix must not be counted as supported.
- Exact SBV3 frontend source (18,695 tokens, 64 declarations,
  85 child rows) still exceeds the existing 16 ordinary helper
  admission with its actual 63 helpers. Full independent LDT1 parity
  confirms declaration intake but not body lowering or a target.

Descriptor/target assessment, separate from this change: admitting
63 helper sources would need 64 wire descriptors (1,024 B instead
of 272 B), a non-overlapping 64×20-byte native descriptor plane
and relocated IR base at least 34,048. Even if 1,000 rows can be
stored, the target cap only permits
`floor((32768-373-37*63)/32)=939` bodies' total cells at that
helper count before any new output sections (at 16 helpers, 993).
No complete actual source target row count has been measured
because the grammar still rejects. Variable-width/layout planning
or proof of independently reproduced stages may be viable later;
passing this stage does not by itself permit raising the bounds
or count as Stage 2/3 self-hosting. The default compiler and CI scripts
are unchanged.
