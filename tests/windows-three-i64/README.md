# Experimental Win64 three-argument signed calls

This source slice extends plain internal `(i64, i64, i64) -> i64` calls
in the development PE profile. The argument and result values remain
full-width through calls and returns. It does not support four arguments,
coercion from `i32`, `u8` or `bool`, arbitrary mixed signatures, or new
record-argument forms. The argument checks reject missing/extra arguments
and duplicate parameter names; overflow while evaluating an argument
still exits 101 before the outer call.

The Windows x64 integer argument registers are RCX, RDX and R8 for
these three arguments; integer return values use RAX. Shadow-space and
stack-alignment rules remain those from the [Microsoft x64 calling
convention](https://learn.microsoft.com/en-us/cpp/build/x64-calling-convention).
Full-width register transfer encodings follow the [Intel architecture
manuals](https://www.intel.com/content/www/us/en/developer/articles/technical/intel-sdm.html).

The timestamp, nested-live-locals and signed-home fixtures exit 42, and
the third-argument-overflow fixture exits 101. The invalid fixtures fail
without emitting a PE image. The independent local replay used the
Linux-hosted x86-64 Win64 ABI test adapter: 268 generated cases, including
independent fixed-seed nonsymmetric 64-bit arguments, and 12 matching
repeated PE builds. Nine rejection cases, five untouched-output checks,
95 preceding exact fixture outcomes and the existing console image also
passed. Two candidate compiler builds matched exactly; the preceding
development compiler was rebuilt for the control. The development profile
remains within its existing 127 reachable-function composition.

This evidence does not run the compiler under Windows or verify the
full calculator or general native bootstrap. The next required GUI
work includes grouped Boolean conditions. Do not infer production
support or benchmarking results from these fixtures.
