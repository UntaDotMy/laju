# Experimental Win64 flat signed conditions

This test slice covers flat signed `i32` and `i64` comparisons combined by
`&&` and `||` in the development PE profile. An individual comparison
must have matching signed operand widths. Different comparisons in a
chain may use different signed widths. Grouped numeric operands are
allowed; grouped Boolean subexpressions and implicit signed coercions are
not added here. Existing `bool`, `u8`, and `usize` condition paths are
unchanged.

`&&` binds before `||`, as in [the compiler parser](../../src/compiler/parser.laju).
Each unnecessary right-hand comparison is skipped at runtime. The checked
arithmetic in a skipped comparison must not run. Signed branch behavior
follows the x86-64 condition-code table in the [Intel architecture manuals](https://www.intel.com/content/www/us/en/developer/articles/technical/intel-sdm.html).
The input cap remains that of the experimental build; no broader seed or
Windows compiler support is implied.

The fixture set includes the unchanged calculator source through its
`check` helper, a separate retention-window example, signed values and
untaken overflow and division traps. Valid fixture programs exit 42 in
the narrow ABI adapter. The invalid fixtures reject without emitting an
executable. Forcing the two skipped trap variants to evaluate their
right-hand sides instead exits 101.

Two local development compiler builds matched byte for byte. The
independent Linux-hosted x86-64 Win64 ABI replay executed 347 generated
cases, including signed boundaries, fixed-seed random comparisons, and
short-circuit trap paths. Twenty-four sample child builds repeated
byte-identically. Two source rejection cases, three untouched output
sentinels, all 88 earlier fixture outcomes, and the pinned console image
were unchanged or passed as appropriate.

These are experimental Linux-hosted ABI checks, **not** execution of the
new compiler under Windows, not a native Windows source build of the
full calculator, and not production or bootstrap qualification.
