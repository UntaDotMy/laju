# Changelog

All notable changes to Laju are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and the project aims to follow [Semantic Versioning](https://semver.org/spec/v2.0.0.html) after the first public compiler release.

## Unreleased

### Added

- Added a [token span regression fixture](tests/shared-frontend/token-span.laju)
  for the shared frontend (#16). It specifies exclusive byte offsets for a
  keyword, an identifier and the end of input. Execution awaits a pinned module build.

- Added a documentation index, A–Z coverage and platform evidence maps, and an executable documentation check with release gates. No new compiler, platform support, or installer is claimed.

- Added an offline, hash-checked source assembly recipe for the experimental Linux and Windows calculator compiler profiles. It does not build or distribute a compiler.

- Added a Linux x86-64 [scalar record layout query](tests/record-projection/README.md)
  with tests for field offsets and write permissions (#22). The `Build` test uses
  the historical Stage 0 source. Integration and native execution remain pending.

- Executable compiler slice in Laju source: structured diagnostics with
  stable codes and spans, arena syntax tree, recursive-descent parser with
  missing-semicolon recovery, lexical name resolution and exact type
  checking, typed LIR v1 basic blocks with SSA validation, and lowering for
  scalar expressions, bindings, calls, branches, loops, and returns. The
  slice is not yet executed by a compiler stage.
- Added [opt-in checking for test units](tests/checker-entry-policy/README.md)
  without `main` (#26). Executable checking still requires `main`. The ten
  diagnostic fixtures await execution with a pinned compiler.
- Seed manifest and exit42 gate contract, including temporary-seed
  retirement, three clean builds, return-41 canary, sandbox verification,
  and error-output sentinel rules. No seed artifact is published and the
  gate remains unpassed.
- Core allocator/layout/slice/checksum contracts, I/O open-mode and seek
  contracts, and a pinned-checksum sorting benchmark kernel.
- Defined [exclusive file creation](docs/library.md#creating-a-new-output-without-replacing-an-existing-file)
  with `OpenMode::CreateNew`, `IoError::AlreadyExists` and a mode classification
  fixture (#18). Native file adapters and their execution tests remain pending.

### Fixed

- Preserved the upper 16 bits of [AArch64 constant `i32` returns](tests/arm64-return-i32/README.md)
  in the encoder source (#28). The byte fixture awaits execution in Laju.

- Fail closed on inconsistent lowered scalar widths, out-of-range i32 immediates, and indexed or dereference loads without checked layout. Preserve distinct signed extend/truncate operations; native source-entry verification remains unpassed.

- Reject incomplete [token windows](tests/parser-token-window/README.md) before
  `parse_program` mutates its arenas (#29). The nine cases await execution.

- Freeze v1.2 golden-digest correction: the recorded SHA-256 for the unchanged 132-byte exit42 golden sequence is corrected, and CI now extracts the golden bytes, validates their length and final instruction bytes, and recomputes SHA-256 instead of only searching for a pinned string. The seed exit42 gate remains unpassed until a pinned seed produces the bytes.

### Added

- Stage 0 freeze v1.1 (`docs/freeze-stage0.md`): bootstrap syntax subset, System V AMD64 ABI, LIR v1, seed manifest requirements, and the exit42 acceptance gate. Contract frozen; no seed artifact exists yet.
- Added the Linux [hosted Stage 0 buffer interface](docs/stage0-hosted-buffer.md)
  and [buffer tests](tests/bootstrap/README.md) against the historical compiler
  source (#20). The tests still need an executable predecessor.

- Initial Laju language specification and examples.
- The standalone Linux reader accepts an [optional `pub` on functions](tests/bootstrap-visibility/README.md)
  while preserving helper replay, record order and the main-last rule (#33).
  The single-module output has no public symbol table.
- Initial compiler modules for tokens, lexing, syntax trees, checking, typed intermediate representation, native code generation, and object files.
- Added [`lex_complete`](tests/lexer-complete/README.md) to preserve the caller's
  token buffer on lexical errors (#27). The streaming `lex` API keeps its
  single scan. The new fixtures await execution with a pinned compiler.
- Initial core-library definitions.
- Architecture, bootstrap, research, benchmark, and roadmap documentation.
- Added [inventory row staging](docs/inventory-workflow/web-transactions.md)
  for a browser storage transaction (#32). The host must wait for commit
  before displaying the proposed balance. Browser verification is pending.
- Design records for language goals, syntax, memory model, native backend, bootstrap, and benchmark claims.
- Repository audit ensuring implementation, test, example, and benchmark source files use Laju.
- Added [immutable record arguments](tests/standalone-borrow-leaf/README.md)
  to the standalone Linux reader for a single leaf returning an `i32`
  field (#36). Other reference uses still require separate support.
- Full bootstrap-subset lexer, structure-validating parser, checker layer rejecting duplicate functions and unresolved indices, LIR jump-target validation, expanded x86-64 and AArch64 encoders, ELF64 header writer, and linker input validation, all in Laju.
- Arithmetic and loop test programs with documented expected exit codes.
- Added an opt-in [AArch64 parameter return](tests/arm64-param-leaf/README.md)
  for checked functions with one to eight `i32` arguments (#31). Native
  calls and the integration fixture await execution.
- Stage 0 seed specification with publication record and exit gate, and the first checksum benchmark kernel.
- The standalone Linux reader accepts [bare hexadecimal `i32` magnitudes](tests/bootstrap-hex/README.md)
  through `0x7fffffff` (#34). The exit range remains 0–255. The original
  [compiler input](docs/stage0-linux-build-evidence.md) is preserved separately.
- Diagnostic contract cases under `tests/diagnostics/` covering undefined and duplicate names, assignment to `let`, type and return mismatches, call arity, non-`bool` conditions, invalid operands, unterminated strings, missing-semicolon recovery, operator precedence, and shadowing, each with its stable diagnostic code. The cases are written, not yet executed; execution waits for a pinned compiler stage.
- Repository audit checks that every diagnostic contract case and code is present, and rejects additional non-Laju source extensions.
- The standalone Linux reader now checks [one immutable record local](tests/standalone-owned-record/README.md)
  per function body and can load an `i32` member (#35). The compiler checks
  compare emitted bytes. Target execution remains pending.
- First native vertical slice in Laju source: byte-exact 132-byte Linux x86-64 ELF64 executable writer for a constant exit status, with golden bytes, SHA-256, layout specification, and the `tests/exit42.laju` acceptance program. The golden bytes are verified to load and exit with status 42; production by a Laju compiler stage waits for the pinned seed and is not claimed.
- Library tier plan and acceptance rules in `docs/library.md`.
- Added [inventory journal read-back checks](tests/inventory-workflow/README.md)
  for a single append (#30). A mismatch leaves the result unconfirmed.
  The source fixture covers byte comparisons; persistence needs a host.
- Benchmark harness contract with output-checksum verification, interleaved opponent order, A/A noise floor, and distribution reporting; the checksum kernel now pins its expected value 16998 in its exit status.

### Changed

- Compiler architecture now specifies Laju-owned frontend, native code generation, object writing, and linking.
- Performance, memory, executable-size, compile-time, library, and cross-platform claims now require the published benchmark gates.

### Removed

- Non-Laju prototype implementation source.
- External compiler-backend dependencies from the planned compiler path.
