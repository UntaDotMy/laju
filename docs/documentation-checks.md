# Check the documentation

From this checkout's root, use Git, a POSIX shell, and Python 3.9 or newer. The check is offline and uses the standard library. It checks local inline Markdown links and heading anchors, the documentation index, coverage rows, the first source fixture and the published exit42 golden digest. It does not test external links, Markdown rendering, the compiler, or CI status.

```sh
python3 - <<'PY'
import hashlib
import re
import subprocess
from collections import Counter
from pathlib import Path
from urllib.parse import unquote

root = Path.cwd().resolve()
files = subprocess.check_output(
    ["git", "ls-files", "-z", "--cached", "--others", "--exclude-standard"]
).decode().split("\0")
pages = {root / f for f in files if f.endswith(".md")}
errors = []
fence_char = chr(96)

def prose(page):
    marker = None
    for line in page.read_text(encoding="utf-8").splitlines():
        fence = re.match(rf"^\s{{0,3}}({fence_char}{{3,}}|~{{3,}})(.*)$", line)
        if fence:
            if marker and fence[1][0] == marker[0] and len(fence[1]) >= len(marker) and not fence[2].strip():
                marker = None
            elif not marker:
                marker = fence[1]
        elif not marker:
            yield line

def anchors(page):
    found = set()
    counts = Counter()
    for line in prose(page):
        heading = re.match(r"^\s{0,3}#{1,6}\s+(.+?)(?:\s+#+)?$", line)
        if heading:
            slug = re.sub(r"[^\w -]", "", heading[1].strip().lower()).replace(" ", "-")
            occurrence = counts[slug]
            counts[slug] += 1
            found.add(f"{slug}-{occurrence}" if occurrence else slug)
    return found

inline = re.compile(r"(?<!!)\[[^\]\n]+\]\(([^()\s]+)\)")
checked = 0
for page in sorted(pages):
    for line in prose(page):
        for raw in inline.findall(line):
            if re.match(r"^[a-zA-Z][a-zA-Z0-9+.-]*:", raw):
                continue
            rel, _, frag = raw.partition("#")
            rel = unquote(rel.split("?", 1)[0])
            dest = ((root / rel.lstrip("/")) if rel.startswith("/") else
                    ((page.parent / rel) if rel else page)).resolve()
            checked += 1
            source = page.relative_to(root)
            if not dest.is_relative_to(root) or not dest.exists():
                errors.append(f"{source}: missing or outside checkout: {raw}")
            elif frag and dest.suffix.lower() == ".md" and unquote(frag) not in anchors(dest):
                errors.append(f"{source}: missing heading anchor: {raw}")

sections = {"tutorials", "how-to-guides", "reference", "explanation"}
if not sections <= anchors(root / "docs/README.md"):
    errors.append("Documentation index is missing a required section")
states = {"Verified check", "Source contract", "Experimental proof", "Planned", "Not available"}
mandatory = {
    "installation", "first-project", "source-reproduction", "language-syntax",
    "types-and-control-flow", "ownership-and-memory", "modules-and-packages",
    "ffi-and-abi", "core-and-stdlib", "cli-and-build", "diagnostics-and-errors",
    "linux-x64", "windows-x64", "additional-platforms-and-gpu", "troubleshooting",
    "upgrades-and-release-notes", "security", "contributing-and-testing",
    "build-provenance-and-bootstrap", "benchmarking", "release-operations",
}
topic_ids = set()
for line in prose(root / "docs/documentation-coverage.md"):
    cells = [part.strip() for part in line.strip("|").split("|")]
    if len(cells) != 4 or not re.fullmatch(r"[a-z][a-z0-9-]+", cells[0]):
        continue
    topic, evidence, status, gate = cells
    if topic in topic_ids or status not in states or not inline.search(evidence) or not gate:
        errors.append(f"Invalid coverage row: {topic}")
    topic_ids.add(topic)
if not mandatory <= topic_ids:
    errors.append(f"Missing coverage topics: {sorted(mandatory - topic_ids)}")

source = (root / "tests/exit42.laju").read_text(encoding="utf-8")
if not re.fullmatch(r"\s*fn main\(\) i32\s*\{\s*return 42;\s*\}\s*", source):
    errors.append("First tutorial fixture no longer matches the expected source")
fence = fence_char * 3
vertical = (root / "docs/vertical-slice.md").read_text(encoding="utf-8")
golden = re.findall(rf"^{fence}text\n([a-f0-9\n]+)\n{fence}$", vertical, re.M)
golden_hex = golden[0].replace("\n", "") if golden else ""
if (len(golden) < 2 or len(golden_hex) != 264 or
        hashlib.sha256(bytes.fromhex(golden_hex)).hexdigest() != golden[1] or
        golden[1] != "de7c40a2373b1f7e6c4a42113cea1a4c3d2f19aabd9ce559cb535c70e0453179"):
    errors.append("Published exit42 byte length or SHA-256 differs from its pinned contract")
if errors:
    raise SystemExit("\n".join(errors))
print(f"Docs: {len(pages)} Markdown files, {checked} local links/anchors, {len(topic_ids)} coverage rows; exit42 source and golden digest verified")
PY
```

Use the [source reproduction recipe](calculator-profile-inputs.md) as a separate check if its pinned Git commits are available. Execute its actual published block under the stated prerequisites. This check does not run arbitrary snippets it encounters or claim a compiler produced the golden bytes.
