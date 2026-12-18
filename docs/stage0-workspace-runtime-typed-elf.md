# Runtime input to a typed record, workspace-built Linux executable

The experimental workspace Stage 0 compiled the [typed runtime source](../bootstrap/experiments/typed-runtime-compiler.laju).
That compiler accepts the previous typed record/caller scope and now also
accepts exact `std::read_stdin_byte()` as a named i32 member initializer.
For example:

```laju
struct Packet { older: i32, current: i32, mark: u8 }
fn read(p: &Packet) i32 { return p.current; }
fn main() i32 {
    let packet: Packet = Packet {
        current: std::read_stdin_byte(),
        mark: 7,
        older: std::read_stdin_byte()
    };
    return read(&packet);
}
```

The executable reads in initializer source order (`current` first, then
`older`) rather than structure layout order. For stdin bytes `*+`, this
program exits 42 and consumes both bytes. The compiled output is not fixed
to 42, and input is not read by the compiler or test harness on its behalf.

## Program plan and target behavior

The compiler checks each dynamic input against the actual typed i32 member
row and natural ABI offset. The ordered plan has at most 32 four-byte
destination offsets, each aligned and inside the checked record. The
Laju-generated ELF stores the plan after the pristine blob in the
non-executable, read-only load. Startup reserves an aligned stack record
and a disjoint 16-byte scratch slot, copies the blob, and executes Linux
`read` for each plan entry. It loads a successful byte as unsigned into
the i32 field, maps disjoint syscall EOF/error to -1/-2, retries EINTR,
and hands the actual materialized record to the source-selected native
reader via the verified readonly SysV parameter in RDI. The Linux exit
guard uses status 101 for a returned i32 outside [0,255], as in the
previous canonical runtime. A nonselected dynamic member still performs
its read even when the chosen result is static. No runtime output
semantics were added. No runtime reads are emitted for a literal-only
source unit: these old executables remain byte-identical.

The compiler's runtime plan staging workspace is `[126496,126624)`,
disjoint from the blob, seen flags, number limbs, staged reader text,
phase state, and immutable parsed declarations. Semantic checking,
layout, EOF-of-source checking and call resolution finish before
reusing the dead source buffer for ELF; on any invalid program stdout
remains empty. The compiler uses all 64 helper slots (65 functions
including main) and does not change the frozen seed or earlier profiles.

The useful successor separation is explicit: a compile-time typed plan is
validated and serialized before emitted code consumes real runtime input
and changes bounded state. A general Stage 1 still needs executable
source-buffer/token workspace reads and writes, reusable typed expression
and statement lowering, and general control flow and linkage. This gate
does not parse general I/O expressions, supply arbitrary main arguments,
implement a general IR, compile itself, or verify other OS targets.

## Offline verification

The Linux x86-64 replay used an approved development builder, GNU binutils
and a local test harness. Inputs were canonical development commit
`3cf259d98b3ecdc274068739521e0242530ca0a2`, the
[workspace source patch](../bootstrap/experiments/stage0-byte-workspace.patch)
and the [prior typed ELF profile](stage0-workspace-typed-elf.md). The
builder, replay harness and compiled binaries are not distributed here.

The replay checks pinned artifacts, rebuilds the variant and then the Laju
compiler twice in fresh directories, requires exact GNU-assembled startup
and reader bytes plus independently calculated ctypes record and ordered
offset bytes before executing any emitted test object, and checks the
actual subprocess status and shared read position for attached inputs.
It confirms pipe input, seekable ordered input, EOF and descriptor error;
the retry branch on EINTR is byte-verified but was not forced in a live
signal test. Result: 23 independent dynamic ELFs and 247 native outcomes,
including 32 reads, out-of-layout-order reads, last offset 248, and
unconsumed adjacent input; 54 old exact static ELFs and 30 atomic
negative sources. The original canonical readonly syscall witness
distinguishes byte 255, EOF, and EISDIR.

Compiler: 35,356 bytes, SHA-256
`c69a92635eb43ed8f3b3c9e9b1cd704d05819a7dc403ece11f4cd0c1033f64fe`.
Demo ELF: 4,124 bytes, SHA-256
`ee18efb75bdc3906185b7404db9d9b41310d33210e97fc273606381a173fe585`.
References: [Linux read(2)](https://man7.org/linux/man-pages/man2/read.2.html)
and [x86-64 System V psABI](https://gitlab.com/x86-psABIs/x86-64-ABI/-/blob/master/x86-64-ABI/low-level-sys-info.tex).
