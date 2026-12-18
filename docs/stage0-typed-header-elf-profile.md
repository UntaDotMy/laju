# Typed local record and borrowed call, Linux AMD64 ELF

This added source profile reuses the exact LDT1 declarations, HCL1 record
layout and checked readonly body lowerers. It does not change the standalone
HCL1 interface or generator. All source parsing, typed initializer handling,
instruction selection and emission are in Laju. GNU assembly and ctypes are
test oracles, not part of executable production.

~~~laju
struct Header { kind:u8, stamp:usize, code:i32, alive:bool }
fn read(h:&Header) i32 {return h.code;}
fn main() i32 {
    let h:Header=Header{alive:true,code:42,stamp:9007199254740993,kind:7};
    return read(&h);
}
~~~

That exact source produces a 4,120-byte Linux ELF, SHA-256
`bd461149e48ada7d927e6e3e0917a2d95ab154b923847ddb4a74d5efaf9b18aa`,
that actually ran and exited **42**. The 64-bit stamp is present exactly
in the initializer, not rounded through a floating-point or host literal.

## What is accepted

One to 16 top-level scalar records, one to 16 typed readonly field
readers, and one no-argument `main() i32`. Record declarations come first;
the entry can appear before, after or between reader definitions. The
entry admits exactly one local nominal record literal followed by a
return of a direct call with an immutable borrow of that binding. A
declared reader name, nominal readonly argument type and i32 return must
all match. Local shadowing cannot resolve as a global function. The
compiler validates every reader body, including ones the entry cannot
reach.

All literal members are required exactly once, may appear in any order,
and are resolved through the completed ABI metadata. The annotation,
constructor and reader’s record must be the same nominal type, not
merely structurally identical. Bool fields accept only true/false.
Unsigned fields reject negative or overflowing literals; signed i32
supports both extrema on any field, but the selected return must be
representable in the Linux process status range [0,255]. Missing,
duplicate, unknown, wrong-type and out-of-range fields fail before
writing any destination bytes. Arithmetic, loops, indirect calls,
mutable borrows, general record values and process arguments are not in
this profile.

## Layout and actual call

Phase A creates the existing HCL1 record layout table with padded
sizes and member offsets; phase B types all reader bodies and the entry
literal. Padding is zeroed and integer values are stored at their actual
widths in little endian. The private selected HCL1 reader is checked for
a bounded i32 load before determining whether the requested process
status would truncate. This is a check of the one source-defined path,
not replacement of the native result.

The ELF64 ET_EXEC has an RX load for headers/code, a separate R-- load
for initializer bytes, and a non-executable GNU stack request. At
0x4000e8, the emitted startup aligns RSP to 16, reserves a padded local
record, and copies the actual literal bytes using REP MOVSB. It restores
RDI to the stack record, performs the resolved E8 rel32 call and forwards
that reader’s actual EAX result to Linux exit. The fixed example’s call
displacement is +11; other source-selected reader slots change it.

The file has no section headers, interpreter, imports or writable
executable mappings. It assumes the tested Linux x86-64 SysV ABI and
a 4 KiB segment alignment. Source is bounded by the existing 65,536-byte
LDT1 gate; total record fields <=128, 32 fields per record, with a largest
valid ABI record of 256 bytes. The maximum emission is 4,352 bytes.
The valid maximum separate scratch allocation is 6,496 bytes: 3,368
LDT1 bytes, 2,840 planner bytes and 288 initializer/seen bytes. Scratch
may change on reject, but output does not. All buffers are disjoint.

## Offline proof and bootstrap limit

Twenty-five independent GNU as/ld code comparisons and exact ABI
initializer-byte comparisons precede any generated ELF execution.
Seventy-five real Linux runs produced their independent expected exit
statuses, including 0 and 255, reversed layouts, renamed local/function
bindings, maximum unit shapes, both signed extrema on unreturned members,
and unchanged behavior with extraneous argv. 259 malformed, unsupported
or invalid-status inputs returned no bytes. Four canaries covered
unchanged output after a late call mismatch, short destination and short
scratch, plus untouched bytes after successful output. Repeated builds
of the local producer matched each other, and the existing minimal
HCL1 result stayed byte-identical.

The current exact bare canonical Stage0 accepts a simple main and
creates a program that exits 42. It returns 65 with no output for this
typed fixture and for the full standalone producer source. This does not
demonstrate a Stage0-built next compiler. The private frozen development
seed built the closed 42,343-byte/63-function bootstrap source into the
105,156-byte host emitter (105,036 text/data bytes). The 99,461-byte
attempt to combine the full declaration/recursive base and both record
extensions instead failed with the unmodified seed’s **token limit** and
no output executable. The working closure does not change that limit or
make the bare compiler understand typed record literals.

The shipped source exposes `compile_header_executable`. Verification used
an approved private development builder, a Linux replay harness and an
independent GNU assembler and linker oracle. No builder, test harness,
generated producer or ELF is included. The complete example above is
the input fixture.

- Frozen record base: `2c4cf51c27cef13cb3ecf7f260a1560aa5bbb45cf59f1b6d8cd5e7eceb2150a3`
- Frozen HCL addition: `a596ce409eaadcd343ae83d45d57f715491a41aa0d4ff9b99dbcaf1b2c414641`
- New source: `e930c9172eb1c854f9018d0c1250218641afa4c26a0d36e766b9121a31c92e63`
- Combined source: `eb2d3041957e59cdfcb528fd58026d57833686fd61e6679fb2200100adb5d00e`

References: [AMD64 SysV layout and calling conventions](https://gitlab.com/x86-psABIs/x86-64-ABI/-/raw/master/x86-64-ABI/low-level-sys-info.tex),
[ELF program loading](https://gabi.xinuos.com/v42/elf/07-pheader.html),
[Linux x86-64 syscall table](https://raw.githubusercontent.com/torvalds/linux/master/arch/x86/entry/syscalls/syscall_64.tbl)
and [Linux exit status semantics](https://man7.org/linux/man-pages/man2/exit.2.html).
