# Laju documentation

Laju is experimental. **There is no supported public installer, compiler release, or end-to-end public bootstrap.** Separate public source checks, language contracts, and native experimental proofs. Start with the [coverage and status matrix](documentation-coverage.md) to see what works today.

## Tutorials

- [Start here: inspect your first Laju program](start-here.md). Read a real example and distinguish its expected result from a compiler test. A tutorial that installs a compiler and builds an executable is blocked until a public toolchain exists.

## How-to guides

- [Stage an inventory row in a browser transaction](inventory-workflow/web-transactions.md). Follow the proposed storage and failure checks for the shared inventory example.
- [Reproduce the calculator compiler inputs](calculator-profile-inputs.md). Assemble and verify public source blobs offline after obtaining their pinned commits; no seed or compiler is downloaded or run.
- [Troubleshoot, upgrade, and report problems](troubleshooting.md). Distinguish a Git/source issue, fixture failure, and unsupported path.
- [Contribute](../CONTRIBUTING.md), [inspect test contracts](../tests/README.md), and [verify docs changes](documentation-checks.md).

## Reference

- [Language design](language.md), [exact frozen bootstrap subset and ABI](freeze-stage0.md), and [implemented frontend and diagnostics boundary](execution-slice.md).
- [Platform support and evidence](platform-support.md), [library plan](library.md), and [seed manifest and exit42 gate](seed-manifest.md).
- [Changelog](../CHANGELOG.md) records source changes and experimental evidence, not available downloads.

## Explanation

- [Compiler architecture](architecture.md), [bootstrap and self-hosting](bootstrap.md), and [the first ELF64 vertical slice](vertical-slice.md).
- [Dual-platform calculator proof](dual-platform-calculator-proof.md) and [benchmark method](benchmarks.md). App correctness, reproducible compiler builds, and comparative performance are different claims.
- [Planned Jalin release test workflow gate](JALIN_TEST_RELEASE_GATE.md) specifies equivalent test coverage and how to compare the full optimized workflows.
- [Roadmap](roadmap.md), [research notes](research.md), [design records](../rfcs/README.md), and [development and release gates](release-gates.md).

The four sections follow [Diátaxis](https://diataxis.fr/): learning, completing a task, looking up facts, and understanding a design are different reading needs. A design page does not serve as installation or API documentation.
