# Two-file Linux experiment inputs

Use `root.laju` as the root and `dep` as the explicit module key.
`library-42.laju` and `library-137.laju` have the same exported symbol.
Substituting the second library should change the compiled program's
Linux exit status from 42 to 137 without changing the root file.

These fixtures cover the [source-only experimental profile](../../docs/two-file-link-experiment.md).
The public compiler does not run them. The reviewed development
file-loading adapter and seed are not part of this source publication.
