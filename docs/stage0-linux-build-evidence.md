# Exact canonical Stage 0 build and Linux runtime gate

The frozen development seed compiled the complete, unchanged
`bootstrap/stage0.laju` from development commit
`3cf259d98b3ecdc274068739521e0242530ca0a2`. The tracked [historical snapshot](../bootstrap/snapshots/stage0-3c13f311.laju) is
**the same Git blob**, `3c13f3116050baba34545a8312febc5cc4d2bb4f`,
not a new implementation or a new build. From a checkout containing this
snapshot, verify the source without fetching historical branches:

```sh
git cat-file blob HEAD:bootstrap/snapshots/stage0-3c13f311.laju | sha256sum
```

The expected digest is listed below. This source defines only the
buffer-to-buffer Linux x86-64 `compile_standalone` core. It is not
the shared frontend in `src/compiler/`, an executable driver, a seed,
or the planned `lajuc` or `jalin` tool. The previously recorded
development builder produced a compiler that consumes Laju source on
stdin and writes ELF bytes to stdout. The development builder and host
packaging are **not** supplied by checking out this source. The earlier
local exit-42 runs do not qualify a [published artifact](stage0.md).

| Artifact | Bytes | SHA-256 |
|---|---:|---|
| Frozen experimental seed | 833112 | `aa74f2b05844ded5fe1ef7d2bc58790b4ecd4e507e34df444ce83e2cd4d87733` |
| Exact canonical source | 50622 | `302be15f48df4662bcae473435897c08f62b5af1a774e5ded990eb9f8cf09bfd` |
| Actual seed-built canonical compiler | 98320 | `5f8cd918fa611bc5917f4a9dab5119ad05fcccf0227e735fdfdb0cf3e37dc803` |
| Actual canonical compiler output for literal exit 42 | 132 | `de7c40a2373b1f7e6c4a42113cea1a4c3d2f19aabd9ce559cb535c70e0453179` |

## Reproduce

The development builder and replay harness are not distributed by this
repository. Given the exact approved builder and source named above, the
recorded Linux x86-64 procedure used empty working directories, no inherited
environment and a direct source-file invocation:

    env -i /path/to/approved-seed compile-stage0-stdio /path/to/bootstrap/snapshots/stage0-3c13f311.laju -o /new/canonical-stage0

The resulting compiler accepts source on standard input, not path arguments,
and emits the binary on standard output. Example for a verified local build:

    printf 'fn main() i32 {return 42;}\n' | ./canonical-stage0 > ./exit42
    chmod 700 ./exit42
    rc=0; ./exit42 || rc=$?
    test "$rc" -eq 42

The three actual outputs were byte-identical, executable (mode 0755), and
ELF64 x86-64 ET_EXEC with one RX PT_LOAD at 0x400000 and entry 0x400078.
The compiled executables were each invoked directly with stdin input,
an empty environment and captured stdout; all three agreed on the byte
stream and accept/reject results. For literal inputs, an independent GNU
assembler + ELF-field oracle constructs **expected** exit code bodies
and headers. Only the actual compiler's emitted bytes are written,
chmod 0700 and executed. No oracle bytes substitute for a product.

- All 256 numeric exit statuses, written as accepted bare decimal token
  forms, match the independent oracle exactly, and their actual products
  exit at the expected status. Five more forms, including line comments,
  leading zeros and exactly 65,536 source bytes, produce the golden 42.
- Six nonliteral products execute with status 42: constant arithmetic,
  conditional, typed two-argument helper, local-variable while loop,
  two-local while loop, and signed division through a helper. They are
  distinct executable byte streams, not the literal fixture.
- A 531-byte genuine byte-copy program successfully copies four streams
  stdin→stdout, including NULs, 0xff, and all byte values.
- 27 malformed or unsupported inputs are rejected with exit 65 and
  zero output, including negative or >255 literal, missing syntax, block
  comment, wrong entry/return type, 65,537 input bytes, leading record
  declaration, a recursive helper and the full canonical source itself.

## First self-hosting gap

The generated canonical compiler **rejects the unchanged source used to
build it** (exit 65, empty stdout); the initial `struct Build` is not
accepted by its function-only declaration dispatch. The control
`struct Simple {x:usize} fn main() i32 {return 42;}` also fails, while
the same main without the struct compiles. This is consistent with the
actual top-level loop in `compile_standalone`, which requires `fn`,
and the helper definition route in `emit_function`, which does the same.
Adding only a syntax skip would not close the gap: actual helper parameter
reading accepts i32 rather than canonical typed references and slices,
and later stages must preserve real layout and call semantics.

This gate establishes original source → canonical Stage 0 → runnable
Linux products, not canonical Stage 0 → full Stage 1 or production.
Builds ran on one Linux worker. No Windows, macOS, mobile, web, remote
CI changes, new seed or performance claim is made.

Reference for ELF fields: [System V ABI ELF header](https://gabi.xinuos.com/elf/02-eheader.html)
and [program header](https://gabi.xinuos.com/v42/elf/07-pheader.html).
