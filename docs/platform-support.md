# Platform support and evidence

**Host** is where the compiler runs. **Target** is the operating system, CPU and executable convention for its output. Record separately whether output bytes were checked, the app ran natively, the compiler ran natively as a host tool, and the toolchain can be publicly rebuilt and installed.

| Platform | Public source and qualified host tools | Native and cross evidence today | Status |
| --- | --- | --- | --- |
| Linux x86-64 / ELF64 | Source and golden-output contract; no qualified public installer or seed | [Known exit42 ELF bytes](vertical-slice.md#status) run natively; [the console calculator profile](dual-platform-calculator-proof.md#linux-x86-64-host--linux-x86-64-elf) has a separate native experimental file-command replay. Neither verifies the [main compiler entry](../src/compiler/main.laju). | Experimental proof |
| Windows x64 / PE | Source inputs for a limited target profile; no qualified public installer, Seed A, or self-contained native source build | [Hosted native console proof](dual-platform-calculator-proof.md#windows-x64-host--windows-x64-pe) used a pinned prebuilt host fixture to compile and run a PE on Windows Server 2025 x64. The emitted bytes also matched a separate Linux-hosted cross-build. These are distinct observations. | Experimental proof |
| macOS / Mach-O | No public release or qualified host proof | A source audit on macOS or the AArch64 encoder source does not establish a Mach-O compiler or target runtime. | Deferred; out of first release scope |
| Other architectures, cross-compilation pairs and GPU | No public release matrix; see [architecture](architecture.md) and [roadmap](roadmap.md) | Do not infer platform support from a source file, design record, fixture, or audit. | Planned |

The [ordinary CI workflow](../.github/workflows/ci.yml) audits source and contracts. A passing platform audit is not a compile-and-run check. An app experiment does not supersede the [frozen exit42 gate](freeze-stage0.md#5-exit42-acceptance-first-gate) or [self-hosting and seed-retirement gate](seed-manifest.md).

Publishing support requires a pinned compiler and reproducible build, supported host/target and environment constraints, native compiler and app validation where claimed, diagnostics and regressions executed, provenance, and release notes. The host versus target distinction follows the example of [Rust's platform documentation](https://doc.rust-lang.org/rustc/platform-support.html), not its tiers or guarantees.
