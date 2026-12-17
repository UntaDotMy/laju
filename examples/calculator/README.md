# Native calculator example

A streaming integer calculator in Laju. It reads one expression per line
from standard input and prints one signed decimal result per valid line.
The supported operators are `+`, `-`, `*`, and `/`. Operands are signed
decimal i32 values; division truncates toward zero. LF and CRLF are
supported, and the last line need not end in LF.

The example stops at the first malformed line, division by zero, or
overflow. Previous results remain on stdout; stderr reports the line
number and reason, and exit status is 2. Normal completion exits 0;
a returned I/O error exits 3 and reports `io-error` if possible.
The example keeps the experimental Linux entry point's default SIGPIPE
behavior and does not normalize inherited closed standard descriptors.

## Run on Linux x86-64

This is for trusted inputs using the independently verified native
[experimental compiler snapshot](https://github.com/UntaDotMy/laju/tree/12a31506696b42ac1a35750184fd243f47652d08/bootstrap)
with opt-in buffered stdin/stdout plus literal stderr writes. It is not
supported by every Stage 0 version. The snapshot does not distribute a
ready-to-run toolchain or qualify as a production compiler. The commands
below expect a locally built, already verified compiler available via an
absolute `STAGE0` path. Its stdin accepts Laju source and its stdout
returns ELF bytes. Use a new scratch directory for the output.

```sh
workdir=$(mktemp -d)
"$STAGE0" < examples/calculator.laju > "$workdir/calculator" &&
chmod u+x "$workdir/calculator" &&
printf '2 + 3\n7 - 9\n6 * -3\n-7 / 2\n' | "$workdir/calculator"
```

Expected stdout:

```text
5
-2
-18
-3
```

For `5 + 6`, `1 / 0`, and `8 * 8` on separate lines, stdout contains
only `11` followed by LF; stderr is `line 2: division-by-zero` followed
by LF; the process exits 2.

## What was verified

The native Linux executable matched 32 exact stdout/stderr/exit fixtures
and the byte-for-byte stdout for 100,000 mixed arithmetic records in an
independent Rust comparison kit. That batch's expected stdout SHA-256 is
`084a56d49c732e2617d298a5f5d7604abd31bfcf499ee74c6a7c60129e0bbd4e`.
Additional checks covered integer boundary conditions, malformed inputs,
stdout flush order, and returned I/O failures.

The 191 lines in this example include all application helpers. No
performance result is asserted for this source: the earlier timing
study used a separate pinned 240-line buffered calculator with the
same contract but different diagnostic code. No Windows results or
production compiler claims are made here.
