# AArch64 i32 return bytes

The pure-Laju fixture [return-i32.laju](return-i32.laju) calls the ordinary
[ARM64 emitter](../../src/compiler/codegen_arm64.laju) ten times using the
same caller-owned vector. Start with one byte (165); the test must return 0
and leave that prefix intact. Compare all appended bytes: MOVZ W0, low16;
MOVK W0, high16, LSL #16 only when high16 is nonzero; then RET. The cases
include 0, 42, 65535, 65536, the inventory ceiling 127872, -1, both signed
extrema, a value with unrelated halves, and -65536. The low-half-only
helper and all other emitter functions retain their contracts.

This is a source fixture, not an Android test result. These are scalar
constants, not a compiled inventory function, JNI integration, a shared
library, or an APK. The complete caller owns layout: use the actual emitted
length (8 or 12 bytes), never assume one length for every return. There is
no standalone main here until there is an admitted owner of the vector.
Executing the fixture and qualifying the wider toolchain are separate gates.
