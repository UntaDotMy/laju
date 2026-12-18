# Experimental Linux object-only link

The [standalone Laju profile](../bootstrap/stage0-linux-three-object-link.laju)
compiles each source unit into its own 480-byte fragment with an
exact logical owner key, scalar signature, instruction bytes, and
at most one symbolic relative call. A separate invocation links
three objects in root, middle, leaf order, without reopening
or recompiling source files. See the [three input files](../tests/three-object-link/README.md).

The source objects encode a restricted role grammar only. The
linker validates their fixed instruction templates, symbol keys,
public definition, call placeholder, role-specific lengths and
copy extents before applying signed little-endian rel32 fixups.
That arithmetic is the call equivalent of [AMD64 PC-relative
relocation](https://gitlab.com/x86-psABIs/x86-64-ABI/-/raw/master/x86-64-ABI/object-files.tex).
Malformed objects and wrong roles report a per-slot error; private
and unresolved definitions report a per-edge error. This is not
ELF relocatable object format, arbitrary machine code, a stable
object format, or a general linker.

This branch ships source and normal input fixtures only. The
experimental driver/seed, assembled objects and native executables
are not distributed. The private C driver only transports stable
inputs and atomically publishes new output without replacing an old
file; canonical fragment creation, validation, resolution, fixups
and ELF emission are in Laju. Concurrent untrusted edits and crash
durability are outside this development contract.

Two matching builds passed 12 native object-only relinks and 544
malformed or unresolved object variants. Five direct checks also
verified unchanged caller output on short stage/output and invalid
input. An independently decoded exact child calls 140→126→120.
Leaf-only change 73→137 used the same saved root and middle bytes,
inodes and modification times. Both linked executables are
byte-identical to the earlier 173-byte source-chain controls.

For this small three-file experiment, 24 warm paired command runs on
one Linux host took median 3.264 ms for three compiles plus link, vs
1.299 ms to compile the changed leaf and relink. The latter retained
two new files instead of four: a 480-byte leaf object and 173-byte
executable. This is explicitly reused objects, not an automatic
incremental cache. The samples include process launch, require exact
linked bytes, and do not qualify a production toolchain, a memory
advantage, or Windows host compilation.
