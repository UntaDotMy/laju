# Experimental one-dependency project build

The [standalone Linux x86-64 source profile](../bootstrap/stage0-linux-project-discovery.laju)
can find a single imported leaf by convention. In a private development
test, `laju-project build --project DIR -o NEW-EXE` reads `src/main.laju`,
derives its import into a logical relative pathname, reads that file
independently, and emits a native executable. See the [small test project](../tests/project-discovery/README.md).

Tests use a single root of the form
`use a::b::f; fn main() i32 { return a::b::f(); }` and a single leaf
`pub fn f() i32 { return 73; }`. Canonical key bytes come from validated
identifier and separator tokens, not the original trivia or host path
operations. The bounded planner ranks module IDs by canonical key and
validates dependency-first order. This experiment still accepts only
one import and one callable. Its self-import is rejected, while no
multi-edge filesystem build or general module grammar is claimed.

The public branch includes neither a binary, development seed, nor
private adapter. The profile's dummy `main` is a build anchor; the host
test calls `project_discover` and `project_emit`. C only opens stable
files and publishes output, not parses, chooses module names, resolves
imports or generates ELF. It anchors at opened `src` and refuses
symlink traversal and mount crossing for its child lookups using
[Linux openat2](https://man7.org/linux/man-pages/man2/openat2.2.html).
It checks exact ASCII spelling and visited-name case collisions, caps
both sources at 64 KiB, rejects cross-slot inode aliases, and publishes
without replacing an existing output. This is a trusted, stable local
directory experiment, not an atomic filesystem snapshot, a guarantee
against hostile changes or external hardlinks, or crash durability.
No unsafe fallback is used when openat2 is unavailable. Windows and
Laju-owned filesystem APIs are not qualified.

Two byte-identical adapters passed 42 paired filesystem cases. The
same main file yielded native exit 73 and 137 when only the leaf
changed; only the callee immediate differed. The run covered comments
in paths, reversed canonical order, a self cycle, invalid module keys,
source-local diagnostics, missing files, exact spelling, alias and
capacity cases, and a preserved existing output. A separate wrapped
ENOSYS case failed without creating output; a separate scalar replay
checked 26,000 graph operations and 2,518 portable keys using the
statement-normalized helper implementations. Independent review ran
the actual emitted Linux ELF and verified its real machine-code call.
