# Hosted Stage 0 buffer regression

These are **prospective** tests for the buffer interface on this branch.
They are not evidence that the compiler is self-hosted, that this branch
has run natively, or that an installable compiler exists.

An admitted Linux x86-64 predecessor must compile the unchanged
[historical core](../../docs/stage0-linux-build-evidence.md), [adapter](../../bootstrap/stage0-hosted.laju)
and [fixture](hosted-stage0-buffers.laju) as a single unit. A trusted test
driver supplies initialized, mutually disjoint byte buffers directly. All
five invocations must return 0. A fixture's return value is its diagnostic
code, not a compiler status or an emitted program's exit status.

Read the 50,622 core bytes with `git cat-file blob 3c13f3116050baba34545a8312febc5cc4d2bb4f`.
Check their SHA-256 against the canonical source row in the build evidence
before appending the adapter. The [record reference test](../../docs/stage0-hosted-buffer.md#first-unmet-source-primitive)
uses an excerpt of the same blob. Using the latest reader would mix two
different compiler inputs in this regression.

| Entry | Buffer sizes in argument order | Evidence required |
| --- | --- | --- |
| `check_hosted_reuse` | 900, 132 | Compile the repository's exact literal 42 and 41 input bytes; check all 132 output bytes after each, and again after each refused call. |
| `check_hosted_reuse` | 900, 140 | Same sequence; the eight tail sentinel bytes must also survive. |
| `check_hosted_short` | 899, 132 | Too little scratch returns -2 without writing the destination. |
| `check_hosted_short` | 900, 131 | Too little destination returns -2 without writing it. |
| `check_hosted_output_capacity` | 1024, 256, 132 | The same nonliteral expression succeeds with a larger buffer, then returns -1 with the smaller one. The committed tail and the rejected destination stay intact. |

The literal oracle is copied from the independent [132-byte golden
image](../../docs/vertical-slice.md#golden-bytes); its only variant is
the exit-argument byte at offset 126. The two refused calls in the reuse
test cover a missing semicolon and an out-of-range exit status. The
capacity control is not a test of expression evaluation or runtime speed.
The fixture calls the adapter itself and never executes emitted code. A
source audit must not mark any of these five fixture invocations passed.
