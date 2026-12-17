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
    return (8 + 4 * 9) / 2 + 20;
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
There are no named variables, unary operators, comments, modules or
library calls in this input subset. The limits are 4,096 source bytes,
16 simultaneous operator/marker cells, 48 postfix records and 16
evaluation stack cells. Every limit rejects before serializing output.

Integer arithmetic is checked. The compiler rejects a known,
non-trapping return outside 0–255. It does not erase a trapping
subexpression: overflow, division by zero or signed minimum divided
by -1 produces a controlled status 101 when the generated executable
runs. Arithmetic instructions and trap branches are emitted even when
the compiler has also checked the constant result. A syntactic bare
literal uses the historical 132-byte ELF layout for **every** accepted
return value, independent of the filename and literal value.

## Exact native replay (one Linux x86-64 worker)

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

The proof stops at the bounded successor grammar. It does not compile
the current production compiler module graph, satisfy the frozen subset,
qualify Seed A, establish self-hosting, or claim Windows support.
