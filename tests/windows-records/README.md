# Bounded local records in the experimental Win64 PE profile

This is a real checked struct and local-record slice, not a declaration
skip. A source unit can start with one named struct with one to four
distinct **usize** and **i32** fields. In a function, at most one
record local may be explicitly annotated and fully initialized by
name with checked decimal literals. Fields may be written in any order
but each must be initialized exactly once. Unknown fields, duplicates,
wrong widths and omitted fields are rejected. The metadata is scoped
to this translation unit, and a local cannot escape its function.

The layout aligns each field to its unsigned pointer width or i32
width, within 32 bytes. The real keypad ReadState fields have offsets
0, 8, 16 and 24. The existing Win64 home area, scalar locals and
temporaries remain disjoint from the fixed 32-byte record lane at
[rsp+192,rsp+224). Record functions use a 232-byte frame with matching
unwind data. They reject expression nesting that would exceed spill
depth four; this retains the previous 248-byte frame limit. See
[Microsoft x64 stack usage](https://learn.microsoft.com/en-us/cpp/build/stack-usage)
and [Microsoft x64 exception handling](https://learn.microsoft.com/en-us/cpp/build/exception-handling-x64)
for home-space, stack-alignment and unwind requirements.

Named i32 projections use ordinary i32 expressions. Named usize
projections use full-width unsigned comparisons and may be copied to
another usize field or adjusted by a checked decimal literal. Assignment
requires a **var** record. A usize projection is not an i32 operand,
and carries and borrows trap instead of wrapping. No raw address,
reference to a record, slice parameter, aggregate copy or record return
is supported in this profile. The Win64 call ABI is unchanged.

| Fixture | Expected behavior |
| --- | --- |
| verbatim-read-state.laju | Uses exact GUI ReadState declaration and actual projected values; exits 42 |
| mixed-natural-layout.laju | Assignment/fields in a helper with an ordinary scalar parameter; exits 42 |
| usize-overflow-traps.laju, usize-underflow-traps.laju | Compile and trap with exit 101 |
| missing-field.laju, readonly-write.laju, usize-to-i32.laju, depth-outside-record-frame.laju | Reject, no PE output |

The experimental PE-only assembly keeps all shared declarations and
drops only the unreferenced ELF functions below from the shared Linux
file before concatenating the usual PE writer, literal target, computed
target and PE entry adapter. This keeps the existing independently
audited experimental seed limits unchanged. No feature is stubbed and
no code in those files is added to the generated PE. The omitted
definitions are emit_function, elf, buffered_elf, compile_standalone,
open_body, store_local, read_local, assign_local, update_statement,
emit_while and read_until_return. A control with the same PE-only
selection produced the same prior fixture outcomes as the original
full-composition control.

A Linux CPU test ran 134 freshly generated Win64 machine-code fixtures
with only ExitProcess resolved by the test adapter, verified the frame
unwind bytes, rejected 20 invalid inputs, and preserved all 39 earlier
compiler fixture outcomes and the pinned console calculator PE
byte-for-byte. This local ABI test is not Windows OS qualification.
The distinct Windows verifier compiles source on Windows before it
executes each fresh PE and is not a full GUI, native seed, or timing test.

The original GUI engine's first two i64 helpers and its ReadState now
compile in a bounded probe. Its next unmodified helper, skip, needs
checked read-only byte slices, typed mutable record references, dynamic
field projection, and that ABI's multiword argument handling. Do not
treat the record fixture as a build of the whole GUI.
