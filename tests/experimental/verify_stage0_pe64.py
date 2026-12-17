#!/usr/bin/env python3
"""Exercise the opt-in PE emitter through the native experimental seed on Linux.

Use the supplied trusted development seed, not a release download. The test
does not interpret Laju source or execute PE on Linux.
"""
import argparse
import hashlib
import os
from pathlib import Path
import platform
import struct
import subprocess
import tempfile

ROOT = Path(__file__).resolve().parents[2]
EXIT_42_PE = "c7f94f3f95aa2933ab9c540cca1cd114efc0f453f3e3feda75b4e8bb77a429c3"
EXIT_41_PE = "31fe08b3e1b007b8d5f2b554d60b2181ebb57080efc78365c5a8e9f98fef5ba5"
EXIT_42_ELF = "de7c40a2373b1f7e6c4a42113cea1a4c3d2f19aabd9ce559cb535c70e0453179"
EXIT_41_ELF = "7912cfc9405cb1a1167bff0ba9c1166457576ac395421a779165a687f56a8c52"
SIZE = 3072
STATUS_OFFSET = 0x405


def sha(data):
    return hashlib.sha256(data).hexdigest()


def run(args, cwd, stdin=b"", status=0):
    result = subprocess.run(args, cwd=cwd, input=stdin, capture_output=True, timeout=15,
                            env={"PATH": os.defpath, "LC_ALL": "C", "TZ": "UTC"})
    assert result.returncode == status and result.stderr == b"", (
        args, result.returncode, result.stderr[:1000])
    return result.stdout


def src(status):
    return f"fn main() i32 {{ return {status}; }}\n".encode()


def probe_source(source, size, expected, status=0):
    # Compile and execute this Laju caller with the seed. Check the whole
    # buffer on error, the exact interior and untouched suffix on success.
    serialized = ("90," * (size - 1)) + "90"
    check = ""
    if expected == SIZE:
        check = (f"if out[0] != 77 || out[1] != 90 || out[{STATUS_OFFSET}] != {status}"
                 " || out[3071] != 0 {return 3;}")
    lower = 0 if expected < 0 else expected
    return f'''
fn main() i32 {{
    var out:[u8;{size}] = [{serialized}];
    let actual:i32 = compile_standalone_pe64("{source}", &mut out);
    if actual != {expected} {{return 1;}}
    {check}
    var index:usize = {lower};
    while index < {size} {{
        if out[index] != 90 {{return 2;}}
        index = index + 1;
    }}
    return 0;
}}
'''.encode()


def verify(seed):
    elf_source = (ROOT / "bootstrap/stage0.laju").read_bytes()
    writer = (ROOT / "src/compiler/executable_pe64.laju").read_bytes()
    entry = (ROOT / "bootstrap/stage0-pe64.laju").read_bytes()
    unit = b"\n".join((elf_source, writer, entry))
    # The out-of-tree seed's stdio adapter binds compile_standalone by name.
    # Select the PE API at the adapter boundary only; the actual source parser
    # and writer are unchanged. The Linux entry still exists in the PE build.
    signature = b"pub fn compile_standalone("
    assert unit.count(signature) == 1
    pe_source = unit.replace(signature, b"pub fn compile_standalone_elf(") + b"""
pub fn compile_standalone(source: &[u8], scratch: &mut [u8], out: &mut [u8]) i32 {
    return compile_standalone_pe64(source, out);
}
"""

    with tempfile.TemporaryDirectory(prefix="laju-stage0-pe64-") as tmp:
        root = Path(tmp)

        def build(name, source, mode):
            directory = root / name
            directory.mkdir()
            (directory / "input.laju").write_bytes(source)
            result = run([seed, mode, "input.laju", "-o", "stage.elf"], directory)
            image = directory / "stage.elf"
            assert result == b"" and image.read_bytes().startswith(b"\x7fELF")
            return image

        linux = build("linux", elf_source, "compile-stage0-stdio")
        pe = build("pe64", pe_source, "compile-stage0-stdio")
        pe_again = build("clean-repeat", pe_source, "compile-stage0-stdio")
        assert pe.read_bytes() == pe_again.read_bytes()
        print(f"source unit SHA-256: {sha(pe_source)}")
        print(f"native Linux PE emitter SHA-256: {sha(pe.read_bytes())}")

        for status, name, digest in ((42, "tests/exit42.laju", EXIT_42_ELF),
                                      (41, "tests/canary/return41.laju", EXIT_41_ELF)):
            image = run([linux], root, (ROOT / name).read_bytes())
            assert len(image) == 132 and sha(image) == digest
            case = root / f"linux-exit-{status}"
            case.write_bytes(image)
            case.chmod(0o700)
            assert run([case], root, status=status) == b""

        controlled = run([pe], root, src(42))
        assert sha(controlled) == EXIT_42_PE
        assert sha(run([pe], root, src(41))) == EXIT_41_PE
        for status in range(256):
            data = run([pe], root, src(status))
            assert len(data) == SIZE and data == run([pe_again], root, src(status))
            assert data[:STATUS_OFFSET] == controlled[:STATUS_OFFSET]
            assert data[STATUS_OFFSET+4:] == controlled[STATUS_OFFSET+4:]
            assert struct.unpack_from("<I", data, STATUS_OFFSET) == (status,)

        # Flexible source formatting, a decoy literal in a comment, and
        # input length at the exact 64 KiB bound.
        valid = (b"\t// return 255;\r\nfn // word\r\nmain ( ) i32 {\r\nreturn"
                 b" // return 41;\n00042 ; }\n// trailing space")
        assert run([pe], root, valid) == controlled
        exact = src(42) + b" " * (65536 - len(src(42)))
        assert run([pe], root, exact) == controlled
        invalid = [
            b"", b"fn other() i32 { return 42; }", b"fn main() i64 {return 42;}",
            b"fn main(x:i32) i32 { return 42; }", b"fn main() i32 {return;}",
            b"fn main() i32 {return 42}", b"fn main() i32 {return 42;",
            b"fn main() i32 {return -1;}", b"fn main() i32 {return true;}",
            b"fn main() i32 {return (42);}", b"fn main() i32 {return 40+2;}",
            b"fn main() i32 {return 0x2a;}", b"fn main() i32 {return 4_2;}",
            b"fn main() i32 {return 42i32;}", b"fn main() i32 {let x:i32=42;return x;}",
            src(256), src(2147483647), src(2147483648), src("9" * 512),
            src(42) + src(41), src(42) + b" trailing", src(42) + b"\x00",
            b"fn helper() i32 { return 1; } " + src(42), exact + b" ",
        ]
        for source in invalid:
            assert run([pe], root, source, status=65) == b""
            assert run([pe_again], root, source, status=65) == b""

        cases = (
            ("fn main() i32 {return 42;}", SIZE - 1, -1, 0),
            ("fn main() i32 {return 0;}", SIZE, SIZE, 0),
            ("fn main() i32 {return 255;}", SIZE + 19, SIZE, 255),
            ("fn main() i32 {return 256;}", SIZE + 19, -1, 0),
            ("fn main() i32 {return 42;} trailing", SIZE + 19, -1, 0),
            ("fn main() i32 {return 2147483648;}", SIZE + 19, -1, 0),
        )
        for i, case in enumerate(cases):
            caller = build(f"caller-{i}", unit + probe_source(*case), "compile")
            assert run([caller], root) == b""

        for status in (0, 1, 41, 42, 255):
            print(f"generated PE exit {status}: {sha(run([pe], root, src(status)))}")
        print(f"PASS: 256 statuses twice, {len(invalid)} rejections twice, "
              f"{len(cases)} native buffer checks, 2 exact native Linux canaries")


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("seed", type=Path, help="trusted native experimental seed executable")
    options = parser.parse_args()
    if (platform.system(), platform.machine()) != ("Linux", "x86_64"):
        parser.error("this development replay needs a Linux x86_64 host")
    verify(options.seed.resolve(strict=True))
