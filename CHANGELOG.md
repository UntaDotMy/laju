# Changelog

All notable changes to Laju are documented here. Documentation department audits this file for every project change.

## Unreleased

### Added
- Initial public scaffold for the Laju language.
- Research, architecture, language, roadmap and benchmark documentation.
- RFC process and first architecture RFCs.
- Go-hosted prototype lexer, parser, AST, type checker, interpreter oracle and scalar LLVM IR emitter.
- Examples, tests and cross-platform CI.

### Changed
- Joshua decision: LLVM is the first native backend; Cranelift is deferred until measurements justify a second backend.
- Joshua decision: GPU/SPIR-V is a later Vulkan compute phase, not v1.

### Performance
- No performance claim yet. Benchmark gates are defined before measurement.
