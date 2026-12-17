# Bounded borrowed byte slices in the experimental Win64 PE profile

A previously declared void helper may take a read-only byte slice and
one mutable reference to the source unit's known record type. A caller
must pass a string literal and borrow a live mutable local record. The
borrow is confined to that call and cannot escape. There is no pointer
conversion, arbitrary foreign function call, mutable input slice, or
whole-record copying.

This checked subset supports an unsigned record-controlled while loop,
one immutable u8 local inside each loop, an early void return on a
short-circuit conjunction of byte comparisons, and checked field
mutation. It can compile the existing keypad evaluator's **skip**
function unchanged. A readonly record, wrong argument form, out-of-range
byte constant or unknown field or variable fails before executable
publication. Comparisons in a skipped Boolean arm are still checked.
Slice indexes are checked against the caller's actual byte count, not a
length-shaped value in the record. An executed out-of-range read traps
with exit 101; an early return or an empty, non-entered loop does not read.

The internal code generator flattens the two source parameters to three
Win64 machine arguments: immutable address in RCX, byte count in RDX,
and the checked stack borrow in R8. These registers are spilled inside
the callee's 232-byte aligned frame. Byte-local storage at [184,188)
and argument spills at [192,216) do not overlap the old depth-four
spill lane. Address-taking is generated only for the caller's known
record slot. The original fixed frame and associated unwind checks stay
in place. See the [Microsoft x64 calling convention](https://learn.microsoft.com/en-us/cpp/build/x64-calling-convention)
and the [existing record fixtures](../windows-records/README.md).
This internal convention is not a public ABI or permission to split
an arbitrary foreign-language aggregate across registers.

| Fixture | Expected result |
| --- | --- |
| verbatim-skip.laju | Existing public ReadState, scale, max_scaled and skip definitions; skip moves exactly three bytes |
| empty-no-access.laju | Empty slice and inactive loop; exit 42 without reading |
| stop-before-invalid-second-byte.laju | Stops on first non-space byte; exit 42 without reading an invalid index |
| reborrow-after-return.laju | Two valid serial borrows mutate the same caller record; exit 42 |
| slice-oob-traps.laju, high-bit-oob-traps.laju | Successful compile, then exit 101 on the guarded access |
| readonly-caller.laju, raw-source-pointer.laju, wrong-index-field.laju | Reject, no output |

The PE-only test build selects the shared functions reachable from
the PE compiler inputs, preserving each selected definition unchanged.
It omits unreferenced ELF-only definitions to fit the original guarded
compiler's fixed function budget. A same-selection control and the
preceding PE profile agree on the earlier fixtures. No seed or trust
rule changes.

A Linux x64 CPU oracle executed 438 freshly emitted Win64 fixture PEs
with a narrow ExitProcess test adapter. The probes cover all 255
non-NUL literal byte values, independent randomized bounds, repeated
borrows, short circuiting and the original helper. Seventeen invalid
inputs reject. All 47 earlier fixture outcomes and the pinned console
calculator remain byte-identical. The direct API additionally preserved
every output sentinel byte on a rejected borrow and insufficient scratch.
This is not Windows OS verification or a full GUI build.

The next unmodified keypad helper, **peek**, still needs immutable record
references, byte-valued returns and forwarding existing arguments.
