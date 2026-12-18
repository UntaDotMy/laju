# Start here: inspect your first Laju program

You can read a real program and verify its expected output contract today. **You cannot install a supported Laju compiler or build a first project from a clean machine using a public release yet.** There is no supported install command, package command, or seed download to try.

## 1. Read the first source fixture

In an existing checkout, from the repository root:

```sh
git show HEAD:tests/exit42.laju
```

That displays the tracked source. It does **not** invoke a compiler. The program defines an entry point with a signed 32-bit return type and returns `42`. The expected result is **process exit status 42**, not text on stdout. [Read the fixture](../tests/exit42.laju) and the [ELF64 format, length, and SHA-256 contract](vertical-slice.md).

- [Fibonacci](../examples/fib.laju) illustrates a function call and recursion; [the test ledger](../tests/README.md) specifies the expected outcome.
- [Hello](../examples/hello.laju) illustrates intended text output. It is **not** a working stdlib tutorial for the baseline compiler.
- [GPU SAXPY](../examples/gpu-saxpy.laju) is a future-subset sketch, not part of the first CPU release.

## 2. Check evidence, then pick a next step

- The [verified source assembly](calculator-profile-inputs.md) is reproducible if you have the three pinned Git commits. It produces source files and checks hashes; it does not build a compiler.
- The [native console calculator proof](dual-platform-calculator-proof.md) documents a bounded Linux/Windows experiment with a pinned host, target and output. It is not a compiler download. Consult [platform evidence](platform-support.md) and the [authoritative bootstrap contract](seed-manifest.md).
- A first-project build tutorial needs verified public inputs/artifacts, a supported host/target, copyable commands tested from a clean machine, expected outputs and failure guidance, and a rollback route. See [release gates](release-gates.md).

A source checkout is enough to read the language and run the [documentation checks](documentation-checks.md). A toolchain must be independently released before this tutorial can add install/build steps.
