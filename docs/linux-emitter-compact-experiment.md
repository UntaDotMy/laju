# Compact experimental Linux emitter

The [isolated emitter source](../bootstrap/stage0-linux-emitter-compact.laju)
retains 59 exact declarations from the reviewed larger experimental
profile. Its [ordered extraction manifest](../bootstrap/profile-inputs/emitter-compact-ranges.json)
records the original source hash, verified ranges, per-declaration
hashes and the new narrow wrapper. The compact wrapper no longer
dispatches to the other supported experimental input profiles;
those remain in their previous separate source. It is not a full
compiler optimization or a smaller production toolchain.

Both builds produce identical child binaries for the 4,827 accepted
emitter/immediate/call cases replayed against the larger profile.
An independent review verified every retained declaration, tested
exact length boundaries, the full 256 runtime-byte inputs plus EOF,
and 50 additional call cases. The scalar golden paths remain
unchanged in the separately retained legacy compiler.

| Local development measurement | Larger profile | Emitter only |
| --- | ---: | ---: |
| Laju source bytes | 107,008 | 35,467 |
| Constructed compiler ELF bytes | 262,064 | 108,809 |
| Median warm build wall time | 2.019 ms | 1.148 ms |
| Median peak child RSS | 3,600 KiB | 1,936 KiB |
| Retained output files per build | 1 | 1 |

The last three rows come from 24 balanced pairs on the same Linux
worker using the same pinned private construction seed and checked
hash at every iteration. They compare different-coverage development
profiles, not installed Laju or Rust. The pair median difference
interval for build wall time was −0.941 to −0.765 ms. This test did
not measure incremental builds, total process-tree RAM, or different
hosts. The compact input fits below the old full-source size limit but
still rejects its own source and the canonical full compiler source,
so this is not Stage 1 or self-hosting.
