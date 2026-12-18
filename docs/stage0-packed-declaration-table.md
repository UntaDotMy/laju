# Packed token starts recover full compiler declaration inventory

Within the unchanged 131,072-byte experimental boot workspace, the token
tape now stores one little-endian u16 source start per token. The exact
frozen lexer validates every token before storing it, and recomputes its
kind and length against immutable source when the declaration parser
needs it. A fixed 16-entry cache avoids nearby repeated lexing. This
changes neither the source length cap nor the seed, workspace or LDT1
format. Grammar/typing beyond declaration inventory is not implied.

The 51,735-byte mutable-record compiler has 21,310 actual lexical tokens.
The old tape would require 106,550 bytes for it and the old inventory
experiment rejects it at 12,096 rows with status 65 and no output.
The new tape uses 42,620 bytes for those starts, and succeeds on every
declaration of that exact source. Each program has a real compiler
lineage: the exact workspace-enabled Stage 0 builds this native Laju
inventory. An independent seed-built streaming LDT oracle is a verifier,
not part of the new inventory.

| Input | tokens | declarations | child rows | LDT1 bytes | SHA-256 |
| --- | ---: | ---: | ---: | ---: | --- |
| Original canonical Stage 0 | 11,193 | 62 | 188 | 5,000 | b3f6aedda9d94154cd570b1fe25713755b8ced9088d684e5476bcce2d039c0fe |
| Exact mutable-record compiler | 21,310 | 65 | 86 | 3,464 | f0c0eb6bd8604ed40a488dfdf92bf3881da6be50fb8a3b8427c6d5f81c8ceffb |

## Memory proof (layout, not RSS)

- Source live prefix stays in [0,65536); each token start is below that
  end and the last byte offset 65535 is valid. The token reserve
  [65536,126016) is still exactly 60,480 bytes, now 30,240 entries.
  The tested compiler token tape actually occupies [65536,108156).
- That compiler's 86 child rows use 1,376 bytes at [51735,53111) beyond
  the immutable source prefix, and 65×32 header bytes occupy
  [126976,129056). Body spans, child names and type positions stay exact.
- State, temporary child rows and the header consistency canary lie
  below 126736. The 128-byte token cache is [126736,126864).
  The disjoint arena test additionally fills source to 65,536 bytes:
  the tail of the token reserve works at 30,232 tokens for one 16-byte
  child row, and fails atomically at 30,233. At exact 30,240 tokens
  a childless declaration succeeds; 30,241 fails before output.
- The existing ELF still has a 147,456-byte writable non-executable
  mapping: 131,072-byte workspace and 16,384-byte stdio. No workspace or source byte limit
  increased, and no byte copy reads beyond validated source. Relexing is
  a space/time tradeoff, not a runtime speed or RSS claim.

## Offline verification

The checked-in [packed table source](../bootstrap/experiments/packed-declaration-table.laju)
was verified with an approved local builder and private harness on Linux
x86-64. Pins include canonical development commit
`3cf259d98b3ecdc274068739521e0242530ca0a2`, the
[workspace source patch](../bootstrap/experiments/stage0-byte-workspace.patch),
the original declaration pass, and the
[exact mutable-record compiler](../bootstrap/experiments/typed-mutation-compiler.laju).
No build harness, seed or generated binary is distributed here.

On Linux x86-64, two builds in separate clean workspaces give the same
18,550-byte native inventory producer, SHA-256
74aa65f47f7c87c4fcb9af271cd1e9b4aa7fc1e0bb475a59b3b9cd82f97164b8.
Replay checks 49 exact complete LDT1 outputs, 256,114 reconstructed
token kind/start/length triples against independent lexical expectations,
1,547 invalid sources and three standalone tape/arena cap rejects.
Late malformed dense input and high bytes after punctuation produce no
output. An audited test-only clone traces all tokens; the ordinary
inventory emits only LDT1.

The full source is now inventoryable, **not compiled by itself**.
Next integrate packed token access into the actual mutable producer
with a cache disjoint from its native reader staging, then extend
ordinary body/type/ABI support to the actual driver and compiler helpers.
