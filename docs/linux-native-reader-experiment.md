# Experimental Linux native named-file reader

The [Laju-written policy](../bootstrap/stage0-linux-native-reader.laju)
reads one explicitly named, trusted local regular file on Linux x86-64.
It owns the descriptor, chunk limits, EINTR retry budget, EOF probe,
metadata rechecks, closure, byte count, LF count, and FNV-1a-32. It
never switches to stdin. A success record has three little-endian
u32 fields: bytes read, LF count, and FNV-1a-32.

The test executable runs with no C or libc runtime or dynamic loader.
Its separate, minimal static assembly boundary handles kernel argv
and the five typed calls open/read/statx/close/write. This branch ships
the source policy, not that private test bridge, the seed, ELF files,
or a runnable product. The dummy main returns 38 and the hooks default
to -ENOSYS; they are not a usable file API without exact binding.
Construction in the development test still used a private C seed and
GNU assembler/linker. No self-hosting or native compiler release is
inferred.

The proof is for trusted stable files up to 65,536 bytes. The last
pathname component cannot be a symlink; ancestor symlink traversal is
not confined. Same-descriptor type, size and time comparisons are
observations, not a filesystem snapshot. The program closes its own
fd once, including fd 0 if the kernel assigned it. Input failure emits
no successful stdout. A stdout transport fault after successful closure
may occur after a partial write or terminate with SIGPIPE; it cannot be
rolled back.

Two final Linux binaries were byte-identical. The paired test replay
checked 118 real-path cases and 11 fault-injected syscall cases.
Independent review decoded all five exact branch bindings, checked the
statx layout against Linux UAPI and ran both final images with empty
PATH and disagreeing stdin, including fd 0 ownership. Windows, native
project-driver integration, and release benchmarks remain unqualified.

Primary references: [Linux syscall ABI](https://man7.org/linux/man-pages/man2/syscall.2.html),
[statx](https://man7.org/linux/man-pages/man2/statx.2.html),
[read](https://man7.org/linux/man-pages/man2/read.2.html), and
[close](https://man7.org/linux/man-pages/man2/close.2.html).
