# Bounded Windows AMD64 target from recursive Laju source

**Static target proof only.** The unchanged local Linux development seed
builds the host-side emitter. No generated PE, DOS stub, or Windows-native
compiler was executed. This does not qualify a Windows loader, Windows
host toolchain, production application, or a general Laju executable.
No CI or runner was dispatched.

The [separate Laju profile](../bootstrap/stage0-recursive-pe-profile.laju)
extends the pinned dependency-closed Linux profile with `compile_recursive_pe(source, entry, fixed_i32, scratch,
packet, destination) -> i32`. Buffers must be separate. Existing Linux
functions are unchanged. The source grammar matches the bounded signed
recursive profile: one to 32 distinct `i32(i32)` definitions, a signed
comparison with typed constant return, then a direct call with the formal
minus an i32 constant. Name differences and forward/back/self calls are
validated from declarations. No untrusted code or relocations are accepted
as inputs; the compiler creates the intermediate RCF1 itself.

The fixed input must be in [-4096,4096]; the named entry must exist. The
compiler validates that selected signed path for at most 256 transitions and
rejects arithmetic overflow or a return status outside [0,255], maintaining
comparability with the Linux profile. The generated image never reads
arguments, input, or environment variables. This bounds only the one
embedded entry/input, not other possible entries or dynamic recursion.
Success emits 4,608 bytes. Failure returns -1 without changing destination;
the two private work buffers may change. Maximum private RCF packet size
is 1,616 bytes; at least 2,184 bytes covers the declaration/recursion scratch.

## PE and ABI

The PE32+ AMD64 image has a DOS prefix, console subsystem, .text RX,
.pdata/.xdata read-only, .idata RW without execute permission, and
read-only discardable .reloc. It requests NX and ASLR. Calls are relative;
a single DIR64 relocation changes an unused .idata marker rather than
any instruction. The only import is `KERNEL32.dll!ExitProcess`, using
separate 64-bit lookup and address tables. No Windows SDK, CRT, or
MinGW compiler is required for emission.

Each recursive body (42 bytes) and the process entry (24 bytes) starts
with `sub rsp,40`. This provides 32 bytes of caller home space plus
alignment before a call. The target consumes ECX, returns EAX, and uses
legal `add rsp,40; ret` epilogues for both returning branches. Checked
arithmetic branches around UD2 only when signed subtraction succeeds.
The owner-relative rel32 field at +33 uses the next instruction at +37.
Entry loads the fixed argument into ECX, calls the selected function, moves
its result from EAX to ECX, calls ExitProcess through the IAT, and traps
if that API unexpectedly returns.

The sorted .pdata includes the entry and every generated body. Each range
refers to an aligned shared version-1 .xdata record describing one
40-byte UWOP_ALLOC_SMALL after the four-byte prolog; no frame register
or handler is claimed. This follows Microsoft's [PE/COFF format](https://learn.microsoft.com/en-us/windows/win32/debug/pe-format),
[x64 calling convention](https://learn.microsoft.com/en-us/cpp/build/x64-calling-convention),
[x64 prolog and epilog rules](https://learn.microsoft.com/en-us/cpp/build/prolog-and-epilog),
[x64 unwind format](https://learn.microsoft.com/en-us/cpp/build/exception-handling-x64),
and [ExitProcess contract](https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-exitprocess).

## Offline checks

The pinned development builder and independent regression harness
were used locally; no development seed, generated PE, host compiler
binary or verifier executable is bundled with this branch.

The test builds its pinned host generator twice, compares all PE text to
independent GNU as/ld output, decodes each path's result and call depth,
and checks headers, permissions, imports, sorted exception directory,
unwind op/padding, and rebasing of only the data marker. GNU objdump reads
all 22 generated PE images without executing them. Includes forward,
backward and self-calls, all six signed comparisons, a 32-member cycle,
and exactly 256 selected transitions. Nineteen unsupported programs or
inputs return no bytes. Five direct output canaries verify failure leaves
the destination untouched. Seven deliberately corrupted PE copies fail
the independent static oracle. The frozen parity example embeds
`even(3)` and has intended process status 21, according to both models.

- Local seed: `aa74f2b05844ded5fe1ef7d2bc58790b4ecd4e507e34df444ce83e2cd4d87733`
- Pinned base: `bd85cfad28e4e90cee7b44c11d73003ef7dfd4e58590ac8b18561e31e1cd7d06`
- Laju extension: `a76210a4d4a80fe9bccb2a06141d1c3c90876b1997dc3a6f4e6924c83b1be9a0`
- Combined source: `895640e376e489fc69c3dd34c6f92685d6fae07a0f4bf395d18b13730f24854a`
- Frozen parity PE: `29d70b8365fa10b059f43db066ddaee4c23c2b93c7415d5e02fc4bab8c4b00ce`

See the [parity source fixture](../tests/stage0-declarations/parity-pe.laju).
The intended process status was calculated statically; the PE has not
run on a Windows machine.
