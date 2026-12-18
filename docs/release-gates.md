# Evidence-based development and release gates

Gates 1–4 are required for every in-scope change. Documentation-only changes still need review and verification of affected links, examples, and claims. Native tests are required when changing behavior on a supported host/target or claiming new native behavior. Gates 5–6 are required for release candidates and releases, respectively. An unmet gate blocks the affected merge, claim, or release. A clearly labeled source-only change can proceed after its applicable gates pass, without claiming native acceptance. Record why a gate does not apply. See [coverage](documentation-coverage.md) and [platform evidence](platform-support.md).

## 1. Plan and acceptance criteria

Name the user-visible outcome, in/out of scope, observable expected behavior, failure cases, host/target pairs, and acceptance tests. Identify security, compatibility, documentation and rollback impact. Link an [RFC](../rfcs/README.md) for substantial design changes. If a decision depends on an external standard, API or platform, link the primary evidence near that decision. Citations are not tests.

## 2. Implement a small, reviewable change

Use an isolated branch and stay within the approved scope. Keep unrelated refactors and release packaging separate. Use synthetic fixtures; never make a private seed, secret, generated binary, or test adapter part of a public release without specific review and authorization. Observe the [source-language rule](../CONTRIBUTING.md). Pin dependencies/toolchains and record source, build commands, artifact hashes, and how outputs can be checked.

## 3. Review before merging

Review actual code and docs on the candidate commit, not a similar branch. Record scope, tests, failure modes, unsafe/ABI boundaries and input handling. Require independent review for compiler, runtime, security and release changes. Resolve findings, then review the updated diff. A completed task, sample or architecture sketch is not behavior proof.

## 4. Test exact head and update docs

- Run the [docs checks](documentation-checks.md); independently run public snippets marked verified. Update the [coverage](documentation-coverage.md), [platform evidence](platform-support.md), diagnostic/API docs, and [changelog](../CHANGELOG.md) for relevant behavior changes.
- Record exact commit, artifact SHA-256, host/target, input version, commands, expected/actual outputs and CI links. Test normal, boundary, rejection and recovery paths. Each gate is passed, failed, blocked or not applicable, with a reason. Queued, cancelled or skipped is not passing.
- Match evidence to scope: static audit; exact-head tests; actual native host/output runs; reproducibility and bootstrap; then comparative benchmarks. A cross-built output or prebuilt app is not a native source build.
- Users need comparable clean and edit-triggered builds, a no-op control, distinct counts for source/assets/build outputs, and build memory. App comparisons need equivalent outputs before looking at startup, interaction latency and memory. Follow the [benchmark protocol](benchmarks.md); report raw distributions and scope, not a whole-language claim from one app or mixed hosts.

## 5. Prepare an immutable release candidate

For each advertised host/target, build from exact reviewed inputs on clean environments and independently verify artifacts and run native smoke tests. Follow the [seed and stage contract](seed-manifest.md) before claiming self-hosting. Record source revision, toolchain/materials, commands, runner environment, artifact digests and verification instructions. Plan signed provenance and publish only approved artifacts. [SLSA provenance](https://slsa.dev/spec/v1.2/provenance) is a model for tracing builds, not a maturity level we claim.

## 6. Release, verify, and rollback

**The first production release is blocked until the [production benchmark gate](benchmarks.md#first-production-release-benchmark-gate) passes on the exact release candidate.** Attach native same-host Laju/Rust correctness and measurement evidence on Linux x86-64 and Windows x64. Inventory CSV is required on both, and the real desktop calculator comparison is required on Windows x64. Other GUI comparisons are required wherever that GUI or its performance is claimed. Preliminary, cross-only, shared-runner-only, missing, or correctness-failed evidence cannot satisfy the gate. No speed win is required; report an inconclusive comparison honestly.

Release notes identify the exact version, changes, supported hosts/targets, installation/verification, known issues and compatibility. Verify the public download against the approved digest and run the first project on a fresh supported host. Keep the previous verified release and document how to reinstall it. If an artifact is wrong, stop promotion, mark it withdrawn, and publish a new immutable revision after review. Never replace bytes behind an existing version.

## Security follow-through

Follow the practices of [NIST SP 800-218 SSDF v1.1](https://csrc.nist.gov/pubs/sp/800/218/final) for protecting build inputs and artifacts, secure development and vulnerability response. Review trust boundaries, least privilege, input handling, artifact verification and secret-free CI. Follow [private reporting guidance](troubleshooting.md#reporting-a-problem-or-vulnerability); track affected versions, fixes, regression tests and accurate advisories without leaking sensitive material. This is guidance, not a certification.

## Definition of done

Provide scoped criteria, review disposition, exact-head test/CI and docs evidence for every applicable gate, and a user-facing outcome with limitations. A release additionally needs immutable verified artifacts, platform proof, notes, and tested rollback. The first production release also requires benchmark sign-off with exact native evidence. Record why any gate does not apply. Keep an absent compiler, unqualified dependency or unexecuted snippet marked as a blocker for the corresponding claim.
