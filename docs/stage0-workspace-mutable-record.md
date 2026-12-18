# Workspace-built nominal mutable record gate

The pinned workspace Stage 0 builds the [mutable-record compiler](../bootstrap/experiments/typed-mutation-compiler.laju). It
accepts one ordinary source helper with a nominal mutable record-reference
parameter, optionally followed by an immutable i32; the result is i32.
In the [included example](../tests/workspace/typed-mutation.laju), two bytes seed a real caller record.
The helper loops over checked p.value = p.value + 1 assignments. An
independent readonly reader sees the updated object after the call.
Input 06 31 hex changes value from 6 to 55 and the executable exits 72.
The 4,116-byte exemplar SHA-256 is
98efb7b8523609394865d95b528db42c61ce7b0b51a422d25cb9e63decacf96d.

Main passes an actual &mut borrow of its own var record. The exact nominal
type must match, not just its fields. Read/write IR rows distinguish real
exact aligned i32 members from padding, out-of-range data and non-i32
members. The typed parser and post-body seal both check them. The native
helper receives a full-width pointer in RDI and optional scalar in ESI,
spills the pointer outside its scalar slots, preserves the caller ABI
and updates the caller's actual record. Arithmetic is checked. No
escaping aliases, arbitrary pointers, mutable arrays/slices or broad
borrow-checker semantics are added. Earlier programs stayed byte-identical.

## Offline verification

Linux x86-64 verification used an approved development seed, GNU binutils
and a private test harness. It pinned canonical development commit
`3cf259d98b3ecdc274068739521e0242530ca0a2` and the
[workspace source patch](../bootstrap/experiments/stage0-byte-workspace.patch).
No seed, compiled executable or private harness is distributed here.

Two fresh workspace builds give the 59,331-byte producer
4a9d61054e514e07e28607c5909ecc3d86749958dcf09fd888864f1d6f3afc69.
Independent GNU text and C record layout are checked before running
any generated fixture. Replay verified 27 ELF layouts, 513 real
stdin/EOF/error outcomes, 93 exact older ELFs, 32 atomic invalid source
rejections and four rejected instrumented field-IR corruptions. The
furthest verified member offset is 248.

## Exact closure blocker

Compaction removes only comments and boundary whitespace. The 51,735-byte
producer has 64 non-main helpers and 21,310 independently counted
lexical tokens. The exact earlier 5-byte-token inventory supports only
12,096 rows and rejected this source with status 65 and no output.
The frozen scalar workspace Stage 0 can build the producer, but the
producer does not compile itself. Its ELF has a 147,456-byte RW
non-executable mapping (131,072-byte workspace plus 16,384-byte stdio),
not measured RSS. Next improve token storage or stream declarations/body
spans, then generalize mutable indexed operands and function bodies.
No change to the frozen seed, default compiler or CI. Linux-only gate.
