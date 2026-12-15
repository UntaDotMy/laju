# Changelog

All notable changes to Laju are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project aims to follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html) after the first public compiler release.

## Unreleased

### Added

- Initial Laju language specification and examples.
- Initial compiler modules for tokens, lexing, syntax trees, checking, typed intermediate representation, native code generation, and object files.
- Initial core-library definitions.
- Architecture, bootstrap, research, benchmark, and roadmap documentation.
- Design records for language goals, syntax, memory model, native backend, bootstrap, and benchmark claims.
- Repository audit ensuring implementation, test, example, and benchmark source files use Laju.

### Changed

- Compiler architecture now specifies Laju-owned frontend, native code generation, object writing, and linking.
- Performance, memory, executable-size, compile-time, library, and cross-platform claims now require the published benchmark gates.

### Removed

- Non-Laju prototype implementation source.
- External compiler-backend dependencies from the planned compiler path.
