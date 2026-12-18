# Experimental AArch64 object checks

With an already approved development profile builder, compile
`bootstrap/stage0-aarch64-object.laju` with `compile-stage0-stdio` into
a fresh scratch executable. In the repository root, with that path as
`LAJU_ARM_OBJECT`:

```bash
directory="$(mktemp -d)"
trap 'rm -rf -- "$directory"' EXIT
"${LAJU_ARM_OBJECT}" < tests/aarch64-object/value-42.laju > "$directory/value42.o"
"${LAJU_ARM_OBJECT}" < tests/aarch64-object/value-137.laju > "$directory/value137.o"
"${LAJU_ARM_OBJECT}" < tests/aarch64-object/signed-minimum.laju > "$directory/signed-min.o"
aarch64-linux-gnu-objdump -d "$directory/value42.o" "$directory/value137.o" "$directory/signed-min.o"
readelf -h -S -s "$directory/value42.o"
```

Valid output is a 624-byte AArch64 ELF relocatable file. Expect
`laju_value` to set W0 to 42, 137 or signed i32 minimum and return without
other effects. The invalid signature must return 65 with no bytes in
this private profile harness. The profile neither links nor runs the
object. See the [architecture proof and its boundaries](../../docs/aarch64-object-smoke.md).

The same reviewed fixtures can be passed to the experimental
`compile_ios_object` entry through an approved private development
harness. Run `llvm-objdump --macho --private-headers --syms` on its
output and independently check the device platform, function symbol,
and exact AArch64 instructions. The [iOS experiment](../../docs/ios-object-smoke.md)
does not change the normal ELF profile or qualify an iOS app.
