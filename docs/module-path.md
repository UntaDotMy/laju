# Portable module path rules

This is an experimental compiler-driver component, not a language
grammar change, a package resolver, or a working compiler command.
It maps a **canonical module key** already separated from any imported
member by the future parser. For example, the key `sales::csv` maps to
the relative logical path `sales/csv.laju`.

- Keys are 1–128 ASCII bytes. Each segment matches
  `[a-z_][a-z0-9_]*`; adjacent segments are separated by exactly `::`.
  No case folding, empty components, dots, separators, drive/stream
  syntax, control bytes, or Unicode are accepted. This narrow rule
  does not limit normal source identifiers or the host project-root name.
- Reject a segment that equals a Windows device basename (`con`, `prn`,
  `aux`, `nul`, `com1`–`com9`, `lpt1`–`lpt9`).
  An extension doesn't make those names ordinary files. See
  [Windows naming conventions](https://learn.microsoft.com/en-us/windows/win32/fileio/naming-a-file#naming-conventions).
- Check the original span length is 1–128 before narrowing to i32 or
  passing it to `module_path_key_size`. Start state 0 and run
  `module_path_step` for every byte, then `module_path_finish`. Negative
  values are errors: -1 malformed, -2 reserved device, -3 too long.
  Length limits apply before lexical status. No path may be emitted
  unless the complete key passes.
- The loader must count each nonnegative `module_path_emit` result using
  the prior state, add five bytes for `.laju`, and reject a short output
  buffer without changing it. Then replay the same immutable key,
  ignoring the first colon and replacing the second with a logical slash,
  and append the suffix. The rules do not access the filesystem or allocate.
- This is a lexical rule, **not** proof of confinement on a real filesystem.
  The future loader must resolve components under an already opened project
  root using native path rules. It must reject symlinks/reparse points in
  the first scope, check exact on-disk spelling on both platforms, detect
  duplicate identities and cycles, and preserve the import span for errors.
  Do not open a raw key, resolve from the process working directory, or
  treat a string-prefix check as proof of containment.

## Native development evidence

Concatenate `src/compiler/module_path_rules.laju` before one of the
following fixtures, then compile the combined source with the experimental
Linux stdin-to-ELF profile (SHA-256
`6410b4440c070f4c02d962aaa3e1351505d10b3b728938a024d9e641d416021d`):

- [Native validation](../tests/module-path/native-validation.laju)
  accepts one raw key through EOF, stopping at the 129th byte if too long,
  and never emits a path. Exit 0 is
  success; 1 malformed, 2 device, 3 too long, or 5 I/O failure.
- [Native scalar trace](../tests/module-path/native-scalar.laju) accepts
  exactly two bytes (prior state 0–15, input byte). It rejects a short,
  invalid-state, or trailing frame with exit 6 before printing. Success
  emits three binary trace bytes: next state plus two, skip flag, and
  proposed byte (zero when skipped). This is a per-byte diagnostic, not a
  validated path. An error state must not be used to produce a path.

An independent Linux run passed 5,335 raw key cases, all 4,096 scalar
state/byte combinations, six malformed frames, and three native I/O
failures. A test oracle reconstructs the logical path only for a key that the
whole-stream validator accepted. There is no replay of unchecked bytes
and neither fixture opens a path. They do not implement capacity-checked
printing, real filesystem confinement, import resolution, public CLI,
signed bootstrap, or native Windows execution.

For example, with an approved profile at `$STAGE0`, run this in a fresh
scratch location `$work` from the project root:

```sh
cat src/compiler/module_path_rules.laju tests/module-path/native-validation.laju | "$STAGE0" > "$work/module-key"
chmod u+x "$work/module-key"
printf 'sales::csv' | "$work/module-key"
```

The example exits 0 with no output. `printf 'sales::nul' | "$work/module-key"`
exits 2 with no output. The scalar probe is compiled in the same order,
substituting its own fixture; the bytes `1, 58` return `2, 0, 47`.

Once the actual compiler driver can read two files, the integration gate
must compile an entry unit plus a helper module to a native executable,
run it for expected output, and prove that changing only the helper
changes that output. Also cover missing imports, cycles, duplicate
canonical identities, mixed case, short output capacity, and linking
errors; rejection must not overwrite a sentinel executable.
