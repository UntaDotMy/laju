# Three-object experimental source fixture

Compile each source independently with its logical owner:
`src/main.laju` as root `main`, `src/a/b.laju` as `a::b`, and
`src/z.laju` as `z`. The private test linker accepts only the
three objects in that role order and emits a Linux x86-64 child.
Changing only the leaf to return a different value does not
require rebuilding the other two objects.

This is not a fixture for the public compiler. See the
[experiment notes](../../docs/linux-three-object-link-experiment.md).
