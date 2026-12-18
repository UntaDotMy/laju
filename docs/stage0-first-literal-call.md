# Bounded first-literal i32 call

This [Linux x86-64 compiler experiment](../bootstrap/experiments/typed-first-literal-compiler.laju)
builds on the [literal-guard profile](stage0-literal-guard.md). A separately
verified compaction preserved all 254 earlier target binaries and
reduced the producer by 1,149 bytes (from 64,586 to 63,437), without
changing behavior or its construction ceiling.
The unchanged frozen workspace-enabled Stage 0 builds the 53,555-byte
source from stdin into an exact 64,713-byte producer. Neither the
64 non-main helper ceiling, immutable seed, workspace, nor output
ceiling is changed (at most 55 bytes remain below the absolute
64,768-byte output bound).

An ordinary call to a previously permitted compiler-resolved source
helper may now supply one signed i32 literal specifically in its
first slot: `f(literal)` or `f(literal, initialized_local)`. Existing
local-only, zero-arg, readonly records and single nominal mutable
paths keep the prior grammar. No second literal, two literals,
general expression operand, extra args, recursive/forward helper edge,
or calling through a shadowed value is admitted. Literal recognition
uses exactly the existing checked signed i32 parser within the
previously bounded current IR row.

The row stays eight bytes. Metadata starts at bit 19 for this
call variant; the prior scalar op/control tags and literal guard
metadata (guard target <80, local slot <8) are strictly below it. The
call marker determines the operand word is raw i32, never a signed
read of encoded bytes or a compound slot index. The sealed compiler
still checks the mode, source helper ordinal, exact legal arity
and second local where needed. The native emitter preserves old
instruction-cell and REL32 call offsets: MOV EDI,imm32 and two NOPs
occupy the existing seven-byte first operand region. A second
argument uses the existing ESI form and source-declared local slot.
The existing return register, accumulator preservation across
calls, overflow path, relocations, and stack layout are unchanged.
Scratch word 126720 is the current bounded operand address only
after prior LDT materialization has finished with its temporary row.

## Offline and differential checks

Verification used the unchanged [workspace source patch](../bootstrap/experiments/stage0-byte-workspace.patch),
GNU binutils and a distinct C oracle. This source-only proof does not
contain the private seed, replay tools, observer or binaries. Native outputs were executed
after an independent whole-image GNU assembler/header comparison.
Two clean builds reproduce the pinned producer image. All 254 old
valid ELF outputs are byte-for-byte identical, including cross-page
record mappings. Of 78 prior negatives, exactly the now-permitted
`f(41)` fixture changes; other old cases still exit 65 without
output. 17 new complete GNU and checked C fixtures compare arg
positions, caller/callee binding, true/false branch and arithmetic
modes, signed MIN/MAX, alternative signed hex, native overflow and
one/two-argument register ordering. The [native input example](../tests/workspace/literal-first-call.laju)
uses the same ELF to produce status 93 on input
`31 06`, 7 on `06 31`, and 50 on EOF while consuming the prior
configured fields in source order. There are 26 new atomic malformed
or unsupported call rejections. An independent review also checked
22 complete native layouts and separately decoded 26 extended
call sites to their resolved native targets.

## Measured next real own-source blocker

The exact own source still does not compile. It materializes 22,196
tokens, 65 declarations, and 86 children matching independent
seed-built LDT1, digest
`0b806401fb690b8d91a35c0547485d37ac7c66d39f3f37474acdd0a8432091fa`.
The real body parser now gets through the exact
`if size>=0 {store32(126016,size)} else {0}`, builds 41 draft IR
cells through eight initialized main locals, then stops at the
ninth local name `at`: token 22,114, byte 53,322, length two. The
ordinary build exits status 65 without writing any output. Only the
test-only private cursor probe reports the position; the probe is
not a compiler release artifact. Later unsupported syntax is not
claimed reached. This is another bounded grammar step, not full
self-hosting or platform/release qualification.
