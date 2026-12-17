# Bounded native expression compiler component

The Laju source in [compile-expr.laju](components/compile-expr.laju)
is a second-generation compiler experiment with a deliberately small
language. A privately rebuilt scratch seed built native Stage0 from Laju
source. That Stage0 in turn built this compiler from Laju source; this
compiler ran independently and directly emitted x86-64 instructions and
ELF headers for arbitrary accepted inputs. No host tool, earlier compiler,
interpreter, or fixture search is used by the generated compiler.

## Interface

Read an ASCII, single-function program from stdin:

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
toward zero. The fixed signature and one terminal return are required.
Before the return, the single function body may contain up to eight
immutable `let NAME: i32 = expression;` declarations. A name becomes
visible after its initializer and semicolon, not during initialization.
Forward references, duplicates, reserved names and assignment are
rejected. Identifiers are case sensitive, with 1–10 ASCII characters:
`[A-Za-z_][A-Za-z0-9_]*`. The table compares exact spellings as two
packed base-64 chunks; it does not use a hash. This subset has no nested
scopes, unary operators, comments, modules or library calls.

The shared limits are 4,096 source bytes, 16 simultaneous operator/marker
cells, 48 postfix records total (including each binding's store and all
local reads), and 16 evaluation stack cells. Every limit rejects before
serializing output. The native host builds the parser with two bounded
checked arrays: its postfix arena and its binding table. It accepts the
same single-array syntax as before.

Integer arithmetic is checked. The compiler rejects a known,
non-trapping return outside 0–255. It does not erase a trapping
subexpression: overflow, division by zero or signed minimum divided
by -1 produces a controlled status 101 when the generated executable
runs. An unused initializer still executes in source order and can trap.
Arithmetic instructions and trap branches are emitted even when the
compiler has also checked the constant result. Named bindings use
separate four-byte RBP-relative stack slots inside a 16- or 32-byte
aligned frame; evaluation pushes are below it. No loads or stores are
replaced with constants. A syntactic bare literal **without bindings**
uses the historical 132-byte ELF layout for every accepted return value,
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

The proof stops at the bounded successor grammar. It does not compile
the current production compiler module graph, satisfy the frozen subset,
qualify Seed A, establish self-hosting, or claim Windows support.
