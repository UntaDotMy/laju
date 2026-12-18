# Bounded UTF-8 first error, experimental Linux source-level library proof

The [UTF-8 core](../bootstrap/experiments/utf8-first-error.laju) is a Laju implementation, compiled natively with the source-built private Stage0 workspace variant. No foreign decoder, generated table, dependency, or host program is linked into either observed native executable. Python is an independent test oracle and driver, not the implementation. This source-only proof is not a package, supported default compiler, complete text library, release, benchmark, or demonstration of Windows support.

## Contract

`utf8_first_error(base:i32,size:i32) i32` borrows caller-owned **bytes** in the Stage0 workspace from `base` inclusive through `base+size` exclusive, with the caller ensuring a stable slice for the duration of the call. Return values:

- `-1`: well-formed UTF-8, including empty slices. NUL, BOM (at any position), noncharacters, private-use and unassigned scalar values are allowed, not rewritten or filtered.
- `-2`: the slice is outside the workspace's reported capacity (131,072 bytes in this build). A zero-length slice at the capacity is valid. Reject negative or overflowing bounds before any read; compare size to capacity minus validated base, not their unchecked sum.
- `0..size-1`: byte offset **relative to the slice** of the first ill-formed sequence's start. A bad follower or truncated suffix points to its lead; a stray continuation points to itself. Example: `41 E2 82 41` returns 1, not 3. No recovery, replacement character, count, or invalid-span length is implied.

Validation reads through at most four bytes per scalar with lookahead bounded by the remaining slice. A known width exceeding the remainder is invalid without reading beyond it. Runtime O(n) worst case, working space O(1); no heap, recursion, I/O, workspace writes, copies, normalization, BOM removal, ownership transfer or persistent state in the core. The witness caller **does** buffer input; bounded memory is not proof of general-purpose streaming. Each slice is a complete byte string: splitting a multibyte character into two independently submitted slices can make both invalid. It is not a stateful streaming decoder.

Normative target: [Unicode 17.0.0 §3.9, D92/table 3-7](https://www.unicode.org/versions/Unicode17.0.0/core-spec/chapter-3/) and [RFC 3629 §4](https://www.rfc-editor.org/rfc/rfc3629.html#section-4). The boundaries protect against overlong forms, UTF-16 surrogate values, obsolete five/six-octet forms, and values greater than U+10FFFF. No character properties are looked up. The independently chosen first-error contract compares to [Python 3.12 UnicodeDecodeError.start](https://docs.python.org/3.12/library/exceptions.html#UnicodeError.start), not the spec's replacement/recovery policy.

## Native witnesses and scope

The identical core is composed with two distinct Laju consumers through source concatenation; no package manager, typed standard-library slice or cross-file import is implied. The [stdin witness](../tests/workspace/utf8-first-error-stdin.laju) reads stdin and exits 0 with no output for valid input, 65 plus the decimal byte offset and newline on stdout for malformed input, 66 with no output for more than the fixed capacity, or 74 for returned input/output failures. A default terminating signal, such as SIGPIPE when writing to a closed pipe, can instead end the CLI. It checks the complete input size before the content, so oversized input has precedence over malformed bytes. Its workspace-backed buffer is not a heap allocation. The optional, trusted test-only `batch-main.laju` uses framed slice probes, including negative API arguments, for amortized testing; it assumes its harness supplies valid framing and placement, and is not a general untrusted-input protocol. The test runner checks the ELF architecture, extent, RX and separate non-executable RW program headers, and compares bytes across three compiler runs before execution.

The [library plan](library.md#first-real-project-library-profile) distinguishes
this scoped algorithm from usable cross-platform library imports. Reuse through
the public library API and Windows native verification are still required.
Iteration, normalization, graphemes, JSON and CSV remain separate.

## Offline verification

Verification used the existing source-built workspace compiler and an
independent strict decoder. No executable, seed, batch test input, or replay
tool is included. The standalone input witness is a separate source part,
not evidence for a released module import.

| Artifact | SHA-256 |
|---|---|
| Workspace Stage0 source | `cc84b17bf2e6a19a6389df1ebdd44200f23fa358177c3a5f77bf4b370b8be0f7` |
| Workspace Stage0 executable | `808c84ee1862a8e292ea7d5cc709049aa88e150192f2ec57a75cc62e7727f7fe` |
| Reused core source | `f352b3d46313f703561f3d486aee76b76adf21b51dc2083435cae0c3daaef4c2` |
| Raw consumer combined source | `2e2954b6f6f7805eb5f61b2ed9720702bd579f0c71709d9b46972fc0ffd856a6` |
| Raw ELF, 3,184 bytes | `7954e61ef56f676ba8fd1bc39fc49a1d4770274eb1aa65dc78a323c75dc0d90f` |
| Batch consumer combined source | `972e231bf9b98720e9bfdcce749ff0e7c2b62d0918abdea2596bb951c49d85aa` |
| Batch ELF, 4,294 bytes | `fdfcda7e6aae56d27a02b9bc12f1e9f3d35878052a15857a94ab9c09c115b789` |

**1,268,222 native observations**: 1,134,855 valid, 133,307 malformed with matching relative offsets, and 60 invalid slices. Each of the 1,112,064 Unicode scalars was tested individually and again packed into 34 contiguous buffers. Other probes include every single byte, every two-byte combination, all 65,536 initial pairs after a known prefix and before additional continuation bytes, all 2,048 UTF-16 surrogate encodings, every candidate at selected third/fourth continuation positions, nonzero base and end-of-workspace truncation, explicit slice splits and signed-i32 extremes, fixed-seed random input, and capacity boundaries. Nine actual stdin/CLI cases exercise good/bad input, offset formatting, over-limit precedence, closed stdin and output error. This is not exhaustive over all possible byte strings and provides no conclusion about speed vs. Rust.

An independent replay verified 1,924,274 native cases using a distinct
scalar decoder and Python's strict decoder. It also checked every byte of
the 131,072-byte workspace across direct successful and failing calls;
the core did not change the input or surrounding memory.
