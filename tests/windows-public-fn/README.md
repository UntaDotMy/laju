# Public declarations in the experimental Win64 PE profile

The single source file may spell **pub fn** wherever this target previously
accepted **fn**. In a file with no module exports or linker the qualifier
does not change generated PE bytes. A repeated **pub** or one before an
unsupported item is rejected. This does not add PE exports or imports.

| Input | Expected result |
| --- | --- |
| literal.laju | Same bytes as the original literal main; exit 42 |
| helpers.laju | Same bytes as the version without pub; exit 42 |
| duplicate-prefix.laju | Reject and leave output untouched |
| wrong-item.laju | Reject and leave output untouched |

Both the literal emitter and the computed target were exercised. Using
the unchanged guarded experimental seed and the same ordered public
compiler inputs as the calculator proof, a Linux-hosted cross-target
test preserved all 30 preceding Win64 fixtures, including the Windows
stdout and loop goldens, byte for byte. It also produced the previously
verified 11,264-byte console calculator PE on the exact source and with
all declarations marked public. These are not new Windows-host runs.

## Building the GUI from source

The keypad calculator's public declarations are later in the source.
The pinned experimental target first rejects **struct ReadState**; it
needs a deterministic, checked record layout. The target also rejects
the next i64 helper independently. Ignoring a struct or changing a result
to i32 would not build the original app.

1. Implement typed record fields, checked byte-slice loads and stores,
   and immutable and mutable argument modes in a shared front end.
   Compile an unmodified helper that updates ReadState before claiming
   record support. Negative cases must reject wrong widths and
   out-of-bounds access.
2. Lower signed i64 arithmetic and the typed Win64 call ABI, including
   slice descriptors, additional arguments, stack layout and unwind,
   and the bounded forward and recursive calls used by the expression
   parser. Run numeric bounds and parser-depth fixtures on the real core.
3. Build a reviewed, fixed Win64 GUI entry, UTF-16 resources and minimal
   import bridge on Windows, or emit and bind those parts directly from
   Laju. Keep the console profile/hash as a guard.
4. With a reviewed pinned compiler built under the existing guarded
   bootstrap, run it on Windows against the exact application and bridge
   sources and write a fresh PE. Require native GUI control smoke,
   arithmetic checks and two clean builds before timing. Use the same
   Windows host and equivalent UI behavior for a Rust comparison.

A reproducible build of the compiler itself on a clean Windows host is
a separate bootstrap milestone. Building a reviewed compiler under the
existing Linux confinement and using that pinned compiler to build the
app natively on Windows does not require changing the seed. Turning off
confinement, publishing a private seed, or using the already built GUI PE
would not satisfy the source-build test.
