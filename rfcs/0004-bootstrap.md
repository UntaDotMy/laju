# RFC 0004: Bootstrap and self-hosting

Status: Accepted

The compiler, runtime, libraries, tests, examples, and benchmarks in the repository are written in Laju. A pinned seed executable outside the repository builds stage 1. Stage 1 builds stage 2, and stage 2 builds stage 3 from the same source.

Self-hosting is proven when stage 2 and stage 3 are byte-identical in the documented reproducible-build environment and pass the full test, library, and benchmark suites.

Seed version, target, hash, provenance, and verification procedure must be published. The design does not claim that an executable can appear without a seed, machine code, or an operating-system loader.
