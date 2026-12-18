# GDL1 single-analysis graph and ELF proof

The prior three-file experiment analyzes its module graph for
inspection and again for compilation. The
[Laju source proof](../bootstrap/experiments/jalin-gdl1-pair.laju)
analyzes it **once** and
then uses the resulting common immutable tape for both original
emitters. It emits the two exact original byte strings. The old
compiler and Jalin remain unchanged. Neither a public compiler,
launcher nor binary is included.

## Narrow protocol and contract

Input is one GDI1 frame: ASCII GDI1, followed by three unsigned
32-bit little-endian sizes (root, library A, library B), then those
three exact consecutive byte snapshots in the same order. Each
must be nonempty and at most 65,536 bytes exactly as in the old
three-file experiment; maximum whole request length is 196,624
bytes. The next read must be EOF. This command accepts no path
arguments, never opens a file, nor starts a child, nor receives
actual source paths. An external caller must separately admit,
authenticate when applicable, and transport the intended bytes,
and perform any subsequent lock, graph, artifact or launch checks.

Successful output is ASCII GDO1, then unsigned 32-bit little-endian
lengths of the canonical GDL1 ledger and ELF image, then the exact
ledger and image, with no trailing data. Separate lengths preserve
the two independent digest/check inputs for a prospective caller.
No hashes are calculated by this framed producer. The large output
capacity is bounded by 12 + 4,212 + 2,528 bytes; 4,212 is the
structural ledger reservation, not a reachable ledger maximum for
an acyclic three-node graph. The largest admissible 48-definition,
16-import DAG here yields 3,828 ledger bytes and 2,528 ELF bytes.
A future driver must still check **both** hashes before authorizing
anything; if the ledger is stale it discards both private outputs.
Producing candidate bytes in memory is not the start of publication.

Former statuses are retained for the old semantics: 65 bad
syntax/size, 66 duplicate modules, 67 duplicate declaration/import,
68 ambiguous names, 69 unresolved or private, 70 resolved cycle,
71 insufficient caller capacity. Invalid framing/truncation/trailer
also returns 65; this transport uses 64 for CLI arguments and 74
for returned failures of stdin/stdout or internally inconsistent
result bounds/magic. No semantic/framing rejection can send even
part of a response. After valid output begins, an ordinary pipe
failure or default signal is not a transaction, and a writer that
never supplies required bytes/EOF may block. EINTR retries are
bounded to eight unchanged consecutive attempts per transfer.

## Where analysis happens

The previous exact source is pinned. The original lexical/parser
rules, module visibility, topological ordering and resolved-call
binding are unchanged. The original gd_plan, gd_ledger and gd_emit
functions are byte-for-byte retained. The two old wrappers are not in
the paired program. The new source-level lower_project_once first
checks capacities, calls gd_plan once and returns a failure before
either output buffer is modified. If success, gd_ledger and gd_emit
receive a read-only view of that already-validated tape. Ledger
serialization's import counting and both emitter passes over the
tape are not second parses, graph resolution or topological sorts.
The entry returns the two lengths packed in one signed i32 using
ledger_length * 8192 + elf_length, bounded well below signed max.
All six slices are distinct in the fixed, disjoint transport
layout; overlapped direct calls are not an API.

The unchanged private seed generated the Laju core in the same way
as the prior named DAG proof. The source is 26,304 bytes; the
64,198-byte stdio producer remains below 65,536. No increase to the
existing seed limits, syntax or code-output controls was needed.
The seed's original stdio wrapper accepts a single 65,536-byte input,
so it is used only to produce/bind the private code image, not to
read the three-source frame. A Linux x86-64 assembly boundary only
reads version/lengths, fills the three buffers, verifies EOF, calls
the Laju-generated SysV entry, and writes both bounded outputs.
It contains no source analysis or differential fixture. The seed
placeholder only passes empty sources if invoked, so it cannot
produce an output itself for that frame. The assembly boundary
does not patch instructions inside the private generated core.

The compiled entry has one direct call to graph analysis and one each
to the old ledger and executable emitters. The private test transport
passes six distinct bounded slices using the System V AMD64 ABI,
preserving call-stack alignment and separate output ranges. The linked
private test ELF uses an RX mapping and non-executable stack.

## Offline verification

- Two exact fresh builds using the old pinned private seed both
  reproduce the 64,198-byte producer and fully linked native image.
  Static inspection checks original code bytes and the one-plan /
  two-emitter call identities. No public bootstrap recipe is claimed.
- 512 actual import-edge masks tested in both library orders:
  25 DAGs match complete old ledger and ELF bytes and an independent
  permutation oracle; 487 real cycles fail with status 70 and no
  response. The two old CLI modes were used as the counterpart:
  2,206 separate invocations across the entire replay.
- 76 emitted ELFs match GNU assembler/link against independently
  generated instruction/metadata vectors and really execute locally.
  Tests include nested imports/aliased calls, 49 additional native
  examples, signed overflow and exit bounds, the exact old 564-byte
  ledger and 416-byte executable (exit 42), maximum valid function/
  import counts and all three 65,536-byte source slices at once.
- 22 additional syntax/resolution/private/alias negatives compare
  the two old modes to the standalone new program. 254 byte-prefix
  truncations (including exact region boundaries at maximum size)
  and 21 version/length/trailer cases produce no output.
- Seven direct separate-buffer ABI canaries prove both capacities
  and scratch cap fail before either output write, as do resolved
  cycles and bad input sizes. On success only the exact old 564
  and 416 prefixes change; neighboring output sentinels remain.
- Two real pipes split into 273 independently drained writes do
  not produce an early response while the writer's open, and
  reject late trailer bytes. Separate interruption and read-failure
  testing covers both early input and the required final EOF read.
  Closed I/O and returned I/O failures were tested separately. This
  source-only proof does not include the private test transport,
  fault-injection harness or compiler binary.

A redundant graph traversal and possibly a child start are now
avoidable at this **candidate module** boundary. No runtime,
subprocess or overall toolchain speed claim follows. This keeps
the same narrow Linux x86-64 GDL1 () i32 source subset, not the
separate GDL2 extension, full compiler, general package manager,
native Jalin integration, or release. Independent tests checked module ordering, byte-for-byte
ledger and ELF outputs, exact bounds and empty rejection paths in
the unchanged scope.

References: [NIST topological sort](https://xlinux.nist.gov/dads/HTML/topologicalSort.html),
[ELF program headers](https://gabi.xinuos.com/v42/elf/07-pheader.html),
[System V AMD64 ABI](https://gitlab.com/x86-psABIs/x86-64-ABI).
