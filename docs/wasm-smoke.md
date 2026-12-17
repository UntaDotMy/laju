# Experimental WebAssembly target smoke

This is a separate, **experimental** Laju-written source-to-Wasm profile.
It is not the public compiler, a web app, browser support, Android/iOS
support, or part of the first Linux/Windows release. The prototype is
`bootstrap/stage0-wasm-smoke.laju`. It does not use a host-language
transpiler for parsing or code generation, or change the frozen native
bootstrap outputs.

## Accepted source

A single public function returns an `i32`, takes either zero arguments
or one `i32` argument, and returns either a checked signed decimal
constant or that same argument. The function name is used for the single
WebAssembly export. This narrow profile permits lowercase ASCII names
starting in `a`–`z`, followed by lowercase letters, digits or underscores,
up to 32 bytes. It rejects the core lexer's reserved keywords and the profile's `i32` token as names. Source is
bounded to 512 bytes; decimal literals have at most ten digits and must
fit signed i32. Only ASCII space, tab, LF and CR are skipped.
Subtraction, arithmetic, extra functions, other types, imports, trailing
syntax, memory, and host APIs are not supported.

The output is a Wasm core v1 module with Type, Function, Export and Code
sections in order. It uses canonical, bounded lengths and signed LEB128
constants. The parser and output sizing finish before writing any byte
of the result. Short scratch/output or invalid source fails without
writing the output (scratch may be modified). Source, scratch, and
output must be disjoint. See the official [binary modules](https://webassembly.github.io/spec/core/binary/modules.html)
and [binary values](https://webassembly.github.io/spec/core/binary/values.html)
chapters; the [web embedding](https://webassembly.org/docs/web/) API is the
later browser boundary, not an implicit feature of this backend.

## Development evidence

With an already approved development profile builder that supports the
`compile-stage0-stdio` harness, build this source profile into a fresh
scratch path. Feed [identity](../tests/wasm-smoke/identity.laju),
[minimum](../tests/wasm-smoke/minimum.laju), and
[the invalid binding](../tests/wasm-smoke/invalid-binding.laju) through
its stdin/stdout interface. The valid outputs export `read_value` and
`smallest` respectively. The former returns different i32 inputs
unchanged; the latter returns -2147483648. The invalid source returns
65 with empty output in this development harness.

Use the [optional Node host check](../tests/wasm-smoke/README.md) to
repeat the fixture, lexer keyword alignment, size bound, and
deterministic i32 edge checks.

In an earlier development run, two Linux host builds of the experimental
compiler matched byte for byte. That run compared 183 distinct emitted modules byte-for-byte
against an independent core encoding oracle. It rejected 23 invalid
sources without output, repeated ten builds byte-identically, and passed
three invalid/short-buffer output sentinels. The installed Node
WebAssembly engine validated, instantiated and ran 251 checked calls.
No desktop or mobile browser was run in this proof.

Next: add typed arithmetic with intentional overflow semantics, more
than one function, and a separately reviewed web host adapter. Require
real browser runs before claiming even the smoke feature on a browser.
Before advertising Android/iOS native support, separately verify platform
ABI, mobile linking and packaging, signing, and real-device execution.
