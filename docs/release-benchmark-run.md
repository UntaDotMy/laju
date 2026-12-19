# Replay a first-release benchmark

This run record implements the [benchmark policy](benchmarks.md#first-production-release-benchmark-gate) and the [Jalin test gate](JALIN_TEST_RELEASE_GATE.md), not a new release gate. **No qualified run exists here.** A shared runner may verify behavior, not qualify timing. Measure Linux x86-64 and Windows x64 separately; macOS is out of scope.

## Case matrix to freeze

| Case ID | Native host | Input and required evidence |
| --- | --- | --- |
| `INV-PERSIST` | Linux and Windows | Run all 18 commands and compare both byte-exact journals in the [PR #21 contract](../tests/inventory-workflow/README.md), using a fresh process per command. This checks persistent behavior, not CSV throughput. |
| `INV-CSV` | Linux and Windows | Freeze the same `sku,delta` corpus, transport (file or pipe), grammar/limits and exact stdout, stderr and statuses for both arms. Include normal, large, overflow, malformed, CRLF/EOF and transport control cases. Pin manifest and fixture hashes. The development Linux CSV experiment and the journal above do not constitute this approved corpus. |
| `CALC-GUI` | Windows | Source-build both native desktop apps on the same host. Reuse or replace the historical 58 key traces, five distinct visual states and 64-calculation trace by explicit review; pin the approved fixtures and expected text/UI states. Check buttons and real keyboard/edit behavior, precision/percent, error and recovery, theme, DPI, font, locale and geometry. Capture fresh app-only images; compare geometry and visible content, reject stale/blank frames, and pin any visual tolerances before running. No CLI substitution. |

Pin app and toolchain source revisions, compiler/linker/OS SDK versions and artifact hashes, profiles, dependency locks, feature selections, and the observer revision before measuring. Check behavior on existing CI if available, but measure both arms on the same stable machine per OS; do not compare different machines or pool OS results.

Historical anchors are not release artifacts: [paired GUI job](https://api.github.com/repositories/1498390192/actions/jobs/154650084229) used two sealed prebuilt PEs, and its 24 pairs are exploratory only. The [Windows-hosted console proof](dual-platform-calculator-proof.md) uses a different app and prebuilt toolchain. [Main CI](https://api.github.com/repositories/1498390192/actions/runs/50459657788) is source audit only.

## Read-only input preflight

Run from a checkout that already has both pinned commits, including the historical GUI commit outside `main`. This uses Git blobs, Bash (or Git Bash on Windows), awk and `sha256sum`; it never unpacks or runs the historical binaries, creates files, fetches objects or measures anything. The hashes identify the merged journal fixture and historical GUI **inputs**, not approved release binaries or an `INV-CSV` corpus.

```bash
(
set -euo pipefail
export GIT_NO_REPLACE_OBJECTS=1 GIT_NO_LAZY_FETCH=1 GIT_ALLOW_PROTOCOL=
inv=ec6658e2c989694b788d86f79e3f13c804145171
gui=dab9a1f3ed1b8ad88b83ec72da3730c109630a70
expect_sha() {
    local got
    got=$(sha256sum)
    test "${got%% *}" = "$1" || { printf 'Unexpected SHA-256: %s\n' "$got" >&2; return 1; }
}
git cat-file blob "$inv:examples/inventory-workflow/inventory.laju" |
    expect_sha ae952ad8636e775f52ed5741fcf553836f91843607d10be5238d0ca78cacc40c
git cat-file blob "$inv:tests/inventory-workflow/ordinary.laju" |
    expect_sha 1f4822e7dd8cb486b1dadf6dd4d75b57510d8bd4907515c3679006d28dd96549
git cat-file blob "$inv:tests/inventory-workflow/README.md" |
    expect_sha 88eba6085df7e834e1169723d01fc660851c74485d1e1faa880533e938c389ae
printf 'LI1\nTEH 007\nKOP 019\nTEH 005\n' |
    expect_sha 5019bd66679ffdd167e1033b46443034d33a21fe2f30bf93d2ae29e3d4578651
printf 'LI1\nPEN 103\nMUG 002\nPEN 112\n' |
    expect_sha a6d032e2f80d960ea1f3f7cedb2dab874c738fca754707619a0071e078c347e3
git cat-file blob "$gui:.github/workflows/windows-calculator-paired-v2.yml" |
    awk '
      /^          # keys<TAB>result;/ { if (seen++) bad=1; in_vectors=1; print substr($0, 11); next }
      in_vectors && $0 == "          " sprintf("%c", 39) "@" { in_vectors=0; closed=1; next }
      in_vectors { print substr($0, 11); rows++ }
      END { if (bad || seen != 1 || !closed || rows != 58) exit 1 }
    ' | expect_sha 6da9fbf79b9bd39a5861846c4e2ac90735fa6b76823c116b8bce77997e5a0604
printf 'Input identities verified; release behavior and metrics not run.\n'
)
```

## Commands and paired runs

Use the pinned project directory and native target on both sides. Replace tool paths with the approved installations. The Jalin rows below are required future invocations, not currently runnable examples; add only the flags/configuration supported by the pinned release. Match locked offline inputs and predeclared compile/test worker counts.

| Operation | Laju (not yet runnable) | Pinned Cargo reference |
| --- | --- | --- |
| Build | `jalin build --release` | `cargo build --release --locked --offline --jobs 1` |
| Unit and integration | `jalin test --release` | `cargo test --release --locked --offline --no-fail-fast --jobs 1 -- --test-threads=1` |

See official [Cargo build](https://doc.rust-lang.org/cargo/commands/cargo-build.html), [test](https://doc.rust-lang.org/cargo/commands/cargo-test.html) and [profile](https://doc.rust-lang.org/cargo/reference/profiles.html) documentation. Pin package/target selection and effective options, including debug symbols, LTO, linkage, safety settings and dependencies. Match actual test case IDs; run an intentional failure untimed and reconcile executed/passed/failed counts. Do not substitute a cached test report, `--no-run`, or direct compiler timing.

For **both** commands allocate separate pairs for clean, edited-warm and unchanged-warm. Clean excludes installation and dependency preparation, and uses empty project build/cache outputs. Restore a matched warm baseline per pair; pin the equivalent edit and its hashes (behavior-preserving for build, changed checked value for test). Unchanged build must show no compiler/linker work for a no-op label; unchanged test must still execute every case. Log compiler/linker activity rather than inferring it from the hash. In a separate diagnostic replay if instrumentation changes timing, use Jalin traces and Cargo [artifact messages](https://doc.rust-lang.org/cargo/reference/external-tools.html) (`fresh: false` marks a rebuilt Cargo unit, not a count of source files).

Measure wall time from before launching the command until it and relevant children finish and output pipes are drained; verify hashes and equivalence outside the timer. Record compile/link, test execution, and full command durations separately. If phase capture is unavailable, report it as not measured, not as a subtraction of independently timed commands. Time the app separately: CLI launch/fixed-input throughput, GUI launch-to-usable-first-paint and scripted input-to-matching visible update. Label method/overhead; a read of an internal field alone is not a painted-frame endpoint.

Predeclare metrics, margins, observer resolution, baseline restore, OS cache/power/affinity and order seed. Use at least five excluded warm-up pairs and 30 measured pairs (balanced orders) per host/case/scenario; measure same-arm A/A drift at the same endpoints. Save raw rows, median and p95, paired absolute and relative effects with 95% interval and method/seed. A 10x claim needs its named paired ratio's lower bound at least 10 and a difference above noise; it is not required for release. Fail correctness before qualifying timings; keep invalid rows and reasons.

## Evidence bundle and sign-off

Use schema `laju.release-benchmark/v1`, UTF-8/LF, explicit byte and nanosecond units, and relative evidence paths. Use a null/blank value with a status and reason for missing data, never a zero placeholder.

| File | Required fields |
| --- | --- |
| `run.json` | Schema version, run ID, RC/source and binary digests, host/target and OS build, observer/tools/config, locale, dependencies/profile, exact argv and environment allowlist, cache scenario and edit digest, fixed corpus/expected files, schedule/seed/thresholds, qualified vs exploratory scope. |
| `cases.tsv` | Case ID, arm, artifact and input SHA-256, command/trace, expected and observed stdout/stderr hashes and exit, journal or rendered-state/PNG hashes, test case reconciliation, status and raw evidence path. |
| `samples.tsv` | Case, host, scenario, operation, arm, artifact and input SHA-256, pair ID/order, warm-up/A/A/measurement tag, raw elapsed ns with compile/test sub-times where available, app throughput/endpoints, memory metric and bytes, status and reason, evidence paths. |
| `files.tsv` | Arm, scenario, role, path, SHA-256 and logical bytes, allocated bytes where measured, new/changed/reused state. Report authored source count, generated/assets/deps, observed compiler input paths and compiled units, retained/cache/transient file counts separately. Record raw executable, compressed distribution, complete installed runtime (including required non-system files), and separate toolchain size. Record hard links, packaging/compression, stripping/linkage/protections. |
| `report.md` | Use the [comparison record](benchmark-result-record.md): per cell build/test/runtime/RAM/sizes with units and intervals, failed/missing measurements, noise decision, artifact pair and exact sample linkage, independent replay/reviewer, sign-off and open gates. |

For build/test memory put each sampled tree in a fresh Linux cgroup v2 before work starts and record [memory.peak](https://docs.kernel.org/admin-guide/cgroup-v2.html#memory-interface-files) after descendants finish, or put the Windows tree into a fresh Job Object before resuming it and read [PeakJobMemoryUsed](https://learn.microsoft.com/en-us/windows/win32/api/winnt/ns-winnt-jobobject_extended_limit_information). Treat missing assignment/coverage as unmeasured, not zero. These tree values are charged memory and peak commit respectively, not RSS. Report app RSS/working set separately; on Windows pin [GetProcessMemoryInfo counters](https://learn.microsoft.com/en-us/windows/win32/psapi/process-memory-usage-information), including idle and workload memory in the GUI. Record timer and resolution (e.g. Windows [QPC](https://learn.microsoft.com/en-us/windows/win32/sysinfo/acquiring-high-resolution-time-stamps)). Report only same-OS comparisons.

Seal the bundle and tie it to the [immutable candidate](release-gates.md#5-prepare-an-immutable-release-candidate). Report 10x package-size comparisons only if comparable complete distributions are at most one tenth as large, without moving dependencies outside the package. For the comparative benchmark gate, independently replay `INV-CSV` on Linux and Windows and `CALC-GUI` on Windows. The separate Jalin test gate also applies. `INV-PERSIST` remains the PR #21 functional acceptance contract, not an added benchmark gate or a substitute for `INV-CSV`. A speed or size result that is inconclusive or favors Rust does not waive the required evidence.
