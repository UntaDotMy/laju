# Experimental Stage0 byte workspace and two-pass span table

This is an **opt-in source-edited experimental variant** of the exact
canonical Linux x86-64 Stage0 compiler, built by its unchanged frozen
development seed. It is not a change to the default canonical compiler,
a user-language standard, or a release. The test composes the variant
only from the pinned canonical source using exact single-match edits.
No seed replacement or special fixture interpreter is used.

## Explicit bootstrap-only ABI

Programs compiled by the variant may call these three scalar expressions:

    std::bootstrap_workspace_capacity()            // returns 131072
    std::bootstrap_workspace_read(index)           // returns byte as i32
    std::bootstrap_workspace_write(index, value)   // writes byte, returns 0

Inputs use the existing i32 ABI. A valid index is 0..131071 inclusive.
Unsigned x86 bounds checks reject negative inputs and values above that
range before any memory access. Write accepts bytes 0..255 inclusive
and rejects negative and wider values before a store. The runtime trap
is the existing exit-101 path. Write evaluates its index and value
once each, left to right, before bounds validation, and uses the existing
tracked expression stack to restore its index through nested calls.
Read zero-extends the byte; neither operation treats a source i32 as a
pointer. Storage is scoped to one process, zero-filled on entry, and
not written back to the ELF via a file-backed data segment. Capacity
alone does not create a workspace mapping.

The ELF retains the original RX segment at 0x400000. The existing
optional RW non-executable segment at 0x800000 has `p_filesz=0`
and expands from `p_memsz=0x4000` to `0x24000` only when workspace
read/write was compiled (workspace-only or workspace+buffered I/O).
Its start, contents boundaries, and ending address are exact:

| Range | Use |
|---|---|
| 0x800000..0x801000 | Existing buffered I/O counters page |
| 0x801000..0x802000 | Existing 4 KiB input buffer |
| 0x802000..0x804000 | Existing 8 KiB output buffer |
| 0x804000..0x824000 | Added 128 KiB byte workspace, only with workspace access |

All endpoints are half-open, aligned to 0x1000. There is no RWX
PT_LOAD. Existing programs that do not request the workspace
retain their original tested ELF bytes, including buffered-only
`p_memsz=0x4000`, and ordinary programs retain only the RX load segment.
This is not a benchmark claim about producer compile time.

## Real two-pass Laju witness

[The two-pass span example](../bootstrap/experiments/two-pass-spans.laju) is written in the ordinary Stage0 scalar subset
plus the three experimental intrinsics. The variant compiles it to a
3,164-byte Linux ELF, SHA-256
`398ff228cd50efb9c1bd527dba72281db4c68b146160629e5386fd2c8626ada7`.
It reads dynamic source bytes using real buffered input and saves them
at workspace offsets [0,65536). A second pass discovers ASCII
identifier-shaped spans and writes eight-byte little-endian
`{start,width}` records to [65536,131072). It then traverses those
records backward and takes the names directly from the original bytes
at the recorded offsets, preserving bytes out of their arrival order.
It emits nothing for input longer than 64 KiB or more than 8192 span
records. This witness is an ASCII span indexer, not a Laju parser and
not a declaration type checker: it does not interpret comments,
literals, or the significance of matching spans.

The next practical step to a typed two-pass compiler is a real lexical
state machine over the saved source, followed by bounded declaration
records for kind, original name spans, parameter/field schemas and
record layout. Then type-check bodies and lower typed calls using those
stored declaration identities. This workspace gives Stage0-produced
programs the required mutable source and metadata storage. It does not
make the current canonical compiler parse records, accept typed
record/slice formals, or compile its own source.

## Reproduce

Use the [reviewed source patch](../bootstrap/experiments/stage0-byte-workspace.patch)
only in an isolated checkout of canonical development commit
`3cf259d98b3ecdc274068739521e0242530ca0a2`. Verify the source hash first,
then use `git apply --check /path/to/stage0-byte-workspace.patch` followed
by `git apply /path/to/stage0-byte-workspace.patch` in that checkout. The
result must match the experimental source hash below before compilation.
An approved development builder is still required. The builder, native
binaries and test harness are not shipped in this change.

Pinned canonical source: `302be15f48df4662bcae473435897c08f62b5af1a774e5ded990eb9f8cf09bfd`.
Experimental source: `cc84b17bf2e6a19a6389df1ebdd44200f23fa358177c3a5f77bf4b370b8be0f7`.
Three same-host empty-environment builds with the unchanged seed yield
identical 103,743-byte ELFs:
`808c84ee1862a8e292ea7d5cc709049aa88e150192f2ec57a75cc62e7727f7fe`.

The replay compares 256 literal, six nonliteral, and buffered-copy
legacy programs byte-for-byte with the exact unmodified compiler.
GNU as independently checks the emitted access and trap opcodes;
readelf plus explicit ELF header decoding verify the mappings. Actual
native tests include 18 zero/read-write endpoint checks, 12 negative or
out-of-range traps, four evaluation-order checks with observable
side effects, nested calls, and an I/O-state no-alias fixture. There
are 13 malformed-input canary checks and two short-capacity no-write
checks. The independent two-pass oracle checks 98 corpus inputs,
including exact source/table capacity, and three rejected overflows
with zero stdout. No Windows, macOS, mobile, Web, power, release, or
full self-hosting claim is made.

References: [System V ABI ELF program loading](https://gabi.xinuos.com/v42/elf/07-pheader.html)
and [Intel instruction-set reference](https://www.intel.com/content/www/us/en/developer/articles/technical/intel-sdm.html).
