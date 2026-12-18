# Variable helper arena and page-separated native layout

The pinned workspace Stage 0 builds the [variable-helper compiler](../bootstrap/experiments/typed-variable-compiler.laju)
from Laju source without raising its workspace, input limits or seed budget.
This experimental Linux x86-64 path supersedes the earlier
[two-helper profile](stage0-two-typed-helpers.md) by lowering a variable
number of ordinary functions through the same typed IR, not by selecting
a fixed helper template. It does not replace the default compiler.

Run the [three-helper example](../tests/workspace/variable-typed-helpers.laju)
with the privately qualified Linux prototype. It reads two bytes and
calls both earlier declarations within the real `fan` helper. Native
output exits with 2 on hex input `06 31` and 45 on `31 06`.

## Binding, storage and target

- Ordinary scalar signatures take zero, one or two immutable i32
  arguments and return i32. A nonempty call must use previously bound
  scalar local names; direct literals or arbitrary expression arguments
  are not accepted (bind one in a local first). Scoped local shadowing
  never resolves a global helper. Main may call any admitted helper by
  its source name, including a helper declared after main. Ordinary
  helpers may call only helpers with earlier source ordinals. Self/forward recursion fails. The older
  single nominal mutable helper mode is retained separately.
- Complete full LDT1 rows are first materialized, then source ordinals
  are recorded in the old declaration-start word that lowering no
  longer needs. The larger provably unused source/token tail receives
  a descriptor reserve proportional to the declaration count, followed
  by exact compact typed body rows. Every row takes exactly eight bytes
  and each body has its own <=80-row bound and common flow seal. No
  fixed N helpers x 80 row reservation remains. Real parameters use
  SysV registers and separate frames; zero-argument calls have neither
  fake slot loads nor a parameter register spill.
- After whole-program verification, the descriptor/IR block is moved
  with correct overlap handling to the dead workspace above 32768.
  Final ELF bytes are disjoint. Entries are laid out in reverse source
  order so sealed inter-helper calls remain forward, with separate
  conditional/loop fixups inside bodies. The R-- file and virtual
  addresses are aligned after the RX file range instead of assuming
  4096. The new output ceiling is 32768 bytes (within unchanged
  workspace), not a wider seed budget. Verified R-- offsets include
  pages 1, 2, 4 and 7, and an over-bound fixture rejects atomically.
  Unchanged older target bytes retain the original single-page layout.


The layout follows the [ELF program-header alignment rules](https://gabi.xinuos.com/elf/08-pheader.html)
and the [System V AMD64 integer argument convention](https://gitlab.com/x86-psABIs/x86-64-ABI/-/blob/master/x86-64-ABI/low-level-sys-info.tex)
for this target.

## Offline verification

Verification used canonical development commit
`3cf259d98b3ecdc274068739521e0242530ca0a2` and the
[workspace source patch](../bootstrap/experiments/stage0-byte-workspace.patch)
on Linux x86-64. The repository does not include the private seed,
test harness, observer or any binaries.

Two independent clean builds of the 54,060-byte Laju source produced
the same 63,875-byte compiler (SHA-256
`2343f6d854428ce418bff94ce229d94ad90fd2d841814acdd8e15dd6b012cdd5`).
Separate native oracles checked 16 complete ELF layouts, including
124 helpers and all 128 declarations. Native testing covered 272 live
outcomes including EOF and read failure, 32 comparisons against the
original scalar compiler, 18 atomic rejections, and 145 byte-identical
earlier outputs. The included example produces a 4,112-byte ELF
(SHA-256 `4bd36f55923ce39c52fdd759405265ac492b2c3fc9d92d81089342957307698e`).

## Exact remaining own-source condition

At 22,319 tokens, all 65 header and 86 child rows are materialized and
match independent LDT1, and all 64 ordinary signatures are admitted.
The next actual blocker is main's record-only entry binding, at body
offset 53,388: the real source starts with the scalar local
`var size:i32=collect();`, not a nominal record literal. The actual
compiler rejects with status 65 and no output. A private test-only
stderr observer confirms this indexed point. Its final packager is
replaced with a must-not-be-reached marker solely to fit the frozen
construction limit; the real classifier is unchanged and the marker
is not reached. This is not self-compilation, a Windows/mobile/web
release, or a production claim. CI and the frozen seed are unchanged.
