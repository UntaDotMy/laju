# Linux x86-64 compiler host boundary

Status: source prerequisite only. The proposed first command is
`laju compile INPUT -o OUTPUT`. The Laju driver has an in-memory entry
point but no runnable command-line entry point, filesystem runtime, or
qualified bootstrap seed. This does not prescribe the temporary seed's
invocation or change the official exit42 gate.

## Read and compile before publication

1. Validate arguments before opening files. Treat pathnames as
   operating-system bytes, not as UTF-8 source text.
2. Read source into bounded caller-provided storage. Advance by the
   actual number of bytes read. A nonempty request returning zero means
   EOF. At the buffer limit, check for an extra byte without writing
   beyond the buffer.
3. Compile in memory. Do not begin publication until compilation
   succeeds. A read or compile failure must not create a destination
   or modify an existing destination.
4. Return nonzero on failure and send diagnostics to standard error.
   Keep the successful exit42 and canary path silent.

`src/std/linux_io.laju` classifies the raw signed result in `rax`, not a
libc `-1` returned with a separate errno. A positive result advances by
that many bytes; a short read or write is not an error. Retry
`-EINTR` without advancing. A zero-byte write for a nonempty request
fails rather than spinning. Other errors, including `EAGAIN` on a
blocking-file path, fail instead of busy-looping. Impossible transfer
sizes fail as boundary errors.

## Publish a complete file, never a partial one

- Hold the destination's parent directory descriptor. Create an
  exclusive regular file in a private staging directory on that same
  filesystem, with no final name visible. Restrict the initial
  boundary to a user-controlled destination directory.
- Write all bytes and set executable mode on the descriptor before
  closing. On write, mode, or close failure clean up only owned staging
  entries. Do not retry Linux `close` on a descriptor that may already
  have been released.
- Commit with `renameat2` and `RENAME_NOREPLACE` relative to held
  directory descriptors. A destination collision, including a symlink,
  must leave the previous entry untouched. Never emulate this with a
  check followed by a replacing rename. An unsupported syscall or
  filesystem is a failure, not grounds to weaken the rule.
- Successful rename commits the result. Cleanup failure after
  publication cannot undo it. This is atomic publication, not
  persistence after power loss.

Still missing: the ABI-backed `argc`/`argv` entry point, usable allocator
and vector storage, actual Linux syscall invocation, and a compiler
stage for this command. The instruction encoder can emit a syscall
opcode; it is not the runtime that invokes it.

## Acceptance

The source contract fixture `tests/host/linux-transfer.laju` must be
run by a compiler stage later. When the host command is runnable, check
exit42 and the canary, bad inputs with absent and pre-existing outputs,
output collisions and symlinks, and a write failure after partial
progress. Check the output bytes and executable mode, status, sentinel
contents and staging cleanup. A source audit is not a runtime pass.
The official gate is in [seed-manifest.md](seed-manifest.md).
