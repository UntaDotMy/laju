# Numeric inventory: an honest seven-line Laju entry point

The same fixed Linux inventory app can now express its application logic
without workspace offsets, output byte loops or exit-code propagation
at every step. This is the complete **compiled** `main.laju`:

```laju
fn main() i32 {
    var has_movement: i32 = read_movements();
    while has_movement == 1 {
        has_movement = record_movement_and_next(movement_id(), movement_delta());
    }
    return print_stock_totals();
}
```

The entry reads and consumes each movement in the original order, applies
its actual ID and delta, then finishes. No generated Rust/C/Python runs
the application. The Laju facade calls the same exact trie and
sorted output stage as the [trie baseline](numeric-inventory-trie-proof.md).
Input loading, number grammar/range checks, decimal formatting and
buffered publication are carried forward byte-for-byte as source
fragments. The scalar facade adds no new arithmetic or index algorithm.

## Contract and limits of this shape

- `read_movements()` reads bounded stdin through EOF before checking
  records and primes the first valid row. Both it and the advance
  function return 1 when a row is ready, 0 on clean end **or** sticky
  failure. The advance function records the two supplied signed i32
  values, applying the same checked aggregation, and reads the next
  row only if the previous update succeeded. The main passes the current
  record's original values; a second compiled client uses the same
  functions without any workspace knowledge.
- `movement_id()` and `movement_delta()` are valid only for a ready row;
  they are scalar value reads, not a loan or a stable row object. The
  advance function rejects non-ready or finished misuse and preserves
  the first earlier error. `print_stock_totals()` returns the real 0,
  65, 66, 67, 70 or 74 status, staging/printing only after clean
  exhaustion. An early finish or invalid repeat is 70 and doesn't
  publish a partial or duplicate summary. This is not a generic
  iterator: callers must finish and must not mistake 0 for success.
- The facade has one fixed process-local context, occupying [8,28)
  previously unused in this app, plus the existing parser's delta
  cell. The same workspace, source caps, record/cap/overflow priority,
  exact stdout, empty stderr and I/O/SIGPIPE rules are retained.
  There is no extra allocator, buffer, algorithmic asymptotic cost or
  concurrent ownership claim.
- This is callable from another scalar source **within the same fixed
  composition** (verified by the second consumer). It is not an
  independently importable or reusable safe stream: the compiler reads
  a fixed file concatenation, resolves prior functions, and
  cannot seal state, hold two sessions, type a row or distinguish end
  from error in the return type. Anyone editing the flat compiled unit
  could still write the underlying workspace.
- Direct source probes compiled simple scalar calls/assignments. The
  same exact workspace compiler rejected tested `use`, struct,
  borrowed argument, tuple return, `Result<i32,i32>` return, and a
  stand-alone effect-only function call in the statement grammar:
  exit 65, empty ELF, no diagnostic bytes. This is a bounded current
  compiler observation, not a statement about the Laju language design
  or newer unsupported toolchains. A usable library version needs real
  imports/visibility, a caller-owned typed context, and a checked value
  that distinguishes row, EOF and error. The standard
  [iterator result](https://doc.rust-lang.org/std/iter/trait.Iterator.html#tymethod.next)
  and [explicit Result type](https://doc.rust-lang.org/std/result/enum.Result.html)
  are design references only; no prospective Laju syntax is shown as
  executable.

## Count all source, not just the entry

Physical lines from the exact input files, counting newline-terminated
lines as written; the second number omits blank and full-line-comment
lines (brace lines counted, no reformatting). “Prior application loop”
is its original `iv_fold` plus `main` bodies. No setup or helper is
excluded from the compiled-input totals.

| Scope | Prior trie app | Facade trie app |
| --- | ---: | ---: |
| Application-facing loop and entry | 29 / 28 | 7 / 7 |
| Application-specific helpers incl. IO, trie, parsing/format interface, stage | 233 / 215 | 300 / 271 |
| Common included vector/UTF-8/text/decimal Laju helpers | 240 / 218 | 240 / 218 |
| **Complete compiled Laju input** | **502 / 461** | **547 / 496** |
| Complete authored/input source files, including common helper files | 8 | 10 |

The facade itself is 67 physical / 56 code lines in the helper subtotal.
Private build and test adapters are not included in these counts or the branch. All components of the exact compiled Laju input are available in the listed order. The entry is shorter; the total program is
not. This is not a general source/readability superiority claim.

The exact Linux ELF is 20,026 B, up 876 B from the intentionally narrower
19,150 B trie app. The same pinned compiler and buffered x86-64 syscall
layout are used. A complete valid row adds **three** LE-i32 workspace
stores (cursor, current ID, row count) and **five** LE-i32 loads (these
scan/control inputs including phase and ID access) compared with the
prior direct loop, plus explicit facade calls. Across 4,096 rows this
models 12,288 extra stores and 20,480 extra loads; fixed begin/end and
error costs excluded. This is not zero-cost, and none of latency,
throughput, CPU, RAM and heap footprint have been timed or measured.
A release compiler should test whether inlining and typed local state
can eliminate those accesses before preferring this shape on speed.

## Verification and replay

Native CLI passed 2,818 inherited cases including full capacity, pipe
fragmentation and exact late failure/no output, 997 additional exact
previous/candidate/second-client/Python oracle streams, and 14 distinct
direct phase-misuse probes (witness separate from main). The latter
include rejecting premature finish on a pending row, preserving sticky
65/66/67, and refusing duplicate publication. All three clean
same-host native candidate rebuilds match per inherited verifier; two
replays produced identical reports. No Windows, Rust measurement,
other toolchain, live data, repository or production support claim.

Independent verification added 325 exact cases including a separately compiled second consumer, and reproduced the source counts. It did not use private I/O-fault probes, Windows, or timing.

## Exact source composition

The frozen compiler concatenated [vector byte helpers](../bootstrap/experiments/vector-i32.laju), [strict UTF-8](../bootstrap/experiments/utf8-first-error.laju), [text buffer](../bootstrap/experiments/utf8-text-buffer.laju), [decimal formatter](../bootstrap/experiments/json-i32-writer.laju), [trie index](../examples/numeric-inventory-trie/inventory-index.laju), [numeric codec](../examples/numeric-inventory-facade/inventory-codec.laju), [output staging](../examples/numeric-inventory-trie/inventory-stage.laju), [stdin/stdout](../examples/numeric-inventory-facade/inventory-stdio.laju), [scalar facade](../examples/numeric-inventory-facade/inventory-facade.laju), and [seven-line main](../examples/numeric-inventory-facade/main.laju) in that order.

Combined input SHA-256: `42511f7775a74e52e82e30362ca94964c821bbfba305ef92034ded1c58e18af3`. Observed Linux ELF SHA-256: `47b72b1a6778cc1d588ece5e9811c38306de9345e7549060aec84260d580fa17`. This is source-only, not an independently importable package or a production executable.
