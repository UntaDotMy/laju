# RFC 0002: Syntax, types and memory model

Status: accepted direction, prototype scalar subset implemented.

Use `let` immutable and `var` mutable. Static strict types, explicit public API types, local inference. Target move ownership, `&T`, `&mut T`, inferred lifetimes, no GC, no hidden allocation, explicit allocator/alignment/unsafe/FFI. Slices carry pointer+length with checked access unless proven safe.
