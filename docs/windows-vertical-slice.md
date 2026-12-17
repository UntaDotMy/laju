# Windows x86-64: constant-exit image

This prototype defines a deterministic PE32+ console executable for the
first target-format slice. `src/compiler/executable_pe64.laju` writes the
image into caller-owned memory, directly and without a C runtime, assembler,
linker, or external backend. It accepts exit codes 0 through 255 for parity
with the first Linux slice. Invalid codes or short output buffers leave the
whole buffer untouched. A successful write changes exactly the first 2048
bytes; the caller owns file publication.

**Scope:** this is a format writer, not a Windows-hosted compiler or a
compiler pipeline. The reference-image test in this branch reconstructs a
reviewed image independently of the Laju writer. It must not be presented
as compiler execution or as a platform-support claim. The fixed image base
and missing base-relocation table are prototype limitations. A release must
support relocation and ASLR without disabling host mitigations.

## Layout

The header and raw sections are aligned to 512 bytes. Their image addresses
are aligned to 4096 bytes. All nonessential fields and padding are zero.

| Range in file | RVA | Contents |
| --- | --- | --- |
| `0x000–0x1ff` | `0x0000` | MZ header, PE signature, AMD64 COFF header, PE32+ optional header, three section headers |
| `0x200–0x3ff` | `0x1000` | Readable/executable `.text`; 16-byte Win64 entry routine |
| `0x400–0x5ff` | `0x2000` | Readable/writable `.idata`; named import, lookup and address tables |
| `0x600–0x7ff` | `0x3000` | Read-only `.pdata`; one runtime function record and its unwind data |

The entry routine reserves 40 bytes for call alignment and shadow space;
passes the exit code in ECX; and calls the loader-filled IAT slot for
`KERNEL32.dll!ExitProcess` through a RIP-relative operand. The named import
requires no direct Windows system-call number. NX compatibility is enabled;
there is no writable executable section. See Microsoft's
[PE format](https://learn.microsoft.com/en-us/windows/win32/debug/pe-format),
[x64 calling convention](https://learn.microsoft.com/en-us/cpp/build/x64-calling-convention),
[x64 unwind format](https://learn.microsoft.com/en-us/cpp/build/exception-handling-x64),
and [ExitProcess](https://learn.microsoft.com/en-us/windows/win32/api/processthreadsapi/nf-processthreadsapi-exitprocess).

## Auditable reference

Start with 2048 zero bytes. Each row gives a hex file offset followed by
16 bytes to overwrite. For the independent exit-41 canary, overwrite byte
`0x205` with `0x29` instead of `0x2a`. Nothing else changes.

```pe64-sparse
0000 4d5a0000000000000000000000000000
0030 00000000000000000000000080000000
0080 50450000648603000000000000000000
0090 00000000f00023000b02000000020000
00a0 00040000000000000010000000100000
00b0 00000040010000000010000000020000
00c0 06000000000000000600000000000000
00d0 00400000000200000000000003000001
00e0 00001000000000000010000000000000
00f0 00001000000000000010000000000000
0100 00000000100000000000000000000000
0110 00200000280000000000000000000000
0120 003000000c0000000000000000000000
0160 00000000000000003820000010000000
0180 00000000000000002e74657874000000
0190 10000000001000000002000000020000
01a0 00000000000000000000000020000060
01b0 2e696461746100006400000000200000
01c0 00020000000400000000000000000000
01d0 00000000400000c02e70646174610000
01e0 14000000003000000002000000060000
01f0 00000000000000000000000040000040
0200 4883ec28b92a000000ff1529100000cc
0400 28200000000000000000000048200000
0410 38200000000000000000000000000000
0420 00000000000000005620000000000000
0430 00000000000000005620000000000000
0440 00000000000000004b45524e454c3332
0450 2e646c6c000000004578697450726f63
0460 65737300000000000000000000000000
0600 00100000101000000c30000001040100
0610 04420000000000000000000000000000
```

| Exit | SHA-256 |
| --- | --- |
| 42 | `3aa382b426f4b09d64d7ad43d5effa6e7ce80b0b87426213c3839184845a338c` |
| 41 | `b817653d6cb71cc23d34ea31edeb2f5435d258f530f1aab35fd44b8618ece615` |

## Acceptance gates

1. On a clean x64 Windows runner, independently reconstruct and hash both
   reference images, then require exit 42 and 41 respectively and no output.
2. Once a trusted Laju stage can call the writer, compare the **writer's**
   image bytes to the pinned digests and test short buffers and invalid
   codes using sentinel bytes. This is not covered by the reference run.
3. Integrate Windows code generation, startup, relocation and the host
   CLI plus file I/O. Run the compiler natively on Windows and run the
   programs it compiles. Verify diagnostics, repeatable builds, and platform
   library functionality before claiming first-release support.
