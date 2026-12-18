# RFC 0006: Indexed byte assignment and explicit byte conversion

Status: Proposed

This draft is not accepted or implemented. It proposes
semantics for one built-in assignment shape. It changes no language
defaults and does not claim compiler or platform support.

## Recommendation

For `bytes[index] = value`, **check where it goes, compute what goes
there, write once**. Evaluate the index once. A failed destination
check prevents the right-hand side from running. For a value already
typed `usize`, `as u8` deliberately keeps the low byte. Ordinary
`usize` subtraction remains checked.

This generic Laju example illustrates the proposal, not code that the
current compiler is expected to accept:

```laju
fn set_count_byte(bytes: &mut [u8], slot: usize, end: usize, start: usize) {
    bytes[slot] = (end - start) as u8;
}
```

The proposed sequence is to validate the selected byte, compute
`end - start`, keep its low eight bits, and write them to that byte.
If `end < start`, subtraction fails rather than producing a wrapped
value. The assignment does not perform its final store.

## Proposed semantics

### 1. Identify one writable destination

The first implementation admits a named built-in byte array or byte
slice and an unsigned `usize` index, including a fitting literal
given that expected type. It distinguishes the ability to reassign a
binding from the ability to write to its referent:

| Base | Element writes in this proposed profile |
| --- | --- |
| Owned byte array in a `var` binding | Allowed while the original storage is live and writable. |
| Owned byte array in a `let` binding | Rejected: the owned array place is immutable. |
| Exclusive `&mut [u8]` in a `let` or `var` binding | Allowed through the exclusive reference. `let` still disallows rebinding it. |
| Shared `&[u8]` in a `let` or `var` binding | Rejected even if the reference binding itself can be reassigned. |

Evaluate the base place exactly once **and snapshot its original
view’s start, storage provenance, and logical length before evaluating
the index**. A slice can start partway through an allocation; the view’s
start is the slice’s start, not the allocation’s base.
The snapshot is compiler bookkeeping carrying provenance and lifetime
obligations, not an element read, copied owner, or independent
reference granting access. Evaluate the index exactly once, then
check `index < snapshot length` as an unsigned comparison. Use logical
length, not capacity. Do not reload the current base after the index
expression. If the index expression performs permitted effects, those
effects precede the bounds check and are not suppressed by its failure.

### 2. Evaluate the right-hand side, then store

After checking bounds, evaluate the right-hand side exactly once. A
temporary reborrow of the original exclusive slice is allowed, including
for a call on the right, only under the usual alias and lifetime rules.
While that reborrow is active, the snapshot does not independently
access the backing storage. An index expression can also use a
permitted temporary reborrow; it must end before access through the
original borrow resumes.

From base evaluation through the final store the compiler must prove
that the original backing storage and its access permission are still
live, its extent and address remain valid for the checked index, and no
overlapping reborrow is live at the store. This first profile rejects
an index or right-hand side that moves or drops the owner, consumes
the exclusive reference, rebinds the target base, invalidates the
backing storage, or leaves an overlapping reborrow live. If the proof
is unavailable, reject rather than retaining a raw address or
checking a different place.

On normal completion, write one `u8` to the checked destination.
Do not re-evaluate the base or index. If the right-hand side legally
writes that byte and later succeeds, its write occurs before and is
overwritten by the final assignment store.

### 3. Distinguish arithmetic from explicit truncation

For the ordinary `usize` subtraction used here, a mathematical
negative result is a checked underflow, not a modular result.
After successful subtraction, explicit conversion from `usize` to
`u8` is the mathematical residue modulo 256: 255, 256, and 257
become 255, 0, and 1. This conversion has no checked-failure edge.
The proposal does not legalize an implicit out-of-range literal
assignment such as assigning the literal 256 directly to a `u8`.

Code that needs to reject out-of-range values should use an explicit
range check or a separately specified, range-checked conversion.
This draft adds no new conversion API and does not generalize the
rule to signed, floating-point, pointer, or other numeric casts.

### 4. Preserve effects up to any reached checked failure

A checked failure reached during base evaluation, index evaluation,
the destination check, or evaluation of the right-hand side (including
a call and its checked operations) does not return normally to this
assignment. No later stage runs, no final store occurs, and the
surrounding computation does not resume normally after the failed
statement. A destination bounds failure specifically prevents all
right-hand-side evaluation, not effects already performed by base or
index evaluation. A failure inside an already-started right-hand side
does not undo earlier effects. In particular, the final store's
absence does not imply that the byte is unchanged if an earlier
permitted reborrow already wrote it. The contract does not promise
durability or flushing of buffered effects.

Bounds failure and unsigned underflow are distinct conceptual reasons;
this does not assign diagnostic codes or specify an OS exit status,
panic/exception API, unwinding, cleanup, or foreign-call behavior.
A recoverable error value is not silently substituted. Optimization
may remove a check only under proof and may not change the order of
observable effects or the first reached checked failure in any
well-typed execution, including those that fail a dynamic check.
Debug and release have the same rule here.

**Out of scope:** computed or nested base places, custom indexing,
compound/destructuring assignment, raw pointers, volatile or concurrent
memory, generalized conversion policy, and platform failure delivery.

## Alternatives and rationale

- [Rust basic assignment](https://doc.rust-lang.org/reference/expressions/operator-expr.html#basic-assignments)
  evaluates the right-hand side before the destination. That avoids
  holding a checked destination across the right-hand side, but can
  perform effects before encountering an invalid destination. Checking
  first makes this order visible from the statement and suppresses
  right-hand-side effects when the destination is invalid.
- [Rust integer casts](https://doc.rust-lang.org/reference/expressions/operator-expr.html#numeric-cast)
  and [Go nonconstant numeric conversions](https://go.dev/ref/spec#Conversions)
  provide precedent for explicit truncation. Zig separates the
  value-preserving conversion `@intCast` from deliberate
  [`@truncate`](https://ziglang.org/documentation/0.15.2/#truncate);
  an out-of-range [`@intCast`](https://ziglang.org/documentation/0.15.2/#intCast)
  is classified as safety-checked illegal behavior, not a promise
  that every build emits a check. A named truncation operation would
  make data loss clearer. This scoped proposal instead gives the
  existing explicit cast spelling one predictable unsigned byte rule
  and keeps checking for a different operation.

## Current repository and acceptance gates

[RFC 0002](0002-syntax-types-memory.md) defines exclusive references
and requires proof before removing slice checks. The
[language overview](../docs/language.md) does not specify either
proposed choice. The [execution slice](../docs/execution-slice.md)
and [lowering-width fixtures](../tests/lowering-widths/README.md)
describe the narrower implemented source boundary, including
`i64`-to-`i32` truncation, but not this cast and checked indexed store.
The [integer checker fixtures](../tests/checker-integers/README.md)
test implicit literal range errors, not explicit truncation.

- **Checker:** the current `Index` expression arm supplies a contextual
  `usize` expectation but accepts numeric types and returns the base's
  type rather than projecting its element type. Indexed assignment
  delegates to that expression arm without its own writable-place
  check; the simple-name mutability check is not sufficient. Require
  the right `usize` index, project the actual `u8` element, and check
  writability and lifetime/reborrow constraints before lowering.
- **Lowerer:** assignment currently starts lowering the RHS before
  dispatching on target shape, supports a simple name, and rejects an
  indexed store. Reorder the dispatch for this new path: build a typed
  checked place and boundaries for validity first, then the RHS, then
  the store. Do not interpret the current rejected partial LIR as
  executable RHS-first semantics. Keep unsupported cases fail-closed
  until the new checks are implemented.
- **Conformance:** verify that one backing snapshot precedes one index
  evaluation, the successful bounds edge dominates RHS and store, and
  every reachable checked-failure edge stops normal continuation. Verify
  distinct array/slice mutability cases and borrowed storage liveness.
  With a successful RHS, assert that the entire resulting state matches
  expected changes and unrelated bytes are untouched. Include a slice
  that starts at a nonzero offset into a larger buffer to verify that
  the store is relative to the view, not the allocation. Include 255/256/257
  cast boundaries and preserve the implicit-literal rejection fixture.
  No new test execution or platform implementation is part of this
  proposal.

## Expected costs

This rule requires no allocation and no copy of the bytes. Keeping
view information and the checked index live across an effectful
right-hand side can add compiler analysis and, depending on lowering,
increase register pressure or spill requirements. The bounds check is
still required unless the compiler proves it redundant; changing its
order is not a general optimization. Executable size, build time,
runtime, and memory effects are unmeasured. This proposal makes no
performance or size claim.

## Unresolved questions

- Accept this byte-conversion spelling or design a separately named
  truncation operation before widening the supported cast family.
- Choose how a target reports and stops on checked failure in a
  separate runtime contract, without changing the ordering or
  visibility rules above.
- Leave extensions to other places, index types, element types and
  value conversions to later proposals. If this design is accepted,
  add its rules to the language reference and its conformance cases
  independently of this discussion document.
