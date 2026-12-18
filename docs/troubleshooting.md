# Troubleshoot, upgrade, and report problems

## The tool or command is missing

The [source reproduction recipe](calculator-profile-inputs.md) uses Git and host utilities; it never installs Laju. The [console calculator proof](dual-platform-calculator-proof.md) records a file command for an already-built reviewed profile; that is not a compiler download or a host-adapter build procedure.

Check [the platform evidence table](platform-support.md), including host versus target. A missing compiler on a clean Windows or Linux machine is expected until a public release, not an instruction to run an unverified seed.

## A source fingerprint or expected result does not match

1. Record the commit and target. Use an isolated checkout and synthetic inputs.
2. Check that Git has each [pinned recipe commit](calculator-profile-inputs.md). Shallow or single-branch clones can miss them. Do not substitute another revision or a checked-out file with changed line endings.
3. With an approved experimental profile, record version/hash, host and target, expected and actual output bytes, exit status, and diagnostic code. Do not reuse output from a failed compile. The [diagnostic catalogue](execution-slice.md#diagnostic-catalogue) lists current contracts, not guarantees of a released CLI.
4. Separate source-audit, cross-build, native-execution and performance failures. See the [test ledger](../tests/README.md) and [benchmark protocol](benchmarks.md).

## Upgrading or rolling back

There is no supported installed toolchain to upgrade. For source review, use the [changelog](../CHANGELOG.md) and a fresh checkout or temporary branch. Record your previous revision and proof. See the [release and rollback gate](release-gates.md#6-release-verify-and-rollback) for what a future release must document.

## Reporting a problem or vulnerability

Ordinary bugs should include a minimal synthetic example, revision, host/target, steps, and expected versus actual outcome. Remove personal paths, credentials, and unrelated logs.

For a security issue, use the repository's private vulnerability-reporting option if enabled. Otherwise ask the maintainers for a private channel without posting sensitive records or exploit details publicly. No private channel or response deadline is promised here. See [security follow-through](release-gates.md#security-follow-through).
