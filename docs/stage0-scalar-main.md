# Recordless native scalar entry

The [recordless compiler](../bootstrap/experiments/typed-scalar-main-compiler.laju)
is an experimental Linux x86-64 successor. It admits a source
unit whose i32 entry uses ordinary scalar locals or a direct return,
without requiring an unrelated nominal record. The frozen seed and
workspace-enabled Stage 0 are unchanged. The candidate is built
through the latter's real stdin source compiler, never directly by the
seed. The existing scalar body IR, scope checks, flow seal, helper
descriptors, SysV convention and output validation are reused.

## Grammar and ELF

- After finding the exact parsed start of `main`, the classifier
  recognizes exact `return`, or `let|var name : i32`. It leaves the
  scalar tokens unconsumed for the normal body parser; the latter
  validates initializers, the full return and the end of the body.
  The nominal record path retains its earlier syntax/initializer rules.
  A malformed or unknown nominal annotation is not reinterpreted.
- A recordless unit deliberately rejects record declarations and both
  readonly and mutable record paths, even if a declared reader would not
  otherwise be called. It does not allow native stdin initializer reads
  via a fake record; ordinary helpers are still bounded zero-, one-
  and two-i32-argument functions, with bound scalar locals as actuals.
  Main can call any admitted helper; a helper can call only earlier
  helpers, and recursive calls are not allowed. Supported scalar values,
  locals, guarded assignments and loops have their existing semantics.
- The ELF keeps the previous entry and main instruction-cell offsets.
  The original aligned frame (48 bytes in scalar mode) and scalar
  slots remain; the 104-byte record copy/read region is NOP in this
  profile. Final headers have one RX `PT_LOAD`, one all-zero
  `PT_NULL` slot, and an RW, non-executable `PT_GNU_STACK`. The file
  ends at the end of RX; it has no record mapping, writable LOAD,
  or data alignment padding. Retaining the slot keeps this candidate
  small and avoids perturbing established target offsets. See
  [ELF gABI program headers](https://gabi.xinuos.com/elf/08-pheader.html)
  and the
  [x86-64 SysV ABI](https://gitlab.com/x86-psABIs/x86-64-ABI/-/blob/master/x86-64-ABI/low-level-sys-info.tex).

## Offline verification

Verification used canonical development commit
`3cf259d98b3ecdc274068739521e0242530ca0a2` and the unchanged
[workspace source patch](../bootstrap/experiments/stage0-byte-workspace.patch).
The private proof environment used Linux x86-64, GNU patch and binutils, and
an independent C reference. No seed, private harness, observer or binary is included.
The source is 54,697 bytes and still
occupies exactly 64 non-main producer helper slots. Independent clean
replays produce identical 64,698-byte compiler ELFs. Fresh ELF
recognition and native execution occur only after every target byte
matches a GNU assembler and independently serialized ELF header oracle.
The reference C program provides a distinct checked arithmetic/status
model; randomized unknown ELF execution is not part of the checks.

- 23 scalar whole-ELF GNU and separately compiled C fixtures; 69 real
  executions with immediate EOF, unread sentinel input (offset stays
  zero), and an invalid read descriptor. Includes both width modes,
  real zero-arity prelude call, one and two args, argument ordering,
  guards, backward edges, signed cancellation overflow, and chains
  through 124 helpers. Largest scalar RX/file size is 28,565 bytes.
- All 161 older complete ELF images (not just .text) are byte-identical
  in both rebuilds, including real IO and nominal data mapping
  preserved over 1, 2, 4 and 7 pages. Combined input/image manifest:
  `d10a1e33b4308a88423c38727745d6e18f410cfd58635902b59fc2821e56ba33`.
- 43 rejection cases exit 65 with empty stdout and stderr, including
  shadowed helper, direct literal actual, no return, late invalid
  helper, malformed record, record borrowing, and unsupported
  scalar stdin expression.
- [Standalone Laju example](../tests/workspace/scalar-main.laju) emits
  and runs a 538-byte ELF with exit status 42. Exact SHA-256:
  `0d0bbcc27f53f048c4ca51db305a18f7f530c1b8d2ea88698e2ee564b018d696`.

## Next measured bootstrap boundary

The exact source is still not a self-hosted compiler. Its own input
materializes 22,610 tokens, all 65 declaration and 86 child rows,
byte-equal to the independent seed-built LDT1 (SHA
`9b9ae39e3332e2164750b100650a6607ef0fc5b74aac7f1c0e9817167d3b9b49`).
All 64 helper signatures are admitted. Parsing `main` successfully
binds the real `var size:i32=collect();` to one initialized local and
two sealed-format draft IR cells (the first is an ordinary call, tag
6; the function as a whole has not yet passed the seal). It then fails
at token 22,379, byte offset 54,067, length two: the exact `if` in
`var ignored:i32=if size>=0 {store32(126016,size)} else {0};`.
Both real compiler rebuilds reject this own-source input with status 65 and no output.
The exact test-only stderr observer captures that position from the
main body's real lowering cursor and never enters its deliberately
unreachable replacement packager. The observer is not a compiler
artifact. Earlier passes and the frozen build caps are unmodified.

Supporting this initializer still requires a scalar conditional-value
join, a literal guard operand, and literal call arguments. Subsequent helper
bodies, full self-hosting, and any platform or production support are
not established by this proof.
