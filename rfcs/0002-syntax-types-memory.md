# RFC 0002: Syntax, types, and memory model

Status: Accepted

Use `let` for immutable bindings and `var` for mutable bindings. Types are static and strict. Public interfaces use explicit types; local inference is allowed where unambiguous.

The memory model uses move ownership, shared `&T` references, exclusive `&mut T` references, inferred lifetimes where safety can be proven, no garbage collection, and no hidden allocation. Slices carry pointer and length, with bounds checks removed only under proof.

Structs, enums, pattern matching, `Option`, `Result`, fixed-width integers, `usize`, `f32`, and `f64` are core language features. Generics are monomorphized. Allocator, alignment, raw-pointer, unsafe, and foreign-function boundaries are explicit.
