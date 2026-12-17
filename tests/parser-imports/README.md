# Module import syntax fixtures

These are parser contract inputs, not executable language tests. The
`parse_module_syntax` API takes caller-owned program and import arenas and
returns the number of parsed functions. It recognizes leading single imports
and nonempty grouped imports (including a trailing comma), then the existing
function-only syntax. Paths have exactly one module segment. Structs, enums,
nested paths, aliases, glob imports, and imports after a function are outside
this slice. Syntax success does not resolve names or permit compilation:
`parse_program` remains the compile-mode entry point and still rejects imports.

Spans below are zero-based `(start, length)` byte pairs. Check both import
declaration windows and function preservation; a caller must not treat a
recovered function-body error as syntax success.

| Fixture | Expected syntax result |
| --- | --- |
| `single.laju` | 1 function; declaration `(0,22)`, module `(4,11)`, item window `(0,1)`; item `(17,4)`; main name `(26,4)` |
| `grouped.laju` | 1 function; declarations `(0,35)` and `(36,30)`, modules `(4,11)` and `(40,5)`, item windows `(0,2)` and `(2,2)`; items `(18,8)`, `(28,4)`, `(48,5)`, `(55,9)`; main name `(70,4)` |
| `rollback.laju` | `ExpectedSymbol` at `(51,1)` (group lacks a closing brace); all seven output arena lengths restored, including the first valid import and partial second group; diagnostic remains |
| `unresolved.laju` | 1 function in syntax mode; compile-mode parser returns `UnsupportedConstruct` at `(0,3)` before any function or executable is emitted |

Additional boundary cases for the eventual runner: reject an empty group,
missing semicolon, adjacent items without a comma, or a recovered
function-body syntax error. A failed parse must leave existing caller-owned
arena entries intact. Run the compile path with `tests/exit42.laju` separately
as a positive no-import control; its byte-exact and runtime gates are
unchanged.

Status: fixtures and expected results are specified, not executed by a Laju
compiler stage. The repository audit checks source shape, not parser results.
