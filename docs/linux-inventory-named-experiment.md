# Experimental Linux named-file inventory

Two native Linux x86-64 apps process the same regular, stable file via
`--file PATH`. No input falls back to stdin, including an absent file.
The [Laju example](../examples/inventory-named-linux-experiment.laju)
keeps an 8 KiB read chunk and a 4 MiB per-file transport cap. It parses
the restricted `sku,delta` CSV, checks signed bounds and row limits,
and closes its own descriptor before writing a success summary. This
example is not buildable with a released Laju toolchain. This source-only
branch omits the fail-closed hook binding, private construction seed,
Rust comparison binary and native test executables.

The optimized version advances a byte-state machine once per read
chunk instead of calling the buffered reader for each byte. It
preserves CRLF across read boundaries, consumes a malformed bare CR
as in the old parser, and retains the error ordering: read failure
while processing a delta, then malformed field, then range. An
earlier parse failure survives a close failure; a close failure
prevents an otherwise valid summary. The Laju and Rust programs have
different broken-pipe and standard-fd startup behavior, which was
not part of the ordinary-file comparison. Laju's statx requirement
only qualifies the local filesystem conditions verified here.

## Correctness and exploratory performance

Both applications matched the independent oracle in six pinned and
1,436 generated cases, the unchanged 100,000-row input, and named-path
and size-cap controls with conflicting stdin. Extra optimized tests
covered 1,563 boundary and random cases plus 15 fault-injected
short-read, I/O and close cases. The large input is 1,602,852 bytes
and both print `100000,-2520926`.

On one Linux shared runner, for the large warm named file:

| Comparison | Median wall time |
| --- | --- |
| Laju per-byte → per-chunk (24 balanced pairs) | 39.08 → 10.14 ms |
| Optimized Laju vs Rust (separate 24 balanced pairs) | 11.35 vs 5.09 ms |

The paired 95% median-difference interval in the first experiment was
−29.52 to −28.34 ms (new minus old). The optimized program still
trailed Rust on this large workload. The 33-byte startup comparison
was inconclusive under the same-binary variability rule. Laju hit the
[wait4](https://man7.org/linux/man-pages/man2/wait4.2.html) control
floor, so no peak-RAM advantage is inferred.

The optimized standalone Laju ELF is 24,928 bytes versus 350,688
bytes for Rust on these exact builds. The former is static and the
latter uses a Linux loader and libraries; this is not a comparison of
full install footprints. Build time, rebuild, build files and process
tree memory were not measured. The source profile uses fail-closed
typed placeholders and was privately built with the experimental
seed and native syscall bindings. No Windows result, production-ready
toolchain, or general language-speed claim follows from this test.
