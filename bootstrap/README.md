# Standalone bootstrap experiment

This non-release prototype is a source-owned, direct Linux x86-64 emitter.
It does not build itself, is not the Seed A artifact, is not pinned, and has
no executable host driver. It does not satisfy seed qualification or the
existing byte-exact exit42 gate.

`compile_standalone` accepts one source buffer and two non-aliasing, caller-owned
mutable buffers. On success it returns the byte length of an ELF64 executable.
On rejection or insufficient space it returns -1 without changing the output
buffer. The scratch buffer may change. No I/O, hidden allocation, system
assembler, linker, libc, or external compiler is part of the implementation.

The experimental grammar is deliberately narrower than frozen Laju v1:
up to 64 named helpers total. Ordinary helpers return `i32`, with zero, one, or two
explicitly typed `i32` parameters. The zero-argument `fn main() i32` is
last. Each body starts with zero or more initialized `let name: i32 = expression;`
or `var name: i32 = expression;` declarations, then zero or more assignments
or `while` statements, then one terminal `return expression;`.
Expressions can contain
decimal literals, local and parameter reads, calls to previously declared helpers,
parentheses, and left-associative addition, subtraction, multiplication and
checked signed division. Division truncates toward zero and shares
multiplication's precedence; remainder is not supported.

An `if` expression selects between two `i32` values. For example,
`if divisor == 0 { 0 } else { amount / divisor }` avoids evaluating the
division when its divisor is zero. The ordinary condition is one comparison of
two `i32` expressions: `==`, `!=`, `<`, `<=`, `>`, or `>=`. Ordering is
signed. Both operands are evaluated left to right; both arms are checked,
but only the chosen arm executes. Each brace pair encloses one expression
without a trailing semicolon, not a statement block. Both arms and the
`else` are required. Conditionals may nest and may appear in arithmetic,
local initializers, or call arguments. Standalone comparison values, bare
integer conditions, boolean bindings, chained comparisons, and `if`
statements are not implemented. Logical operators and grouping are
available only in the typed byte predicates documented below.

Ordinary helper calls require exactly the declared number of `i32` arguments, evaluated
left to right. Parameters cannot be assigned or called as functions;
duplicate or reserved names, other parameter types, forward or recursive
calls, and trailing items are rejected. Parameters arrive in Linux x86-64
System V integer argument registers and are spilled to frame slots.

Each body has a single lexical scope with up to 16 local slots. A name is
visible only after its initializer, and may not duplicate a local or hide
a parameter in that body. Only `i32` declarations are accepted. A
`name = expression;` statement can update only an initialized `var` in that
body, never a `let`, parameter, or helper. Reads before declaration, late
declarations, compound assignments, and assigning through references are
rejected. Functions with locals reserve one 80-byte frame; a local uses a
four-byte slot. Initializers run in source order, and a local read is not
folded even if its initializer is a constant.

A `while left < right { ... }` statement uses the same signed `i32`
comparison grammar as `if` and tests the condition before each iteration.
A loop body can contain assignments and nested loops, or be empty. It
does not introduce a new declaration scope and cannot contain a
`return`, `break`, or `continue`. Even a never-entered body is checked.
Executed expressions keep the usual checked arithmetic traps. This
prototype does not limit the number of runtime iterations.

The standalone Linux prototype recognizes three direct experimental
`std::` calls:

| Call | Result |
| --- | --- |
| `std::read_stdin_byte()` | The next byte as an `i32` in 0–255; -1 at EOF; -2 on a returned I/O error. |
| `std::write_stdout_byte(value)` | 0 after writing exactly one byte; -2 on a returned I/O error. An `i32` outside 0–255 traps with status 101 before writing. |
| `std::write_stderr_byte(value)` | The same write contract, on stderr instead. |

The generated program reads only its inherited stdin and writes only its
inherited stdout or stderr. These calls do not open files, access the environment,
choose a descriptor, or expose syscall numbers, addresses, or lengths.
Each call uses one byte of private stack storage and retries an interrupted
system call (`EINTR`); a would-block result is an error, not a retry.
A broken stdout or stderr pipe keeps normal Linux `SIGPIPE` behavior. This is a
byte-level, unbuffered experiment, not the frozen public std API; it does
not support importing modules or any other `std::` call. The compiler's own
buffer API still performs no I/O.

Three additional calls opt in to buffered I/O:

| Call | Result |
| --- | --- |
| `std::read_stdin_byte_buffered()` | Same results as the direct read, using a 4 KiB read-ahead buffer. Do not mix the two read APIs: the direct call bypasses prefetched bytes. |
| `std::write_stdout_byte_buffered(value)` | Queues one byte and returns 0. A full 8 KiB buffer is flushed first. If that fails, returns -2 without queuing the new byte. Invalid values trap with status 101 before touching the buffer. |
| `std::flush_stdout()` | Attempts to drain buffered stdout, returning 0 when empty or -2 on a returned write error. An already-empty flush does not write. |

A short write advances only the sent prefix. If a flush then fails, the
unsent suffix stays queued for the next flush; retrying does not repeat
bytes already delivered. The buffer is not flushed automatically on
return or trap. Flush before successful exit and before emitting a
fail-fast diagnostic on stderr, and handle any flush failure as an I/O
error. Direct stdout writes bypass the queue; flush before mixing them
if order matters. Stderr stays direct. Calls can block; would-block
returns -2, EINTR is retried, and broken pipes still have normal Linux
SIGPIPE behavior. No signal dispositions or inherited descriptor flags
are changed; initially closed descriptors are not replaced.

An emitted ELF has a separate zero-filled 16 KiB readable/writable,
non-executable mapping for buffer state and storage only when compiled
code calls the opt-in API. Other programs keep their exact existing ELF
layout and bytes. This is a Linux x86-64 standalone experiment, not a
portable standard interface or a compiler I/O change.

For fixed messages, `std::write_stdout("text")` and
`std::write_stderr("text")` each accept exactly one quoted byte-string
literal. They do not accept a pointer, a slice variable, a computed
expression, extra arguments, or an arbitrary descriptor. A literal
can decode to at most 8 KiB; `\n`, `\r`, `\t`, `\"` and `\\` are supported.
Other escapes and raw NUL, CR or LF in the quotes are rejected. Other
source bytes, including UTF-8 text, are written unchanged. Empty
literals return 0 without a syscall. No terminator is written.

The Linux prototype stores each payload inline in read-only executable
memory that control flow jumps over. The emitted code uses its internal
RIP-relative address and exact decoded byte count. A direct literal write
loops over positive short writes, retries EINTR, and returns 0 only after
the whole message is sent. It returns -2 on a returned I/O error or no
progress. A failure can already have sent a prefix, so do not retry a
failed literal from the beginning. Default Linux SIGPIPE still applies.
These are direct writes: call `std::flush_stdout()` first if earlier
buffered output must be visible before a literal or a diagnostic.
No general string/slice I/O or portable API is implied.

ASCII whitespace and line comments are recognized. Input and scratch are
each bounded at 64 KiB. Parentheses, argument-bearing calls, conditionals,
and loops share the depth limit of 32. The first 768 scratch bytes are the helper symbol table;
the staged ELF grows above it. While emitting a body with locals, the last
128 scratch bytes hold its name spans; that tail is reclaimed after each
helper.

A main return expression made only of decimal literals, parentheses and the
supported arithmetic rejects a known, non-overflowing result outside 0–255
at compile time. An `if` with two known comparison operands uses the
selected arm for this check; unknown or trapping comparisons keep the
runtime behavior. With no helper functions, declarations, or other statements, a valid bare
literal emits the compact, historical 132-byte ELF for any status 0–255. That layout retains the historical
`e_shentsize=64` despite there being no section table and `p_paddr=0x4000` despite
`p_vaddr=0x400000`. Linux uses the virtual address for this userspace load.
General expressions use normal code generation and a runtime status check.
Helper-call results are not folded. Signed overflow, division by zero, or a
runtime exit value outside 0–255 traps with status 101. This includes
`INT_MIN / -1`; neither division error is allowed to become an uncontrolled
hardware fault. An expression such as `20 + 22` exits 42 but is not claimed to
match the 132-byte literal layout.

## Development verification

- `tests/exit42.laju`: the 132 emitted bytes matched the documented fixture, with
  SHA-256 `de7c40a2373b1f7e6c4a42113cea1a4c3d2f19aabd9ce559cb535c70e0453179`.
- `tests/canary/return41.laju`: emitted native ELF exited 41.
- `arithmetic-calls.laju` and `main-expression.laju`: exited 37, including a
  helper call with a pending left operand on the evaluation stack.
- `overflow.laju`: exited 101 for signed multiplication overflow.
- `forward-call.laju` and `out-of-range-exit.laju`: rejected without writing output.
- `constant-exit-too-high.laju` and `constant-exit-negative.laju`: rejected
  without writing output even though the return is not a bare literal.
- `constant-exit-overflow-trap.laju`: compiles and traps with exit 101; the
  final multiplication must not erase overflow in an earlier operation.
- `division-signed-call.laju`: exits 42 after dividing a negative dividend by a
  helper result; the quotient truncates toward zero.
- `division-by-zero.laju` and `division-overflow.laju`: compile and trap with
  exit 101, including when a later multiplication would erase the result.
- `division-exit-out-of-range.laju`: rejects a known quotient of 256 before
  writing output.
- `parameter-nested-calls.laju`: exits 42 with nested argument calls, signed
  division and parameter reads after calls and division.
- `parameter-arity-mismatch.laju`, `parameter-type-mismatch.laju`, and
  `parameter-value-not-callable.laju`: reject before writing output.
- `let-locals-and-calls.laju`: exits 42 using locals in main and helpers.
- `let-before-declaration.laju` and `let-shadow-parameter.laju`: reject without
  writing output.
- `let-init-trap.laju`: exits 101 even though the return does not use the
  overflowing initializer.
- `if-checked-division.laju`: exits 42; calls the same helper with a valid
  divisor and with zero. The latter path returns zero without dividing.
- `if-signed-nested.laju`: exits 42 across negative, equal, and greater inputs.
- `if-i32-condition.laju` and `if-invalid-unselected-arm.laju`: reject an
  integer used as a condition and an ill-typed arm that would not execute.
- `while-signed-counter.laju`: a helper counts from a negative starting value.
- `while-nested-skips-trap.laju`: nested loops count to 42, then an untaken
  loop leaves a divide-by-zero expression unevaluated.
- `assign-immutable-local.laju` and `while-no-such-local.laju`: reject writes
  to a `let` or to an unknown name, even in a never-entered loop.
- `stdio-byte-copy.laju`: preserves every byte of stdin on stdout and
  distinguishes EOF from I/O failure.
- `stdio-byte-out-of-range.laju`: traps before writing an invalid byte.
- `stdio-unsupported-call.laju`: rejects an unknown `std::` call.
- `stdio-separate-stderr.laju`: writes the input byte to stdout and `!`
  to stderr as separate streams.
- `stdio-stderr-invalid-byte.laju`: traps without writing an invalid byte.
- `stdio-buffered-copy.laju`: copies exact byte streams across read and
  write boundaries and flushes the final output.
- `stdio-buffered-flush-before-error.laju`: flushes stdout before emitting
  a diagnostic on stderr.
- `stdio-buffered-invalid-byte.laju`: traps before queuing an invalid byte.
- `stdio-literal-escapes.laju`: decodes the supported escapes into
  separate native stdout and stderr byte streams.
- `stdio-literal-after-flush.laju`: sends buffered output before direct
  stdout and stderr literals.
- `stdio-literal-malformed.laju`: rejects an unsupported escape.

The preceding main-expression milestone used an external test-only
source-translation harness that checked 364 deterministic
native ELF executions, including all 256 literal statuses, and 12 rejections
that preserved the output sentinel. Reproduction on Linux x86-64:
`node laju-standalone-main-qa.mjs /path/to/pinned/laju-checkout`. The harness is
not part of the repository, verifies the input hashes, and does not invoke a
Laju compiler. That reproduction is for the previous source revision; its
pinned SHA-256 for `bootstrap/stage0.laju` was:
`b9063e5dffc7987c806956dd956dda68576bb6f450c13fe50a630ea4f133e484`.
For the constant exit-range follow-up, the same test-only translation method
with exact i64 folding arithmetic ran 428 deterministic native ELFs. Each
accepted program's bytes matched the preceding revision's output. All 67
rejections preserved the output sentinel. The 132-byte fixture hash was
unchanged. SHA-256 of the follow-up `bootstrap/stage0.laju`:
`b8794edfcdddf400acd18b34e41ea761202d71cd5ffdedae0a766d21f5d0697a`.

These checks are not seed qualification or acceptance-gate results.

### Checked division native replay

On one Linux x86-64 worker, a clean rebuild of the scratch direct-native seed
matched its prior binary SHA-256
`aa74f2b05844ded5fe1ef7d2bc58790b4ecd4e507e34df444ce83e2cd4d87733`.
The rebuilt seed separately reproduced the pinned parent replay, then compiled
the division source and the scratch stdio adapter twice to the same ELF.
Division source SHA-256:
`3ecbead9641ba2f6e5605498d3048463775d5852064c54fd579a310c6d93160b`.
Native Stage0 ELF SHA-256:
`ddf96e0a88c7a23377874f2c7724c01f2a67a23b1596c1613fc9cf04ff1825f0`.

That Stage0 compiled and ran 263 unchanged regression cases and 269 more
division and comment cases, with exact deterministic bytes. It rejected
19 inputs without stdout. A separately compiled Laju caller verified that
rejecting out-of-range division and malformed syntax left its output
buffer unchanged. The canonical exit42 bytes and return41 canary were
unchanged. This is native prototype verification, not a qualified seed,
self-hosted compiler, or release CLI.

### Typed helper native replay

The same hash-checked scratch seed was rebuilt on one Linux x86-64 worker
and compiled the typed-helper revision twice to identical native Stage0.
Source SHA-256:
`0f3718af0c60f7a3a1f272a9b301c3798947d93d6fb3022883cf3482b87a4508`.
Native Stage0 ELF SHA-256:
`0402827f30d1ebb5fa91825f0bfb150c40a5ddbaf227c252226262597ff9a4e8`.

The resulting Stage0 compiled and ran 266 unchanged regression cases and
158 new helper-argument cases, with deterministic bytes, including a helper
whose code offset was above 62,000. Twenty-five rejections produced no
stdout. An independently compiled Laju caller verified an untouched output
buffer on arity and type errors, and an unchanged output suffix on
success. Disassembly of the nested fixture confirmed 16-byte stack alignment
at all five calls and a balanced frame at each of the three helper returns.
The canonical exit42 and return41 binaries were unchanged. This is an
unqualified native prototype replay, not a calculator CLI or release.

### Lexical local native replay

On one Linux x86-64 worker, the rebuilt scratch seed compiled the exact
local-declaration source twice to identical native Stage0. Source SHA-256:
`a044aabf65fd25f8c28d562444ba9c4c2ab7025bc0cfec066278863526c2d034`.
Stage0 ELF SHA-256:
`2d968958d894f73d2b233a7d725713f48c2d5fda9e3ebb14b0528e4109a0be01`.

The resulting Stage0 compiled and ran 425 legacy cases byte-identical to the
preceding compiler and 161 local-declaration cases. Forty-four rejections
produced no output. The native buffer API retained sentinels on invalid
scope or insufficient scratch and preserved bytes beyond a successful
write. A disassembly walk checked 16-byte alignment at four calls and
balanced returns from three helpers in a local/call fixture. Near-capacity
cases verified that a new declaration scope cannot overwrite earlier code
when reserving its scratch tail. The exit42 and return41 bytes were unchanged.
These are native prototype tests, not a self-hosted build or a calculator CLI.

### Signed conditional native replay

On one Linux x86-64 worker, the hash-checked scratch seed reproduced the
preceding locals compiler, then compiled this source and a scratch stdio
adapter into identical native Stage0 images in two clean directories.
Source SHA-256:
`34380da49703fb45fc68575a09041863993e34451c7033a6e1f2bbee973b937e`.
Native Stage0 ELF SHA-256:
`b7e108da9b72b64b707c076206f39ce3230635605da3c6b97f8879840bfcf7e1`.

All 586 previously accepted regression programs produced the same ELF
bytes as the locals compiler and ran with the expected status; all 44
negative cases still rejected. The conditional test matrix ran 477
successful compilations and checked 264 rejections, including signed
boundaries, both paths, nested branches, skipped traps, and jumps across
large arms. Fifty-eight native buffer-API probes checked untouched output
on failures including partial branch emission, and output bounds on
success. Disassembly of the nested fixture showed signed conditional and
unconditional jumps over the appropriate arms. This is not an interactive
calculator, a Windows run, or a bootstrap qualification.

### Mutable locals and while native replay

On one Linux x86-64 worker, the rebuilt, hash-checked scratch seed
reproduced the pinned conditional compiler and built the mutable-locals
compiler twice to the same bytes. Source SHA-256:
`475bc1849347a3271bae7ad4308e350b3b762539e0af49aef4ef534fcc56410a`.
Native Stage0 ELF SHA-256:
`8a4ed9e3c03889d1cb2d7e6c65b83e0dd3ecc9964df7b2f68ab898b2b1c2b1f1`.

The two prior native regression suites emitted byte-identical executables
for 1,063 successful cases and preserved 308 rejections. Another 304
successful cases and 49 rejections exercised mutation, sign boundaries,
checked traps, nested loops, and overlong code. Disassembly of one loop
showed a signed jump out and a backward jump to the start of the test.
A further 213 native buffer probes checked failure without changing an
existing output buffer (including when branch emission ran out of
scratch) and checked exact-fit output.

Mutation and loops are prerequisites for parsing input, not a calculator
CLI. The standalone compiler still needs an audited interface for
reading arguments or input and writing output, plus integer parsing and
formatting, before a real comparison with a Rust calculator.

### Bounded byte I/O native replay

On one Linux x86-64 worker, a clean, hash-checked scratch seed rebuilt the
pinned loop compiler and built this compiler twice to identical bytes.
Source SHA-256:
`8c38d77abb8a599226eb00b613e7f28196d2a7477ae30129064de6d49b6a02a0`.
Native Stage0 ELF SHA-256:
`b6b7332677eb9d7710952a1718807bb072bf3f704f1e588d61068dccdc9b3c2a`.

All 1,367 prior success cases remained byte-identical and ran, and all 357
prior rejection cases still rejected. The new suite made 305 native runs,
including every byte value, exact binary streams, empty input, invalid
bytes, closed descriptors, a full/nonblocking pipe, and returned write
errors. It rejected 27 invalid programs and passed 120 native buffer
probes. Disassembly checked fixed descriptors and lengths, stack
restoration, call alignment and the retry branches. Live injection of
`EINTR` was not verified because tracing was unavailable on this worker.

This permits a future streamed parser and formatter. A complete calculator
still needs those parts, an agreed input protocol, and the same behavior
as the comparison implementation. No Windows, speed, or portable std API
claim follows from this experiment.

### Separate stderr native replay

The same rebuilt scratch seed reproduced the pinned stdin/stdout compiler
and produced the same stderr-enabled Stage0 twice on one Linux x86-64
worker. Source SHA-256:
`2d785c06a11b870938af0c2e8573d1ea2b2cc224096946cf1d87597b0ce58b30`.
Native Stage0 ELF SHA-256:
`57a7b6548df298860a616c64669b10100b12cf0e9d17063b11c4a91327b48bca`.

All 1,398 earlier accepted programs, including the stdin/stdout cases,
remained byte-identical, and 384 earlier rejection cases still rejected.
There were 277 new native runs, 10 rejected cases, and 120 native
buffer-API probes. Separate streams, all byte values, closed and
nonblocking stderr, output bounds, and the fixed fd 2 instruction path
were checked. This enables calculator diagnostics but is not a calculator
parity or release result.

### Opt-in buffered native replay

The checksum-verified scratch seed rebuilt the exact previous compiler
and built the buffered compiler twice into identical ELF bytes on one
Linux x86-64 worker. Source SHA-256:
`508560d6102434d1931a8a2525c2c6a3a6f8054d1947662cd1a6b6cf5c02e776`.
Native Stage0 ELF SHA-256:
`ff844ad36bbd2115669eb893a96bf4f9f05e98ff0494a83e2a6b0b04d5804c20`.

All 1,412 prior accepted programs stayed byte-identical and ran, and
394 prior negative cases still rejected. The new suite made 70 native
runs, tried 10 invalid calls and passed 119 native buffer probes.
It verified read-ahead, exact repeated binary streams up to 1 MB,
flush-before-diagnostic order when stdout/stderr are merged, and the
actual RX and RW/non-executable process mappings. Ten nonblocking
pipe runs forced real partial writes, then errors and successful retries
without duplicating any prefix; both explicit and full-buffer flush paths
were checked. Linux default SIGPIPE is unchanged. This verification did
not measure calculator speed, qualify the seed, or test Windows.

### Literal writes native replay

On one Linux x86-64 worker, the rebuilt scratch seed produced the pinned
buffered compiler and two byte-identical literal-write compiler images.
Source SHA-256:
`39a22b833b6d2382f6212d43d80105accfc60df8fab20bb8c1a4b1e3c5db0303`.
Native Stage0 ELF SHA-256:
`cfbbf3d7f6d8bc86bff2c669877f1917722b7c731b97e76642e696360aa2e598`.

The six prior regression suites still ran 1,440 accepted cases with
byte-identical output and preserved 404 rejections. The new matrix ran
55 native process tests, rejected 26 invalid programs, and verified
120 buffer sentinels/bounds. It checked decoded maximum length, mixed
stdout ordering, and the actual jump-over and RIP-relative payload address.
Five nonblocking runs forced a true short write and a second syscall
attempt for the suffix before a would-block error. The source contract
does not promise a resumable literal after a returned error. No Windows
execution, calculator changes, or performance claim follows.

The next executable milestone must implement host argv/read/write/exit and
pin a source-shaped bootstrap input plus an independently auditable Seed A
that actually compiles it. This narrower prototype does not supply that input.

### Direct comparison operands

The standalone compiler can emit a single signed `cmp` for a right
operand that lowers to exactly one immediate or frame-slot load.
Immediate values 0–127 use the sign-extended 8-bit form; larger
immediates keep all 32 bits. Comparison flags and branch conditions are
unchanged. Computed or effectful right operands still use the ordinary
stack-preserving path, and checked arithmetic is unchanged.

`fixtures/compare-simple-rhs.laju` checks true and false outcomes for
all six signed comparisons with immediate and frame operands, then
checks left-to-right literal output. Expect stdout `AB`, empty stderr
and exit 42 on native Linux. The emitted bytes of programs using the
optimized form can change; the 132-byte literal-only golden stays
unchanged. This is not a qualified bootstrap or Windows claim.

### Public functions and byte predicates (Linux experimental profile)

Single-file declarations may spell either `fn` or `pub fn`, including
`main`. This adds no module exports, import resolution or new link mode.
Beyond ordinary `i32` functions, a predicate may have one named `u8`
parameter and a single `return` producing `bool`. Comparisons have two
operands, the parameter or decimal literals from 0 through 255. Predicates
can call previously declared predicates on the same parameter or a byte
literal. A predicate result is never an integer operand. The compiler
rejects recursive, forward or wrong-signature calls.

Parentheses group Boolean expressions (up to 32 nested groups); `&&` binds
more tightly than `||`. Both operators evaluate left to right and skip the
right side when the result is known. The compiler checks both sides even
when one is unreachable. A call from an ordinary `if` or `while` still
requires one decimal byte literal and must make up the whole condition.
General byte variables, implicit numeric or Boolean casts, Boolean
literals, multi-argument byte predicates and arbitrary Boolean expressions
in ordinary functions are beyond this slice. This is not a Windows claim.

The exact `is_digit`, `is_hex_digit`, `is_alpha` and `is_alnum` definitions
from `src/compiler/lexer.laju` compile together unchanged in a single file.
`bootstrap/fixtures/lexer-byte-predicates.laju` puts those definitions
before a main that must exit 42. The `byte-predicate-*.laju` rejection
fixtures must not produce executable output. To repeat a complete-domain
native check with an independently built stdin/stdout compiler in
`$STAGE0` (absolute path), run from the checkout root:

```sh
set -eu
d=$(mktemp -d)
trap 'rm -f "$d/main" "$d/input" "$d/routines"; rmdir "$d"' EXIT
sed -n '/^pub fn is_digit(/,/^fn bytes_eq(/p' src/compiler/lexer.laju |
  sed '$d' > "$d/routines"
test -s "$d/routines"
v=0
while [ "$v" -lt 256 ]; do
  cat "$d/routines" > "$d/input"
  printf 'fn main() i32 { return
    (if is_digit(%s) { 1 } else { 0 }) +
    (if is_hex_digit(%s) { 2 } else { 0 }) +
    (if is_alpha(%s) { 4 } else { 0 }) +
    (if is_alnum(%s) { 8 } else { 0 }); }\n' "$v" "$v" "$v" "$v" >> "$d/input"
  "$STAGE0" < "$d/input" > "$d/main"
  chmod u+x "$d/main"
  actual=0; "$d/main" || actual=$?
  dec=0; alpha=0; hex=0
  if [ "$v" -ge 48 ] && [ "$v" -le 57 ]; then dec=1; fi
  if { [ "$v" -ge 65 ] && [ "$v" -le 90 ]; } ||
     { [ "$v" -ge 97 ] && [ "$v" -le 122 ]; } ||
     [ "$v" -eq 95 ]; then alpha=1; fi
  if [ "$dec" -eq 1 ] ||
     { [ "$v" -ge 65 ] && [ "$v" -le 70 ]; } ||
     { [ "$v" -ge 97 ] && [ "$v" -le 102 ]; }; then hex=1; fi
  alnum=0; if [ "$dec" -eq 1 ] || [ "$alpha" -eq 1 ]; then alnum=1; fi
  test "$actual" -eq "$((dec + 2 * hex + 4 * alpha + 8 * alnum))"
  v=$((v + 1))
done
```

This is native execution of four lexer functions. The checked-slice extension below adds the next lexer helper. The full
lexer still needs compiler features absent from this experiment. The test
seed remains experimental.

### Internal checked-slice predicates (Linux experimental profile)

A second exact predicate signature is `(&[u8], usize, u8, u8) -> bool`. It
accepts the same `&&`, `||` and grouping rules. Comparison operands can be
byte literals, either byte parameter, or a byte from the slice. The index
is the `usize` parameter or a decimal `usize` literal; it may be followed
by one checked addition with a decimal `usize` literal. Byte parameters and
indexes are not interchangeable. The declaration's names are resolved;
its identifier and parameter names need not match any particular fixture.

A call from an ordinary condition uses a string-literal slice and three
typed decimal literals. The first numeric argument can span the complete
64-bit unsigned range; the two byte arguments are limited to 0 through
255. The existing string decoder accepts at most 8,192 decoded bytes and
supports the same escapes as the literal I/O path. The bytes are embedded
in the ELF's read-only load segment. The caller cannot supply a raw
pointer, cast an integer to a slice, or use arbitrary address arithmetic.

The internal Linux System V ABI passes the slice's address and byte length
in RDI/RSI, the 64-bit index in RDX, and the two zero-extended byte arguments
in ECX/R8D. A predicate returns a canonical Boolean in EAX. Index addition
is checked for carry, then an unsigned bounds check precedes every load.
An executed invalid load exits 101; a skipped operand does not access
memory. This is a private generated-code contract, not a public C ABI or
Win64 FFI promise.

`lexer-bytes-eq.laju` uses the exact helper from `src/compiler/lexer.laju`
and must exit 42, including a short-circuited second load. The
`slice-predicate-out-of-bounds.laju` and `slice-predicate-index-overflow.laju`
programs compile but must exit 101. The invalid-index and raw-address
fixtures must not produce executables. For example, to compile the exact
helper directly, run this from the checkout root with the absolute path
of an independently built stdin/stdout compiler in `$STAGE0`:

```sh
set -eu
d=$(mktemp -d)
trap 'rm -f "$d/input" "$d/main"; rmdir "$d"' EXIT
sed -n '/^fn bytes_eq(/,/^}/p' src/compiler/lexer.laju > "$d/input"
test -s "$d/input"
printf 'fn main() i32 { return if bytes_eq("prefixfn", 6, 102, 110) { 42 } else { 1 }; }\n' >> "$d/input"
"$STAGE0" < "$d/input" > "$d/main"
chmod u+x "$d/main"
actual=0; "$d/main" || actual=$?
test "$actual" -eq 42
```

The slice-range extension below adds the next helper, `is_keyword`. The
standalone profile does not yet compile the complete lexer or add Windows
support.

### Borrowed slice ranges and conditional returns (Linux experiment)

The third predicate signature, `(&[u8], usize, usize) -> bool`, adds a
second unsigned parameter. It is distinct from the byte-pair signature.
A call from an ordinary condition takes a string-literal slice and two
decimal `usize` literals. The second number is application metadata
(for example, the requested keyword length), not the memory extent.
The caller supplies the actual slice length independently in RSI;
the offsets arrive in RDX and RCX via the internal System V contract.

A slice-range predicate may have consecutive `if condition { return expr; }`
statements, then a mandatory terminal return. Boolean literals and the
existing short-circuit operators are supported. An unsigned comparison
starts with an index parameter; the other operand is a `usize` parameter
or literal. Checked addition by one such literal is allowed. Statement
nesting, `else`, local declarations and loops are outside this slice.

A slice-range predicate can call a previously declared byte-pair
predicate with its original slice, a checked unsigned offset expression,
and two byte literals. The internal call reuses exactly the original
pointer and extent; it cannot manufacture a slice or enlarge it. Each
called predicate still checks every byte load. Offset overflow and
executed out-of-bounds reads trap with exit 101, but neither skipped logic
operands nor skipped statement blocks evaluate those expressions.

The `lexer-is-keyword.laju` fixture has the exact `bytes_eq` and
`is_keyword` definitions and must exit 42. `slice-range-forward-overflow.laju`
must compile and exit 101. The invalid-borrow (including an unreachable
bad branch) and missing-return fixtures must not produce output. A
short live replay of the actual source against an expected token list:

```sh
set -eu
d=$(mktemp -d)
trap 'rm -f "$d/input" "$d/main" "$d/routines"; rmdir "$d"' EXIT
sed -n '/^fn bytes_eq(/,/^fn is_two_byte_symbol(/p' src/compiler/lexer.laju |
  sed '$d' > "$d/routines"
test -s "$d/routines"
for token in fn if as in let var pub for use mut else true enum while match false break const return struct unsafe continue   Fn user usage not_a_keyword; do
  case "$token" in Fn|user|usage|not_a_keyword) want=41 ;; *) want=42 ;; esac
  cat "$d/routines" > "$d/input"
  printf 'fn main() i32 { return if is_keyword("xx%sxx", 2, %s) { 42 } else { 41 }; }\n' "$token" "${#token}" >> "$d/input"
  "$STAGE0" < "$d/input" > "$d/main"
  chmod u+x "$d/main"
  actual=0; "$d/main" || actual=$?
  test "$actual" -eq "$want"
done
```

This exercises real lexer helpers, not the full token stream or a
self-hosting compiler. The standalone core source already exceeds the
unchanged 65,536-byte single-input cap. A separate bootstrap milestone
should split front end, backend emission and host glue into bounded
modules with independently checked imports and deterministic linking;
concatenating them again would not remove the limit. Nothing in this
slice changes the experimental seed or defines an FFI ABI.
