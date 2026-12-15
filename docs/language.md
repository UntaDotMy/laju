# Language sketch

Status: prototype scalar subset plus Joshua's target model. Syntax may change before 1.0.

## Bindings

```laju
let answer: i32 = 42;
var count: i32 = 0;
count = count + 1;
```

`let` is immutable. `var` is mutable. Public API types are explicit; local inference is allowed where unambiguous.

## Functions

```laju
fn add(a: i32, b: i32) i32 {
    return a + b;
}
```

## Target memory model

- Move ownership.
- Exclusive `&mut T`, shared `&T`, inferred lifetimes where safe.
- No GC and no hidden allocation.
- Slices carry pointer and length; bounds checks are removed only when proven safe.
- Explicit allocator, alignment, raw pointer and `unsafe` boundaries.
- `extern "C"` FFI and `repr(C)` only where ABI requires it.
- Structs, enums, `match`, `Option`, `Result`, fixed-width integers, `usize`, `f32`, `f64`.
- Generics monomorphized; no broad macro system or dynamic dispatch in the prototype.

Target slice example, not implemented in the scalar prototype yet:

```laju
pub fn saxpy(a: f32, x: &[f32], y: &mut [f32]) {
    for i in 0..x.len {
        y[i] = a * x[i] + y[i];
    }
}
```

## GPU sketch

GPU kernels are a later subset with explicit address spaces and synchronization. A kernel is not ordinary CPU code with a different flag.
