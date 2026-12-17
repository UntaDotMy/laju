# Experimental Linux Stage 0 emitter dependencies

The [isolated Stage 0 source profile](../bootstrap/stage0-linux-emitter-component.laju)
compiles the exact canonical `Build`, `emit`, `immediate`, and
`emit_call` definitions from
`bootstrap/stage0.laju` at commit `3cf259d98b3ecdc274068739521e0242530ca0a2`
without rewriting them. See the [small source fixtures](../tests/stage0-emitter-component/README.md).
The source-only branch does not contain a compiler binary, seed,
or any release artifact.

The tested subset borrows a private scalar record and an actual
caller-owned mutable byte slice. The compiler emits separate native
calls, checked loads/stores, and explicitly bounded arithmetic on
the narrow helper path. The record's logical limit does not replace
the independent runtime slice bound. The fixture record layout is
private to this profile, not a general ABI or arbitrary borrow/type
system. Nested helper calls preserve arguments and the stack under
the [System V x86-64 ABI](https://gitlab.com/x86-psABIs/x86-64-ABI/-/blob/master/x86-64-ABI/low-level-sys-info.tex).

Three successive local component replays checked 1,285 emitter
cases, 965 little-endian immediate cases, and 2,577 aligned or
unaligned relative-call cases. Runs compared two independently built
local compiler binaries byte-for-byte, not builds on independent
workers. One emitter child took all 256 runtime byte values in
separate input runs; the committed sample itself is fixed. Controls
checked untouched neighboring bytes, a lying record limit, and
partial emission at the cap. The unaligned relative-call oracle is
`48 83 ec 08 e8 ef ff ff ff 48 83 c4 08` for cursor 8 and target 0.
Ordinary truncated records and attempted local shadowing of callable
helper names fail without output or a bounds trap.
The original 132-byte exit42 and return41 outputs are unchanged.

The exact full public compiler source still returns a rejection with
empty output. This development profile has a 64 KiB program-input
cap and is itself larger than that limit. Its development build is
also close to the existing seed output capacity. This does not qualify Stage 1, a self-host, an installable
toolchain, native Windows compilation, or independent-worker seed
provenance. Whole-compiler type and language closure and independently
reproducible signed bootstrap stages remain separate gates.
