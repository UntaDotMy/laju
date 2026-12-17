# Windows x64 native dialog prerequisite

This verification branch scopes an experimental GUI path to one exact
standalone declaration, shown in
[the dialog smoke source](../examples/windows-dialog-smoke.laju).
It is an application probe, not a calculator, portable GUI API, general
FFI, Windows release, or accepted bootstrap. Its title and two control
strings are source-driven and limited to 1–48 printable ASCII characters,
without escapes. They enter a bound-checked UTF-16 data template, not code.

The small target emits AMD64 PE32+, the GUI subsystem, and five imports
from KERNEL32 and USER32. It calls DialogBoxIndirectParamW, passes a
nonzero LPARAM in the fifth argument slot, and checks it in the
WM_INITDIALOG callback before displaying the first label. The Calculate
button reports a distinct label via the actual WM_COMMAND callback; no
arithmetic is implemented. WM_CLOSE ends the modal dialog. Both generated
nonleaf routines have the Win64 shadow space, alignment and unwind records
for their exact prologues. The dialog template lives in read-only data,
uses native Edit, Static and Button classes and needs no external assets.
The PE is still fixed-base, like the pinned experiment, and is not ready
for production mitigation/ASLR claims.

## Build and unchanged console behavior

The source adapter is [standalone and opt-in](../bootstrap/stage0-pe64-gui.laju).
Its Windows PE console path delegates to the original computed emitter at
e6192355773201e763c248fb23b926312f3c3b28. The scratch build took the exact
Stage0 Linux/shared, PE writer, literal PE and computed PE source at that
revision; renamed the original ELF entry, then projected the unchanged
declarations reachable from the new entry in source order to respect the
128-function seed limit. The tested combined input used 108 functions and
has SHA-256
`d9ea8bcc815fc162f8c8d907ef90bd84c79a5a3d2afe5ed287b2f9df4fee92dc`.
No limit, trusted constant exit fixture, or existing console source changed.

Local development used the original private guarded seed, not a publicly
qualified build. The output GUI application is exactly 4,096 bytes,
SHA-256
`114cd3c5858ae9cadf56344215b28f6d185870d82f0ba486604bca14d366f022`.
The same compiler emits the existing 191-line Windows console calculator
unchanged: 11,264 bytes, SHA-256
`f950d2cb5eff3bccb92a6408f9fd1105d6343f5eff76caf5f49658f540928ba2`.
This preserves the binary covered by the earlier 32-case and 100,000-op
console proof; it is not a claim that this probe re-ran that whole suite.

## Native verification boundary

The scoped verification workflow checks and runs only the generated
probe application. The compiler, seed, and host adapter are not
transmitted. It requires a real visible dialog in the Windows x64
runner's session, all four native controls, the correct initial label,
a button message reaching the callback, and orderly closure. It attempts
a window-only PNG render; runner desktop availability is reported rather
than assumed. This is not a paired interactive benchmark or parity proof.
If the Windows job fails or stays queued, the PE structure inspection
and exact local digests do not substitute for the native callback gate.
