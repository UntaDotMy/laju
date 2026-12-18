# Derived additive compiler, built by canonical Stage 0

The original frozen seed builds the unchanged canonical Stage 0 source.
That canonical executable compiles the new authored
`additive-stream-compiler.laju`, using only its actual scalar language.
The resulting derived compiler reads source from stdin and emits ELF to
stdout. No host parser, old derived compiler, assembler, or precomputed
table supplies the compiled output. The host's separate reference is an
oracle only.

| Artifact | Bytes | SHA-256 |
|---|---:|---|
| Unchanged canonical Stage 0 source | 50622 | `302be15f48df4662bcae473435897c08f62b5af1a774e5ded990eb9f8cf09bfd` |
| Exact seed-built canonical Stage 0 | 98320 | `5f8cd918fa611bc5917f4a9dab5119ad05fcccf0227e735fdfdb0cf3e37dc803` |
| New additive compiler source | 9829 | `d4f49332a9027bd6b7e4fb5bdeb47ae70d11335fde57f87deac74ff1ee222b3b` |
| Canonical-produced additive compiler | 6008 | `7c1eaf3a13902e013ebb48e684c029b679a52cd8fca58ec546e87d610faefed1` |
| Historical runnable exit42 product | 132 | `de7c40a2373b1f7e6c4a42113cea1a4c3d2f19aabd9ce559cb535c70e0453179` |

## Grammar and limits

    program := "fn" "main" "(" ")" "i32" "{" "return" expr ";" "}" EOF
    expr    := atom { ("+" | "-") atom }
    atom    := unadorned_decimal_i32 | "(" expr ")"

Whitespace and line-comment handling, exact keyword boundaries and the
65,536-byte input limit are retained from the earlier published derived
literal compiler (source SHA-256 `1b2d731370acc9bf932a106261b534a01b4cb0efa919e06fd805e8d967286418`).
The expression is left-associative, allows four nested parentheses and
at most 1,024 operators. Those are explicit profile limits, not hidden
runtime fuel. Unary signs, multiplication/division, other expressions,
and multiple declarations are deliberately out of scope. Decimal atoms
range from zero through INT32_MAX, with checked accumulation before
every multiply/add and no suffixes or separators.

An integer overflow in an otherwise valid pure expression traps at
runtime with exit status 101, as in canonical Stage 0. Negative signs of
intermediates are retained; both positive and negative i32 overflow
directions are checked before the corresponding operation. An overflow
cannot be cancelled by later arithmetic, even when the unbounded result
would fit. But malformed syntax or a later out-of-range decimal atom
still rejects the *source* with status 65 and zero stdout. Successful
nontrapping expression results must be 0–255, matching canonical checked
exit semantics. The parser completes validation through EOF before any
output call; the bit-packed operator stack and four ordinary signed
accumulator slots only organize the source parser and are not emitted.

## Deliberate ELF shape difference

Canonical Stage 0 evaluates nonliteral arithmetic at runtime and emits
its checks inline. This derived compiler folds its pure, finite grammar
after full validation. It emits the historical 132-byte literal ELF
carrying either the validated status or the checked trap status 101.
It does not claim identical nonliteral x86 code, instruction counts or
performance. Canonical output for `50-9+1` is a 201-byte ELF; the derived
output is a 132-byte ELF; both run and exit 42. For
`2147483647+1-2147483647`, both compile successfully and exit 101.
All 256 prior literal binaries remain byte-identical, and the checked
trap image SHA-256 is
`182e1958c8c1a5fc3eb340f03e0c82a8fe9a83c6f39e091f8cafd3b37e484695`.

## Replay and next dependency

The exact canonical source is pinned to development commit
`3cf259d98b3ecdc274068739521e0242530ca0a2`. Linux x86-64 verification used
an approved development builder, Python 3 and GNU as/objcopy. This change
includes the compiler source, not the private builder, harness or binaries.

The replay verifies the exact hashes, compiles the exact canonical source
directly in three isolated empty directories with an empty environment,
then runs each canonical compiler on the actual additive compiler source.
A separate recursive grammar/evaluator computes the expected result
or ordered i32 trap and rejects unsupported cases. GNU assembler and an
independent ELF header encoder construct expected bytes only. Executed
ELFs are the actual compiler products. Also compare accepted runtime
results and common rejections with the original canonical compiler.

Observed on one Linux worker: **360 normal native statuses, 97 preserved
runtime traps, 412 zero-output rejects, 457 canonical runtime agreements,
and 262 common rejects**. Of successful canonical comparisons, 156 real
nonliteral ELFs intentionally differ in bytes. The deterministic corpus
covers exactly the depth/operator boundaries, signed boundary arithmetic,
intermediate negative values, associativity, comments, malformed tail,
and 570 generated/mutated expressions.

This expands a real derived generation but is not a Stage 1 bootstrap
claim. Its fixed-local expression stack is a pragmatic consequence of the
canonical compiler's current scalar-only profile, not a scalable route
to full self-hosting. The next meaningful step is reachable typed
top-level record declarations and real record/slice parameter and call
layout, not additional special cases in this scalar stream compiler.
The actual canonical compiler still rejects its own source, beginning
with `struct Build`; even a syntax-only record skip would leave canonical
helper parameters/returns and body types unsupported. No Windows, Web,
mobile, performance or release claims.

Reference: [System V ELF Program Loading](https://gabi.xinuos.com/v42/elf/07-pheader.html).
