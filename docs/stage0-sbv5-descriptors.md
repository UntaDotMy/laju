# SBV5 active descriptor growth — gated staged bootstrap evidence

The [experimental frontend](../bootstrap/experiments/scalar-sbv5-frontend.laju)
and [validating backend](../bootstrap/experiments/scalar-sbv5-backend.laju)
extend the descriptor plane of [SBV4](stage0-sbv4-group.md) on Linux
x86-64, not scalar syntax or target code widths. Two clean builds of both Laju components use the
same unchanged frozen seed and workspace-enabled Stage 0. The
front source is 49,531 bytes and its upstream-generated ELF
58,490 bytes; the back source is 24,987 bytes and its upstream
ELF 33,447 bytes. An upstream ELF size is **not** an SBV5 target
or evidence that the staged pipeline compiles its own sources.

## Contract and non-overlap

The wire magic/version `SBV5`/5 admits 1–65 bodies (main plus up
to 64 ordinary helpers). The earlier V1–V4 exact magic/version
pairs still use their original ≤17 bodies, feature restrictions,
and old IR base 33,088. The original 16 scalar slots, 80 cells
per body, 1,000 cells per wire unit, fixed row/ELF widths and
32,768-byte native cap all remain. Upstream seed/code/scratch
limits are unchanged. V5 reuses the 16-byte header, 16-byte
descriptor schema and eight-byte cell format. It transmits no
native offsets or pointers.

The verifier clamps body/row bounds before arithmetic and requires
the exact wire length (maximum 9,056 bytes). Descriptor starts
must equal each previously validated prefix cell count; both
overlapping and skipped rows reject, as do empty/overlong bodies,
wrong arities, byte suffixes and conflicting magic/version.
After declared body count is bounded, the V5 helper descriptor
interval is `[32768,32768+20*h)`. The actual IR base is
`32768+align16(20*h)`, checked after the descriptor end and
before its own workspace ceiling; the input wire and eventual
ELF use bytes below 32,768 only. The same pure base calculation
is used by wire relocation and by final native emission.
Maximum descriptors are 1,280 bytes, with IR at 34,048 and
at most 8,000 IR bytes. Native call ordinals still bind validated
source helpers in declaration order; none can jump outside the
sealed table.

## Native results and hard boundary

Linux verification used the unchanged
[bootstrap workspace patch](../bootstrap/experiments/stage0-byte-workspace.patch),
GNU binutils and an independent C oracle. It rebuilt both exact
components twice in clean directories, compared the actual Laju
frontend wire against an independent typed model, then the whole
native ELF against independently GNU-assembled code and headers,
and ran the result and separate checked C model. No private seed, test
tools, observer, staged wire or binaries are included. `readelf`
confirms RX-only LOAD, PT_NULL and NX stack (see
[ELF gABI program headers](https://gabi.xinuos.com/elf/08-pheader.html)).

- 109 previous V1–V4 complete ELF images remain byte-identical
  on their original wires and when freshly issued in V5 framing;
  all 204 earlier malformed packets are still rejected atomically.
- Nine new GNU/C/native cases: source-ordered 20, 32, 63 and 64
  helper chains with both real signed/group/product outcomes and
  mixed literal/bound-argument calls at high ordinals, plus a
  64-helper output just below the hard size limit. 30 new wire
  and seven source cases reject cleanly with status 65 and no
  output. This includes wrong-version wide packets, 65 ordinary
  helpers, descriptor overlap/holes, oversized counts and a
  well-shaped wire that exceeds the target byte cap.

| Helpers | Measured IR cells | Verified IR interval | Exact ELF bytes | Rows left below hard cap |
|---:|---:|---|---:|---:|
| 20 | 38 | [33,168, 33,472) | 2,329 | 951 |
| 32 | 50 | [33,408, 33,808) | 3,157 | 925 |
| 63 | 81 | [34,032, 34,680) | 5,296 | 858 |
| 64 | 82 | [34,048, 34,704) | 5,365 | 856 |
| 64 | 938 | [34,048, 41,552) | 32,757 | 0 |

The [64-helper example](../tests/workspace/staged-wide-helpers.laju)
emits a 5,365-byte native executable that exits 87. At 64 helpers,
`373 + 37×64 + 32×rows` admits 938 rows. The
unchanged native cap rejects the real 939-row source and a
separately constructed valid-shape 939-row packet, which would
need 32,789 bytes. Positive targets always come from actual
source-produced wire; the model never chooses their running input.

## Actual named source intake with stock gate

A separate private instrumented build keeps the exact V5 admission,
applies no diagnostic cap override, and uses a memory-only cursor
trace with an unreachable packager and independent full LDT1.
The ordinary production-purpose frontend fails silently (status
65 and no output) on each exact named compiler implementation.
Unlike the earlier cap-only diagnostics, the actual stock 64
helper gate really admits these definitions and reaches body IR.

- Exact V5 frontend (20,966 tokens, 65 declarations, 87 children,
  64 helpers) gets to `std` in
  `std::write_stdout_byte_buffered(ws_read(at))` at token 20,897,
  byte 49,331, length 3. Nine locals and 44 draft IR cells were
  built. Exact immutable V4 frontend reaches the same real
  syntax at token 20,887, byte 49,306 with the same 9/44 draft
  state. Neither main nor a complete artifact is emitted.
- Exact V5 backend (10,369 tokens, 22 declarations, 35 children,
  21 helpers) gets to the unsupported computed guard operand
  `read32` at token 10,213, byte 24,584, length 6. Exact V4
  backend (20 helpers) reaches the same grammar gate at token
  10,007, byte 24,071. Both had two locals, 12 draft IR rows.
  Independent seed-built complete LDT1 matched for all four
  inputs. The actual backend source was not rewritten into a
  smaller demonstration or stub to claim its compiler output.

## Variable-size comparison: read-only budget, not emitted code

A separate read-only sizing model reads actual V5 packets and counts
compact lengths of the existing signed native operations.
It preserves the outer ELF/frame byte skeleton, uses one NOP for
zero-effect markers to retain distinct boundaries and leaves
20-byte compares conservative. It is a sizing model, not a
different compiler or an altered target ELF.

| Existing exact target | ELF now | Dry variable-cell estimate | 4-byte cell/end offsets |
|---|---:|---:|---:|
| 20 helpers | 2,329 | 1,723 | 236 B |
| 32 helpers | 3,157 | 2,431 | 332 B |
| 63 helpers | 5,296 | 4,260 | 580 B |
| 64 helpers | 5,365 | 4,319 | 588 B |
| 64 helpers / 938 rows | 32,757 | 15,921 | 4,012 B |

A potential versioned planner would first compute a validated
per-cell and final-boundary offset table, then emit independent
bounded relative fixups from those offsets rather than
`row_index * fixed_width`. At most 1,000 rows +65 endpoints
gives 4,260 bytes; it could be staged after the disjoint 1,280
byte descriptor and 8,000 byte raw cell planes if verified.
The old format and target bytes would remain untouched. The
compact-size model is only evidence of possible space savings
on these measured programs; neither named exact implementation
has a fully admitted body/row count yet. The bigger grammar and
I/O gaps still matter, so there is no self-hosting, Stage 2/3
fixed point, or production/other-platform claim here.
