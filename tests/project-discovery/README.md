# Project discovery smoke inputs

The single required entry is `src/main.laju`. Its import resolves to
`src/a/b.laju`, without a caller-provided dependency key or path.
The emitted Linux x86-64 test image should exit 73. Changing only the
integer in the helper should change the native exit code.

The [experimental profile](../../docs/project-discovery-experiment.md)
is separate from the public compiler and does not ship the development
seed or file adapter used to reproduce this result.
