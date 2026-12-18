# Experimental iOS device object checkpoint

The experimental `compile_ios_object` entry in
`bootstrap/stage0-aarch64-object.laju` reuses the same parser and
signed i32 AArch64 leaf emitter as the ELF profile. The ordinary
development `compile_standalone` entry still selects ELF. This is an
object-file experiment, not an iOS compiler release or an app.

The input is one public zero-argument function named `laju_value`
returning a signed i32 literal. The result is a 360-byte arm64
`MH_OBJECT`. It contains one `__TEXT,__text` section, one defined
`_laju_value` symbol, and `LC_BUILD_VERSION` set to iOS device
(platform 2), minimum 15.0, with the object SDK unspecified.
There are no relocations, imported functions, platform syscalls,
stack accesses or x18 use. Source, scratch and output must be
disjoint. Full parse and capacity checks precede output writes.

## Evidence

Two Linux x86-64 development compiler builds matched byte-for-byte.
For 205 signed inputs, the emitted Mach-O structures validated and
the exact AArch64 instructions matched LLVM's independently assembled
reference and the unchanged ELF profile. Eighty-five malformed or
over-limit source inputs produced no output. LLVM's Darwin linker
cross-linked four iOS-device inputs to unsigned test dylibs on Linux.
No Xcode/Apple SDK, app package, code signing, simulator or device
execution was performed.

Do not infer platform support from a successful link. The object and
linked image need separate platform checks. A linker can stamp its
explicitly requested platform even when given this simple device
fixture. A simulator build is not proof that a device package loads.
The real device gate is a signed, provisioned iPhone app which loads
the linked code and verifies source-dependent results on the device.

References: [Apple Mach-O headers](https://github.com/apple-oss-distributions/xnu/blob/main/EXTERNAL_HEADERS/mach-o/loader.h),
[Apple symbol table headers](https://github.com/apple-oss-distributions/xnu/blob/main/EXTERNAL_HEADERS/mach-o/nlist.h),
[Apple ARM64 conventions](https://developer.apple.com/documentation/xcode/writing-arm64-code-for-apple-platforms),
and [Apple device setup](https://developer.apple.com/documentation/xcode/distributing-apps-to-your-development-devices).
