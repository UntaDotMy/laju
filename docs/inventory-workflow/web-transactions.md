# Website inventory: staging and commit

Status: proposed source, not an executable website, release, or stable Wasm ABI.
Use the [existing inventory fixture](../../tests/inventory-workflow/README.md) unmodified for acceptance.
The candidate [stage helper](../../examples/inventory-workflow/web-stage.laju) copies
one row produced by [the common core](../../examples/inventory-workflow/inventory.laju)
and returns its proposed balance. It does not own the store or accept raw pointers.
The caller supplies a real nonoverlapping eight-byte slice. On rejection the
caller must ignore its unchanged bytes. Passing slice addresses from JavaScript
without a checked Wasm32 adapter is not supported. An implementation requires
a compiler-emitted module with identified exports and memory, a reviewed
length/bounds and non-aliasing contract, and executed tests for those boundaries.

## Browser host boundary

Use a fresh, non-private browser profile and one HTTP(S) origin per comparison.
Instantiate the exact same-origin release module with valid Wasm MIME before
enabling UI. No network or script substitute if load fails. Initialize the
database and object store through the normal schema upgrade. Store the whole
journal as a raw Uint8Array under a single fixed key; do not preinstall rows.
Read with an exact-key cursor: only a successful cursor request whose result
is null means the record is missing. If a cursor exists, validate its value,
even when undefined. A plain get returning undefined does not distinguish
an absent key from a present undefined value. A failed read, invalid value
or empty buffer must never initialize or overwrite the journal.

For each Add, start one read/write transaction covering the object store.
Read the current journal inside this transaction; in the request success
callback stage synchronously through the compiled Laju export with distinct
owned input and output regions. Reject a bad core result, trap, failed ABI
check, or detached/out-of-range memory without writing. Copy the successful
eight returned bytes before any subsequent module call/grow, append them to
the unchanged prefix, and queue the put while the transaction is active.
Do not await unrelated work inside this callback. Wait for the transaction's
complete event before displaying the saved total. A successful put request
alone is not a commit. If abort/error fires or storage is unavailable, show
failure, never success; do not retry an add automatically. A fresh Find reads
the journal from the store and calls the genuine stock_find. Prevent later
UI callbacks from an old request from overwriting a newer answer (simplest:
one operation at a time on each page). A successfully reopened record is the
claim here, not an unconditional guarantee against eviction or power loss.

## Observer checks for an actual application

Run both full [inventory scenarios](../../tests/inventory-workflow/README.md) through visible Add/Find with
two real browser shutdown/reopen boundaries per case; do not substitute a
page refresh. Compare all 18 visible outcomes and both final 28-byte exports.
Pin browser, OS, profile, origin, compiler, core/module and glue hashes.
Additional browser-host checks, separate from core functional parity:

1. Missing key on first run: Find TEH is a miss, then Add TEH 7 yields TEH 7
   only after complete. A present undefined value, zero-byte buffer, or truncated
   journal is rejected and remains unchanged.
2. In a test-only storage harness abort the real read/write transaction in
   put.onsuccess (before transaction complete). The UI must never report the
   proposed positive total. Reopen the same profile; journal bytes and Find
   are unchanged. Do not add a production hook for this injection.
3. Optional host stress only, not part of the one-writer baseline: open two
   tabs in the same profile; Add TEH 7 and TEH 5. Both committed rows must
   survive; Find after both commits yields TEH 12. Order follows the actual
   read/write transactions, not keypress timestamps.
4. Missing/invalid module: no Add/Find availability or data writes. Retain
   failures, elapsed release build time, browser start time and interaction
   time as separate observations. No website passes on source checks alone.

References: [WebAssembly web API](https://www.w3.org/TR/wasm-web-api-2/),
[WebAssembly JS memory](https://www.w3.org/TR/wasm-js-api-2/#memories),
[IndexedDB transaction lifetime](https://www.w3.org/TR/IndexedDB-3/#transaction-lifetime)
and [transaction scheduling](https://www.w3.org/TR/IndexedDB-3/#transaction-scheduling).
