# Hosted Stage 0 buffer boundary (Linux x86-64)

Use the [historical Linux core](stage0-linux-build-evidence.md) for this
test. Its Git blob is `3c13f3116050baba34545a8312febc5cc4d2bb4f`. The
working copy of `bootstrap/stage0.laju` can change as the reader evolves.
A host already able to compile the historical core
can include the [adapter](../bootstrap/stage0-hosted.laju) immediately
after it in the same Laju compilation unit, with a newline between files.
The adapter does not define an entry point or add imports, allocation,
copying, native I/O, or a new executable format. It calls the core's
existing `compile_standalone` once. Neither component can stand in for the
executable that compiles them.

## Caller contract

Pass the exact source bytes, private scratch, and a writable ELF destination
as three disjoint slices. A positive return is the number of bytes produced;
use only that prefix, not the size of the destination. The adapter rejects
source longer than 65,536 bytes, scratch outside 900 through 65,536 bytes,
or an output slice shorter than 132 bytes with status `-2`. Inside this
envelope the core returns `-1` if the input is unsupported or work/output
capacity is insufficient. Output stays unchanged on either negative status;
scratch is not an output and may change. The adapter never writes a file
or runs the emitted program.

`hosted_stage0_elf_bound` returns zero outside the scratch envelope and
`scratch_bytes - 768` inside it, at most 64,768. The core starts emitting
at scratch offset 888, limits all appended bytes by scratch length, and
copies only the committed output starting at offset 768. The literal path
adds 12 machine-code bytes to a 120-byte header, so source
`fn main() i32 { return 42; }` needs 900 scratch bytes and 132 output bytes.
The bound describes capacity, not the number of bytes a given input will
produce. Programs with helpers, locals or buffered I/O can need more scratch.

## First unmet source primitive

The [record-reference fixture](../tests/bootstrap/stage0-record-reference.laju)
exercises the stock core's private `Build` record and actual `peek` and
`space` helpers. The mutable reference must update the caller's
`Build.cursor`, the following shared reference must observe the same
record, and the other checked fields must not change.

To isolate this slice before the predecessor can compile the entire core,
use this Bash block from the repository root. It writes only the exact
`Build`, `peek`, and `space` lines from the frozen blob and the fixture
from the current commit to standard output. Keep the excerpt separate from
the full core; only the full core can be used with the adapter.

```sh
(
    set -euo pipefail
    export GIT_NO_REPLACE_OBJECTS=1 GIT_NO_LAZY_FETCH=1 GIT_ALLOW_PROTOCOL=file
    stock=3c13f3116050baba34545a8312febc5cc4d2bb4f
    git cat-file -e "$stock^{blob}"
    git cat-file blob "$stock" | sed -n '3,24p;31,50p'
    printf '\n'
    git cat-file blob HEAD:tests/bootstrap/stage0-record-reference.laju
)
```

| Source bytes (escapes denote single bytes) | Cursor after `space` | Byte from `peek` |
| --- | ---: | ---: |
| ` \t// x\nk` | 7 | 107 (`k`) |
| `//` | 2 | 0 (end sentinel) |
| ` /` | 1 | 47 (`/`) |

In the first row, whitespace gives cursor 2, the two slashes give cursor 4,
the comment scan stops at line feed at index 6, and the next whitespace
step gives cursor 7. In the second the comment reaches length 2; in the
third the last-byte slash must stop before any lookahead. These are
source-level expectations, not a run of the fixture. The historical standalone
compiler rejects a leading `struct Build` in its own source: the top-level
dispatcher expects `fn`, and its helper parameters are only `i32`. The
predecessor must support the record, field access, and real references,
not just skip the declaration. See the
[historical self-host gap](stage0-linux-build-evidence.md#first-self-hosting-gap).

## Acceptance once a predecessor is available

1. Use a pinned, reviewed executable according to the
   [seed gate](seed-manifest.md). Compile the source excerpt with fixture,
   then run it on Linux x86-64. Expect exit 0; codes 1 through 5 identify
   individual failures. Repeat with the fixture appended to the complete
   unmodified core after the predecessor supports all its source features.
2. Build a driver around the adapter using that predecessor. Pass
   [exit42](../tests/exit42.laju) with 900 scratch bytes and a 132-byte
   destination. Expect count 132 and the [pinned ELF](vertical-slice.md).
   Verify that the emitted file exits 42. Repeat with ordinary source
   [return41](../tests/canary/return41.laju); its emitted file must exit 41.
3. Prefill the destination and check that rejecting an undersized buffer
   (`-2`) or a syntactically invalid program inside the envelope (`-1`)
   leaves every output byte untouched.

No qualified executable predecessor, native run of this fixture, or
benchmark is supplied by this source-only change.
