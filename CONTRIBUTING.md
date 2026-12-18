# Contributing

Thank you for helping improve Laju.

## Principles

- Implementation, runtime, library, test, example, and benchmark source code is written in Laju.
- Keep the language small, explicit, and understandable.
- Prefer measured evidence over assumptions, especially for performance, memory, executable size, and compile time.
- Do not add hidden allocation, hidden control flow, or platform behaviour that is not documented.
- Update documentation and `CHANGELOG.md` with every user-visible change.

## Changes

Substantial language, compiler, library, package, or target changes should start with an RFC in `rfcs/`. Smaller fixes should include a focused test and explain the affected target or language rule.

Before submitting a change:

1. Run the available compiler and library tests for the affected targets.
2. Add or update tests for new behaviour and regressions.
3. Update the relevant documentation.
4. Add a changelog entry under `Unreleased`.
5. Include benchmark methodology and raw results for any performance claim.


Use the [evidence-based development and release gates](docs/release-gates.md).
Run the [offline documentation check](docs/documentation-checks.md) and update
the [coverage matrix](docs/documentation-coverage.md) when accepted behavior
or proof changes. A passing source audit does not replace native execution.

## Benchmark contributions

Benchmarks must pin tool versions, target, flags, input data, and output checks. Report clean and incremental compile time separately from runtime, peak memory, and executable size. Comparative claims must follow [docs/benchmarks.md](docs/benchmarks.md).
