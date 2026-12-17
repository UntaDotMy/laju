# Windows-hosted Laju compiler core, Linux target only

This branch contains a one-off Windows x64 runner verifier. The compressed
PE in the workflow is a reproducible **test fixture**, not a published
compiler release, Seed A, or a bootstrap qualification. It runs the
standalone compiler body **built from Laju**, not a C reimplementation
of that compiler. Its only target is Linux ELF64. It does not run ELF
outputs on Windows. This does not prove Windows-native Seed A, a shipping
Windows compiler, Windows-target builds, or self-hosting.

## Pinned inputs and boundaries

- Compiler input: `bootstrap/stage0.laju` at commit
  `12a31506696b42ac1a35750184fd243f47652d08` (repository MIT license).
  Source SHA-256 `39a22b833b6d2382f6212d43d80105accfc60df8fab20bb8c1a4b1e3c5db0303`.
- Out-of-repo MIT-0 scratch C seed source SHA-256
  `e8af9cf90e0432c1b086445d75b90d799d8f6c85d9d751ad3e0b43d8362eec89`.
  Rebuilt Linux Seed A SHA-256
  `aa74f2b05844ded5fe1ef7d2bc58790b4ecd4e507e34df444ce83e2cd4d87733`.
  The experiment does not publish either seed source or executable.
- Scratch derivative source SHA-256
  `05d95e74dc20ab4eb20c90323b1b0157f5b58e226dbf92c24a1eb50d66c9fbd0`.
  It preserves the Linux compile-phase guard, reproduces the existing
  Linux Stage0 `cfbbf3d7f6d8bc86bff2c669877f1917722b7c731b97e76642e696360aa2e598`,
  and adds a scratch mode for a raw native body. That mode omits the Linux
  syscall adapter; internal compiler traps become fail-closed illegal
  instructions. It limits stack frames and touches their bottoms. The raw
  container reproduced byte-for-byte in a repeated build.
- The resulting Laju machine code is 96,381 bytes, SHA-256
  `becaf6ea0a3cdecb314db772a93f2810e9b0db671c30530320204b212fba93dd`,
  at PE file offset 4,608. It uses a private SysV-compatible ABI inside
  the program, not the Windows ABI.
- The 375-byte scratch Win64 adapter (SHA-256
  `ac387e456d4b843043c29ac026bce69b053aeb67ce63446f0839de0f58e26ef1`)
  is separately assembled once. It uses KERNEL32 standard-handle reads
  and writes, private zero-filled buffers, and a bounded non-returning
  bridge to the Laju compiler. Neither assembler nor linker is called
  by the PE or supplies the Laju codegen. Only the Win64 adapter has
  Windows unwind metadata; the private core does not support Windows
  structured exception recovery. No Windows syscall numbers or POSIX
  calls appear in the adapter.
- Gzip 17,928 bytes, SHA-256
  `00e989c54492de4f1c7db56507539bc02bb8e517108ed1794be8c7dcd6ad3707`.
  Decompressed PE 101,888 bytes, SHA-256
  `14e85ccb232f274bb9853a538b1472cf33e900d9f931fe0c528e4af356f08fb3`.
  The fixture imports only `GetStdHandle`, `ReadFile`, `WriteFile`,
  `ExitProcess` and `GetLastError`. No seed executable, private paths,
  credentials, debug paths, or test-golden output is packed into it.

## Independent Linux controls

The immutable Linux compiler above compiled and executed the first three
inputs locally, with the indicated ELF size, SHA-256 and run exit. The
Windows runner compares the bytes it produces to those pinned references,
not to fixture bytes passed to the child process.

| Input | Bytes | SHA-256 | Linux run exit |
| --- | ---: | --- | ---: |
| exit42 | 132 | `de7c40a2373b1f7e6c4a42113cea1a4c3d2f19aabd9ce559cb535c70e0453179` | 42 |
| return41 | 132 | `7912cfc9405cb1a1167bff0ba9c1166457576ac395421a779165a687f56a8c52` | 41 |
| computed loop, helper and conditional | 332 | `deeb196d72094136c7c7a023eb69e6d4d7af0f69263d7291e8161e456225d84d` | 37 |

The Windows child should also reject a missing helper and input over 64 KiB
with exit 65 and no output. The workflow has no token permissions, avoids
checkout and external steps, clears the child environment except for
`SystemRoot`, bounds gzip decompression/transfer/runtime, and verifies
both hashes before launch. Runner evidence, not this document, decides
whether Windows execution passed.
