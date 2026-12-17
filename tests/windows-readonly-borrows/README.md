# Read-only slice and record helpers returning a byte

The experimental Win64 PE profile accepts a previously declared helper
with a read-only byte slice, a read-only reference to the unit's known
record type, and an explicit u8 return. It accepts successive early
returns guarded by unsigned field comparisons, and requires a terminal
byte return. Byte values are checked decimal literals, bounded indexed
reads, or results from forwarding the original arguments to an earlier
read-only byte helper. This compiles the keypad parser's verbatim **peek**
together with the preceding **ReadState**, **scale**, **max_scaled** and
**skip**. It does not lower general u8 variables or Boolean-return helpers.

An ordinary condition can compare a direct readonly helper call with a
byte literal. Direct callers provide immutable source text and a live
record with a read-only borrow; both let and var records are valid.
A mutable borrowing helper may forward its original two arguments to
a read-only helper for its bounded byte initializer. It cannot acquire
another reference or call a writable helper through that path. A
readonly helper cannot edit its record or the slice, and the previous
mutable **skip** syntax and emitted PE bytes do not change.

The private three-register lowering reuses each saved descriptor word
and record pointer, not a rebuilt logical range. Checked reads compare
against the actual source byte count before dereferencing. A byte result
is canonical in EAX, and an implicit use as i32 is rejected. No pointer
can escape, no general FFI is added, and there are no forward references
or recursion through this mode. The same Win64 frame, shadow space, and
unwind rules apply. See the
[Microsoft x64 calling convention](https://learn.microsoft.com/en-us/cpp/build/x64-calling-convention)
and [mutable borrow fixtures](../windows-slice-borrows/README.md).

| Fixture | Expected result |
| --- | --- |
| verbatim-peek.laju | Returns the exact source byte; check exits 42 |
| empty-exact-end.laju | Reads nothing at logical and physical end; check exits 42 |
| forward-original-length.laju | Forwarded out-of-bounds access traps with exit 101 |
| mutable-to-readonly-reborrow.laju, original-skip-then-peek.laju | Valid borrow sequences; exit 42 |
| readonly-mutation.laju, implicit-i32.laju, forward-to-writable.laju, out-of-range-return.laju | Reject with no PE |

Local Linux x64 execution of generated Win64 ABI fixtures checked 451
cases with only a bounded ExitProcess adapter. This includes all 255
non-NUL literal bytes, 185 random ranges, and explicit readonly,
forwarded and guard paths. Eighteen source-invalid cases rejected; all
56 earlier fixture outcomes and the pinned console PE were byte-identical.
A direct API sentinel check confirmed rejection does not change the output
buffer, even with short scratch. The PE-only assembly selects only
statically referenced shared functions and uses the same unchanged guarded
test seed. This evidence is not a native Windows OS run of this revision
or a full GUI, published bootstrap, or performance result.

The next unmodified keypad helper, **numeric**, has a typed scalar u8
parameter and bool return. The main evaluator also still needs general
i64 arithmetic, additional typed calls, and the complete GUI link path.
