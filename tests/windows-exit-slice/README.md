# Windows constant-exit test inputs

`return42.laju` and `return41.laju` are source fixtures for a future
Windows compiler integration test, not inputs to the reference-image
verification job. A pinned Laju stage must compile both, independently
match the reference digests in [the PE32+ layout](../../docs/windows-vertical-slice.md),
and run both programs natively on Windows without stdout or stderr.
Writer boundary checks must also cover exit codes 0 and 255, reject -1
and 256, and leave short or rejected output buffers unchanged.
