# Bounded module dependency planning

This compiler-driver component plans the load/check order for a project
of at most five canonical modules. It does not parse import syntax,
read files, resolve names, link objects, build a two-file executable,
or implement general module support.

The caller first resolves a module key and its origin under the project
root, sorts the distinct canonical keys bytewise, and assigns IDs 0–4.
A duplicate declaration must be passed with the same ID before any edge.
Distinct names assigned the same ID are invalid compiler inputs, not
aliases. Reject a sixth key explicitly; never discard it. Establish exact
file identity and path confinement in the loader, not in this planner.

Call `module_graph_declare(state, id)` on every individual declaration
starting from state 0. Only then call
`module_graph_add_edge(state, importer_id * 5 + dependency_id)` for each
resolved import. The importer and dependency must already exist; the
planner does not invent a node. Edges are directed from importer to
dependency. Repeating either a declaration or an edge is an error.
Once an edge exists, a further declaration is a phase error.
A self-import is detected as a cycle during ordering.

`module_graph_order` emits dependencies before their importers. When
several unfinished modules are ready, it selects the lowest canonical
ID. No order is returned for a cyclic graph, even if some modules could
be processed first. As a neutral source for topological terminology see
the [Python graphlib reference](https://docs.python.org/3/library/graphlib.html).
This policy differs from that library: unknown and repeated relationships
are rejected, tie-breaking does not depend on insertion order, and a
cycle never exposes a partial successful order.

| Result | Meaning |
| --- | --- |
| Nonnegative graph state | Opaque i32 state, not a public storage/wire format. |
| Nonnegative final order | IDs plus one in base six, most significant digit first; zero means the empty graph. |
| -1 | Unknown or out-of-range ID/edge, or an edge pointing to an undeclared module. |
| -2 | Duplicate module ID. |
| -3 | Duplicate edge. |
| -4 | Cycle, including self-import. |
| -5 | Invalid packed representation or late declaration. |

Errors remain sticky during construction. The planner returns one status,
not a source diagnostic or cycle trace; a future driver maps statuses to
stable codes and import spans. For a project entry point, the loader
must also reject an empty project and enforce exactly one entry module.
The fixed representation uses 30 nonnegative bits; checked arithmetic
in this source never needs a negative bit mask or shifts.

## Native development check

Concatenate `src/compiler/module_graph.laju` before
`tests/module-graph/native-planning.laju` and compile the combined source with the reviewed experimental
Linux stdin-to-ELF development profile, SHA-256
`6410b4440c070f4c02d962aaa3e1351505d10b3b728938a024d9e641d416021d`.
For example, from the checkout root with an approved `$STAGE0` and a
fresh scratch directory `$work`:

```sh
cat src/compiler/module_graph.laju tests/module-graph/native-planning.laju | "$STAGE0" > "$work/module-graph"
chmod u+x "$work/module-graph"
printf '\002\000\000\000\103\000' | "$work/module-graph" | od -An -t u1
```

The fixture is a test adapter, not a compiler CLI. The six-byte request is
opcode, signed big-endian four-byte state, signed one-byte operand;
opcode 0 declares, 1 adds an edge, and 2 orders (operand 0).
Success writes four big-endian bytes and exits 0; domain errors exit 1–5
without output, malformed frames exit 6, and I/O errors exit 7.
The example reflects modules 0 and 1 with 0 importing 1: expected bytes
`0 0 0 13` are the base-six value for order `1, 0`.
Add edge 1->0 by changing the state bytes to `0 0 4 67`;
the same order request must exit 4 with empty stdout.

The independent Linux replay passed 11,423 graph construction and ordering
cases against a permutation oracle, six malformed frames, and two
native I/O failure checks. It does not prove parser, loader, native Windows,
qualified bootstrap, or multi-file compiler behavior. The next integration
gate starts from an actual source entry plus named helper, rejects missing,
duplicate and cyclic imports with spans, runs the built executable, and
demonstrates that changing only the helper changes behavior. This follows
the [compiler architecture](architecture.md) and extends the existing
[source-only slice](execution-slice.md) rather than replacing the driver.
