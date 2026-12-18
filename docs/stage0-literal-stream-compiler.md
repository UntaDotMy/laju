# Exact canonical Stage 0 builds a fresh runnable compiler slice

The pinned seed directly builds the unchanged canonical Stage 0 source.
That **canonical Stage 0 executable**, not the seed or an assembler,
compiles the newly authored [literal-stream compiler](../bootstrap/literal-stream-compiler.laju). The resulting
3,705-byte executable then reads new Laju programs and produces Linux
ELF files. Execution of those actual files confirms the parsed exit
statuses. This is a derived, narrowly scoped compiler two build steps
after the seed, not canonical-source Stage 1 or self-hosting.

| Item | Bytes | SHA-256 |
|---|---:|---|
| Unchanged canonical Stage 0 source | 50622 | `302be15f48df4662bcae473435897c08f62b5af1a774e5ded990eb9f8cf09bfd` |
| Seed-produced canonical Stage 0 executable | 98320 | `5f8cd918fa611bc5917f4a9dab5119ad05fcccf0227e735fdfdb0cf3e37dc803` |
| Authored literal stream compiler source | 5727 | `1b2d731370acc9bf932a106261b534a01b4cb0efa919e06fd805e8d967286418` |
| Canonical-Stage0-produced derived compiler | 3705 | `5faa7068f83593b480fb1dee332db58c2f0309f969f323eb4e579bd81baeb285` |
| Exit42 program from the derived compiler | 132 | `de7c40a2373b1f7e6c4a42113cea1a4c3d2f19aabd9ce559cb535c70e0453179` |

## What it actually compiles

Exactly one `fn main() i32 { return <decimal>; }` with no helpers,
locals, operators, extra statements or extra declarations. The parser
accepts space/TAB/CR/LF and canonical single-line comments, validates
word boundaries and complete EOF, and enforces the 65,536-byte input
ceiling. Decimal status can have leading zeroes and must be 0–255.
The compiler uses a bounded lookahead/count packed into i32 since
the canonical compiler accepts scalar functions but not custom
record declarations. Out-of-range decimal accumulation saturates to
the reject value instead of overflowing. All grammar/status checks occur
before any output operation; rejects return 65 with empty stdout. This does
not guarantee atomic output if a valid compile encounters a write failure.

The emitter derives little-endian bytes from fields and the parsed status
using Laju helper functions, not a host program or precomputed array of
candidate files. It writes the historical 132-byte AMD64 ELF header/
program header and an exit syscall sequence. The parsed result is encoded
in the emitted instruction immediate. The ELF is RX-only, uses no
interpreter or sections, and matches the established historic literal
output including the physical-address field. The test's GNU assembler
and Python ELF encoder are independent expected-byte oracles only;
neither supplies executable output to the compiler under test.

## Verification

The original Stage 0 source is pinned to development commit
`3cf259d98b3ecdc274068739521e0242530ca0a2`. This proof ships Laju source
only. The approved local development builder, replay harness and binaries
are not included. Linux x86-64 verification used Python 3, GNU as and objcopy.

Replayed on one Linux worker in three empty build directories with
an empty inherited environment. The unchanged seed
`aa74f2b05844ded5fe1ef7d2bc58790b4ecd4e507e34df444ce83e2cd4d87733`
compiles the original Stage 0 path; the exact output compiler then reads
the new literal stream compiler source, with no call back to the seed.
The three resulting derived executables match exactly. Actual derived
outputs were compared to canonical Stage 0 and the independent
GNU/ELF oracle, then run on Linux. All **256** exit-status values pass,
along with **31** targeted grammar/limit cases and **512** deterministic
mutations (17 matched accepts and native runs, 495 rejected with no bytes).

The exact canonical Stage 0 executable still rejects its own original
source (starting with a struct declaration). The derived compiler also
rejects canonical and its own source and cannot compile arithmetic.
Unlike the derived compiler, canonical handles the existing conditional,
helper and loop witnesses. Next work toward full bootstrap is a real
top-level declaration/record ABI and typed body path reachable from
canonical source; do not replace that missing path with a fixture or
claim that this derived artifact is a full Stage 1. No Windows, Web,
mobile, release-performance, new seed or production readiness claim.

Reference: [System V Generic ABI ELF Program Loading](https://gabi.xinuos.com/v42/elf/07-pheader.html).
