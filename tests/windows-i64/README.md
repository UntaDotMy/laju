# Signed i64 literal helpers in the experimental Win64 PE profile

A prior zero-argument helper may return a signed decimal i64 constant.
Its return value uses the full RAX register under the existing Win64 frame
and unwind rules. A condition may compare a call to such a helper with a
single signed decimal i64 literal using the six comparison operators.
The compare uses the full width and signed order. The compiler checks both
the positive and negative magnitude bounds, including signed minimum.
An ordinary i32 operand cannot call this helper and silently narrow it.

- **exact-gui-helpers.laju** uses verbatim scale and max_scaled from the
  six-place keypad calculator. Expected exit: 42.
- **no-low-dword-narrowing.laju** compares values with identical low
  32 bits and different high bits. Expected exit: 41.
- **signed-minimum.laju** compares at the full negative boundary.
  Expected exit: 42.
- **reject-implicit-i32.laju** and **reject-oversized-magnitude.laju**
  must produce no executable.

Linux-hosted PE inspection covered 252 signed compares across all six
operators, 12 rejected cases, all 34 prior fixture outcomes, and the
unchanged pinned console calculator PE. The separate Windows runner
uses a private-ABI compiler fixture built under the unchanged guarded
Linux seed and the previously reviewed Win64 pipe bridge. The fixture is
a compiler only: the runner verifies source hashes, creates fresh PE files
on Windows, checks their digests against the independent target build,
and runs them there. This does not establish a Windows-native seed or
benchmark timing. No compiler source outside the repository is required
to understand the typing change.

The full calculator still needs checked record declarations, field
projection and mutation, typed slices and multi-argument i64 helpers,
checked arithmetic, and the UI linker/entry path. The new path does not
accept general i64 expressions or make the GUI source build-ready.
