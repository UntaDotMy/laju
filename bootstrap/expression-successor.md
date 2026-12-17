# Bounded native expression compiler component

The Laju source in [compile-expr.laju](components/compile-expr.laju)
is a second-generation compiler experiment with a deliberately small
language. A privately rebuilt scratch seed built native Stage0 from Laju
source. That Stage0 in turn built this compiler from Laju source; this
compiler ran independently and directly emitted x86-64 instructions and
ELF headers for arbitrary accepted inputs. No host tool, earlier compiler,
interpreter, or fixture search is used by the generated compiler.

## Interface

Read an ASCII, single-module program from stdin:

```laju
fn main() i32 {
    let total: i32 = 8 + 4 * 9;
    let half: i32 = total / 2;
    return half + 20;
}
```

The result is binary Linux x86-64 ELF on stdout. Run only after a
successful compilation and stage output separately from valuable files;
this is a filter, not a file-publishing command. The generated example
exits 42. The compiler itself exits 0 after a successful write, 65 for
malformed input or an out-of-range literal/known exit, 66 for a size
limit, and 74 for returned I/O errors. It does not emit textual
diagnostics or write stderr. Syntax, size and exit-range failures write
nothing; an OS write failure after valid emission may already have
sent a prefix. Linux's default SIGPIPE still applies.

This parser permits ASCII whitespace and uses decimal nonnegative
signed-i32 literals, parentheses, and binary `+`, `-`, `*`, `/`.
Both precedence levels associate left to right; division truncates
toward zero. The final function must be `fn main() i32`, with one terminal
return. Before that return, the main body may contain up to eight
`let NAME: i32 = expression;` or `var NAME: i32 = expression;`
declarations. A name becomes visible only after its initializer and
semicolon. Forward references, duplicates and reserved names are rejected.
Identifiers are case sensitive, with 1–10 ASCII characters:
`[A-Za-z_][A-Za-z0-9_]*`. The symbol table compares exact spellings as
two packed base-64 chunks; it does not use a hash.

After the declarations, `NAME = expression;` can update an existing
`var` but never a `let`. The body can also contain one `while`
statement; it compares two arithmetic expressions with one signed
`==`, `!=`, `<`, `<=`, `>`, or `>=` and reevaluates the condition
on every iteration. The loop body can hold zero or more assignments
to existing mutable bindings. Both operands and the entire body are
checked before emission, including a body that will never run.

```laju
fn main() i32 {
    let stop: i32 = 6;
    var index: i32 = 0;
    var total: i32 = 0;
    while index < stop {
        total = total + 7;
        index = index + 1;
    }
    return total;
}
```

There is no automatic runtime iteration limit. The program must make
its own progress. This subset has no nested scopes or loops, late
declarations, early return, break/continue, boolean values, chained
comparisons, unary operators, comments, imports, or library calls.
Parenthesize individual comparison operands, not the whole condition.

Up to four top-level helpers may precede main. A helper returns
`i32` and has zero, one, or two uniquely named `i32` parameters; its
body is one return expression. Calls in any expression target an
earlier, fully parsed helper and must supply precisely its arity.
A call can have arithmetic argument expressions, but cannot appear
inside another call's argument. Neither forward calls nor recursion
are accepted. Helpers may call already declared helpers, with bounded
acyclic call depth. Parameter names are immutable and in scope only
inside that helper. A main local can share a helper name as a value,
but the shadowed name cannot be called.

```laju
fn difference(left: i32, right: i32) i32 {
    return left - right;
}

fn shifted(value: i32) i32 {
    return 2 + difference(value * 2, 10);
}

fn main() i32 {
    return shifted(25);
}
```

The shared compiler limits are 4,096 source bytes, 16 simultaneous
operator/marker cells, 48 total postfix records across the entire
module (including function/loop records, loads and stores), 16
evaluation stack cells per body, and 2,048 emitted ELF bytes. Limits reject before serializing output. The native Stage0
host is unchanged: it builds the successor with two checked arrays,
one for postfix records and one for symbols and bounded parser state.

Integer arithmetic is checked. In a helper-free, loop-free program,
the compiler rejects a known, non-trapping main result outside 0–255,
including across sequential assignments. It does not fold across a
loop or through helper bodies or calls. An out-of-range non-trapping
main result in an emitted program traps with status 101; helper returns
are ordinary signed i32 values, not process statuses. The compiler does not erase a trapping
subexpression: overflow, division by zero or signed minimum divided
by -1 produces a controlled status 101 when the generated executable
runs. An unused initializer still executes in source order and can trap.
Arithmetic instructions and trap branches are emitted even when the
compiler has also checked the constant result. Named bindings use
separate four-byte RBP-relative stack slots inside a 16- or 32-byte
aligned frame; evaluation pushes are below it. No loads or stores are
replaced with constants. A syntactic bare literal **without bindings
or helpers** uses the historical 132-byte ELF layout for every accepted return value,
independent of the filename and literal value.

## Initial expression milestone (one Linux x86-64 worker)

The parent array host is `513c2218f2ab7de37d038319d47c4801a2440542`.
The minimal typed `if` statement extension was built twice, and these
two compiler images produced the same successor ELF:

| Material | SHA-256 |
| --- | --- |
| Extended Stage0 source | `bf4e013ea4540c7081a605a523e7c557d66852f751d6255b11d5e36ea7f4b4f8` |
| Extended Stage0 ELF | `28429225f5b153f7ce55b0ac8b0a9366a9c5a5b504c42d12502d86518e619679` |
| Expression compiler source | `561a474bf02a94244a97947733391e62b81a3053f2ae7c2bdb57430a858edfad` |
| Expression compiler ELF (12,028 bytes) | `1858cc320ee8fdb9e2faf6468cc7523ec31a2810ef6d4aa0d829690500d63f96` |

The exact predecessor rejected the successor source. The extended host
compiled it; its executable accepted and ran 550 freshly generated
programs, matched all 256 existing literal outputs including the frozen
exit42 and return41, and rejected 124 malformed, out-of-range or
over-limit inputs with no output. A separate precedence-climbing oracle
checked arbitrary expressions. A disassembled nonfixture contains the
expected signed multiply and divide, overflow branch and exit syscall.

The typed statement capability passed 80 compile cases, 10 rejections and
49 independent scratch/output buffer checks. All 1,647 accepted cases
from the prior native suites remained byte-identical and 457 previous
negative cases still rejected.

## Immutable bindings replay (one Linux x86-64 worker)

The direct parent is `377000145a1ac5656a5a76f4f6b43fa3dc6c40ad`.
A hash-verified experimental scratch seed rebuilt the Stage0 compiler
in two directories on one worker. Both builds compiled the exact
successor Laju source to the same native ELF. The new successor then
compiled and executed 336 new Linux child programs, with 77 distinct exit
statuses. It also rejected 224 inputs with no output. Tests include an
independent expression/scope oracle, exact identifier and record limits,
real frame stores/loads, duplicate and unresolved names, and trapping
unused initializers. Missing stdin and a full stdout sink returned 74.

| Material | SHA-256 |
| --- | --- |
| Two-array Stage0 source | `ee850cb1fc69fdec32fc1652b2afd1e91eedaf98f24ebbfee53c0cf7616b66ca` |
| Two-array Stage0 ELF | `949867a875092d5d64058261088fe8ce589c7f7add598a16f78b0cd8e29a7054` |
| Successor Laju source | `1f886382d53be47959c4615b9df742f86dc5b3dcbf7f465210fb90bda6208196` |
| Successor ELF (17,465 bytes) | `cabc4fe57559203f01e9cbf5a2a99be63bde0a295c6edee27c15072ffc580e1e` |

The 550 previously accepted return-only cases remained byte-for-byte
unchanged and ran again, including both frozen fixtures and all 256
exit statuses. All 123 still-invalid inputs stayed rejected. The one
intentional older rejection replaced by this milestone was an immutable
binding. Stage0 also ran 102 new two-array cases, rejected 12 invalid
programs, and preserved output on 32 checked scratch/output boundary
probes. Its previous 1,727 accepted cases remained byte-identical; the
old two-array rejection now has coverage as an accepted input, and a
third-array rejection replaces it in the negative regression suite.

Use `successor-let-bindings.laju` (exit 42), `successor-let-unused-trap.laju`
(exit 101), or `successor-let-forward-reject.laju` (compile status 65,
no output) to exercise the native successor; `array-two-frame.laju`
exercises two arrays directly via Stage0.

## Mutable bindings and while replay (one Linux x86-64 worker)

The direct parent is `96937ecdf018079e9c4b96cd1d4d749cbf1a4137`.
A hash-verified scratch seed reproduced the same Stage0 image in two
clean build directories, and both built this successor to identical
native bytes. No changes to Stage0 were needed.

| Material | SHA-256 |
| --- | --- |
| Stage0 ELF (unchanged) | `949867a875092d5d64058261088fe8ce589c7f7add598a16f78b0cd8e29a7054` |
| Successor Laju source | `07cd75018bb4c0fc53135779fca0c0054652088a8c5581ed63c850340dbcdf68` |
| Successor ELF (23,632 bytes) | `c123f5086463d8fd5fdc2159cdf7dcf85d566d86686c2802024d34f4b7036ad3` |

The successor compiled and ran 420 new Linux child programs, including
315 loop executions. An independent signed-comparison oracle covered
zero through multi-iteration cases across all six comparisons, including
negative operands. 63 invalid or oversized programs emitted no bytes.
Disassembly and byte-level checks confirmed the comparison and inverse
conditional jump, the backwards jump to re-evaluate the condition,
displacements beyond 256 bytes, and real stack loads and stores.
Both paths reach a balanced evaluation stack; the compiler verifies
that property before writing ELF. The 886 previous accepted programs
were byte-identical and reran, and the 347 previous negative cases
continued to reject. Both frozen fixtures remained exact.

See `successor-var-while.laju` (exit 42), `successor-while-zero.laju`
(exit 42 without evaluating the body) and
`successor-while-immutable-reject.laju` (status 65 and no output
even though the body would not run).

## Typed helpers replay (one Linux x86-64 worker)

The direct parent is `062ed68e99b15d12982390912645964a3ff7bedf`.
Unchanged Stage0 rebuilt from the scratch seed twice and built the
successor from the exact Laju source. Both successor images matched.

| Material | SHA-256 |
| --- | --- |
| Stage0 ELF (unchanged) | `949867a875092d5d64058261088fe8ce589c7f7add598a16f78b0cd8e29a7054` |
| Successor Laju source | `3054e15041ebe83226135986e9b455a1ee463011cedf19984f6f9fb3abd014c2` |
| Successor ELF (33,874 bytes) | `2b18f74b334e2347201db29bb6a734192d57eafa43bb8935bfa98ea9f6720bb2` |

The compiler stages helper code before main, sets the ELF entry to
main, and resolves checked signed rel32 displacements to earlier
function entries. Calls use Linux x86-64 System V integer registers,
16-byte stack alignment at the call, and frame-local parameter slots;
the return value becomes one evaluation-stack cell. No object files,
system linker or external backend are used.

287 newly compiled native children ran, including 260 deterministic
helper programs checked against an independent integer oracle. 49 new
malformed or over-limit sources emitted nothing. Decoded ELF machine
instructions show real call targets, register spills, padded and
unpadded call sites, balanced returns, and signed displacements beyond
256 bytes. The 1,306 earlier legal test programs emitted the exact
prior bytes and reran; all 410 earlier rejection cases still failed.
The historical literal outputs remain exact. Use
`successor-typed-helpers.laju` (exit 42) and the forward/arity
rejection fixtures for a short replay.

The proof stops at the bounded successor grammar. It does not compile
the current production compiler module graph, satisfy the frozen subset,
qualify Seed A, establish self-hosting, or claim Windows support.
