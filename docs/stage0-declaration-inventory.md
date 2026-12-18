# Workspace-compiled two-pass declaration inventory

The [scalar inventory source](../bootstrap/experiments/declaration-inventory.laju) is compiled **by the reviewed experimental
workspace Stage0 executable**, not directly by the seed. The seed builds
only that source-edited compiler and the separate reference oracle. At
runtime the new compiled program reads source bytes, tokenizes into a
bounded workspace tape, then inventories typed top-level declaration
headers using that tape. There are no canonical record or function name
tables. This is a declaration inventory, not a compiler or body type
checker, and does not establish canonical self-hosting.

| Artifact | Bytes | SHA-256 |
|---|---:|---|
| Original canonical Stage0 source | 50622 | 302be15f48df4662bcae473435897c08f62b5af1a774e5ded990eb9f8cf09bfd |
| Original source plus pinned workspace patch | 53727 | cc84b17bf2e6a19a6389df1ebdd44200f23fa358177c3a5f77bf4b370b8be0f7 |
| Seed-built experimental workspace compiler | 103743 | 808c84ee1862a8e292ea7d5cc709049aa88e150192f2ec57a75cc62e7727f7fe |
| Authored inventory scalar source | 17609 | e8e0c77afcdaf19ac6b71a96b375e43f979cfa888ce9261549127856d56c46c8 |
| Workspace-compiler-produced inventory | 15558 | 0ad576e7c386c89fc082d834df5031e4b3fd81aed27088808a7807516dd7a299 |
| Derived SDI1 on full canonical source | 57965 | acd2d3eba86239f1df1e274c358ddfb113641231ee816db7d24816c5593d855b |

## Real lexical and declaration passes

Workspace offsets are disjoint, half-open ranges:

- [0,65536): source bytes, input capped at 65,536.
- [65536,126016): up to 12,096 five-byte token records.
- [126016,126976): fixed parser cursors, current child name references,
  and a 64-deep bracket stack.
- [126976,131072): up to 128 completed 32-byte declaration headers.

The lexical pass matches original LDT1 tokenizer boundaries for ASCII
names/keywords, ordinary whitespace, line comments and nonnested block
comments, decimal/hex-shaped numeric tokens, quoted strings with escaped
bytes, and single/two-byte punctuation. Comments and whitespace are not
part of the tape. Numeric spellings are a **lexical** inventory, not
integer validation inside a body: examples such as bare 0x or suffixed
tokens follow the original lexer's token boundaries. Unknown source
bytes outside comments or strings, unterminated comments/strings,
overwide spans, and exceeded limits are rejected. The packed two-symbol lookup requires
an ASCII right-hand byte, so a byte from 128 to 255 cannot carry into the
left byte's key. High bytes in a successfully closed comment or quoted
string are opaque, matching the pinned original lexer.

The declaration pass consumes leading structs then plain or public
functions. It validates declaration and child names, uniqueness, up to
32 children, supported scalar fields, explicit function parameter
types, earlier nominal record references or byte-slice borrows, and
optional primitive returns. Bodies are recorded by type-aware structural
bracket balance (round, square and curly), not evaluated. Delimiters in
a single string token are ignored. It does not support imports, enums,
generics or arbitrary typed bodies. No stdout is emitted until both
passes accept the input. Syntax/limit failure is exit 65 with no bytes.

## Private binary format

All whole words are little-endian. SDI1 begins with ASCII SDI1 and three
u32 words: original input size, token count, declaration count. It is
followed by the contiguous five-byte token records (kind byte, source
start u16, length u16), then contiguous 32-byte declaration headers.
There is no EOF token. Token codes 1–4 represent name, number, string
and multi-byte symbol; 5–9 distinguish pub/fn/struct/mut/other keyword;
10–15 distinguish primitive spellings; a single punctuation token uses
its ASCII code. The replay normalizes these private codes to the
original LDT1 lexer categories before byte-span comparisons.

Each declaration header is the exact projection of the original LDT1
eight u32 header words: kind (1 record, 2 function), name start, name
length, declaration start, opening body brace offset, end-exclusive
offset, child count, and primitive-result code plus 256 for public
functions. LDT1's variable child records are not exported. Their
signatures are validated during the inventory. This packet is not a
general LDT1 replacement, parse tree, or code artifact.

## Reproduce and next gate

Linux x86-64 verification pinned canonical development commit
`3cf259d98b3ecdc274068739521e0242530ca0a2`, the
[workspace source patch](../bootstrap/experiments/stage0-byte-workspace.patch),
and the original declaration pass. It used a private approved development
builder, Python 3, GNU patch and readelf. Only Laju source and observations
are supplied here; the builder and replay harness are not distributed.

The replay builds the exact workspace compiler twice, uses it to build
the inventory twice, and compares both runtime products. A separate
extracted original lexer/declaration-pass oracle checks token category,
start and length and the exact header projection. The full canonical
source produces **11,193 tokens and all 62 declarations (2 records
and 60 functions)**. The inventory also inventories its own authored
source into 58 headers; this is not self-compilation. Observed:
**112 exact positive projections, 3,220 atomic malformed rejections,
and one additional atomic token-capacity rejection**. This includes
every high byte (128–255) after every accepted ASCII punctuation
character (3,072 tests), and nine valid/invalid high-byte contexts in
and around strings and comments. The replay checks
the inventory ELF has distinct RX and RW/non-executable load segments
and uses the pinned experimental workspace.

Next, emit typed child rows and preserve declaration and member identities
through body lowering. The canonical unit's header projection and tokens
fit comfortably, but adding child rows within the current fixed worst-case
workspace needs a separately bounded region or a carefully specified
reclamation strategy; do not overlap source/tape that later passes need.
The original canonical compiler still does not compile its own source.
No change to default Stage0, frozen seed, or product/platform claims.

Design context: [LLVM tutorial: lexer tokens and source processing](https://llvm.org/docs/tutorial/MyFirstLanguageFrontend/LangImpl01.html).
