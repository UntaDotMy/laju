# INV-CSV v1: named-file corpus candidate

Data only. No matched release projects or native results are claimed. The corpus covers the [CSV benchmark](../../docs/benchmarks.md#first-production-release-benchmark-gate) on Linux x86-64 and Windows x64 after independent parity review. It is not the [persistent inventory workflow](../../tests/inventory-workflow/README.md) for `add`, `find`, the browser, Android or native journal restoration. All inputs are synthetic under the repository [MIT license](../../LICENSE).

## Contract shared by both arms

The comparison starts from the ordinary-file behavior of the pinned [Laju experiment](https://api.github.com/repositories/1498390192/contents/examples/inventory-named-linux-experiment.laju?ref=177a2a33d91f118939c41112973f1f0a06ca8ac8). Its published source has unbound host calls, and the historical Rust source and large fixture bytes are not part of it. This is a new corpus, not a replay or timing of the historical experiment. It is deliberately narrower than [RFC 4180](https://www.rfc-editor.org/rfc/rfc4180.html); do not substitute a general CSV parser that changes acceptance.

- Use exactly `--file PATH` on a stable regular file and binary I/O. A missing path or a file above 4,194,304 bytes fails with the I/O error, even with usable stdin; never fall back to stdin. For an untimed second run of `lf-mixed`, `empty` and `missing-file`, feed the pinned conflicting stdin bytes below, then close it. For all other trials stdin is empty. Also replay `lf-mixed` untimed at a path containing a space and non-ASCII character; only the path changes.
- Require the exact ASCII header `sku,delta` followed by LF or CRLF. Then allow zero to 100,000 two-field records. A SKU is 1–16 bytes from `[A-Z0-9_-]`. Delta is ASCII digits, optionally preceded by one `+` or `-`, in `[-1000000,1000000]`; leading zeros are allowed. Data records may end in LF or CRLF, mixed in one file, or at EOF after a complete final record. Bare CR, empty fields/rows, quoting, NUL and extra fields are invalid. Never normalize corpus bytes by reading text lines first.
- Check the signed i32 running sum after each record. Malformed syntax, then magnitude, then the row-count cap, then total overflow are the order of checks for an otherwise successfully read row. The parser refusals and both tested transport refusals publish no stdout summary. Success exits 0 with `count,total` plus one LF on stdout and empty stderr. Parser refusals exit 2; missing/above-cap exits 3. Compare output/error as exact bytes, including LF on Windows. This does not claim universal file semantics, a new error for arbitrary OS failures, pipe throughput or crash recovery.

The only timing candidates here are `lf-mixed` (short file) and `large-100k` (varied SKUs/deltas and periodic CRLF). The remaining cases are untimed correctness checks. `crlf-8192` places CR at zero-based byte 8,191 and LF at 8,192 to exercise a split when the buffer is the historical 8 KiB; implementations may use other buffer sizes. The two file-cap cases deliberately use a long zero delta to keep the numeric and row limits separate.

## Pinned bytes and outputs

The following manifest is `laju.inv-csv/v1`. Each row is `[id, raw ASCII bytes or named recipe, byte count, sha256, exit, stdout, stderr key]`. Null input is an absent file, not empty content. An empty stderr key means zero bytes. The byte lengths and hashes describe the **materialized** inputs, not Markdown.

```json
{
  "schema": "laju.inv-csv/v1",
  "stdin_control_cases": ["lf-mixed","empty","missing-file"],
  "stdin_control": ["sku,delta\nOTHER,99\n", 19, "ccbdee54c0e3609d0b5c584cd7e2a05bd34d58064d4c33eb7ab63bfc8805be46"],
  "stderr": {"format":"inventory: invalid CSV record or header\n","range":"inventory: delta outside -1000000..1000000\n","total":"inventory: running total overflows i32\n","rows":"inventory: more than 100000 records\n","io":"inventory: I/O error\n"},
  "cases": [
    ["header-only","sku,delta\n",10,"f8419ec572f923aaf9e56b8604e7fbf86ba8743c0c430ce454dfba54a7d79257",0,"0,0\n",""],
    ["lf-mixed","sku,delta\nTEH,7\nKOP,-19\nGUL,+12\nTEH,0004\n_0,-0\nBAG-1,1\n",55,"4ed9118f572e9c6226b0d7219ba45eda704f188493c8a121a180b658167528c1",0,"6,5\n",""],
    ["crlf-eof","sku,delta\r\nTEH,7\r\nKOP,-19\r\nTEH,12\r\nNA_1,-0",42,"88bcb507478622e43b899d2bc4ece91d0d4979845bdaaba3ed45f54ae6ac2c25",0,"4,0\n",""],
    ["sku-delta-bounds","sku,delta\nABCDEFGHIJKLMNOP,+1000000\n_0,-1000000\n",48,"1aecbb0f6ae9c506f04b89a4d72831126868c3fc6dce4899a16588c3488b06af",0,"2,0\n",""],
    ["crlf-8192","@crlf-8192",8197,"0b590f4a72ea691dabaf17a73b725a1d37ad10f00dd86c026101df25f86f579d",0,"1024,-2\n",""],
    ["i32-max","@i32-max",25786,"8e5c6ec36b6d6cf004314db0d49136cf141419d77755caf6ba59e2c99b0674f0",0,"2148,2147483647\n",""],
    ["i32-min","@i32-min",27934,"7ca2e7f962727b8d4eab90fa39e2abc3654fb3f0ae6f9cc283bf12e0daf5f39b",0,"2148,-2147483648\n",""],
    ["large-100k","@large-100k",1351689,"62da5a9283b38dd50a9a453bc0f2de21bfad8efae908927dbcd9efafacfa1cd5",0,"100000,2806\n",""],
    ["file-at-cap","@file-at-cap",4194304,"a22ef5ea86263ee1524c9bbcf066e5ac9d659fee9159b95a8f9fae98d68683a5",0,"1,0\n",""],
    ["empty","",0,"e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",2,"","format"],
    ["bad-header","SKU,delta\nA,0\n",14,"3ae52d65f1c2629fb63786d159080f171feba29d8c70cdf6878c285f25123cc3",2,"","format"],
    ["header-no-eol","sku,delta",9,"40182a3759aa41b8dba81ccda4418a8447a5d3122b048d7078ae97d5b6e15557",2,"","format"],
    ["blank-line","sku,delta\nA,1\n\n",15,"9f5df12e69a2744ffd32a5e599861e72bc593a32ba024d3f6008f2f6558147ad",2,"","format"],
    ["empty-sku","sku,delta\n,1\n",13,"c94e6528dfe8836670eb39d6d673c6f85c12001e561765c25aaeadd2d1d6527a",2,"","format"],
    ["long-sku","sku,delta\nABCDEFGHIJKLMNOPQ,1\n",30,"c7e1f0fa34c5dfce09c21cd898d7d0d18fc42df2c0ccc650b864054ffa798838",2,"","format"],
    ["quoted-sku","sku,delta\n\"ABC\",1\n",18,"e6afec0787da9c8f413db28dec17a84edc8addb6951eddb40d56e089af1b398a",2,"","format"],
    ["missing-delta","sku,delta\nA,+\n",14,"58f4d96ad2194203de85cc900e4cf6b4aedaa32f5f9fe11c914fd517a1354dc6",2,"","format"],
    ["nul-in-delta","sku,delta\nA,1\u0000\n",15,"b736e02bd3529da61b4e49d44e8e80c639e3322b1fb56d151fb7379f73c649eb",2,"","format"],
    ["bare-cr","sku,delta\nA,7\r",14,"9cb297af5ebf2af68db8e97e39a5976c3dd72b3fd1337678c0cec1a9fd9ed54e",2,"","format"],
    ["positive-range","sku,delta\nA,1000001\n",20,"d9472bf84c66a9e4e06883fe8b6b6444ff6b3526c100ad04bb98ded655d7d8fd",2,"","range"],
    ["negative-range","sku,delta\nA,-1000001\n",21,"d3ad17ff984524643994d6c1ea50b63a8e614250379ae1afb4601968a3f88cdd",2,"","range"],
    ["format-before-range","sku,delta\nA,+1000001X\n",22,"071bf66c7811802423580067a4821ad8b7fc75c4910ae7573d4dbc08e8653fdc",2,"","format"],
    ["i32-over","@i32-over",25799,"8ae6baf766133c75173640fba4aa254b56cc46e0d11dce59cfc61699a287a464",2,"","total"],
    ["i32-under","@i32-under",27947,"63890f3b801174aca0f184356ad37ae2b1a9d8cdc4c916243f84555c68914606",2,"","total"],
    ["large-too-many","@large-too-many",1351695,"f9a6cbf391e6107c8a4814c67b5c0522e05c6e26681bf6838a5a19a6d93a7db2",2,"","rows"],
    ["file-over-cap","@file-over-cap",4194305,"1db67772468dd823b0f6a41b33eb0db5473652d5f73d5d8d00d50d748a61f7bd",3,"","io"],
    ["missing-file",null,null,null,3,"","io"]
  ]
}
```

## Offline preflight and optional materialization

From the checkout root, run the shell block with Python 3.9+ and only its standard library. By default it verifies all identities in memory and writes nothing. To stage files before a run, set `LAJU_CSV_OUT` to a new authorized scratch directory; the block refuses any existing output directory. `cases.json` reports expectations, not observed behavior. The helper never invokes a compiler or app; neither fixture preparation nor hashing is timed.

```sh
python3 - <<'PY'
import hashlib
import json
import os
import re
from pathlib import Path

H = b"sku,delta\n"
NAMES = ("TEH", "KOP", "GUL", "MUG", "PEN", "BAG", "SUS", "COK")
CAP = 4 * 1024 * 1024

def fixture(spec):
    if spec is None:
        return None
    if not spec.startswith("@"):
        return spec.encode("ascii")
    if spec == "@crlf-8192":
        return H + b"PAD,000\n" * 1022 + b"B,000\r\nX,-2"
    if spec in ("@i32-max", "@i32-over"):
        b = H + b"BOX,1000000\n" * 2147 + b"LAST,483647\n"
        return b if spec == "@i32-max" else b + b"END,1\nEND,-1\n"
    if spec in ("@i32-min", "@i32-under"):
        b = H + b"BOX,-1000000\n" * 2147 + b"LAST,-483648\n"
        return b if spec == "@i32-min" else b + b"END,-1\nEND,1\n"
    if spec in ("@large-100k", "@large-too-many"):
        b = bytearray(H)
        for i in range(100000):
            sku = f"{NAMES[(i // 32) % 8]}-{(137 * i + 19) % 8192:04d}"
            delta = ((i * 7919 + 17) % 2001) - 1000
            eol = "\r\n" if i % 8 == 3 else "\n"
            b.extend(f"{sku},{delta}{eol}".encode("ascii"))
        if spec == "@large-too-many":
            b.extend(b"END,0\n")
        return bytes(b)
    if spec in ("@file-at-cap", "@file-over-cap"):
        zeros = CAP - len(H) - len(b"A,\n") + int(spec == "@file-over-cap")
        return H + b"A," + b"0" * zeros + b"\n"
    raise ValueError(f"unknown fixture recipe: {spec}")

doc = Path("benchmarks/inventory-csv/README.md").read_text(encoding="utf-8")
cfg = json.loads(doc.split("```json\n", 1)[1].split("\n```", 1)[0])
if cfg["schema"] != "laju.inv-csv/v1":
    raise SystemExit("unexpected corpus schema")

def sha(buf):
    return hashlib.sha256(buf).hexdigest()

ctrl, ctrl_len, ctrl_sha = cfg["stdin_control"]
stdin = ctrl.encode("ascii")
if len(stdin) != ctrl_len or sha(stdin) != ctrl_sha:
    raise SystemExit("conflicting stdin identity mismatch")
ready = {}
for case, spec, size, digest, code, stdout, err in cfg["cases"]:
    if not re.fullmatch(r"[a-z][a-z0-9-]*", case) or case in ready:
        raise SystemExit(f"duplicate or unsafe case id: {case}")
    data = fixture(spec)
    if data is None:
        if (size, digest, code, stdout, err) != (None, None, 3, "", "io"):
            raise SystemExit(f"invalid absent-file case: {case}")
    elif len(data) != size or sha(data) != digest:
        raise SystemExit(f"input identity mismatch: {case}")
    want_err = b"" if not err else cfg["stderr"][err].encode("ascii")
    want_out = stdout.encode("ascii")
    statuses = {"": 0, "format": 2, "range": 2, "total": 2, "rows": 2, "io": 3}
    if code != statuses[err] or (code == 0) != bool(want_out):
        raise SystemExit(f"invalid expected result: {case}")
    ready[case] = (data, {
        "path": case + ".csv", "present": data is not None, "input_sha256": digest,
        "input_bytes": size, "exit": code, "stdout_hex": want_out.hex(),
        "stderr_hex": want_err.hex(),
    })
if len(ready) != 27 or cfg["stdin_control_cases"] != ["lf-mixed", "empty", "missing-file"]:
    raise SystemExit("unexpected v1 case roster or stdin controls")
if any(case not in ready for case in cfg["stdin_control_cases"]):
    raise SystemExit("stdin control names an unknown case")
out_name = os.environ.get("LAJU_CSV_OUT")
if out_name:
    out = Path(out_name)
    out.mkdir(exist_ok=False)
    for data, record in ready.values():
        if data is not None:
            with (out / record["path"]).open("xb") as f:
                f.write(data)
    (out / "conflicting.stdin").write_bytes(stdin)
    (out / "cases.json").write_bytes((json.dumps({
        "schema": cfg["schema"], "stdin_control_sha256": ctrl_sha,
        "stdin_control_cases": cfg["stdin_control_cases"],
        "cases": {case: record for case, (_, record) in ready.items()},
    }, indent=2) + "\n").encode("ascii"))
print(f"{len(ready)} named-file cases verified; no compiler or app ran.")
PY
```

Before a qualified run, build the same approved app/adapter behavior from locked release sources in both arms on each host, replay all 27 rows and the transport controls, and retain observed stdout/stderr/status hashes separately from this manifest. An absent Rust baseline, failure to compile a Laju app, or a mismatched case blocks the pair. This fixture by itself is neither correctness evidence for either implementation nor a Rust performance result.
