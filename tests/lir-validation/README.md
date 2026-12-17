# LIR validator cases

`validate_lir` checks unique SSA definitions, instruction ownership and
chain length, valid CFG targets, local definition order, and dominance of
cross-block SSA operands. It derives reachability from terminator edges,
not block storage order or the lowerer's advisory `reachable` field.
An entry-unreachable use still requires an existing SSA definition and
still enforces order within its own block.

These direct IR cases describe inputs for a future native-Laju harness.
All blocks have valid instruction chains and terminators unless the
case says otherwise.

| Case | Shape | Expected |
| --- | --- | --- |
| Sibling leak | B0 branches to B1 and B2; B1 defines v1; B2 returns v1 | Reject |
| Join bypass | B0 branches to B1 and B2; both jump to B3; only B1 defines v1; B3 returns v1 | Reject |
| Valid entry definition | Same diamond, but B0 defines v1; B3 returns v1 | Accept |
| Reverse storage order | Entry B2 jumps to B1; B1 defines v9 and jumps to B0; B0 returns v9 | Accept |
| Loop | B0 defines v6 and jumps to B1; B1 branches to loop body B2 (back to B1) and exit B3, which returns v6 | Accept |
| Switch bypass | Switch default visits a defining block; a case reaches the use directly | Reject |
| Dead definition | An entry-unreachable B1 defines v4; reachable B0 returns v4 | Reject |
| Dead use | Unreachable B1 returns v4; another block defines v4 | Accept, but reject if v4 has no definition |
| Local order | A cast uses v0 before a later instruction defines v0 in the same block | Reject |
| Malformed arena | Two blocks claim the same instruction, an instruction links to itself, or an arena instruction has no owner | Reject |
| Bounds and identity | Out-of-range target or operand range, or duplicate SSA result ID | Reject |

The source fixtures `call-after-short-circuit.laju` and
`binary-after-short-circuit.laju` preserve realistic lowering cases where an
earlier operand spans a later short-circuit expression. Their expected exit
statuses are 0 and 42 respectively. The validator must accept the earlier
operand at its dominated use after the short-circuit merge.

Cost: each reachability pass marks every block at most once. A full sweep
checks at most all blocks and edges, and each changing sweep adds a marked
block. Cross-block use checks scan definitions and may repeat reachability
when the defining block changes; consecutive checks reuse the last bypass
map. This trades worst-case analysis time for two block-sized flag regions
in the existing caller-owned scratch vector; local uses require neither a
definition scan nor a bypass traversal.

Development verification mechanically translated the exact old and new
validator functions to a temporary JavaScript harness. The old validator
accepted the sibling leak and rejected the reverse-order valid dominator.
The replacement met 18 direct cases and agreed on 9,216 directed graph/use
cases with an independent predecessor-set dominator implementation.
This is translated control-flow validation, not native Laju execution;
the Laju source fixtures are not claimed to have run.
