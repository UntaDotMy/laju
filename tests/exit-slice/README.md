# Checked literal ELF writer contract

The existing `../exit42.laju` and `../canary/return41.laju` exercise the checked
constant-return LIR path once a Laju compiler stage is available. The 132-byte
layout is parameterized by the exit status, not the file or input text. The
existing ELF header already sets `e_shentsize=64` with no section table. The
fixed layout uses `p_paddr=0x4000` and `p_vaddr=0x400000`. Linux loads at the
virtual address. General ELF output continues to set both addresses to
`0x400000`.

Regression checks:

- For 0, 41, 42 and 255, compare the full 132 bytes against the unchanged
  [golden layout](../../docs/vertical-slice.md), parameterizing only the
  byte at offset 126 for statuses other than 42. Execute each on Linux x86-64.
- Compare exit42's SHA-256 to the existing digest before execution.
- A status outside 0–255 returns `ExitCodeOutOfRange` and leaves an initially
  empty output empty. Any valid status passed with a nonempty sentinel
  returns `OutputNotEmpty` without changing the sentinel.
- A general ELF with a one-byte text section reports size 121 and retains
  the standard virtual and physical load addresses.

Development reproduction (test-only harness outside the repository, not a
Laju compiler run), on Linux x86-64:

```text
node laju-shared-exit-elf-qa.mjs /path/to/pinned/laju-checkout
```

The harness pins the source/header inputs, mechanically translates only their
writers to JavaScript, and compares each of the 256 status variants against the
fixture before executing the emitted ELF. It checks range errors, sentinel
preservation and the general mapping separately. SHA-256 of the tested
`src/compiler/executable.laju`:
`2adbb6bc62ee1626112d9404142ead66a1739c15304ef04afaea8d31eaf81b11`.
This does not run the full driver or pass the seed qualification gate.
