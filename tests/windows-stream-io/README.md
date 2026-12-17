# Opt-in PE64 stream standard I/O gate

This opt-in Stage0 PE target lowers buffered stdin/stdout/flush expressions
to three Win64 runtime routines. It uses the same Laju test inputs as the
Linux buffered prototype, including conditional expressions and repeated
reads inside a loop. The separate, older one-byte forms retain their API
and exact emitted bytes; mixing raw and buffered I/O on the PE target is
rejected to avoid bypassing prefetched input or queued output.

This is an experimental Linux-hosted compiler emitting Windows programs,
not a Windows-hosted compiler, self-hosting, or a general Windows release.

## Runtime contract

Expose the same experimental byte API as Linux:

| Entry | Inputs | Result in EAX |
| --- | --- | --- |
| `read_stdin_byte_buffered()` | none | 0–255 for a raw byte, -1 at EOF, -2 on I/O error |
| `write_stdout_byte_buffered(value)` | i32 in ECX | 0 when enqueued, -2 on I/O error; trap 101 outside 0–255 |
| `flush_stdout()` | none | 0 when pending output has been written, -2 on I/O error |

Only inherited synchronous file handles and byte-stream pipes are in
scope. No text conversion, console input semantics, message-mode or
overlapped handle support. No implicit flush at exit; the application
checks the return from an explicit flush. As in the Linux prototype, a
flush drains the application buffer through successful writes; it is not a
disk durability guarantee or a request to wait for the pipe reader.
Do not call `FlushFileBuffers` as part of this contract.

Use `GetStdHandle(-10)` for input and `GetStdHandle(-11)` for output.
Null and `INVALID_HANDLE_VALUE` are errors; don't close inherited handles.
A 4096-byte refill only runs when cached input is exhausted. On success
verify the DWORD count is in 1–4096 before publishing new cursors. A
successful zero count on a disk file is EOF; on a byte pipe it can
correspond to a zero-byte write and is retried. Check type through
`GetFileType`; after a failed `ReadFile`, call `GetLastError` immediately.
`ERROR_HANDLE_EOF` and a pipe's `ERROR_BROKEN_PIPE` are EOF; other failures
are errors. Read a byte with zero extension so NUL and FF remain data.

Buffer up to 8192 output bytes. Flush when full before enqueueing a new
byte or when called explicitly. Drain with `WriteFile` while pending
bytes remain. Advance only by a positive count at most the requested
length; a false BOOL, zero progress or an impossible count returns -2.
On failure after a successful short write, retain the unwritten tail so
a retry does not duplicate consumed bytes. Reset both output cursors only
on success. An empty flush succeeds without opening or querying stdout.

## Integration boundary

The three callable routines are emitted by the Laju PE generator. It
uses the existing expression parser and explicit runtime-call fixups. Each
routine has a separate 56-byte frame and its own unwind metadata. At a
synchronous API call:
RCX is HANDLE, RDX is the buffer, R8D is requested bytes, R9 points to a
separate DWORD count, and the NULL OVERLAPPED is at caller `[rsp+32]`.
Keep the 32-byte home area and 16-byte pre-call alignment. Don't retain
data across imports in volatile registers or borrow the caller's live
locals/expression spills. An enqueued byte awaiting an internal flush
must have its own saved slot. Use bounded fixups for actual imports, runtime helpers and RIP-relative buffer
access. Conditional arms use their own spill level, preserving a caller's
live operands and arguments.

Buffered mode reserves zero-initialized RW, non-executable `.bss` after
the existing PE sections. The 0x4000 virtual bytes hold four DWORD cursors
at +0/+4/+8/+12, the input buffer at +0x1000, and the output buffer at
+0x2000. The section has no file bytes. Programs not using the new builtins
retain the old layout.

Primary references: [Win64 ABI](https://learn.microsoft.com/en-us/cpp/build/x64-calling-convention),
[ReadFile](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-readfile),
[WriteFile](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-writefile),
[FlushFileBuffers](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-flushfilebuffers).

## Native Windows x64 runner gate

Run the exact candidate PE on Windows x64, recording the pinned compiler
identity, fixture and emitted PE hashes, machine architecture, exit status
and hex/digest of output. Drive redirected pipes as binary streams with
timeouts; don't use shell text pipelines or close stdin early in the
flush test. Check empty stderr. Require all of:

- [buffered-echo.laju](buffered-echo.laju): empty pipe exits 0 with no
  output. Input hex `00ff300aff` echoes byte-for-byte and exits 0.
  Repeat 00–FF 73 times (18,688 bytes) to force multiple refills and flush
  boundaries. Repeat the same data through redirected disk input and output.
- [flush-before-wait.laju](flush-before-wait.laju): keep stdin open;
  stdout must yield literal FF before input or EOF is supplied. Close stdin
  afterward; expect exit 0 with no further output. A process that only
  writes at exit fails this assertion.
- [grouped-buffered-helper.laju](grouped-buffered-helper.laju) combines the
  inherited grouped/lazy conditional lowering and a two-argument helper
  with actual buffered I/O. Input 0 must produce one byte (hex 06);
  input 5 produces hex 10. Input FF is rejected by the program as exit 74
  with empty output.
- Give the child an inherited handle valid for the wrong direction (or
  start it with a broken output pipe in a dedicated process harness).
  Read failure and explicit-flush failure each surface as fixture exit 74;
  neither may be mistaken for EOF or a successful flush. Exercise zero
  progress and partial-success-then-error deterministically against a
  controlled import shim as a separate ABI check.
- Verify pre-existing one-byte PE output and literal PE 41/42 images and
  Linux ELF 41/42 are byte-identical. The entry function and a guarded
  I/O loop must preserve live locals/temporaries across Win32 calls.

## Local source-build replay

Two builds of the Linux-hosted compiler generated identical native bytes
(SHA-256 `637efec94bd7cdf27b4a2125f62a4b2e49034ccd62a96e35b296d90a7a78302b`).
Both compiled the original two Laju fixtures and the grouped helper. The three runtime function
bodies matched the independently exercised ABI routines after checking
each import, code and state relocation. All 256 literal PE images, 24
other accepted Windows fixtures, and ELF 41/42 stayed byte-identical.
Seven malformed or mixed raw/buffered forms produced no executable.

| Generated program | PE SHA-256 |
| --- | --- |
| `buffered-echo.laju` | `a9362e2023b711c196645ced1812910811906c5189c3915cc7044817d9aca1c7` |
| `flush-before-wait.laju` | `fe638cc0158ecd3eb5a8473b8e953642da09d2977b7215e23a3020acc3f47dd3` |
| `grouped-buffered-helper.laju` | `1e46e2eee57905382a0081e7195bca4d47f972b65381e2f6a7fe3481d425d5aa` |

Repository audit CI does not run native Laju. The local source-build
replay is separate from the Windows runner gate above. GitHub Actions run
50086430508, job 154420647090, passed these three exact output binaries on
Windows Server 2022 x64. No calculator,
bootstrap qualification, or performance claim follows.
