# Documentation coverage and status

This matrix tracks work toward an A–Z release manual. Listing a subject does not mean its documentation or behavior is complete.

- **Verified check**: a public, documented action was reproduced within a stated scope.
- **Experimental proof**: an exact prototype and outcome are recorded; no general support or installer implied.
- **Source contract**: design, implemented source, or expected tests are described; native end-to-end acceptance is not established here.
- **Planned**: release coverage is required, but behavior has not been accepted.
- **Not available**: no user-facing command, service, or release is offered.

| Topic ID | Coverage today | Status | Exit evidence before claiming supported documentation |
| --- | --- | --- | --- |
| installation | [Start here](start-here.md) and [platform evidence](platform-support.md) | Not available | Test supported installs on fresh Linux x86-64 and Windows x64; verify public artifact identity and provenance. |
| first-project | [First source fixture](start-here.md#1-read-the-first-source-fixture) | Source contract | On a clean host: install, write source, build, execute, verify output and exit code. |
| source-reproduction | [Pinned offline source assembly](calculator-profile-inputs.md) | Verified check | Re-run the same public commands and verify eight SHA-256 checks whenever the input or recipe changes. |
| language-syntax | [Language design](language.md), [frozen syntax](freeze-stage0.md#1-frozen-syntax-subset-bootstrap-subset-v1) | Source contract | Tested grammar and accepted/rejected examples; identify syntax outside the release. |
| types-and-control-flow | [Checker](execution-slice.md#checker-slice), [integer parsing](../tests/literal-parsing/README.md), [width fixtures](../tests/lowering-widths/README.md) | Source contract | Verify literal, conversion, control-flow and type behavior with diagnostic/native fixtures. |
| ownership-and-memory | [Memory design](language.md#memory-model) and [checker boundary](execution-slice.md#checker-slice) | Source contract | Verify ownership, lifetime, initialization, unsafe rules and rejected borrow examples. |
| modules-and-packages | [Architecture: packages](architecture.md#packages), [frozen one-file rule](freeze-stage0.md#1-frozen-syntax-subset-bootstrap-subset-v1) | Planned | Accepted imports, name resolution, versioning, and package workflow if offered. No package command documented today. |
| ffi-and-abi | [Frozen Linux ABI](freeze-stage0.md#2-frozen-abi-linux-x86-64-system-v-amd64), [scalar field layout](../tests/record-projection/README.md), [Windows proof](dual-platform-calculator-proof.md) | Source contract | Per-platform interoperability, layout, call/unwind rules, unsafe boundaries, and rejection tests. ABI notes are not general FFI. |
| core-and-stdlib | [Library tiers and acceptance](library.md), [core](../src/std/core.laju), [I/O contracts](../src/std/io.laju), [exclusive creation](library.md#creating-a-new-output-without-replacing-an-existing-file) | Source contract | Per-API docs and running tests for errors, platform support, allocation/ownership, blocking and complexity. |
| cli-and-build | [Experimental file command](dual-platform-calculator-proof.md#smallest-reproduction-available-today) and [entry point](../src/compiler/main.laju) | Experimental proof | Public tool, verified options/help, actual build/run paths, bad input rejected and no unexpected output. |
| diagnostics-and-errors | [Diagnostic catalogue](execution-slice.md#diagnostic-catalogue), [test ledger](../tests/README.md#diagnostic-contract-cases) | Source contract | Execute positive/negative fixtures for stable codes and spans, recovery guidance and no partial output. |
| linux-x64 | [Linux host/target evidence](platform-support.md) | Experimental proof | Native host/target tests, reproducible bootstrap, verified distribution and supported OS details. |
| windows-x64 | [Windows native and cross evidence](platform-support.md) | Experimental proof | Rebuild host tool from approved inputs, qualify in native CI, document exact target/OS/ABI and verify distribution. |
| additional-platforms-and-gpu | [Platform support](platform-support.md), [roadmap](roadmap.md). macOS is deferred and out of first release scope. | Planned | Name unsupported platforms; require exact evidence before claiming support for a new OS/CPU/GPU. |
| troubleshooting | [Triage and recovery](troubleshooting.md) | Source contract | Exercise failure/recovery procedures on each released platform, including common installation symptoms. |
| upgrades-and-release-notes | [Changelog](../CHANGELOG.md) and [release steps](release-gates.md#6-release-verify-and-rollback) | Planned | Exact release notes and compatibility policy; test upgrade/rollback and retain or withdraw prior versions explicitly. |
| security | [Private reporting guidance](troubleshooting.md#reporting-a-problem-or-vulnerability) and [security follow-through](release-gates.md#security-follow-through) | Source contract | Verify private intake, reviewed inputs, provenance and regression tests; do not claim certification. |
| contributing-and-testing | [Contribution guide](../CONTRIBUTING.md), [test ledger](../tests/README.md), [docs check](documentation-checks.md) | Verified check | Keep docs checks runnable offline; collect exact-head review and affected native tests where possible. |
| build-provenance-and-bootstrap | [Seed manifest and gate](seed-manifest.md), [shared frontend milestone](bootstrap.md#shared-frontend-bootstrap-milestone) | Source contract | Published immutable reviewed seed, independent-worker exit42/canary and verified stage agreement and retirement. |
| benchmarking | [Mandatory production benchmark gate](benchmarks.md#first-production-release-benchmark-gate) and [console correctness](dual-platform-calculator-proof.md) | Source contract | Match output first; published native same-host Laju/Rust results for Linux and Windows, build/runtime and workload scopes, raw distributions and limits before production. |
| release-operations | [Release gates](release-gates.md) | Planned | Rehearse build, artifact verification, publication, fresh-host checks and rollback; publish exact evidence and limits. |

The [docs check](documentation-checks.md) checks links/anchors, the required topics and status labels. Re-evaluate each affected row when an implementation, proof or release claim changes.
