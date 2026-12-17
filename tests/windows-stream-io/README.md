# Opt-in PE64 stream standard I/O gate

These same Laju inputs pass on the Linux buffered prototype. The native
Linux-hosted Windows emitter built from
`0866f51c3b73be393396168f07a82fede82cbcaa` rejects both without producing a
PE. It supports one `read_stdin_byte()` as the first local initializer,
assignment-only loop bodies, and one terminal `write_stdout_byte(expr)`.
The old synchronous API call borrows local/spill slots. Reusing that inline
sequence in a loop can clobber live values. This directory records a
boundary and future gate; it does not implement Windows stream I/O.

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

Emit the three callable routines in a separate experimental fragment,
shared by expression-level builtins when supported. No fixture detection
and no second parser. Use a separate 56-byte frame and matching per-function
unwind metadata for each runtime routine. At a synchronous API call:
RCX is HANDLE, RDX is the buffer, R8D is requested bytes, R9 points to a
separate DWORD count, and the NULL OVERLAPPED is at caller `[rsp+32]`.
Keep the 32-byte home area and 16-byte pre-call alignment. Don't retain
data across imports in volatile registers or borrow the caller's live
locals/expression spills. An enqueued byte awaiting an internal flush
must have its own saved slot. Use bounded fixups for actual imports and
runtime helpers.

For the buffered mode only, reserve zero-initialized RW, non-executable
state after the existing PE sections (an opt-in `.bss` is suitable).
Reserve 0x4000 virtual bytes for cursors, the input buffer beginning at
+0x1000, and the output buffer at +0x2000. Update image sizing, section
bounds and displacement verification for that mode. Keep the old layout
and exact bytes for programs not using stream I/O. Calls and conditional
expressions must be wired through the existing Windows expression path,
after the independent helper/call work is ready; a single acceptable
grammar is preferable to narrower syntax forks for these fixtures.

Primary references: [Win64 ABI](https://learn.microsoft.com/en-us/cpp/build/x64-calling-convention),
[ReadFile](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-readfile),
[WriteFile](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-writefile),
[FlushFileBuffers](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-flushfilebuffers).

## Native Windows x64 runner gate (unpassed)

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
- Give the child an inherited handle valid for the wrong direction (or
  start it with a broken output pipe in a dedicated process harness).
  Read failure and explicit-flush failure each surface as fixture exit 74;
  neither may be mistaken for EOF or a successful flush. Exercise zero
  progress and partial-success-then-error deterministically against a
  controlled import shim as a separate ABI check.
- Verify pre-existing one-byte PE output and literal PE 41/42 images and
  Linux ELF 41/42 are byte-identical. The entry function and a guarded
  I/O loop must preserve live locals/temporaries across Win32 calls.

The native development replay matched the existing one-shot PE and both
PE/ELF 41/42 digests. On Linux it ran binary echoes of 0, 5, and 18,688
bytes, proved FF became visible while stdin remained open, and observed
exit 74 on wrong-direction stdin and stdout handles. Neither
fixture emitted a PE at the Windows baseline. Source audit CI does not
run these cases. No Windows stream, calculator or release claim follows
from the Linux control, old one-shot proof, or this document.
