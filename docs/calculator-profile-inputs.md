# Reproduce the calculator compiler inputs

This **source-only** check assembles the pinned public compiler sources behind
the [dual-platform calculator proof](dual-platform-calculator-proof.md), plus
the same 191-line application. It does not build a compiler, run a binary, or
download a seed. No compiler implementation is copied here.

Use a full clone containing the three pinned commits (a shallow or
single-branch clone may not have them). From a checkout containing this
recipe, run the block with a Linux shell, Git, standard text utilities
and `sha256sum`. Git reads local objects, not the working tree for those
three revisions: no network, Git hooks, target toolchain or checkout
line-ending conversion is required. Use an absolute `TMPDIR` if overriding
it. Eight hashes must report `OK` before using either profile.

```sh
(
set -eu
repo=$(git rev-parse --show-toplevel)
export GIT_NO_REPLACE_OBJECTS=1 GIT_NO_LAZY_FETCH=1 GIT_ALLOW_PROTOCOL=file
linux=3cf259d98b3ecdc274068739521e0242530ca0a2
win=e6192355773201e763c248fb23b926312f3c3b28
app=5caa433812ee3b0dcbfc38d137206169fdfcd8a8
for ref in "$linux" "$win" "$app"; do
    git -C "$repo" cat-file -e "$ref^{commit}"
done

# mktemp creates a new private directory; no existing output is reused.
out=$(mktemp -d "${TMPDIR:-/tmp}/laju-profile.XXXXXXXX")
cd "$out"
ok=no
trap 'if [ "$ok" != yes ]; then rm -f -- calculator.laju linux-profile.laju win-core.laju win-writer.laju win-literal.laju win-computed.laju win-unadapted.laju windows-profile.laju; fi' EXIT
blob() { git -C "$repo" cat-file blob "$1"; }
blob "$app:examples/calculator.laju" > calculator.laju
blob "$linux:bootstrap/stage0.laju" > linux-profile.laju
blob "$win:bootstrap/stage0.laju" > win-core.laju
blob "$win:src/compiler/executable_pe64.laju" > win-writer.laju
blob "$win:bootstrap/stage0-pe64.laju" > win-literal.laju
blob "$win:bootstrap/stage0-pe64-computed.laju" > win-computed.laju

# One additional LF between complete Git blobs, even when they end in LF.
{ cat win-core.laju; printf '\n'; cat win-writer.laju; printf '\n'
  cat win-literal.laju; printf '\n'; cat win-computed.laju; } > win-unadapted.laju
test "$(grep -c '^pub fn compile_standalone(' win-unadapted.laju)" -eq 1
{
    sed 's/^pub fn compile_standalone(/pub fn compile_standalone_elf(/' win-unadapted.laju
    printf '\n'
    cat "$repo/bootstrap/profile-inputs/windows-entry.laju"
} > windows-profile.laju
sha256sum --check "$repo/bootstrap/profile-inputs/sources.sha256" || exit 1
ok=yes
printf 'Verified source directory: %s\n' "$out"
)
```

`linux-profile.laju` is the exact Linux ELF compiler core, 50,622 bytes.
`windows-profile.laju` is the 111,932-byte Windows PE target core. Its
four source blobs also remain available individually in the output
directory. The one target-specific source transformation renames the ELF
entry declaration and appends a Laju function that selects the computed PE
emitter. The source-only entry wrapper does **not** implement the native
Windows file adapter. This recipe pins a canonical combined source; it does not
assert that unpublished host packaging consumed the same intermediate text. The hashes in
[`sources.sha256`](../bootstrap/profile-inputs/sources.sha256) cover each
pinned blob, the intermediate unit and both resulting profiles. They are
identities, not signatures or substitute qualification evidence.

In a separate development check on one Linux host, an unpublished guarded
test seed rebuilt both target compilers from this recipe twice. On each run,
the unchanged app produced the 6,603-byte ELF and the 11,264-byte PE with the
exact hashes in the proof manifest. These were **Linux-hosted target builds**,
not new Windows executions or independent-worker qualification.

Building either compiler still requires a separately reviewed bootstrap seed and
host file adapters. Neither is published here. Matching the source hashes
cannot establish byte-identical native compilers, platform qualification,
self-hosting, or performance. For the observed calculator output hashes and
native execution evidence, see the proof manifest.
