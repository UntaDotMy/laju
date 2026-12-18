# Experimental direct call layout

The separate `bootstrap/stage0-rel32-layout.laju` proof consumes
typed fixture records and closed 27-byte SysV x86-64 bodies. It does
not parse source, infer types, accept arbitrary instructions, write
an ELF, or build Stage1. The canonical compiler does not use this
experimental layout adapter.

Input is an eight-byte header (`LCF1`, count 1–32, version 1, two
reserved zero bytes), eight bytes per declaration and one 27-byte
body per declaration. A row holds the nonzero declaration ID,
signature tag, base-result byte, owner ID, 16-bit little-endian
displacement-field offset, callee ID and expected signature tag.
Only tag 1, `i32(i32)`, is accepted. The fixed body returns its
declared Boolean-like base value for nonpositive input; otherwise it
calls the declared target with input minus one. Source, scratch and
output buffers must be disjoint.

Before committing any output, Laju validates the complete body
template, unique IDs, call owner, signature and resolved target. The
patch is a signed 32-bit displacement from the next instruction,
calculated in a wider integer and encoded little-endian. A target
can be earlier, later or the same declaration; no declaration order
is imposed. The proof does not calculate a run-time recursion depth
bound. See [Intel's CALL specification](https://intel.github.io/SDM/instruction/CALL.html)
and the [AMD64 ABI](https://gitlab.com/x86-psABIs/x86-64-ABI/-/blob/master/x86-64-ABI/low-level-sys-info.tex).

On Linux x86-64, a development replay matched all five complete
code images to independent GNU assembler output, including forward
and reversed order, mutual recursion and a self-call. Native callers
tested 400 small inputs. A further 167 malformed records and two
short capacities left output untouched; 72 separate arithmetic tests
covered the signed displacement endpoints. These results validate a
fixed address-layout demonstrator, not recursive Laju source
compilation, a generalized linker, or support for other hosts.

With an already approved development builder, build the separate
`compile-stage0-stdio` harness for this source. The following
read-only code-byte check sends an explicit two-row fixture. It
does not execute the result. Replace the external path with the
locally generated experimental executable.

```bash
python3 - /path/to/development-rel32-adapter <<'PY'
import hashlib, struct, subprocess, sys
body = bytes.fromhex("85ff7e1183ef014883ec08e8000000004883c408c3b800000000c3")
rows = [(19,1,213), (213,0,19)]
meta = b"".join(struct.pack("<BBBBHBB", key,1,base,key,27*i+12,target,1)
                for i,(key,base,target) in enumerate(rows))
data = b"".join(body[:22]+bytes([base])+body[23:] for _,base,_ in rows)
p = subprocess.run([sys.argv[1]], input=b"LCF1"+bytes([2,1,0,0])+meta+data,
                   capture_output=True, check=True, timeout=10)
if p.stderr or hashlib.sha256(p.stdout).hexdigest() != "ea49a00a747cf749600d6b9b3cb0439216dbab6b5d0bd22228f4bf606af188e6":
    raise SystemExit("unexpected code bytes")
PY
```
