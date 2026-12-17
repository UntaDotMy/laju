# Win64 stderr in the experimental PE target

`std::write_stderr_byte(i32)` writes one raw byte and traps at status 101
for values outside 0–255. `std::write_stderr("literal")` writes decoded
literal bytes using the same `\\n`, `\\r`, `\\t`, quote and backslash escapes
as the Linux prototype. A successful call returns 0; a failed write,
zero progress, impossible count, or invalid inherited handle returns -2.
An empty literal performs no OS call. For a failed call after a successful
short write, some diagnostic bytes may already have been written; this
unbuffered API does not promise atomic diagnostics.

Both builtins use the same 72-byte Win64 helper and its own unwind
record. It acquires inherited stderr through `GetStdHandle(-12)` and
advances by the exact synchronous `WriteFile` byte count. It does not
redirect stdout or flush stdout implicitly. The calculator explicitly
calls `flush_stdout` before writing an error message. This preserves the
ordering when both handles point to the same file or pipe.

Literal bytes are bounded to 2,048 per compiled input and staged above
the maximal .text scratch. The compiler writes them to a read-only,
non-executable `.rdata` section only when used. Programs that also use
buffered I/O retain separate writable, non-executable `.bss`. No literal
or raw stderr use changes existing one-byte or buffered I/O output bytes
when those new builtins are not selected.

| Fixture | Stdout | Stderr | Exit |
| --- | --- | --- | --- |
| `stderr-byte.laju` | empty | one byte `2a` | 0 |
| `stderr-literal.laju` | empty | `line 1: overflow` then LF | 0 |
| `stderr-empty.laju` | empty | empty | 0 |

Local source-build replay produced identical images for all 256 previous
literal PE exits, 24 older Windows specimens, and all three native-tested
buffered I/O specimens. Literal sizes 1, 511, 512, 513 and 2,048 emitted
with the expected section alignment; a 2,049-byte literal emitted no PE.
The compiled program can only address literals from its own bounded
pool, not a caller-supplied pointer.

Two clean Linux builds using the development seed matched:
native PE emitter SHA-256
`12812657895001c2b1e642b6ce78826bf97c3e868076e164f4d99b1846d64ba6`.
The same exact 191-line calculator example from source `5caa433` produced
an 11,264-byte PE (SHA-256
`f950d2cb5eff3bccb92a6408f9fd1105d6343f5eff76caf5f49658f540928ba2`).
This uses the experimental seed's 128-function limit unchanged. It is
a Linux-hosted compiler that emits Windows programs, not a Windows-hosted
compiler, self-hosting, production toolchain, or performance comparison.
