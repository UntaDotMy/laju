# Persistent inventory acceptance fixture

One small inventory app, four independent acceptance rows: an Android APK, a
website, and native CLI programs on Windows x64 and Linux x64. The
[shared Laju core](../../examples/inventory-workflow/inventory.laju) and
[ordinary source test](ordinary.laju) are candidate inputs, not working
platform adapters. A source check, an APK file, a Wasm module, a cross-built
executable or a screenshot alone does not pass any row.

## The behavior all four must share

Use a new isolated test store for each case, initialized to the four ASCII
bytes `LI1\n`. Here and below `\n` represents one LF byte, not a backslash.
`add SKU units` adds units to that SKU, even if it already exists.
`find SKU` reports the current total or a miss. The core accepts a
three-letter uppercase ASCII SKU and 1..999 units per add. An accepted
addition returns the new total and an eight-byte journal row: three SKU
bytes, a space, three zero-padded decimal digits and LF. The host must save
those exact bytes before showing success. A missing new store is different
from an existing, truncated or invalid store: never reinitialize the latter.
The sample reads at most 128 rows; a full store remains readable, but a new
add is rejected without changing it. One writer per case; transactional
recovery, concurrent updates, an SQL engine and general inventory management
are outside this fixture. No external database or account is required.

Each line below is `case | session | command | expected display`. On the CLI,
expected display is the exact stdout line, followed by LF, with empty stderr
and exit 0. A normal miss is not an error. On Android and web drive the
visible Add/Search controls; the SKU, quantity or explicit miss must be
visibly equivalent. A successful add shows the balance, not merely the input.
Keep both cases and their order. Start a fresh app process/browser session
when the session number changes, keeping the same store for that case.

```text
A | 1 | find TEH | MISS TEH
A | 1 | add TEH 7 | TEH 7
A | 1 | add KOP 19 | KOP 19
A | 1 | find TEH | TEH 7
A | 2 | find KOP | KOP 19
A | 2 | find GUL | MISS GUL
A | 2 | add TEH 5 | TEH 12
A | 3 | find TEH | TEH 12
A | 3 | find KOP | KOP 19
B | 1 | find PEN | MISS PEN
B | 1 | add PEN 103 | PEN 103
B | 1 | add MUG 2 | MUG 2
B | 1 | find PEN | PEN 103
B | 2 | find MUG | MUG 2
B | 2 | find BAG | MISS BAG
B | 2 | add PEN 112 | PEN 215
B | 3 | find PEN | PEN 215
B | 3 | find MUG | MUG 2
```

Final bytes in order: A = `LI1\nTEH 007\nKOP 019\nTEH 005\n`;
B = `LI1\nPEN 103\nMUG 002\nPEN 112\n` (28 bytes each, no CR or BOM).
In addition to the visible results, compare the stored bytes, using a
read-only export if direct inspection is unavailable. Do not install a
fixture log with the program or use a mock response.

## What is Laju and what is the host?

Both functions must be compiled from the linked Laju source. `stock_find`
validates the entire journal and totals matching rows. `stock_add` validates,
returns that balance after the add, and encodes the row. The adapter may
translate a button press or CLI argument, allocate buffers, present results
and persist bytes; it must not reimplement parsing or balances. Do not pass
off a JavaScript, Kotlin, Rust or host-script implementation as Laju.
For the core-only test, compile the unmodified core and test in one unit
(core first) or link them with the same semantics. Exit 0 is expected only
after all checks. Its fixed input snapshots do **not** test persistence.

## Evidence required for an application pass

- **APK:** build a release APK containing the compiled Laju core and record
  its package/version, target ABI and hash. Install it on an identified
  Android device or emulator and launch its activity. Drive all interactions.
  Force-stop the package and cold-launch it at both session changes; do not
  reinstall or clear app data. Keep the journal in persistent app storage,
  not the cache. Record the UI before and after restart plus a read-only
  journal export. See [Android debugger commands](https://developer.android.com/tools/adb)
  and [app-specific files](https://developer.android.com/training/data-storage/app-specific).
- **Website:** serve the built release assets at one recorded HTTP(S) origin.
  In a real browser, record the loaded Laju-built Wasm and the host calls
  into its exports; run the visible workflow. Fully close the browser and
  reopen the same URL with the same isolated, non-private profile at each
  session change. Store the opaque ASCII journal in origin-persistent
  storage, not just process memory or session storage. No remote fallback,
  prefilled initial state or scripted replacement for the Laju module. See
  [Web Storage](https://html.spec.whatwg.org/multipage/webstorage.html) and
  [WebAssembly JavaScript interface](https://www.w3.org/TR/wasm-js-api-2/).
- **CLI (two separate rows):** build and run the release binary on the named
  Windows x64 and Linux x64 hosts. Invoke a fresh process for *every*
  command with the same scratch store for that case, using binary file I/O.
  Record stdout, stderr and exit codes for all 18 commands per host, plus the
  journal bytes. Windows cross-output inspected only on Linux is not a pass.

Record exact compiler/app sources, flags, native build host and execution
target, artifact names/bytes and hashes, and raw per-case observations.
Report clean release build and test workflow elapsed times separately;
identify installation, launch, restart and UI automation overhead rather
than counting them as compiler time. Measure process-tree RAM separately if
available. Only compare to an identically behaving Rust release on the same
platform; do not infer a speedup or production readiness from this fixture.
The [existing release benchmark workloads](../../docs/benchmarks.md) remain
separate. No Android, browser, Windows or Linux result or timing is claimed here.

### Optional read-back check for the single-writer native adapter

Keep the original journal snapshot, perform the write, flush and close, then
reopen the same store and read its actual bytes into a separate buffer.
Use `stock_confirm_append_readback(before, sku, units, after)` to check the
entire previous prefix and the one proposed row before reporting success.
A mismatch or I/O error leaves the result **unconfirmed**: do not append the
row a second time automatically or assume the previous file is unchanged.
Comparing a self-assembled buffer or rereading the same open handle is not
restart evidence. Matching bytes alone do not prove crash durability.

The standalone [read-back fixture](readback.laju) links with the same Laju
core as the ordinary test in a separate test executable. Its 20 prospective
cases cover a new entry, accumulated balance, the 128th row, stale, altered,
partial, duplicate and invalid journals, and rejected requests. No host
adapter, native execution, concurrent writes or rollback is claimed here.
