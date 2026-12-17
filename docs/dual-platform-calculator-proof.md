# Dual-platform calculator proof manifest

**Status: experimental execution evidence, not a release or public bootstrap.**
Both native host prototypes compiled the same Laju calculator source through
`compile INPUT -o OUTPUT`. The public source revisions below identify the
compiler cores and app, not a public installer or self-contained source build.
This page does not distribute a seed, a host adapter, or a compiler executable.

## Pinned input

| Input | Identity |
| --- | --- |
| Calculator | [`examples/calculator.laju`](https://api.github.com/repositories/1498390192/contents/examples/calculator.laju?ref=5caa433812ee3b0dcbfc38d137206169fdfcd8a8) at `5caa433812ee3b0dcbfc38d137206169fdfcd8a8`, 191 lines, 7,491 bytes |
| Calculator SHA-256 | `595f81304d9355f0bcaed0111df8ac4f712847a6cd0e75e30d94537157ae91ab` |
| 32 correctness cases | 4,695-byte fixture catalog, SHA-256 `6c34e756ef1b1370f6d874ac5a19473f9fefb208a366a6d26a807a98a12b0b9e` |
| 100,000-operation batch input | 980,477 bytes, SHA-256 `9487da25cf0bd714688b1c6f5be02066ec4d58c17a314a2e5e56a66dfe44551c` |
| Expected batch stdout | 448,712 bytes, SHA-256 `084a56d49c732e2617d298a5f5d7604abd31bfcf499ee74c6a7c60129e0bbd4e`; exit 0 and empty stderr |

The correctness suite treats stdin, stdout and stderr as bytes. Cases with
`input_hex` use the decoded bytes; they must not be substituted with UTF-8
text or empty input. CRLF and EOF without a trailing newline are deliberate.
The program stops on the first invalid input, syntax or arithmetic error,
preserves earlier stdout, prints the prescribed line and reason to stderr,
and exits 2. That rule does not cover I/O failures.

## Two compiler profiles

### Linux x86-64 host → Linux x86-64 ELF

- **Core source:** [`bootstrap/stage0.laju`](https://api.github.com/repositories/1498390192/contents/bootstrap/stage0.laju?ref=3cf259d98b3ecdc274068739521e0242530ca0a2) at
  `3cf259d98b3ecdc274068739521e0242530ca0a2`, SHA-256
  `302be15f48df4662bcae473435897c08f62b5af1a774e5ded990eb9f8cf09bfd`.
  This is the comparison-optimized standalone profile.
- **Host adapter:** an unpublished experimental Linux file adapter built
  with the scratch seed. Two clean-directory builds on one Linux worker
  produced the same file-command executable, SHA-256
  `f131df901689ab2f7548abe07c093a035eeefdcc921d77f70e6a4ba7921c0efb`.
  This is a proof identity, not a downloadable tool.
- **Observed native result:** the file command compiled the exact source at
  a path containing spaces and non-ASCII characters, yielding a 6,603-byte
  ELF, SHA-256
  `971fff04af7dd189d6a6382fd590f1836c2a42c15c97558ca01c8c2cb29fc5da`.
  That executable passed all 32 cases and the full 100,000-operation batch.
  This was a scratch native replay, not a published executable CI job or
  an independent-worker bootstrap qualification.
- **Publication checks in that replay:** exact historical `exit42` and
  `return41` bytes and exits, executable mode, invalid and oversized sources,
  missing input, same-file and symlink destinations, concurrent no-clobber
  and cleanup after a forced short write. The adapter assumes a
  user-controlled output directory; a hostile directory or power-loss
  guarantee was not tested.
- **Public audit record:** [GitHub Actions run `50084061908`](https://api.github.com/repositories/1498390192/actions/runs/50084061908) for the pinned
  Linux source. Its source audit is not the native replay above.

### Windows x64 host → Windows x64 PE

- **Core source:** `e6192355773201e763c248fb23b926312f3c3b28`.
  It builds on `4dd216ce4d0aefda3c4943d4382b6978e147d702`, which added
  Windows stderr and read-only literal support. The ordered compiler
  inputs are `bootstrap/stage0.laju`,
  `src/compiler/executable_pe64.laju`, `bootstrap/stage0-pe64.laju`,
  and [`bootstrap/stage0-pe64-computed.laju`](https://api.github.com/repositories/1498390192/contents/bootstrap/stage0-pe64-computed.laju?ref=e6192355773201e763c248fb23b926312f3c3b28). The experimental composition
  exports the bounded PE compiler entry separately from the ELF entry.
- **Host adapter:** a pinned experimental Win64 file-command fixture wraps
  the compiled Laju core. The hosted executable in the verification job
  was 217,600 bytes, SHA-256
  `5312a6c1802c7454e9132cdb22ea1422b2e96f7b4109ff19b88e1226e08eb98e`.
  The job runs the pinned fixture; it does not rebuild its bridge or seed
  from published source.
- **Observed native result:** GitHub Actions run `50091888352`, job
  [`154439984984`](https://api.github.com/repositories/1498390192/actions/jobs/154439984984), proof commit `173431f5a7ca9ba52260b9b4db5923f6a61588e8`.
  On Windows Server 2025 x64, the file command read the unchanged app at
  a Unicode path and emitted a fresh 11,264-byte PE, SHA-256
  `f950d2cb5eff3bccb92a6408f9fd1105d6343f5eff76caf5f49658f540928ba2`.
  The PE matched the separate Linux-to-Windows cross-compile byte for byte.
  On the freshly emitted executable, that same Windows job ran all 32
  correctness cases (including invalid UTF-8 and NUL) and the full
  100,000-operation batch. Batch stdin and stdout matched the input-table
  digests and byte lengths, with exit 0 and empty stderr. The job also
  checked no-clobber and no output on rejected input. These are
  correctness tests, not speed measurements.
- **Earlier native record:** run `50090901125`, job
  [`154436494084`](https://api.github.com/repositories/1498390192/actions/jobs/154436494084),
  proof commit `533bfdc19732250e45429d0b87c766c8cb04c1f7`, passed the
  32-case corpus but did not run the batch.
- **Scope:** this is a native Windows file-command proof, not evidence of
  a Windows-native Seed A, a shipping compiler, or Rust timing parity.

The independent Linux expression successor at
`90f4dbdc236c60834b8d39c9b0645b1a29127ae2` demonstrates a smaller native
compiler chain. It does not compile this app and is not used in either
profile above.

## Smallest reproduction available today

To reproduce and verify both public compiler source inputs without a seed, see
[the offline source recipe](calculator-profile-inputs.md).

With the pinned app commit already available in a checkout, extract the
unaltered source and compare its SHA-256 to the input table. For example,
from a POSIX shell:

```sh
git show 5caa433812ee3b0dcbfc38d137206169fdfcd8a8:examples/calculator.laju > calculator.laju
sha256sum calculator.laju
```

If an independently reviewed host compiler matching one of the above
profiles is already available, run its `compile calculator.laju -o OUTPUT`
command with an absent output path: `calculator` on Linux or
`calculator.exe` on Windows. Verify the emitted file against its platform
digest. Supply literal bytes through a pipe or a binary input file and
capture stdout and stderr separately. Input bytes `5 + 6\n1 / 0\n8 * 8\n`
should produce stdout `11\n`, stderr `line 2: division-by-zero\n`, and
exit 2. Use a byte-preserving harness for the full matrix; shell text
conversion is not a substitute.

There is no supported public build command for obtaining the exact hosted
compiler images recorded here. The executable hashes and job records are
verification anchors, not installation instructions.

## Minimum gates for a release candidate

1. Keep the two emitter profiles and the same app pin. Use one reviewed
   manifest for host and target, ordered source units, adapter and toolchain
   provenance, image digests, output hashes, and fixture IDs. Share the
   lexer and name-binding code by extracting it into a Laju module; keep
   ELF and PE lowering and the host entries separate. Do not ship a second
   copy of the calculator or weaken a bootstrap limit to fuse emitters.
2. Rebuild the host tool twice from reviewed material for each platform.
   On actual Linux and Windows workers, compile the exact source through
   the file command, run the 32 byte-exact cases and the full batch, and
   check ordinary file and pipe I/O, Unicode paths, malformed and oversized
   input, no-clobber and staging cleanup. A change to either host adapter
   needs new native evidence. Review the Linux held-directory publication
   boundary and the Windows host ABI and unwind coverage before packaging.
3. Keep ordinary source audits distinct from execution. Keep both the
   historical direct golden and emitted-compiler golden checks until the
   reviewed [bootstrap contract](bootstrap.md) and [frozen stage
   contract](freeze-stage0.md) are reconciled. Publish only reviewed
   provenance and recipes at an approved location outside the source
   tree where required, validate the accepted signer and exact artifact
   and material digests, and run the required independently identified,
   pinned offline worker gates. Establish same-source stage closure and
   seed-free CI before claiming self-hosting.

No Windows or cross-platform performance comparison is established by this
manifest. A working calculator is evidence for these profiles and tests,
not proof that the production compiler or language is release-ready.
