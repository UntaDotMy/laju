# Experimental Win64 mixed record call

This source-only test slice covers the internal call shape `(i64, &mut Record) -> i64` in the development PE profile. It does not qualify the public compiler, the bootstrap seed, or a general Windows FFI.

The first argument and return value preserve all 64 bits. The caller lends a live, owned mutable local record for the call; neither a raw address nor a borrow from another function may be forwarded. A callee can assign a checked signed `i32` literal to a declared `i32` field. Assignment from an `i64` value, writes to a `usize` field through this slice, dynamic indexing and reference escape are rejected. The signed return path retains the profile's checked arithmetic.

## Fixtures

| Fixture | Expected |
| --- | --- |
| `timestamp-record.laju` | Exit 42; checked write, full-width return, and untouched identity fields. |
| `sequential-same-owner.laju` | Exit 42; the same owner can lend its record again after the first call returns. |
| `invalid-wide-field-assignment.laju` | Compiler rejects without emitting a PE image. |
| `invalid-owner.laju` | Compiler rejects a call without the required mutable owner. |
| `invalid-reborrow.laju` | Compiler rejects forwarding a borrowed record. |

The reviewed source's experimental compiler was built twice with identical bytes. A pinned local x86-64 Win64-ABI test adapter on Linux ran three basic generated cases and 269 generated boundary or fixed-seed random cases. The tests checked both successful runs and the expected overflow exit 101. Twelve rejection cases, four untouched-output sentinels, byte parity with 83 previous fixture outcomes and the existing console calculator image, and 13 repeated case builds also passed. The two previous compiler-control builds matched exactly. This is **not** a run of the new compiler or its generated files under Windows itself. The exact next full-GUI constructs still include compound signed conditions in a mixed helper.

The internal register layout follows [Microsoft's x64 calling convention](https://learn.microsoft.com/en-us/cpp/build/x64-calling-convention). The checked wide arithmetic already present in the profile follows signed overflow semantics, not unsigned carry; consult the relevant instructions in the [Intel Software Developer Manuals](https://www.intel.com/content/www/us/en/developer/articles/technical/intel-sdm.html).
