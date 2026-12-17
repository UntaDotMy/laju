# Experimental three-module Linux build

The [isolated Laju source profile](../bootstrap/stage0-linux-three-module-chain.laju)
supports one convention-discovered dependency per source file in a
reachable chain of at most three Linux x86-64 source units. In the
[example](../tests/three-module-chain/README.md), root imports and calls
a middle function, which imports and calls the leaf. Files retain
separate buffers, token storage, source IDs and local byte spans.
Final compilation scans the original immutable sources again, so this
is not a single-pass or cached build.
A repeated key is a graph reference, not a repeated open; distinct
keys with the same opened file identity are separately rejected.
A graph cycle and a fourth required unit fail explicitly. Cycle spans
refer to the closing edge in this trusted linear discovery order, not
an arbitrary graph handed in by an untrusted host.

The prototype emits a 173-byte ELF with two real relative calls.
The middle routine aligns its stack before calling the leaf in
accordance with the [System V x86-64 ABI](https://gitlab.com/x86-psABIs/x86-64-ABI/-/blob/master/x86-64-ABI/low-level-sys-info.tex).
The two-unit compatibility case still emits the prior 159-byte ELF.
Native children return 0–255 directly, or status 101 for other signed
i32 values. The root may also be declared `pub fn main` in this profile.
The tested grammar is one declaration per unit, with a
qualified zero-argument i32-return call or a signed decimal constant
return. Multiple imports, diamonds, general linking, full language
parsing, and native Windows builds are not supported by this profile.

The source-only branch does not ship a toolchain, seed, C driver, or
generated executables. The private development driver opens a stable
local project and publishes a new output without overwriting files. The
dummy main is its build anchor; the tested interfaces are
`chain_scan_unit` and `chain_compile`. The trusted project-directory
and filesystem assumptions are unchanged from the one-dependency build.

Two separately built adapters yielded byte-identical results for 384
cases: 365 valid, including all 256 ordinary exit codes, changed names
and comments, maximum padded inputs, and the two-unit compatibility
case; plus 19 rejections covering cycles, private or missing members,
an unavailable path, source-local diagnostics and the unit ceiling.
Changing only the leaf 73→137 changed the child status and one byte
of the callee immediate. Failures preserved an existing output
sentinel and did not create a new output. No compile-time, RAM or
throughput claims are inferred from this smoke.
