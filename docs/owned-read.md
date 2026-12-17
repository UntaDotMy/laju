# Bounded input for the inventory CLI

**Status:** an experimental, executable scalar classifier plus an owned-file
API proposal. There is no implemented Laju named-file feature. Today's
inventory app reads borrowed standard input. Shell redirection tests
file-backed stdin; the experimental compiler's host file command is not
an application file API.

## Native classifier

The internal functions in [the scalar source](../src/std/bounded_read.laju)
do no OS calls, memory access, allocation, or handle operations.
`bounded_read_count(request, count)` accepts requests 1–4,096 and counts
0 through the request. It returns -3 for an invalid request, -4 for an
invalid count, or the checked count. Zero here is unresolved, not EOF.
An eventual caller must also check the writable slice length before
asking the OS for bytes.

`bounded_read_end(kind, event)` maps defined normalized inputs:

| Source | Successful zero, nonempty request | EINTR | EAGAIN | HANDLE_EOF | BROKEN_PIPE | Other OS error |
| --- | --- | --- | --- | --- | --- | --- |
| Linux file or borrowed byte pipe (0) | EOF | Interrupted | WouldBlock | I/O | I/O | I/O |
| Windows disk (1) | EOF | I/O | I/O | EOF | I/O | I/O |
| Windows borrowed byte pipe (2) | NoProgress | I/O | I/O | I/O | EOF | I/O |

Events are 0–5 in table order. EOF is 0, NoProgress -1, I/O -2,
Interrupted -5, and WouldBlock -6. Unknown source kinds or event values
return -4. A real adapter must keep the raw OS error separately.

With the reviewed Linux experimental stdin-to-ELF profile at `$STAGE0`,
compile the combined scalar and [fixture](../tests/bounded-read/native-classifier.laju)
into a new scratch location `$work`:

```sh
cat src/std/bounded_read.laju tests/bounded-read/native-classifier.laju |
    "$STAGE0" > "$work/read-classifier"
chmod u+x "$work/read-classifier"
printf '\001\000\002\000\004\000\000' | "$work/read-classifier"
```

Expected exit status is 42 with no output: the Windows pipe rule for
BROKEN_PIPE maps to EOF in the model. This runs only the Laju classifier
on Linux; it does not call `ReadFile` or verify a Windows program.

An independent Linux replay passed 1,124 count cases, 70 source/event
cases, ten malformed frames, a wrong-expectation check, and a closed-input
check. Repeated fixture builds were byte-identical. Separately generated
scalar probes also passed signed i32 extremes and both frozen ELF canaries.

## Proposed owned-file boundary

First support read-only `inventory --file PATH` for ordinary regular files.
No flag continues to use borrowed stdin. The proposed opaque, machine-width
`OwnedReadFile`, `open_existing_read(path)`,
`read_chunk(&mut owner, scratch, requested)` and `close(owner)` are design
names, not working API examples. No hidden heap allocation, public raw
handle, global stdin redirection or CSV logic in the platform bridge.

Expose exactly the positive prefix of a short read. Report raw platform
error identity and expose no prefix on error. On close, consume the owned
handle even on failure and preserve earlier primary diagnostics. Close
before reporting a successful summary. A close failure after otherwise
valid input must be an I/O error with empty stdout. Never close borrowed
stdin. Two independent readers must not share a cursor or scratch buffer.

- Linux: [openat](https://man7.org/linux/man-pages/man2/open.2.html) read-only,
  close-on-exec, nonblocking-open, no controlling terminal. Inspect the
  exact descriptor for a regular file before reading. Do not treat fd 0
  returned by open as borrowed by number. A nonempty [read](https://man7.org/linux/man-pages/man2/read.2.html)
  can return zero for EOF, a positive short count, EINTR, or a distinct
  EAGAIN/EWOULDBLOCK. Bound retries and never blindly retry Linux
  [close](https://man7.org/linux/man-pages/man2/close.2.html) on a recycled descriptor.
- Windows: [CreateFileW](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-createfilew)
  with read-only existing-file, synchronous non-inheritable input. Preserve
  UTF-16 and full-width HANDLEs; check INVALID_HANDLE_VALUE and verify a
  non-directory disk file on the opened handle. Capture the original error
  immediately after [ReadFile](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-readfile)
  fails; apply pipe rules only to an admitted byte pipe. Named-file scope
  excludes pipes. [CloseHandle](https://learn.microsoft.com/en-us/windows/win32/api/handleapi/nf-handleapi-closehandle)
  only on the owned handle.

Reject embedded NUL and unsupported device namespaces. This is ordinary
user-selected path handling, not the module loader's project-root confinement
or permission to open adversarial paths.

## Integration acceptance

Use pinned, synthetic fixtures with real native application builds on both
Linux x86-64 and Windows x64. Check ordinary paths, spaces/non-ASCII paths,
missing/denied/directory input, rejection of nonregular sources, empty and
short final reads, buffer edges, LF/CRLF/EOF bytes, duplicate independent
readers, no leak or inheritance, and close once across failure. Test
injected invalid counts and late close failure without changing input
bytes or emitting a successful result. Compare exact stdout, stderr, and
exit codes to the pinned inventory stdin corpus. Validate real borrowed
pipe behavior separately; never infer it from a disk case or from inspecting
a cross-built executable.

The existing Linux inventory proof is only borrowed, file-backed stdin and
native byte pipes: six fixture files, would-block with the writer still
open vs EOF when closed, and a directory-input I/O error. It does not
verify the proposed named-file route or native Windows inventory support.
