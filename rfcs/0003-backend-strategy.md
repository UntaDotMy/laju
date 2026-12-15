# RFC 0003: Native backend strategy

Status: Accepted

Laju owns its frontend, typed intermediate representation, optimization passes, native code generators, object writers, and linker. Implementation source in the repository is Laju.

The first complete target is Linux x86-64 with ELF output. Linux AArch64, Windows x86-64 with COFF/PE output, and macOS AArch64 with Mach-O output follow as complete target slices.

Each target must prove instruction selection, register allocation, calling conventions, relocations, object writing, linking, runtime behaviour, library tests, and benchmarks before support is claimed.
