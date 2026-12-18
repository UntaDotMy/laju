# One RFC 8259 string token into a bounded caller buffer — Linux experiment

[Laju source](../bootstrap/experiments/json-string-writer.laju), using the exact earlier [UTF-8 validator](library-utf8-first-error-proof.md) and [text-buffer descriptor helpers](library-utf8-append-proof.md). Future JSON writer applications can call this primitive for a name or string value and provide the remaining punctuation from their own syntax layer. It does not generate a full object/tree, provide a reader, serialize numbers, impose key policies, write to a file/socket, or touch any filepath. It is not a released standard library or direct evidence of Windows support.

## API and exact escaping

`json_append_string(desc:i32) i32`: the immutable workspace descriptor is the same five little-endian signed i32 fields as the experimental text buffer: destination base, already used length, reserved destination capacity, source base, source length. All live in the bounded 131,072-byte workspace. Return the new used byte count; the caller updates its own length after success. The existing used prefix must already be valid UTF-8; it is not required to be a complete JSON value (e.g. it may contain `{"name":`). Source is a raw UTF-8 string value, not pre-escaped JSON syntax. Empty source writes two quotes. Valid source scalars survive exactly after JSON decoding (including NUL, allowed noncharacters and BOM-as-data).

The writer uses [RFC 8259 §§7, 8.1](https://www.rfc-editor.org/rfc/rfc8259.html#section-7):
- Surround with ASCII double quotes, escape quote and backslash as `\"` and `\\`. Backspace, tab, LF, form feed and CR use `\b \t \n \f \r`.
- Other ASCII C0 use four lowercase hex digits (`\u00xx`). Forward slash is preserved. Other UTF-8 is preserved, not normalized or ASCII-transliterated. U+2028/U+2029 remain raw UTF-8. **This is JSON string syntax, not HTML/JavaScript context escaping**: callers embedding JSON in another language need the enclosing context's escaping policy.
- A malformed/truncated/overlong UTF-8 sequence never produces replacement characters or escapes. Reject before writing. No unpaired surrogate is emitted by this UTF-8 profile.

## Preflight and mutation guarantees

Return status order: `-1` the 20-byte descriptor is not wholly inside the workspace, `-2` invalid span/used, `-3` overlap among full destination reservation, source, or descriptor, `-5` invalid existing UTF-8 prefix, `<=-6` malformed source (relative first bad source sequence byte is `-status-6`), then `-4` insufficient space for exact escaped token. Empty spans are disjoint; adjacent half-open nonempty spans are allowed. This is not the raw text buffer's validation order, because a valid source must be measured to know the true escaped size. Destination capacity checks use subtraction after nonnegative bound checks. The sizing phase computes the exact byte count, always <=2+6*n with validated n<=131072, before entering the only destination-write path. The return cannot exceed declared capacity or wrap i32. The emit phase appends only the token within the previously verified capacity; existing used bytes, unused suffix, source and metadata stay unchanged. Every negative result leaves the entire workspace unchanged under the stable exclusive-borrow preconditions. No allocations, recursion, syscalls or mutation outside the borrowed output. This is not crash/concurrency/stream atomicity. Time O(existing used bytes+source bytes) worst case, constant extra state; repeated small calls currently revalidate the used prefix.

## Native verification

The batch verification witness was built three times with the exact pinned Linux workspace compiler, checked for identical native x86-64 ELF bytes and separate RX/zero-file non-executable RW mappings, then executed. Python stdlib `json.dumps(ensure_ascii=False)` is an exact-value/escape/count oracle, and `json.loads` decodes each native success again to validate the original scalar string. Its independently maintained memory comparison covers full workspace for substantial valid/invalid canaries, preserving both the destination and neighboring data on all negative outcomes. The second run produced byte-identical evidence.

- **3,630 cases**: 1,512 successful native string tokens, 2,118 rejections (8 descriptor, 7 span/used, 5 overlap, 580 capacity, 276 invalid prefix, 1,242 invalid input).
- **1,112,064 Unicode scalar values**, every scalar in 134 packed strings, plus all ASCII control representations, every possible single octet in several source contexts, U+FEFF/NUL/noncharacters, exact capacity and one less, malformed scalar sequences and late offsets, signed i32 extreme bounds, an adjacent nonoverlapping case, and incremental object tokens with punctuation provided by the caller.
- **183 complete 128 KiB snapshots**. Includes a valid input of 131,052 control bytes with an impossible 786,314-byte escaped requirement and no write, demonstrating nontruncating size math, and exact fit for shorter sixfold-expansion inputs. Also 2,400 deterministic seeded cases and real failed wrapper output at /dev/full (not an I/O path in the library).

| Item | SHA-256 |
|---|---|
| Workspace compiler source | `cc84b17bf2e6a19a6389df1ebdd44200f23fa358177c3a5f77bf4b370b8be0f7` |
| Workspace compiler binary | `808c84ee1862a8e292ea7d5cc709049aa88e150192f2ec57a75cc62e7727f7fe` |
| Reused UTF-8 core | `f352b3d46313f703561f3d486aee76b76adf21b51dc2083435cae0c3daaef4c2` |
| Reused buffer helpers, full frozen source | `434a32d688390c14126e7c50ddd6991e0a8e4d135fef710aa706ff2280f85418` |
| JSON string writer module | `99495e489014b5ff006315b0586d4a51874b23c3bff7f31e175ee306ff9d014e` |
| Combined witness source | `8c04926e70d8a1d3e8d9cb060632e5749c1b0ecc17f007245f5f0ddec8208161` |
| Witness Linux ELF (10,777 B) | `e2b08197edc8f6cf7f5ca22b8482be998f1a2208051e6f77a1c6d377ef826425` |
| Input frames | `41335129c63273b88b6760b41c9c3dce932abd987e634165e202941d436d7144` |
| Observed native bytes | `101a97324f2337b3613ade9ce1994fbfd5175a35c1ef43c90b1df48e6c174f68` |

An independent encoder matched 10,565 exact status and byte outcomes, including 140 full workspace snapshots, and decoded all 1,238 successful native tokens. The source-only proof does not include the private witness or binary. Real package/import boundaries, a typed Span/Result ABI, native Windows testing, and performance qualification remain open.
