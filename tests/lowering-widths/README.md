# Scalar width boundary in source lowering

The checker distinguishes integer annotations from the language contract.
Recognition by the checker does not imply that this lowering slice can
represent the type or execute it correctly. Explicit scalar `i8`, `i16`,
`u8`, `u16`, `u32`, and `u64` are unavailable to this lowerer. It must
not report success after substituting a different width or signedness.

The guard applies at the explicit type mapping used by parameter and
return declarations, typed `let`/`var`, casts, and a callee's result type.
A rejected type makes `lower_function` return false. The work arena may
then contain partial LIR; the caller must discard it. No diagnostic code,
message or command-line exit status is promised by this guard.

The `i32`, `i64`, `usize`, `bool` and unit mappings are unchanged.
An i32 immediate must fit its signed width. An i32 result cannot stand
in for a wider or unsigned output at a binding, assignment, operand,
call, or return. Explicit I32-to-I64 and I64-to-I32 casts emit distinct
Sext and Trunc instructions, respectively; other differing scalar casts
fail closed. Raw indexed and dereference loads are rejected until checked layout
and bounds are available. This remains a narrow source gate, not native
execution or proof of general operand/ABI verification.

## Written cases for a future native harness

Each named function is a separate direct `lower_function` case with fresh
arenas after parsing and checking with the repaired literal checker.
Do not use the constant-return ELF driver as the harness for these
multi-function fixtures; it can reject them before lowering.

| Fixture | Probe | Expected lowering |
| --- | --- | --- |
| [unsupported-u64.laju](unsupported-u64.laju) | Each `div_u64`, `rem_u64`, `less_u64`, `shift_u64` | Reject; no signed substitution |
| [unsupported-narrow.laju](unsupported-narrow.laju) | Each `add_i8`, `add_i16`, `add_u8`, `add_u16`, `add_u32` | Reject; no widening past the annotated overflow boundary |
| [unsupported-narrow.laju](unsupported-narrow.laju) | Each `typed_let`, `typed_var`, `cast_target`, `return_type`, `invoke` | Reject even when the enclosing function or operands are otherwise supported |
| [supported-scalar.laju](supported-scalar.laju) | `signed_div`, `signed_wide_div`, `unsigned_div` | Accept at source lowering; signed `DivS` for `i32` and `i64`, unsigned `DivU` for `usize` |
| [contextual-integers.laju](contextual-integers.laju) | Each `reject_*` case | Reject; never substitute i32 for an accepted wide/unsigned context or emit an unchecked load |
| [contextual-integers.laju](contextual-integers.laju) | `signed_minimum`, `widen_explicit`, `narrow_explicit` | One signed i32 minimum constant, Sext, and Trunc respectively |
| [exit42.laju](../exit42.laju) | `main` | Existing `i32` constant-return source path unchanged |

For a future width-aware implementation, test narrow additions at the
upper boundary (`127i8 + 1`, `32767i16 + 1`, `255u8 + 1`,
`65535u16 + 1`, `4294967295u32 + 1` as values supplied to typed
operands), and verify the overflow policy. Use the high-bit value
`9223372036854775808` through a typed parameter for `u64`: dividing by
2 gives `4611686018427387904`, remainder by 3 is 2, comparing with 1
gives greater, and shifting right by 1 gives `4611686018427387904`.
These examples specify results, not supported literal syntax.

These native cases are written, not executed. The source audit neither
executes the compiler nor qualifies any bootstrap or release.
