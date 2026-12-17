# Windows Stage0 file command proof

This verification-only branch runs a native Windows x64 file adapter with
the exact Laju PE-emitting core already verified at
`73f5362c9bbf8b5626740b62f1854d5f79692707`. The executable recognizes
`compile INPUT -o OUTPUT`, with actual UTF-16 paths. This is an experiment
for the pinned Windows PE subset, not a distribution, production Windows
CLI, Windows-native Seed A, or self-hosting proof.

## Bounded file behavior

- `0`: the output was published. `64`: incorrect arguments. `65`:
  rejected source. `74`: path, file, write, flush, or no-clobber failure.
  This small proof reports by exit status and does not print diagnostics.
- Ordinary relative and drive-qualified names are supported through
  Win32 wide-character APIs. The adapter bounds normalized paths in
  UTF-16, rejects UNC/device prefixes and alternate streams, and does
  not claim long-path support or sandbox untrusted filesystem redirects.
- The input is a disk file; at most 65,536 bytes are accepted. No output
  is opened until the trusted Laju core has returned a complete output
  within its bounded private buffer.
- The adapter exclusively creates an owned sibling temporary file using
  `CREATE_NEW`. It writes the complete PE, checks progress and count,
  flushes the file, and publishes by handle using
  [FileRenameInfo](https://learn.microsoft.com/en-us/windows/win32/api/winbase/ns-winbase-file_rename_info)
  with replacement disabled. No truncate, unlink, or copy fallback is
  used for the destination. A failed write or rename requests removal
  of only the owned temporary file by handle. A process crash or a
  cleanup failure can leave that sibling, not a partially published
  final executable. This is not a durability claim across power loss.

## Reproduction and audit

The prior proof's source, seed provenance, and Linux cross-compile
control still apply. The Laju machine code is the exact same 124,722
bytes, SHA-256
`0c296be20d5c951a788106330e7044e634560b46d23119799a0d53de2d5f0bbc`.
The CI job reads the prior workflow fixture as data from its immutable
commit; checks the entire prior PE and core digest; then reuses that
core without recompiling, rewriting, or relocating its bytes.

The new 1,140-byte out-of-tree Win64 bridge was assembled once from
MIT-0 source SHA-256
`a6bedc0202254877569012c8b0ec9f42c9b92a972d58f6801eabe506e518795e`.
Its machine-code SHA-256 is
`c98b762d9fe1f0838f752bc1462d01c6c9413c33915b98bdde262f0a24fe56a9`.
The PE packer (scratch MIT-0 source SHA-256
`1d5ceb614580bc6161bb498cd0f3a2a427a4e253046b9c1dc1e00abb8ceaff42`)
only packages already built machine code. No assembler, compiler, or
network operation is available to the native process; it imports only
the Windows argument/path/file functions and process exit listed by
the fixture audit.

Only a small bridge/header delta is carried in this verification
workflow: 1,206 compressed bytes (SHA-256
`b83bf3bc62bd4c9edb32aa5451e518ae45a667f73aca1bebf8d314a6cad0900b`),
expanding to exactly 6,350 bytes (SHA-256
`587c6069456551d7d597def5fa0b7d5f271c15b3b9593ca4145a01b93c52b5a4`).
With the exact pinned core reinserted, the PE is 131,072 bytes, SHA-256
`45531a431518692ce86339f159ef7dc786c897b57c6508854b2d20ef31dd7f34`.
No new compiler core or precompiled application image is embedded.

The runner uses an immutable checkout action in read-only mode, does
not persist credentials, and treats the checked-out fixture as data
only. The child environment excludes checkout and runner credentials.
It exercises regular and Unicode filenames, checks generated PE bytes
against independent Linux cross-build hashes, and runs the generated PE.
Separate cases require a malformed command, invalid/oversized source,
and missing input to leave no output; test preservation of an existing
file, input/output alias, and directory; and require two simultaneous
writers to leave one complete output with no leftover temporary files.

The out-of-tree Seed A, host bridge assembly, and packaging recipe
are not public repository source. The public verifier can reproduce the
pinned test image from earlier bytes, but a clean source-only Windows
build still needs reviewed public host tooling/source and the full
bootstrap provenance, qualification and stage tests. No bootstrap
trust rule was modified by this branch.
