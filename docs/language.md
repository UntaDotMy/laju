# Language

Laju is a statically typed systems language with explicit memory control, no garbage collector, and no hidden allocation. Syntax and semantics may change before version 1.0.

## Bindings

```laju
let answer: i32 = 42;
var count: i32 = 0;
count = count + 1;
```

`let` creates an immutable binding. `var` creates a mutable binding. Public function signatures use explicit types. Local type inference is allowed when the type is unambiguous.

## Functions

```laju
fn add(a: i32, b: i32) i32 {
    return a + b;
}
```

The return type follows the parameter list. A function with no return type returns no value.

## Types

The initial type system includes:

- Signed integers: `i8`, `i16`, `i32`, `i64`, `i128`
- Unsigned integers: `u8`, `u16`, `u32`, `u64`, `u128`
- Pointer-sized integers: `isize`, `usize`
- Floating point: `f32`, `f64`
- `bool`, `char`, string slices, byte slices, arrays, and slices
- Structs, enums, tuples, `Option<T>`, and `Result<T, E>`
- Shared references `&T`, exclusive references `&mut T`, and raw pointers inside explicit unsafe code

Generics are monomorphized. Dynamic dispatch, macros, asynchronous functions, and exceptions are outside the bootstrap subset.

## Memory model

- Values have move ownership by default.
- Shared references may coexist. An exclusive reference cannot overlap another active reference to the same value.
- Lifetimes are inferred where the compiler can prove safety and written explicitly where an interface requires them.
- Slices carry a pointer and length. Bounds checks are removed only when the compiler proves access is safe.
- Allocation requires an explicit allocator or a documented library operation that allocates.
- Alignment, layout, raw pointers, foreign-function interfaces, and unsafe operations are explicit.
- `repr(C)` is used only where a C-compatible application binary interface is required.

## Control flow

The bootstrap subset includes `if`/`else`, `while`, `for`, `match`, `return`, `break`, and `continue`.

```laju
pub fn saxpy(a: f32, x: &[f32], y: &mut [f32]) {
    for i in 0..x.len {
        y[i] = a * x[i] + y[i];
    }
}
```

## Libraries

The allocation-free `core` library provides primitive types, `Option`, `Result`, slices, memory operations, formatting primitives, and panic handling. The `std` library adds allocation, collections, strings, files, paths, environment, processes, time, networking, threads, and platform interfaces.

Library APIs must document allocation, ownership, error behaviour, platform support, and complexity where those properties affect performance or correctness.

## GPU programming

GPU kernels are a separate language subset with explicit address spaces, work-group dimensions, synchronization, and host/device data movement. GPU support is not part of the initial CPU compiler milestone, and no GPU performance claim is made without hardware benchmarks.
