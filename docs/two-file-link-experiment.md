# Experimental Linux x86-64 two-file link

An isolated build of Laju-written compiler source has parsed and resolved
one explicit named import across two independently opened files, and
emitted an ELF executable making a real x86-64 call to the library.
The [source profile](../bootstrap/stage0-linux-two-file-link.laju) and
[example inputs](../tests/two-file-link/README.md) are published as an
experiment. Its dummy `main` is only an anchor for the private
development build; the tested entry is `link_two_files`.
The development seed and host adapter are not distributed here.
Neither the regular Laju compiler nor Windows supports this profile yet.
This is not a qualified seed, general module system, or production build.

## Bounded source contract

Given `ROOT KEY LIBRARY`, one source is exactly a leading
`use K::H;`, then `fn main() i32 { return K::H(); }`, and end of unit.
The other is exactly `pub fn H() i32 { return -?DECIMAL; }` and end of
unit. Lexical comments and whitespace follow the bounded shared scanner.
The explicit key matches the imported and called module bytes, while
the imported and called symbol tokens match the library definition.
The directory or filename does not implicitly define a module name.
Negative and large positive i32 values compile; values outside 0–255
return status 101 when the executable runs on Linux.

C only opens ordinary stable regular files and transports the result.
The Laju body handles lexing, parsing, resolution, emitting the helper
and call, and selecting the native exit path. The C bridge is not a
shipped runtime, handles only the trusted local path contract, and does
not implement an object linker. The test driver does not create an
output file; stdout contains ELF only after semantic success, and a
failed stdout pipe can terminate with SIGPIPE.

The 159-byte ELF contains one read-execute load segment. Its entry
executes a signed rel32 call to a preceding helper and dispatches its
result, not a root-side baked result. See the [ELF program-header
specification](https://gabi.xinuos.com/elf/08-pheader.html) and [Intel
CALL instruction](https://intel.github.io/SDM/instruction/CALL.html).
These references describe the format and instruction, not the project
test result.

## Linux development evidence

Two privately built executable adapters were identical and passed the
same 582 named pair requests: 563 distinct signed values (all 256
success exit statuses plus 307 boundary and randomized i32 values), 3
independent module/symbol renames, and 16 diagnostic rejections with
no output. The runner checked both native adapter outputs byte-for-byte
and executed each accepted ELF. With root and key fixed, only four
possible bytes, the callee's immediate, differ between accepted values.
Native programs emitted no stdout/stderr. Source inputs were unchanged.

Statuses in the 300s are private profile transport statuses, not
published Laju diagnostics. Missing/extra tokens and overflowing values
are diagnosed in file-local byte spans. A fully native path, general
module resolution, path confinement, import cycles, common project
builds, Windows output and release performance all remain unqualified.
