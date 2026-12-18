# Experimental WebAssembly target smoke

This is a separate Laju-written source-to-Wasm profile, not the public
compiler or a supported web/mobile release. No host-language transpiler
parses the source or generates the module. The prototype does not
change the frozen native bootstrap outputs.

## Accepted source and behavior

```laju
pub fn add(a: i32, b: i32) i32 {
    return a + b;
}
```

One public function returns an `i32` and exports its name. A single
operand is a checked signed decimal constant or a declared argument,
with zero or one argument allowed. A binary body accepts exactly two
such operands with `+` or `-`, and zero, one, or two distinct `i32`
arguments. A result outside signed i32 traps when called, including
binary expressions with two constants. Literals outside signed i32
are rejected before emission. There is no wrapping, chained arithmetic,
extra functions, memory, import, host API, or inter-module linking.

Names are lowercase ASCII, start with a letter, may then contain digits
and underscores, and have at most 32 bytes. Core lexer reserved words
and `i32` are not names. The 512-byte source accepts ASCII space, tab,
LF and CR, and decimal literals have at most ten digits. Parsing and
capacity checks finish before writing any output. Source, scratch, and
output must be disjoint. An invalid input or insufficient capacity
does not commit an output; scratch may change.

The Wasm core v1 module uses Type, Function, Export and Code sections,
canonical lengths, and signed LEB128 literals. Binary operations use
an i64 intermediate and trap if a signed i32 round trip changes it.
See the official [binary modules](https://webassembly.github.io/spec/core/binary/modules.html),
[instructions](https://webassembly.github.io/spec/core/binary/instructions.html),
[numeric semantics](https://webassembly.github.io/spec/core/exec/numerics.html)
and [WebAssembly JavaScript API](https://www.w3.org/TR/wasm-js-api-2/).
JavaScript applications must validate user input before passing values
to Wasm; host coercion is not part of this test.

## Development evidence and boundaries

Two private Linux development builds emitted byte-identical compiler
executables. In Node 24.24.0, 192 new source files matched an independent
WebAssembly byte oracle: 19,806 correct calls, 4,770 overflow traps.
Another 256 legacy source inputs stayed byte-identical, and 69 invalid
inputs gave no output. The largest reviewed emitted module was 96 bytes.
Independent review exercised a distinct 367-source corpus and 360
binary-identical legacy cases.

On Linux x86-64, Chrome for Testing Headless 159.0.8154.112 validated,
instantiated and ran all 192 Laju-generated modules in an offline HTML
document. It returned the expected value for 19,876 calls and trapped
on 4,700 overflow cases with a different seeded input set. This is an
actual desktop browser smoke, not a website or support for every browser,
Android, iOS, or a complete toolchain. See the [optional repeatable host
checks](../tests/wasm-smoke/README.md).

Next: review interoperable host APIs and browser tests across engines.
For native mobile, separately verify Android/iOS ABI, linking, package
installation, signing and execution on real devices. Desktop Laju
support remains a separate first-release gate.
