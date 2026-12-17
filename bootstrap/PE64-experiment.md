# Experimental Stage0 Windows x64 target

The opt-in `compile_standalone_pe64(source, output)` buffer API reads, checks,
and compiles one Laju source file to a 3072-byte PE32+ executable. The
entire program must be a zero-argument `fn main() i32 { return N; }`, where
N is one bare decimal integer token from 0 through 255. The shared Stage0
lexer accepts whitespace and line comments. The target applies the checked
decimal parser, verifies the closing delimiters and end of input, and
passes the resulting integer to the PE writer. It does not inspect filenames,
pick an application fixture, or generate an ELF as an intermediate step.

Input is limited to 64 KiB. Source and output must not alias. Invalid input
or an output buffer shorter than 3072 bytes returns -1 without changing the
output. Success returns 3072 and leaves any output suffix untouched.
The emitter is independent of file I/O, libc, and host backend tools.
The literal milestone did not change the Linux entry point or its output. Later stages share small parser helpers without changing those Linux canary bytes.

## Scope of the evidence

This bootstrap writer uses the same reviewed PE layout as
[`1cf36b7`](https://github.com/UntaDotMy/laju/blob/1cf36b7e5013d1cb283cecce57cf6d7193a73cde/docs/windows-vertical-slice.md).
It expresses the layout using the experimental seed's restricted type
system and a caller-owned byte slice. It does not pull in the shared
compiler pipeline or its `Vec`/generic code, and is not a second release
linker. The named Windows import, entry stack alignment and unwind
metadata are the same as in the reviewed format.

On Linux x86-64, the experimental seed built this Laju source into a native
Linux compiler image twice, byte-identically. That image generated all 256
distinct statuses, each deterministically. Its outputs for 41 and 42 matched
the pinned reference files byte-for-byte. The two references had both
already been run on
[Windows Server 2022 x64](https://github.com/UntaDotMy/laju/actions/runs/50052372564/job/154301808567)
with the expected exit statuses and empty stdout and stderr. No other
generated status was run on Windows. The host that ran the compiler
was Linux, not Windows.

Nothing here qualifies Seed A, runs a Windows-hosted compiler, builds
a calculator, or establishes first-release platform support. The
fixed-base prototype still needs relocation and ASLR, general Win64
code generation/imports, a native host CLI and standard I/O, and direct
compile-and-run tests on actual Windows.

## Reproduce on Linux x86-64

Use a trusted experimental native seed supporting `compile` and
`compile-stage0-stdio`. The development seed is not distributed in this
repository. The replay uses the Linux test-only stdio adapter to call
the PE API, and separately runs the default Linux build and both Linux
canaries. The verifier is external because this repository tracks only
Laju implementation and tests. Use the checker's external launch copy
(SHA-256 `6b3a9c8d2904d38dbb3b6c30a744f0b979959caf8daf4910fa1d4048ebc76502`)
and check out the recorded literal baseline `0021413` to reproduce the
compiler hashes below. The adapter only marshals buffers; the tested compiler does
the parsing and emission. Run without Python's optimization flag:

```sh
LAJU_CHECKOUT=/path/to/pinned/laju python3 /path/to/external/verify_stage0_pe64.py /path/to/seed-prototype
```

| Evidence | SHA-256 |
| --- | --- |
| Tested seed source (out of tree) | `e8af9cf90e0432c1b086445d75b90d799d8f6c85d9d751ad3e0b43d8362eec89` |
| Native seed | `aa74f2b05844ded5fe1ef7d2bc58790b4ecd4e507e34df444ce83e2cd4d87733` |
| Pinned unmodified Linux Stage0 source | `508560d6102434d1931a8a2525c2c6a3a6f8054d1947662cd1a6b6cf5c02e776` |
| Laju compilation unit including the test-only adapter | `0b30137760183f61d138b1ee69eaa491a6c380102f6162d2da52e1e7acc3da46` |
| Linux-native Stage0 PE emitter | `af38909e84790c16438a2a8582f00ebc7bf92f7f472cc8c9e00504e2ad5c832c` |
| PE exit 41 | `31fe08b3e1b007b8d5f2b554d60b2181ebb57080efc78365c5a8e9f98fef5ba5` |
| PE exit 42 | `c7f94f3f95aa2933ab9c540cca1cd114efc0f453f3e3feda75b4e8bb77a429c3` |

The native replay checks 24 malformed, unsupported, or oversized inputs
against both compiler builds, six native output-buffer probes, exact Linux
canary bytes, and both native Linux canary exit statuses.

## Computed PE pilot (experimental)

The optional `compile_standalone_pe64_computed(source, scratch, output)`
uses a distinct lowering path and the same PE image layout. Standalone
literal programs still use the matching 3072-byte literal writer.
At this milestone, computed main bodies could contain one optional `var name:i32=expr;`, one
optional `while left < right { name=expr; }` after that declaration, and a
required `return expr;`. Operands are bare decimal i32-range literals and
reads of that declared local. Expressions support left-associative
checked signed `+`, `-`, and `*` with normal precedence. Negative values
can be expressed as subtraction. There are no calls, I/O operations,
parentheses, division, or arbitrary loop bodies. A loop is not
guaranteed to terminate. Overflow or a computed return outside 0–255
terminates with status 101; that runtime check is not the frozen
compile-time constant-evaluation contract.

Non-literal emission requires at least 1400 scratch bytes. This milestone
originally allowed at most 512 bytes of machine code; input still has the 64 KiB bound. All
three buffers are caller-owned and non-aliasing. Failure leaves output
unchanged. The entry uses a fixed 56-byte Win64 frame with 32 bytes of
home space and nonoverlapping temporary slots. The PE includes a
single matching unwind record and named `KERNEL32.dll!ExitProcess`
import. Code and data permissions are unchanged from the literal layout.

On Linux x86-64, two clean builds of the Linux-hosted computed compiler
were byte-identical (SHA-256
`15c9e81a9f0a2b139c2f8d157d5ad8ff5f342dd18b5b07184f5a721f66a63497`).
Its compilation unit including the validation adapter had SHA-256
`8dfb612bc912106a8cfc19b7d78d66c24853b3a2ac7e5adae8031369ec2e6564`.
The external test executed 16 computed instruction sequences on that CPU
using a Win64-convention stand-in for the imported exit routine. It also
checked the PE layout and unwind record, 18 malformed inputs on each
compiler build, and five sentinels around caller output buffers. Both
Linux ELF canaries and all 256 literal PE outputs remained unchanged.

| Fixture | Generated PE SHA-256 |
| --- | --- |
| `tests/windows-computed/loop42.laju` | `4d58420d467c4c50a44adbe712ecc316470c22679fcdbe06b30ff504b2cc5dbe` |
| `tests/windows-computed/loop54.laju` | `46cdfb6a2bdaccc5f6f6fb208cf49281ee07bb3cc42cd50bfa5d1cd8e35d5144` |

Reproduce from this computed checkout with the same trusted seed and the
separately preserved verifier scripts:

```sh
LAJU_CHECKOUT=/path/to/computed/laju python3 /path/to/external/verify_stage0_pe64_computed.py /path/to/seed-prototype --export /path/to/empty/export
```

This exercise does not validate the Windows loader or Windows unwinding.
An external Windows check will accept only the two digests above, run
each on Windows x64 and require the expected exit code and empty streams.
Both exact computed images [passed on Windows Server 2022 x64](https://github.com/UntaDotMy/laju/actions/runs/50073354536/job/154374408138). The compiler still runs on Linux only.

## Windows stdout pilot (experimental)

The computed target now accepts the terminal form
`return std::write_stdout_byte(expr);`, optionally after the same local
and loop. This form writes one raw byte to inherited stdout. The value
must be in 0–255. A successful write exits 0; arithmetic overflow, an
out-of-range value, a missing/invalid stdout handle, or a failed/non-single
write exits 101. A negative I/O result cannot be returned as a process
exit status by this pilot. No file handle is opened or closed, and there
is no implicit newline, text encoding, buffering, or supporting stdio API.

The Win64 entry uses the same fixed 56-byte stack frame and unwind record.
It calls the named imports `GetStdHandle`, `WriteFile` and `ExitProcess`.
It checks `WriteFile`'s return value and the actual byte count separately.
See [GetStdHandle](https://learn.microsoft.com/en-us/windows/console/getstdhandle),
[WriteFile](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-writefile)
and the [x64 calling convention](https://learn.microsoft.com/en-us/cpp/build/x64-calling-convention).
Basic PE layout and byte output are unchanged for programs without I/O.

The Linux-hosted verification built the compiler twice identically
(`6dc3ac1ee3d2b9693f3b12943b308a5b2d5534593cd202c5e57321dafc920cfe`).
The source unit including the test adapter hashed to
`b0923b1112f9bf6df107a91eb19345f7050e357eee3bb24d9be8e8af87fed89b`.
Four compiled fixtures passed raw-byte/status comparisons with local Win64
import stand-ins and [on Windows Server 2022 x64](https://github.com/UntaDotMy/laju/actions/runs/50074376530/job/154378011499). Five injected handle/write-error cases trapped with
no output. Seven malformed inputs were rejected on both builds; three
native callers checked output-buffer preservation. Both Linux ELF canaries,
the 256 literal PE statuses, and the previous computed PE canaries remained
byte-identical. This is not a Windows-hosted compiler or calculator gate.

Run the externally preserved stdout verifier with the same trusted
development seed:

```sh
LAJU_CHECKOUT=/path/to/stdout/laju python3 /path/to/external/verify_stage0_pe64_stdout.py /path/to/seed-prototype --export /path/to/empty/export
```

The verifier SHA-256 is
`e381bf640ace40b93c06deeceabea64e7479a6fd7f54ae6706a99fa4eed70ae6`.
See [fixture expectations](../tests/windows-stdout/README.md).

## One-byte stdin and pipe echo (experimental)

The mutable local initializer now accepts `std::read_stdin_byte()`. A
bounded number of early guards `if lhs < rhs { return expr; }` can follow
the optional local and loop. They share the checked arithmetic, signed
comparison and exit path. The echo fixture uses these guards to return
0 without output for EOF, 74 without output for a read error, and to
write the exact byte otherwise. A failed output write still exits 101.

The one-byte read uses inherited stdin only. `GetStdHandle`, `GetFileType`,
`ReadFile` and `GetLastError` distinguish byte values 0–255, EOF (-1) and
errors (-2). Passing a valid pipe handle to `ReadFile` can report
`ERROR_BROKEN_PIPE` after its writer closes; this is input EOF, not a write
failure. A successful read with zero bytes on a pipe retries; for other
handles a successful zero-byte read denotes EOF. Explicit
`ERROR_HANDLE_EOF` denotes EOF. Missing handles, other system errors
(including would-block/no-data), or any unexpected count are read errors.
No handles are opened or closed by this small program.
See [ReadFile](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-readfile)
and [GetFileType](https://learn.microsoft.com/en-us/windows/win32/api/fileapi/nf-fileapi-getfiletype).

PE images using stdin share the same Win64 frame and unwind information.
The shared synchronous byte-call lowering supplies a null fifth
argument. The Windows image has 440 bytes of text for the echo fixture.
The full image SHA-256 is `b4231dd83dfed066377129987113dfbd09c8465ec37a0eb8bf32934e10569b72`.
Two Linux-hosted compiler builds matched
`3794d6f8e5a52e8926a62f76fb7bf8402bbff7c43109bfd80f47070bcc3f52aa`;
the tested source unit with adapter matched
`bbf70fad2c6d5377f2f8ddbac7f8793ce78173dec27af4581ccda4fc83f79687`.
The Linux ABI replay covered 17 selected Win64 import cases, all 256
byte values, six invalid sources on both builds, and three output buffer
sentinels. All previous ELF, literal PE, computed PE and stdout PE
reference results were unchanged.

The separately preserved stdin verifier has SHA-256
`94a87802f1b6309b36b15731ca93f8e972591257dc68e8a387c877bd4b7887ae`:

```sh
LAJU_CHECKOUT=/path/to/stdin/laju python3 /path/to/external/verify_stage0_pe64_stdin.py /path/to/seed-prototype --export /path/to/empty/export
```

These exact echo bytes [passed with anonymous pipes on Windows Server 2022 x64](https://github.com/UntaDotMy/laju/actions/runs/50075499352/job/154381960264).
This is an echo of **one byte**, not an implementation of streaming
standard I/O or a calculator. The calculator needs repeated reads and
writes within functions/loops, additional locals, helper calls, broader
control flow, signed division for parsing and formatting, distinct
stderr output, and suitable buffering/flush behavior. The compiler
still runs on Linux only.

## Variable-size .text and relocated imports

The fixed-base PE pilot now accepts up to 16 KiB of emitted machine code
for this source subset, provided caller scratch and output fit. The
input still has a 64 KiB bound; computed scratch includes an 888-byte
prefix and requires at least 1400 bytes. The target reserves up to 64
import fixup records, validates bounded code sizes before alignment,
then aligns section file locations to 512 bytes and image RVAs to
4096 bytes. The import, unwind and section metadata use those computed
locations. Programs fitting in the old 512-byte sector use exactly
the earlier layout. No relocations or ASLR are claimed by this pilot.
See Microsoft's [PE format](https://learn.microsoft.com/en-us/windows/win32/debug/pe-format).

The source-created test images contain 704 and 4348 bytes of machine
code. The latter moves the import address table from the first
adjacent page to RVA `0x3050`, and exercises that address through the
stdout and exit calls. These two images [ran on Windows Server 2022 x64](https://github.com/UntaDotMy/laju/actions/runs/50076613449/job/154385891304), separately from the compiler itself.

Two clean Linux compiler builds matched
`c1f233d1f6e88b6b818a4abb693a13f114ad7e253c39b51cea543d332136bd84`,
from source/adapter SHA-256
`8dc040bd61e9d319536a45c83f244caacb910a8d0fff7cba7e8d621683621af9`.
The replay ran 12 machine-code cases via a Win64 import stand-in,
verified ten exact alignment/capacity boundaries and four native
output-buffer sentinels, and rejected over-limit inputs on both builds.
Prior Linux exit images and prior Windows literal, computed, stdout
and stdin outputs matched byte-for-byte.

The external layout verifier SHA-256 is
`987f43099005c3325350aaf68b7cbd5bd5485dbe8bdee958764299c7aba51e98`.
Reproduce with the same trusted development seed:

```sh
LAJU_CHECKOUT=/path/to/paged/laju python3 /path/to/external/verify_stage0_pe64_layout.py /path/to/seed-prototype --export /path/to/empty/export
```

See [fixture expectations](../tests/windows-layout/README.md). This change
does not add additional language forms, a Windows host compiler, or a
calculator.

## Multiple i32 locals and signed division

The PE subset accepts up to 16 typed `let` and `var` declarations, followed
by at most one simple `while lhs < rhs` containing assignments to initialized
mutable locals, existing early-return guards, and a final return. Only
earlier declarations are visible in an initializer. Duplicate names,
reads before declaration and assignment to `let` are errors. The scope
does not introduce nested declarations, helper calls or recursion.
The experimental stdin call remains restricted to the first initializer.
Shared Stage0 parser helpers track names, mutability, operator precedence
and comparison tokens. The Windows emitter still lowers directly to
machine code; it does not pull in the general compiler AST/LIR modules.

Signed `/` has multiplication precedence and truncates toward zero.
Division by zero and the unrepresentable signed `INT_MIN / -1` case branch
to the normal trap (exit 101) before the hardware divide. General
standalone checked arithmetic retains the same status behavior; this
is not a claim of full SEED or language conformance.

The frame stays 56 bytes for up to one local, then grows in 16-byte steps
to at most 120 bytes. The first local, I/O home space and spill slots
retain their original locations, and extra locals are placed above them.
The function table describes the exact fixed allocation, and the divisor
lives in a volatile integer register. Zero or one local with no new source
features keeps the previous Windows PE bytes.

Two Linux builds of the experimental PE compiler were identical
(`01e5432470b18d6cd66b615ad3006ffbda700695f258ef07a80d9b0e40a93101`).
The source and test-only adapter hash is
`dcb6ba13a7fca0ff8557d25ad869c5863b2282d7302597fb9107c8b1ec67e4f6`.
Native Linux and a Linux CPU replay with Win64 import stand-ins agreed
on all 15 accepted inputs, including the 16-slot boundary. Nine invalid
inputs were rejected by both compilers; three native tests verified output
buffer sentinels. The shared Linux parser changes reproduced all 216
comparison inputs' prior behavior and bytes. Both Linux ELF canaries
and all earlier Windows reference images still match byte-for-byte.

The external verifier SHA-256 is
`21da53eb563d67744e44f46d79fb2f66551d5c5ddafc2ba3394a99fec9aa0113`.

```sh
LAJU_CHECKOUT=/path/to/locals/laju python3 /path/to/external/verify_stage0_pe64_locals_division.py /path/to/seed-prototype --export /path/to/empty/export
```

Next, lower a bounded helper signature with Win64 integer argument
registers and fixed per-call slots, with no nested calls initially.
The image writer needs a sorted runtime-function table and matching
unwind entries for all frames before enabling helpers; deterministic
call fixups can be resolved after function offsets are final. This
milestone does not claim calculator or release support.

## Initial direct helper calls with Win64 frames

The computed target accepts up to eight helpers before `main`, taking
zero, one, or two explicitly typed `i32` parameters and returning one
checked arithmetic expression. In `main`, an entire initializer or
final return may be a direct call. Calls evaluate arguments left to
right, put the first two in ECX and EDX, and return through EAX. A fixed
slot above the 32-byte home space saves the first argument while the
second is evaluated. The callee copies its parameters to its own
slots, and returns through a fixed `add rsp, size; ret` epilogue.
Helpers are not callable from other helpers or as arguments until the
pilot supports nested calls. No function addresses or recursion.

The two targets share the typed signature parser and name/arity
lookup, plus the existing local and expression helpers. Each Win64
function owns an aligned stack frame and trap path. A helper overflow
uses the helper's own home area to call `ExitProcess(101)`, without
reusing the main frame. An exact-size, sorted runtime-function table
covers every emitted function with its own unwind slot. The PE
entrypoint points to the trailing `main`, not the earlier helpers.
The 64 bounded fixups now cover both IAT references and direct call
rel32 displacements. Old single-function images remain exact.

Two Linux-hosted compiler builds agreed on
`69843dc7f8dfadbcfed7fd58abcbd6d8959d7cb4d65cb69a1857caefa76e7d59`;
the tested source/adapter hash was
`3a179cf5dbd49700c2d425f8d8f289eb3585eed2a408dd8cfc6658a94c40e92f`.
Native Linux and a Win64-ABI CPU replay agreed on 140 executions,
including 128 byte inputs to one compiled executable and overflow
inside a helper. Both compilers rejected nine malformed programs. Four
additional inputs tested Windows-only restrictions, and three native
buffer probes checked exact writes and failure preservation.
The external verifier SHA-256 is
`b19de168c0e0d7fb42b189a8e6614d1d481223f57bd77b7efb408ceb21b6eb38`.

```sh
LAJU_CHECKOUT=/path/to/helper/laju python3 /path/to/external/verify_stage0_pe64_helpers.py /path/to/seed-prototype --export /path/to/empty/export
```

The 191-line calculator uses 18 helpers, more than the initial eight. It needs calls
inside expressions, comparisons, assignments and other helper
bodies; parenthesized arithmetic; nested typed `if` expressions;
nested loops and the remaining comparison operators; repeated
buffered stdin/stdout, flushing, and byte and string stderr output.
Those items and a Windows-hosted calculator parity run are separate
gates. See [fixture expectations](../tests/windows-helpers/README.md).

## Nested calls and capacity for twenty helpers

This stage accepts up to 20 prior helper declarations, each with zero
to two `i32` args, and main as the final function. Helpers may call
earlier helpers; calls also work in expression operands, comparisons,
assignments, and other arguments. Unknown, forward, recursive,
shadowed, or wrong-arity calls reject. Argument evaluation is left to
right. Helper bodies still return one arithmetic expression; general
parenthesized expressions and expanded control flow are out of scope.

Depth zero uses the existing Windows spill slots. Nested argument
expressions get independent 16-byte slots above both locals and I/O.
Four active nested argument spill levels are allowed; an otherwise
complete initializer or return call can use the legacy depth-zero
slots as its enclosing call. The maximum fixed frame is 184 bytes.
A layout replay selects the 7-byte Win64 prolog and
`UWOP_ALLOC_LARGE` for only the functions that need more than 120
bytes; narrow functions retain their previous encodings. Branch,
direct call, and import fixups use the final layout. The runtime
function table remains source-order/ascending with one unwind record
per function. No transient pushes or nonvolatile register borrowing.

Both Linux-native compiler builds matched
`e52427b0fd5fafe561b193e4c836623bab9c04f1ce64dbe0f8acbd1e07e0893e`;
the common source/adapter hash is
`645c070bf0bb1631763162a7e21d8449cd255a51dd84a2d3de6417cc03d2e039`.
The Win64 ABI replay matched native Linux on 272 cases, including the
20-helper and nested argument boundaries. Six shared invalid sources
and two experimental capacity overflows were rejected, with three
native failure/suffix buffer probes. Earlier Linux and Windows canary
outputs were byte-identical, including the first helper milestone. Both
nested-call images [ran on Windows Server 2022 x64](https://github.com/UntaDotMy/laju/actions/runs/50081524823/job/154403290626).

The external verifier SHA-256 is
`89d3c608d4e16cc909c1f74dbd1d902e60880d554faea4aa08587da8692c71cd`.
See [the exact source fixtures](../tests/windows-nested/README.md).
The 191-line calculator's 18 declared helpers fit the current count,
but helper locals and statements, parentheses, nested loops/`if`
expressions, remaining comparisons, buffered repeated I/O, stderr
and flush still require separate integration and verification.

## Shared helper and main bodies

Helpers now use the same staged declaration and statement lowering as
`main`. One function may use a total of sixteen slots for typed
`i32` parameters and locals. Parameters are immutable, copied into their
own slots on entry and cannot be shadowed by locals. Local names are
visible after initialization; scopes end with their function.
Declarations precede statements. Statements are assignments to mutable
locals, up to eight statically nested `while` blocks, and guarded
`if lhs cmp rhs { return expr; }` statements. Functions still require a
final return. All six signed comparisons use the existing shared Linux
Stage0 parser. This does not add grouped expressions, `if` expressions,
ordinary `else` blocks, or freestanding declarations in loop bodies.

Helper returns carry any valid signed `i32` in EAX through their own
epilogue. Only the process-entry return is checked against the exit
status range. Overflow traps remain local to the function frame. Fixed
slots for arguments/locals/spills do not alias one another. The
historical direct stdin shortcut remains restricted to the first
initializer in `main`; general buffered I/O is a separate milestone.
Invalid source may change compiler scratch, but the output is not
changed until full parsing, branch validation, layout and frame checks
succeed.

The two native Linux builds matched
`7f91807cf24facca1856aefbdb54e0d450cdd53067ed01d2f2960f2fa2de7dca`
from source and adapter hash
`301a343d2d19c686000eab71fdf9b9867dc9372e3520bb0919358279f0728594`.
Native Linux and the Win64 ABI replay matched 283 inputs, including all
256 input bytes for a digit checksum. Four more ABI runs checked
negative and nonnegative guarded returns on the PE-only path. Seven
shared invalid sources and both explicit PE slot/loop bounds reject;
three caller-owned buffer probes verify no partial output and untouched
suffixes. All previous Linux and Windows reference outputs were exact.

The external verification script SHA-256 is
`0e0c861300595dc5d376214a0c03334c12d2f423fc267d9f0d43092050afff1f`:

```sh
LAJU_CHECKOUT=/path/to/body/laju python3 /path/to/external/verify_stage0_pe64_helper_bodies.py /path/to/seed-prototype --export /path/to/empty/export
```

See [the source fixtures](../tests/windows-helper-bodies/README.md).
This is not the full calculator or a release compiler.

## Grouped arithmetic and lazy typed conditionals

The value parser accepts parenthesized arithmetic and nested
`if lhs cmp rhs { expression } else { expression }` wherever an
`i32` value is required. Both branches must be valid `i32` expressions,
including a branch that will be skipped, but only the selected branch
executes. Statement-level guarded returns are unchanged. Grouping
does not introduce a new scope or permit parentheses around a relational
condition itself; operands of the comparison may be grouped.

The target reuses the signed comparison parser, relative fixups and
Win64 stack/unwind machinery. A nested group, conditional or argument
gets disjoint temporary slots. The combined spill depth limit is
eight, including the existing sublimit of four nested argument
spill levels. The frame is still fixed and 16-byte aligned before
calls, with a maximum allocation of 248 bytes. Old golden images
without these new forms stay byte-identical.

`min_i32`, `mul_overflow`, and `fits_digit` in the tests are unchanged
from [the 191-line calculator source](https://github.com/UntaDotMy/laju/blob/5caa433812ee3b0dcbfc38d137206169fdfcd8a8/examples/calculator.laju);
only the surrounding input drivers are different. On Linux, the native
and Win64 ABI variants agreed on all 256 inputs to each of three
fixtures, plus three grouping/depth runs. The divisor fixture has a
division by zero in an unselected expression and must still return 42.
Eight invalid sources and two PE depth overflows were rejected.
Three native callers checked output-suffix integrity and no output
mutation on errors.

The native compiler hash for both builds is
`f70d5b766a4744bd266bd0568e55f0e8250b69bd9fec8a58395098fc11aaa2da`,
with source and harness hash
`a6e86f616bd59b8db189ea797123af6569cb6077f6907ac1ad9e5bed74ed3586`.
The external verifier SHA-256 is
`f31ba544010421445ab033c38288cbb9699325b2eebd7399c4dbaef9f35f0fb8`:

```sh
LAJU_CHECKOUT=/path/to/value-flow/laju python3 /path/to/external/verify_stage0_pe64_value_flow.py /path/to/seed-prototype --export /path/to/empty/export
```

This is the language integration anchor. Buffered Windows I/O and
stderr/flush use a separate runtime track from the prior common
commit and are not included here. See [the exact fixtures](../tests/windows-value-flow/README.md).
