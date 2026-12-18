# Bounded x86_64 Android-compatible ELF object

This is a sibling Laju profile for an Android-compatible x86-64 object. The public
[ARM64 source at f0466156](../bootstrap/stage0-aarch64-object.laju)
was not changed. The new emitter accepts only a public no-argument function
named `laju_value` with a single signed decimal i32 return. The accepted
whitespace and symmetric constraints match the ARM profile: up to 512
input bytes, up to ten decimal digits, with the full signed i32 range.
Unknown or extra tokens, malformed literals and short destinations reject
without changing output. Scratch is unused; buffers are separate.

~~~laju
pub fn laju_value() i32 {
    return 42;
}
~~~

Success writes a 592-byte little-endian ELF64 `ET_REL` object, machine
`EM_X86_64`; there are no program headers or entry point. Its six machine
bytes are `mov eax, imm32; ret`, with no stack manipulation, imports,
absolute addresses or relocation entries. The single global default-visible
`STT_FUNC` lives in a 16-byte-aligned, read-execute .text. Symbol and
string tables are private format metadata. The zero-size .note.GNU-stack
has no executable or alloc flags. This is an Android-linkable object, not
an executable, Android shared object, APK, JNI fixture, or general compiler
by itself.

## Verified offline

- GNU as independently encoded 201 values including signed extrema, and
  every emitted object matched its exact machine bytes. The same values
  returned correctly in a linked **Linux x86_64 control**. This verifies
  the leaf's return ABI, not Android runtime.
- 67 invalid inputs reject; three error/short-output/tail canaries and
  nine ELF metadata/byte mutation checks pass. Two producer builds from
  the pinned local development seed were byte-for-byte identical.
- Android NDK r30 (30.0.16248370) successfully linked the exact Laju 42 and
  137 objects with its `x86_64-linux-android24-clang`. Each test shared
  library has API 24 Android notes, 16 KiB-aligned read/execute and
  read/write load segments, a non-executable GNU stack, and exactly one
  defined dynamic export: `Java_dev_laju_androidx64proof_Probe_value`.
  The link map ties the leaf to its seed-generated input. The JNI symbol's
  only instruction is a relative jump to the exact untouched Laju leaf.
  No alternate return implementation is linked.
- SDK 36 (AAPT2/D8/zipalign/apksigner) built and inspected two debug
  **test-only** APKs with no declared app permissions, min API 24,
  target API 36, only `lib/x86_64/liblaju_smoke.so`, direct native-library
  loading, 16 KiB uncompressed ZIP alignment and valid v2/v3 signatures.
  The throwaway signing key was used locally and is not included.
- No Android device/AVD was connected or started and no APK or Android
  shared library was executed. This environment had no emulator or
  `/dev/kvm`. These steps establish produced objects, link and packaging,
  not native app loading, Android hardware/runtime, any ARM64 evidence, or
  Android production readiness.

## Inputs and reproducibility limits

The two strict Laju inputs are [42](../tests/aarch64-object/value-42.laju)
and [137](../tests/aarch64-object/value-137.laju), shared with the sibling
ARM64 profile. A private approved development builder compiled the Laju
emitter on Linux. The Android packaging replay used GNU binutils, a C
compiler, a JDK, the official NDK r30 and SDK 36 tools. The builder, replay
infrastructure, generated objects, APKs and signing material are not
distributed here. A clean checkout cannot reproduce the packaging test
without an approved builder and test harness. APK hashes identify these
individual test builds, not cross-host signing reproducibility.

## Pending device proof, separate x86_64 ABI

On one explicitly authorized x86_64 Android AVD, verify API, primary ABI and
64-bit instrumented process. Check APK digests. For each APK separately,
`adb -s SERIAL install -t APK`, then
`adb -s SERIAL shell am instrument -w -e expected VALUE dev.laju.androidx64proof/.Probe`.
Assert `laju_status=PASS`, `laju_abi=x86_64`, exact `laju_observed` of
42 and then 137, and successful instrumentation completion. Uninstall only
the proof package between the two variants. Do not describe this as
ARM64 handset qualification. APK inspection, an x86 host process, or a
static alignment check cannot establish on-device behavior.

| Witness | SHA-256 |
|---|---|
| New source | `245791ef09d861db36907a333a94c7f1be66161c76bb69ef7c1640ddb7688710` |
| ARM profile unchanged | `a26d29bfcba434f9a038f3fe0ffa11e0f33b1d83012e2b1a18467d39504357a8` |
| 42 ET_REL | `c0c0e6ad925833eb449c7da1db71eaa017c68f3ad362cfa3c24240b58725257a` |
| 137 ET_REL | `220d2fbd3d13a8e39c6fbfd8f21220a9c081fbabfd3f830f629bc7ff590ac639` |
| 42 local APK | `b428d4a465ef2f9919b4005fac9b55e752dcd36afa5feb061458c446462746e9` |
| 137 local APK | `364c317350169f27548a6fd7799db1e3505018bc0018eac8b51f0292cd00dc12` |

References: [Android ABIs](https://developer.android.com/ndk/guides/abis),
[NDK target triples](https://developer.android.com/ndk/guides/other_build_systems),
[ELF header](https://gabi.xinuos.com/elf/02-eheader.html),
[ELF sections](https://gabi.xinuos.com/elf/03-sheader.html),
[linker stack-note semantics](https://sourceware.org/binutils/docs/ld/Options.html),
[Android 16 KiB alignment](https://developer.android.com/guide/practices/page-sizes),
and [Android runtime tests via adb](https://developer.android.com/studio/test/command-line).
