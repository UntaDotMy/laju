# Workspace-built typed caller and real Linux ELF

The frozen experimental workspace Stage 0 builds a second Laju compiler from
[the typed ELF source](../bootstrap/experiments/typed-elf-compiler.laju) (stdin Laju, stdout ELF). This workspace-built
compiler processes a separate, bounded typed Laju unit and writes a full
Linux x86-64 executable. Its entry creates an actual stack record from
validated named literal values, passes a readonly borrow in RDI, calls the
resolved native reader via E8 rel32, and forwards the reader's EAX to Linux
`exit`. HCL1 and GNU tools are comparison oracles, not in the production
path of the workspace-built compiler.

```laju
struct Header { kind: u8, stamp: usize, code: i32, alive: bool }
fn read(h: &Header) i32 { return h.code; }
fn main() i32 {
    let h: Header = Header { alive: true, code: 42, stamp: 9007199254740993, kind: 7 };
    return read(&h);
}
```

This emits a 4,120-byte ELF (SHA-256
`bd461149e48ada7d927e6e3e0917a2d95ab154b923847ddb4a74d5efaf9b18aa`) and
exits 42 on Linux. The 64-bit stamp above is preserved exactly.
The compiler has no special cases for these identifiers, field values, or
member positions.

## Bounded grammar and staging

- Requires 1–16 primitive-only nominal records before any functions, 1–16
  readonly scalar field readers, and one no-argument `main() i32`. Entry
  may precede or follow readers; every reader body must be valid whether
  called or not. Maximum 32 fields per record, 128 fields across records,
  256 bytes of one ABI-aligned record, and 65,536 source bytes.
- Entry body is exactly `let local: Record = Record { member: literal, ... };
  return reader(&local);`. The literal supplies every member once in any
  order. The selected reader and local have to agree on the *same nominal*
  record and reader result i32; a local may not shadow the callee name.
  The fixed status-only profile rejects selected results outside 0–255,
  not just their truncated representation. Local names follow the
  inherited nonkeyword identifier class.
- Literals are exact width integers (unsigned decimal/hexadecimal, signed
  i32 additionally allowing a leading minus) or `true`/`false` for bool.
  In the Laju compiler, eight bounded base-256 limbs check carry before
  committing bytes, including the u64 maximum and signed i32 minimum.
  Missing/duplicate/wrong-type members, unknown names, unsupported
  expressions/borrows, and overflowing literals fail before stdout.
- Exact materialized LDT1 rows provide both the selected reader's argument
  type and record field types, identities, and alignment. The cleaned-up
  lexer dispatch is composition-equivalent to the prior raw profile's
  lexical classes. Before verification, source composition checks the old packed lookup keys, then
  substitutes equivalent, more compact helper definitions. This retains
  63 total source functions to fit the unchanged experimental Stage 0
  compiler. The frozen raw readonly profile is unaffected.
- After materialization, private workspace stages the literal
  `[126192,126448)`, seen flags `[126448,126480)`, byte limbs
  `[126480,126488)`, reader code `[126736,126864)`, and phase state
  `[126864,126892)`; the live header/child/tokens remain unchanged. Only
  after every semantic and output-shape check finishes, the dead source
  prefix `[0,4096+record_size)` is reused to stage the exact ELF. The file
  has a read/execute text load, separate read-only literal load and
  non-executable stack. No host chooses the generated instruction bytes,
  dynamic record layout, destination offset or call target.
- Input rejection status 65 always has empty stdout, including a malformed
  unused reader after valid declarations. Output I/O error returns 74.

## Offline verification

The replay used Linux x86-64, GNU binutils and an approved local development
builder. It pins canonical development commit
`3cf259d98b3ecdc274068739521e0242530ca0a2`, the
[workspace source patch](../bootstrap/experiments/stage0-byte-workspace.patch)
and the independent [typed ELF profile](stage0-typed-header-elf-profile.md).
Only the authored compiler source and evidence are distributed here; the
builder, test harness and generated binaries are not included.

The replay pins every source, recompiles the exact workspace variant in two
fresh directories, and compiles the producer only through that executable.
Both producer ELFs are 31,995 bytes and have SHA-256
`5115dda69ee91aca00101ea184b6552221749cb9967cfb4149628972d2512857`.
It independently compares all ELF bytes to the exact earlier seed-built
typed-output oracle and checks the full startup/reader text against GNU
assembly and literal bytes against ctypes record layout before any native
execution. Result: 54 matched ELFs, 162 real Linux exits, six actual reader
slots including the last of 16, 292 atomic negatives, and the sink-error
case. Includes both source-tail and token-tail workspace allocation and
exact 65,536-byte source boundaries. The native replay was local; it is not a production qualification.

This is a source-to-runnable bootstrap gate for one typed subset. Main
cannot evaluate arbitrary expressions or statements, and this compiler
cannot compile its own source or the full original compiler. No Windows,
mobile, web or production-readiness claim. ABI basis: [x86-64 System V
psABI](https://gitlab.com/x86-psABIs/x86-64-ABI/-/blob/master/x86-64-ABI/low-level-sys-info.tex).
