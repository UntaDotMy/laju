# Laju numeric inventory sample (experimental Linux profile)

This is a real native Laju stdin-to-stdout program: fold signed quantity
deltas by integer part ID, then emit a signed-key-sorted snapshot. It is
not the earlier SKU parser, not a general CSV reader, and not a reference
for ordering between stock events from different sources. Only synthetic
examples are in this proof.

```text
$ printf '42,12\n-3,9\n42,-4\n7,0\n-3,-2\n' | ./inventory-id.elf
-3,7
7,0
42,8
```

The input contains two updates to ID 42, two to ID -3, and a zero update
to ID 7. Zero and negative final quantities are kept. A business rule
prohibiting negative stock would be an additional application policy.

## Wire contract

- Each nonempty record is exactly `id,delta` in ASCII; IDs and deltas are
  signed 32-bit decimal integers in canonical form: `0` or an optional
  single minus followed by a nonzero digit and zero or more digits.
  Reject plus, negative zero, leading zeroes, whitespace, non-ASCII,
  extra columns, and blank records. No header or quoted values.
- LF separates records; one terminal LF is optional. No CR/CRLF.
  Zero input bytes yields a zero-byte summary. Each output record is
  canonical `id,total\n`, sorted in ascending **signed** ID order.
- Input is blocking and scanned through EOF before parsing, up to 65,536
  bytes. It accepts at most 4,096 records and 1,024 distinct IDs. Updating
  an existing ID is valid at exact distinct-ID capacity. The output is
  bounded to 24,576 bytes (1,024 × up to 24 bytes including comma/LF).
- Each total must remain in i32 after **every** record, not just at EOF.
  An overflowing intermediate total fails even if a later record could
  cancel it. The absolute magnitude of i32 MIN is never formed inside
  an i32. This follows the behavior of [Rust's checked signed
  addition](https://doc.rust-lang.org/std/primitive.i32.html#method.checked_add)
  as a contract reference only; no Rust counterpart ran for this proof.

| Exit | Meaning |
| --- | --- |
| 0 | Exact snapshot was flushed, possibly empty |
| 65 | Malformed record or non-canonical number |
| 66 | Byte, record-count or distinct-ID cap exceeded |
| 67 | Decimal field outside i32 or an intermediate total overflows |
| 70 | Unexpected internal workspace/formatting status (not an input case) |
| 74 | Input or output I/O error returned by the tested buffered runtime |

Input byte-cap and input I/O errors are determined before row parsing; the
parser checks record count before a new record, then fields left-to-right.
An out-of-range numeric field is a 67 even if a later byte in the same row
would lead to a delimiter error. A valid row's checked total is computed
before it is saved. All input, format and capacity failures yield no
stdout bytes even if the earlier rows would fill multiple output buffers.
That is not a transaction on output I/O: after output starts, an OS failure
can leave a partial write; a closed peer can also terminate the process
with Linux's default SIGPIPE. See Linux [read(2)](https://man7.org/linux/man-pages/man2/read.2.html)
and [write(2)](https://man7.org/linux/man-pages/man2/write.2.html).

## What the application reuses

[inventory-fold.laju](../examples/numeric-inventory/inventory-fold.laju) has the record format, checked aggregation and snapshot serialization; [main.laju](../examples/numeric-inventory/main.laju) binds buffered Linux stdin/stdout.
The executable includes the exact frozen i32 vector byte helpers, ordered
i32 table, UTF-8/text helpers, and canonical i32 formatter, in that build
order. It does not implement another collection or decimal writer. It
uses the table's real init/get/upsert calls, then walks the validated
private sorted backing once because this prototype does not expose a
typed iterator. It initializes the formatter for each next suffix
(with zero used prefix), calls the checked public experimental formatter,
and does not rewrite the previously staged output.

Today the proof has fixed byte regions, manual descriptor-field offsets,
status codes, an explicit result slot and a source-concatenation build.
These are actual application code, not omitted boilerplate. A practical
future app API needs typed module imports, validated input/output slices,
`Result`, a checked arithmetic helper, and an ordered iterator rather
than exposing the backing layout. No line-count or unimplemented API
claim follows from this fixture.

The core fold does not invoke OS I/O, allocate, or mutate the source input
region. This single-thread/single-process sample reserves the compiler's
128 KiB static workspace; input, output stage and table occupy disjoint
ranges. The ELF's separate 16 KiB runtime I/O state is also non-executable
zero-fill storage. The executable depends on Linux x86-64 syscalls; it
contains no ELF PT_INTERP or PT_DYNAMIC and has no external library
dependency at run time. These are storage/structure facts, not RAM use.

For B input bytes, R records and K distinct keys, input and serialization
cost O(B+K) for this bounded fixed-width format. Table validation is O(K)
on every get/upsert, followed by O(log K) search and O(K) worst-case sorted
tail movement on a new key. Overall worst case is O(B+R·K+K), not an
amortized hash-map guarantee. Publishing starts only after the full result
is built and error-free. The sample is not streaming results.

## Replay

The experimental workspace compiler assembled the following audited Laju sources in this exact order. The proofs do not yet have imports in this compiler profile, so this is a source concatenation, not a project-build benchmark:

1. [i32 vector byte helpers](../bootstrap/experiments/vector-i32.laju)
2. [Ordered i32 table](../bootstrap/experiments/ordered-i32-table.laju)
3. [Strict UTF-8](../bootstrap/experiments/utf8-first-error.laju)
4. [UTF-8 text buffer](../bootstrap/experiments/utf8-text-buffer.laju)
5. [Canonical i32 formatter](../bootstrap/experiments/json-i32-writer.laju)
6. [Inventory fold](../examples/numeric-inventory/inventory-fold.laju)
7. [Stdin/stdout entry](../examples/numeric-inventory/main.laju)

The concatenated source SHA-256 is `c61d745b9ee78ba5531eab55fb25cac12858352621afe28120c44a067d47e46e`. The Linux 18,410-byte executable has SHA-256 `fe50d2a1614ce8d7d11cd1ee33b09a4f330921c192d2742e7b6879a5ed579d3b`. The private compiler, built executable and local harness are not included in this source-only proof.

The independent Python oracle uses decimal integer conversion, an
unbounded integer intermediate checked against i32 limits, a dict, and
sorting. It compares exact status, stdout and empty stderr for 2,742
native corpus inputs (1,210 success; 1,308 malformed; 4 cap; 220 overflow).
It also runs 70 fragmented pipe probes; checks that a >4 KiB eventual
snapshot emits nothing while stdin remains open and a late invalid row
is rejected; verifies 1 stdin error and 4 output-error/control cases.
The full case yields exactly 24,576 bytes of output from all 1,024 keys.
Three fresh scratch rebuilds using the pinned local compiler reproduce
the same actual binary per verifier run. Two verification calls produce
byte-identical reports. An independent reviewer rebuilt the ELF and passed
1,650 additional exact Linux runs, including overflow, output capacity,
ordering, and absence of partial stdout on late input failure. Not independent hosts; no Rust timing,
performance or binary-size comparison; no Windows or production claim.
