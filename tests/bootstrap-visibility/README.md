# Optional public function declarations in the experimental Stage 0 reader

The frozen language contract lists both `pub fn` and `fn`. The original
standalone reader accepted only the second spelling, even though the
compiler's own source uses the first. This change admits one optional,
whole-word `pub` before an otherwise supported top-level function. A
helper is reparsed from its actual `fn`, so lookup, parameter checking,
the main-last rule, and code generation are unchanged. A standalone
single-module ELF does not publish a module symbol table.

`check.laju` is a same-unit fixture, not a command-line program or a
prebuilt executable. A qualified builder should compile it **with the
candidate** `bootstrap/stage0.laju` and invoke
`check_standalone_visibility` with disjoint buffers of 4096, 1024 and
1024 bytes. A zero result requires four matched public/plain cases and
eight refusals that preserve the entire destination. No emitted binary
has to be run for this check. The first pair also checks the historic
exit-42 image length and selected instruction bytes; the independent
full golden still applies to the public and private spellings alike.

This is a source candidate. It does not implement public modules,
structs, reference or slice ABIs, full parsing of the compiler source,
a bootstrap seed, or a release. The unmodified historical input, still
tracked byte for byte, is under `bootstrap/snapshots/`.
