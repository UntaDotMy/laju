# SBV8: bounded workspace read and real buffered stdout

This opt-in Linux x86-64 experiment descends from the exact independently
reviewed SBV7 profile. It does not widen the cap or implement arbitrary
I/O, pointers, FFI, a generic syscall interface, or a language-wide
standard library. This branch changes no prior profile.

## Bounded source/wire contract

In a complete scalar value position the new frontend accepts exactly
three qualified forms:

- `std::bootstrap_workspace_read(local)`, where `local` is an
  initialized i32 formal or local binding.
- `std::write_stdout_byte_buffered(earlier_helper(local))`, where the
  same kind of initialized local is the sole ordinary argument to a
  resolved one-argument i32 helper. Shadowed, later, self-recursive,
  wrong-arity, computed, or literal argument forms do not qualify here.
- `std::flush_stdout()` with no argument.

This includes assignments and direct outer conditional-value arms.
It does not extend the narrower linear inner/group grammar to accept
new direct effects. An ordinary earlier helper may legally perform its
own verified effects when called by a selected path. Source sections
outside the profile (stdin built-ins or workspace writes, record ABI,
generic eval/order) are unchanged or still rejected.

Wire magic/version SBV8/8 enables disjoint rows WSREAD 88 with a slot
payload, BUFWRITE 96 with zero payload, and FLUSH 104 with zero payload.
WSREAD cannot read an uninitialized slot. BUFWRITE is accepted only
as the second cell of a validated mode-zero ordinary CALL/BUFWRITE
pair with exactly one bound-local actual and one i32 return.
The enclosing body/arm verifies zero incoming live accumulator before
the complete atom, marks the internal consumer nonentry, and
preserves one i32 result for the known outer store/tail. No foreign
control edge may target a live/partial inside, and both conditional
arms are validated even when not selected. The packet supplies no
native offset, arbitrary memory address, descriptor, or syscall
number. V1-V7 keep their earlier constraints and bytes.

## Exact reused runtime, ELF permissions and compiler bounds

The original frozen workspace Stage 0 compiled three bounded Laju
functions into relocatable 44/181/106-byte capsules. Their entire
331-byte concatenation matches independent GNU assembly and has no
unresolved or external relocation; SHA-256
`40a2db667dd99dfc1c37e199106423a89d87be69a2f475374f0fa5b231127f02`.
The mechanical `cap_embed.py` generator only accepts this exact
trusted constructor input. Generated writes put audited fixed bytes
in the sealed RX tail, never copying packet bytes as instructions.
`install-runtime.laju` is 3,772 source bytes; its measured incremental
cost is 5,234 bytes in the upstream backend compared with a stub model,
not space in the emitted target. Selected capsules use 44, 181 and/or
106 target bytes. Runtime call sites are marked by the verified IR
and patched only to those in-image capsule starts.

Workspace uses the bounded unsigned index range [0, 131072), at
fixed target base 0x804000. Bytes are loaded unsigned. Out-of-range
indices and output values outside [0,255] trap 101 before reading,
flushing, or appending that operation. Output below buffer capacity
does not issue write; full-buffer append flushes first; explicit flush
handles partial writes and EINTR and returns -2 on I/O error.
A failed automatic flush does not append the next input byte.
A later flush may resume the still-pending suffix. There is no
implicit final flush, byte-by-byte output syscall, write on an
untaken arm, or change to a process's default signal dispositions.
The prior EOF/input behavior is unmodified by this output-only
profile. The standalone capsule probe forces partial progress plus
EAGAIN and resumption on Linux; it checks EINTR by exact emitted code,
not a live signal handler test.

Verifier-derived capabilities select no extra mapping for no I/O;
[0x804000,0x824000) for workspace-only; [0x800000,0x804000)
for stdio-only; or [0x800000,0x824000) for both.
The spare program-header slot becomes a zero-file-size PT_LOAD
only as needed, with RW, never executable. RX text and the NX stack
are unchanged. File size counts active capsule bytes before output.
At 64 helpers and all capsules the exact target cap is reached at
928 rows and 32,768 bytes; 929 rows would require 32,800 and
both source frontend and wire backend reject without output.
Without capabilities the existing exact 32,757-byte legacy program
still fits. No workspace/source/IR/target cap is lifted.

The front-end producer is 64,421 bytes (347 bytes left of the
unchanged 64,768-byte upstream production limit) with exactly
64 non-main helpers. Its only unrelated source refactor is inlining
the sole caller's hex-digit predicate, retaining the same value
and evaluation order. The backend producer is 45,730 bytes.
These were built by the upstream workspace-enabled Laju compiler,
not by themselves. Given 347 available bytes, the next capability
should earn measured frontend headroom rather than blindly adding
more monolithic code or silently raising a cap.

## Exact reproducible checks

Run `python3 -u replay.py` and `python3 -u observe.py` here
on Linux x86-64 with Python, GNU binutils/GCC and patch. Two clean
builds derive exact stages and independently rebuild the exact
capsules. The pipeline actual frontend → typed wire → validating
backend matches the independent whole GNU assembler ELF before any
candidate target execution. A separate C reference and actual
Linux output/status are checked:

- 192 complete previous images remain exact for old envelopes and
  regenerated V8 body tapes. 348 older malformed packets and 45
  older malformed source forms still reject silently.
- 32 new full source/wire/GNU/C/native cases, including both
  condition choices, unsigned indices, automatic flush boundary,
  explicit/no-flush behavior and errors against `/dev/full`.
  59 malformed V8 packets, 37 malformed sources, and the active
  target-size cap+one reject atomically.
- `typed-demo.elf` is a 1,381-byte Linux native target, writes
  exactly `A` after explicit flush and exits 42. The separate
  `effects-928.elf` 32,768-byte target contains all capsules,
  invokes real source helpers, writes `*` and exits 42.

The private diagnostic uses the same stock admission, caps, and
body parser; the package marker is unreachable in the measured
cases. Separate stock invocations on all exact V7/V8 frontend and
backend sources still return 65 with empty stdout/stderr. Independent
LDT token and declared-child counts, the reported token index and
its precise span agree. The actual named sources now finish their
main bodies (including buffered output and explicit flush) and
first ordinary helper `ws_read`, then stop in **second helper** at
`bootstrap_workspace_write` in
`std::bootstrap_workspace_write(at,value)`, token 34 byte 118,
length 25. This is not a claim that subsequent helper bodies, the
eventual caps, or a self-host fixed point already close.

Primary references: [ELF program header flags and zero-fill](https://gabi.xinuos.com/v42/elf/07-pheader.html),
[Linux write(2)](https://man7.org/linux/man-pages/man2/write.2.html),
[Linux pipe(7)](https://man7.org/linux/man-pages/man7/pipe.7.html),
and [System V x86-64 psABI](https://gitlab.com/x86-psABIs/x86-64-ABI/-/blob/master/x86-64-ABI/low-level-sys-info.tex).
