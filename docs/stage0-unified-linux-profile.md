# One native Laju compiler profile, two bounded source grammars

On Linux AMD64, the frozen development seed built **one** native
`compile_standalone` interface containing the unchanged pinned
canonical scalar compiler (only its entry name changed), the typed
record ELF compiler, and a small Laju selector. That binary reads source
from stdin and selects its own compiler path. No host process selects
the grammar per input, supplies instruction bytes, or combines outputs.

The selector uses the existing LDT1 lexer to inspect the first token
after trivia. Only the exact leading `struct` token selects a typed
unit. Punctuation or identifier prefixes are not matched as `struct`;
a comment containing `struct` does not dispatch typed. Once selected,
the typed path returns its own success or failure, without retrying the
other compiler. Everything else keeps the exact legacy scalar lexer and
grammar. A record declared after a scalar function remains unsupported.
This integrates the entry and packaging, not a shared typed IR or a
combined language that can mix arbitrary constructs from the two subsets.

## Exact artifacts derived from source

| Host compiler variant | Laju source bytes | Lexical items (excluding end marker) | Functions | Linux ELF bytes |
|---|---:|---:|---:|---:|
| Literal union | 93,461 | 24,979 | 123 | 203,806 |
| Dependency-closed default | 82,184 | 20,946 | 107 | 173,044 |
| Default with identical tokens, whitespace diagnostic only | 54,973 | 20,946 | 107 | 173,044 |
| Closed workspace alternate, opt-in comparison only | 85,289 | 21,544 | 110 | 178,467 |

The source-assembly helper pins the inputs, renames the one original
entry, and can remove declarations unreachable from the new entry by
conservative exact token identity. It retains each selected definition
verbatim and preserves source order. For example, the named scalar
record updater and raw HCL1 debug entry aren't transitively called by
this unified ELF entry; all original separate artifacts are unchanged.
This helper is a source assembly/reachability tool, not a runtime
dispatcher or binary generator. The compact producer reproduces
byte-for-byte, including when rebuilt from the token-equivalent
diagnostic source.

## Direct verification

- 296 scalar-source successes matched the original bare compiler byte
  for byte: all 256 literal exits, helpers, typed scalar locals, while,
  unbuffered and buffered byte copies, stdout literals and stderr.
  Legacy byte-exact `exit42.laju` and `canary/return41.laju` remain
  accepted. Pinned repository `arithmetic.laju`, `while.laju`, and
  `fib.laju` were already rejected by the original compiler and are
  still rejected; this is regression equivalence, not broader support.
- 25 typed record target images matched the original typed compiler
  and an independent GNU linker/instruction and scalar ABI data
  oracle; the exact prior `Header` example still exits 42 and its
  initializer still contains the exact integer 9007199254740993.
- 661 actual Linux default target exits and I/O runs verified direct
  argv/stdin, expected exit and byte streams. Three more runs verified
  the separate workspace alternate. There are 18 malformed dispatch
  or feature-exclusion controls; nine canaries check failure atomicity,
  caller buffers too short, or the unchanged success tail. Both
  grammars accept valid input at precisely 65,536 bytes, and reject
  above that in the tested entry.
- The opt-in checked-workspace scalar input has 11,779 tokens versus
  original scalar 11,181; the unchanged typed input has 13,658. The
  literal workspace addition measures 25,577 tokens/126 functions;
  only the separate closed workspace alternate was executed. Its
  capacity/read-write/out-of-range controls match the separately
  reviewed workspace compiler and exit 42, 137 and 101; the typed
  inputs stay byte-identical. These intrinsics remain unsupported by
  the default candidate.

With the exact compiler a shell can run the direct interface as:

    printf 'fn main() i32 {return 42;}\n' | ./one-compiler > ./known-program
    chmod 700 ./known-program
    rc=0; ./known-program ignored argv </dev/null || rc=$?
    test "$rc" -eq 42

For a program that copies bytes directly, the executable reads from
its stdin (not its compiler's stdin); runtime tests use binary data
including NUL, 0xff, newlines and a buffered 12,800-byte stream.

## Unchanged caps and bootstrap blocker

On controlled compile-only inputs, the exact frozen seed reached the
parser at 32,767 lexical items and returned 65/token limit for one
more. It accepted 128 function declarations and rejected 129. Under
the lexical and function limits, an i64-array fixture emitted a
262,263-byte ELF (262,143 code/data bytes plus the 120-byte header);
one extra initializer item failed the unchanged 262,144-byte code
guard with no ELF. Synthetic stress outputs were never executed. The
default integration leaves 11,821 lexical items, 21 function slots
and 89,220 code/data bytes of headroom against those measured limits;
different limits can still bind first for future features.

Readable combined source is above the source frontend's 64 KiB
limit. Removing only trivia, verifying equal lexical tokens and
rebuilding yields an *identical* native artifact from 54,973 bytes.
Both the exact canonical bare and new combined compiler reject that
under-limit source with status 65 and no output. The legacy parser
does not support record declarations, and the typed path only admits
complete bounded record-reader/literal-entry units, not the compiler's
actual general source. Lowering source size is not enough to self-host.
This is one temporary-seed-built development compiler, not Stage1,
formal bootstrap acceptance, production support, or a speed result.

## Source and reproduction limits

Only the reviewed [dependency-closed default profile](../bootstrap/stage0-unified-linux-profile.laju)
is shipped here. The original scalar source is from development commit
`3cf259d98b3ecdc274068739521e0242530ca0a2`; the typed source is the
[separate typed ELF profile](../bootstrap/stage0-typed-header-elf-profile.laju).
Verification used an approved local development seed and test harness.
No binary, source assembly helper or test harness is included, and a
checked-out file is not a qualified bootstrap kit.

- Canonical scalar source: `302be15f48df4662bcae473435897c08f62b5af1a774e5ded990eb9f8cf09bfd`
- Typed record ELF source: `eb2d3041957e59cdfcb528fd58026d57833686fd61e6679fb2200100adb5d00e`
- Exact Laju dispatcher: `c64a90f52a29f2316b4274ef77fa51a007c5e41115c8738fd5d8bf5241ac598e`
- Literal union source: `ebada7215595d2f85a4bc7ec72da84fae6d5709348f8a645f3304c324dd4eea9`
- Compact source: `3ecea62f9dcdbb7187bc5ccf5e58d29f9e08030814389659238edbbd77fc46e5`
- Compact local native artifact: `ab86c74d95ce18007bcb95053008a0343599ce0dfdf649b92d68f1a7c2e1a26a`
- Compact workspace alternate source: `c37a4ed023b6574d111c66f4f6238acbdfac9b573be7cd4781267aa41aed0580`
- Compact workspace alternate local native artifact: `aa551faf23a19890e8e04c215c4cf3335a389ced3074ec448c2798f346afe40e`

References: [AMD64 SysV ABI](https://gitlab.com/x86-psABIs/x86-64-ABI/-/raw/master/x86-64-ABI/low-level-sys-info.tex),
[ELF program loading](https://gabi.xinuos.com/v42/elf/07-pheader.html), and
[Linux x86-64 syscall numbers](https://raw.githubusercontent.com/torvalds/linux/master/arch/x86/entry/syscalls/syscall_64.tbl).
