# Native Jalin migration gate: exact manifest-to-plan parser

This [Linux x86-64 source experiment](../bootstrap/experiments/jalin-manifest-plan.laju)
implements the narrow [Jalin](architecture.md#toolchain-commands) manifest
grammar in Laju without a Python parser at runtime. The exact existing source-built workspace compiler emitted
the standalone program. It parses **bytes**, not files: it takes the
manifest on stdin and emits only the three canonical plan lines on
stdout. It neither changes nor replaces the actual Jalin command.

Synthetic example input:

```toml
[package]
name = "app"
root = "src/main.laju"

[dependencies]
storage = "vendor/db/storage.laju"
bridge = "vendor/bridge/code.laju"
```

Exact demo plan (LF terminated; no heading or other stdout):

```text
root app src/main.laju
dependency bridge vendor/bridge/code.laju
dependency storage vendor/db/storage.laju
```

That is 107 bytes and SHA-256
`4192719bf9780b64f9f9dc75828026a208d7cf8f61cadb595110941f054271db`,
the same **plan bytes** whose digest the private Jalin prototype uses.
The parser does not perform SHA-256. Python is only the independent
test oracle for the already frozen host policy, not part of compilation
or native parser execution.

## Exact accepted subset

- This is a small manifest grammar, **not general TOML**. The input cap
  is 4096 bytes including whitespace/comments. ASCII printable bytes
  plus tab, LF and CRLF are allowed; a stand-alone CR, high-bit byte,
  NUL or other control byte is malformed. Final LF is optional.
- Exactly one `[package]` table with exactly one `name` and `root`,
  and one `[dependencies]` table with exactly two distinct names,
  in any order. Before a table no assignment is accepted. Whitespace
  around a line or the equals separator is space/tab. `#` starts a
  comment at the first `#` byte, either whole line or after a complete
  row. A `#` inside a quoted path does not form a valid string in this
  subset. The two table spellings are literal. Duplicate/unsupported
  tables and keys fail, not skip.
- Bare keys and module names use `[A-Za-z_][A-Za-z0-9_]{0,31}`, exact
  case, and the root name cannot duplicate a dependency name. Valid
  metadata name spellings do not reserve every Laju grammar keyword:
  for example, `module`, `as` and `i32` can pass the *metadata-only*
  check, and the downstream language/backend retains authority to
  reject them as declared module identities. The parser doesn't widen
  source-name rules or open any file to verify headers.
- Values are one literal double-quoted unescaped word. Path values
  must be distinct, at most 255 bytes, with one to eight slash-separated
  components. Each component is one to 64 ASCII bytes, starts with
  an alphanumeric or underscore, and may continue with those plus
  `.` and `-`. The last component must have a nonempty stem and
  exactly the extension `.laju`. No absolute path, parent/dot
  component, empty segment, escaped shell text, URL, inline table,
  arrays, hooks, registry key, workspace, or arbitrary build values.
  Repeated strings in the three path slots return 66 before unrelated
  path shape checks, preserving the previous host ordering.
- Output is one `root NAME PATH\n` record followed by two
  `dependency NAME PATH\n` records sorted by ASCII dependency name
  (case sensitive). Paths and names retain exact admitted bytes. It
  never includes a filesystem root, identity hash, proof of package
  access, lock, error message, timestamps, or code output.

Only the earlier recorded scalar bootstrap workspace and buffered
stdin/stdout intrinsics are used. The parser validates content and
structure before any canonical output write, including capacity and
duplicate path checks. Status 65 means unaccepted input/grammar, 66
reused path string, 71 insufficient/invalid staged output capacity in
the direct plan helper, and 74 a reported input/output failure. A default terminating signal
such as SIGPIPE may instead end output early. Parse and bound
rejections emit no stdout. This is not a claim of atomic Unix streams
after a valid output begins writing to a failing pipe.

## Bounded workspace and evidence

The standalone reader fills [0,4096). The source-only planner takes
a validated bound and owns checking every input byte, parses into
a separately reset role table [4096,4124), and normalizes only after
the entire plan is proven into [8192,9086). Lexer/output spelling
constants occupy [4608,4683). The output range is at most 894 bytes.
Spans use nonnegative scalar indices, never process addresses. After checking the input bounds and
allowed bytes, inventory resets role metadata. A later valid reparse
is independent of earlier inventory, while early rejected inputs need
not reset it. A failed plan does not touch the output range. The host remains
responsible for trusted paths, lock verification, opening and digest
checking the three files, authorized output and commit.

- Real native parser matches the exact existing Python host policy for
  the canonical fixture, 64 equivalent LF/CRLF/whitespace/comment/order
  variants, nine explicit positive boundary shapes, 59 explicit
  syntax/schema/path rejections, three distinct duplicate-path controls,
  and seven exact-size or newline boundary cases.
- 1,300 reproducible seeded differential edits: 225 native positives
  with exact output and 1,075 rejects with exact status and no output.
  This is a differential suite, not exhaustive arbitrary TOML.
- Nine direct Laju helper canaries prove short output capacity, overwide
  requested capacity, malformed input, exact-capacity maximum of 894
  canonical bytes, and repeat-plan behavior. The canary output prefix
  is checked byte-for-byte and the tail/neighbor sentinels remain
  intact. Each canary also invokes direct negative and 4097-byte
  source bounds before staged parsing. A closed input fd returns 74
  without stdout. Test-only canary entry points never ship in the
  standalone parser.
- Two exact compile invocations of the pinned old workspace producer
  emitted byte-identical 10,187-byte Linux ELFs from the 11,819-byte
  source. ELF has RX code and a bounded RW, non-executable workspace
  mapping, no RWX load segment. Stack flags were not newly qualified.

## Migration design

This closes only the first native migration gate: host manifest
recognition and canonical plan ordering now have real Laju-source
evidence. The straightforward next gate is to bind a reusable,
versioned input/output byte-tape entry in the native project driver and
compare its canonical plan bytes in both actual `jalin lock` and
`jalin build` against the current host before switching policy.
An already-built standalone ELF at fixed Laju workspace addresses
is not a drop-in linked library. Avoid adding a production subprocess
for this parser only to make the name native; a stable callable entry
or native source integration is needed.

The native project driver still needs audited fd-relative path
and lock input admission, file identity snapshots, bounded SHA-256
and a constant compiler identity, plus an owned no-replace commit
implementation. It should keep verifying the complete immutable
source/plan/artifact bytes, not trust an existing executable or an
untrusted borrowed metadata tape. Graph planning/direct code emission,
module identity and package features are separate from this parser.
The frozen launcher, compiler, lock and stopwatch/protocol proofs
are unchanged. No registry, hooks, network, filesystem access
widening, installer, new platform, benchmark improvement or
native end-to-end Jalin is claimed.

## Verification boundary

The privately replayed workspace compiler SHA-256 is
`808c84ee1862a8e292ea7d5cc709049aa88e150192f2ec57a75cc62e7727f7fe`.
The standalone output SHA-256 is
`66eb37751e8d639056e07712f639eef3daee9afdbf6f33a4ec99f393b0d376f6`.
Independent verification also compared 3,822 cases with both prior
manifest oracles. This source-only proof contains neither the pinned
compiler nor the generated parser, test adapters or private logs.
Grammar design reference only: [TOML 1.0](https://toml.io/en/v1.0.0);
mapping verification reference: [ELF program loading](https://gabi.xinuos.com/v42/elf/07-pheader.html).
