# Experimental Windows x64 two-file target

This [standalone Laju source profile](../bootstrap/stage0-windows-two-file-link.laju)
can generate a narrow Windows x64 PE from independently loaded root
and library inputs with one explicit module key. It is not the released
compiler. The private development build and Linux C file adapter are
not published. The dummy main is an anchor for that build, not the
compiler entry; the tested entry is `link_two_files`.

The generated image is 3,072 bytes with an actual relative x64 CALL
from the entry into its library helper, an unsigned exit-code check,
and the fixed image-base PE's sole operating-system import,
`KERNEL32.dll!ExitProcess`. See the [Windows PE format](https://learn.microsoft.com/en-us/windows/win32/debug/pe-format)
and [x64 calling convention](https://learn.microsoft.com/en-us/cpp/build/x64-calling-convention).
The Linux proof does not exercise the Windows loader or establish
compatibility with relocation requirements.

Under Linux, both independently built adapters generated matching
outputs over 582 cases. A Linux executable-memory test exercised the
Win64 call sequence and substituted a test hook for ExitProcess.
The independent review also decoded the PE and ran 42 and 137
through separate Linux ABI harnesses. These checks are not native
Windows runs.

The associated scoped CI job checks the exact two independently
verified PEs on a native Windows x64 runner. A green result there
would qualify only these target fixtures, not compile Laju code on
Windows, reproduce the compiler in CI, or qualify production support.

A result qualifies this narrow target only when the Windows job logs
both pinned SHA-256 values and exact child exit codes 42 and 137, with
empty standard streams. A queued or unavailable runner is not a pass.
