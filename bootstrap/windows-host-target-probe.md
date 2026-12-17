# Windows-hosted Laju compiler → Windows PE child

This one-off verification branch composes two separate experiments:
a bounded Win64 host adapter for a real native Laju compiler core, and
the opt-in Windows PE output slice. The runner compiles fresh Laju
source and executes the resulting PE children on the same Windows x64
host. The compressed input fixture is the compiler, not precompiled
child executables. None of this is a release, a Windows-native Seed A,
general Windows compiler support, or self-hosting.

## Exact source, generation and limits

- Test input tree: `bf4b4ca2a534f79f713c335504ae683085061f03`,
  the independently exercised Windows-stdout target snapshot. The PE
  output implementation and main Linux sources are unchanged.
- The scratch builder concatenates `bootstrap/stage0.laju`,
  `src/compiler/executable_pe64.laju`, `bootstrap/stage0-pe64.laju`,
  and `bootstrap/stage0-pe64-computed.laju` separated by LF. It renames
  the lone `compile_standalone` declaration to
  `compile_standalone_elf`, then adds a Laju
  `compile_standalone(source, scratch, out)` function of the same
  typed slice signature that delegates to
  `compile_standalone_pe64_computed`. This combined input is MIT
  per the repository license; its SHA-256 is
  `b0923b1112f9bf6df107a91eb19345f7050e357eee3bb24d9be8e8af87fed89b`.
- Original scratch seed source SHA-256
  `e8af9cf90e0432c1b086445d75b90d799d8f6c85d9d751ad3e0b43d8362eec89`,
  rebuilt Linux binary SHA-256
  `aa74f2b05844ded5fe1ef7d2bc58790b4ecd4e507e34df444ce83e2cd4d87733`.
  The unchanged scratch host derivative from the Linux-target probe
  has source SHA-256
  `05d95e74dc20ab4eb20c90323b1b0157f5b58e226dbf92c24a1eb50d66c9fbd0`
  and Linux seed binary SHA-256
  `47106d7eb828c469f9efb6665290e225aa030c5080fd808d8179204ce56193ea`.
  Original and derivative seeds produced identical **Linux-hosted**
  Windows-target compiler binaries, SHA-256
  `6dc3ac1ee3d2b9693f3b12943b308a5b2d5534593cd202c5e57321dafc920cfe`.
  The derivative's raw Laju machine-code container was built twice
  identically; neither seed is included in the workflow or branch.
- The verifier PE contains a native Laju core of 124,722 bytes at file
  offset 5,120, SHA-256
  `0c296be20d5c951a788106330e7044e634560b46d23119799a0d53de2d5f0bbc`.
  The 375-byte separately assembled, out-of-tree host adapter code has
  SHA-256 `3663357199e8ad50f37b4108d9ad9413a672a22e64d66254fd5c760bb1466e05`.
  It uses the same fixed Win64 bridge and checked Win32 stdio as the
  Linux-target host experiment. The private SysV-compatible Laju
  core has no Windows exception-unwind guarantee or access to an
  assembler, linker, external compiler, or network.
- The workflow verifies the exact gzip size of 23,194 bytes, SHA-256
  `1f3f93c3c03654dbd08342287d2edf687b7124be292f3e063a710774ea98a510`,
  and the strictly bounded 130,560-byte native PE, SHA-256
  `eb2c8785bfbe38f221ed4cdc3178c4efbb7b6fcdbae1540ef01e9b2f1b6ae039`.
  The image imports only KERNEL32 `GetStdHandle`, `ReadFile`,
  `WriteFile`, `ExitProcess` and `GetLastError`. It contains no
  seed executable, private paths, credentials, or child PE fixture.
  The workflow does not check out code, grants no token permissions,
  runs only on its verification branch, uses bounded execution, and
  clears inherited child environments except for `SystemRoot`.

## Independent output expectations

The runner must produce each exact 3,072-byte PE through its hosted
Laju core before it launches that child on Windows. The starting hashes
also match independent Linux-hosted cross-compilation and earlier
Windows PE output verification runs. Stderr must be empty in every step.

| Source | Expected PE SHA-256 | Child stdout (hex) | Child exit |
| --- | --- | --- | ---: |
| `tests/windows-stdout/stdout-a.laju` | `fd0cd30ba51ae02a333e2bc11bbeb20bff50dd61603b584236a211dbf752a202` | 41 | 0 |
| `tests/windows-stdout/stdout-ff.laju` | `3a83dafb17226d13866284c16b42002115675b410de34c4b717dfd980a811fa9` | ff | 0 |
| `tests/windows-computed/loop42.laju` | `4d58420d467c4c50a44adbe712ecc316470c22679fcdbe06b30ff504b2cc5dbe` | empty | 42 |

The runner separately requires missing-helper and oversized source
rejection (exit 65, no stdout and no stderr). The previous Windows-host
probe remains separate and still targets Linux ELF; this branch does not
modify bootstrap trust rules or the global repository audit.
