# Experimental WebAssembly host check

From the repository root, replace the compiler path in the snippet and
run it in a Linux terminal. This optional Node-only check executes the
Laju-written profile and validates its outputs. Node is not used to
compile Laju source or generate the Wasm module.

```bash
node --input-type=module - /path/to/development-compiler <<'EOF'
import assert from 'node:assert/strict';
import { readFileSync } from 'node:fs';
import { spawnSync } from 'node:child_process';

const compiler = process.argv[2];
assert.ok(compiler, 'pass the compiled Wasm smoke profile');
function compile(input) {
  const result = spawnSync(compiler, [], { input, timeout: 3000 });
  if (result.error) throw result.error;
  return result;
}
function valid(source, name, args, expected) {
  const { status, stdout } = compile(source);
  assert.equal(status, 0, source);
  assert.ok(WebAssembly.validate(stdout));
  const module = new WebAssembly.Module(stdout);
  assert.deepEqual(WebAssembly.Module.imports(module), []);
  assert.deepEqual(WebAssembly.Module.exports(module), [{ name, kind: 'function' }]);
  const run = new WebAssembly.Instance(module).exports[name];
  assert.equal(run.length, args.length);
  assert.equal(run(...args), expected);
  return stdout;
}
function invalid(source) {
  const { status, stdout } = compile(source);
  assert.equal(status, 65, source.toString());
  assert.equal(stdout.length, 0);
}
const fixture = (name) => readFileSync('tests/wasm-smoke/' + name);
valid(fixture('identity.laju'), 'read_value', [123], 123);
valid(fixture('minimum.laju'), 'smallest', [], -2147483648);
invalid(fixture('invalid-binding.laju'));
invalid(fixture('invalid-keyword.laju'));
invalid(fixture('invalid-duplicate.laju'));
const addBytes = valid(fixture('add.laju'), 'add', [19, 23], 42);
const subtractBytes = valid(fixture('subtract.laju'), 'subtract', [5, 47], -42);
const fn = (bytes, name) => new WebAssembly.Instance(new WebAssembly.Module(bytes)).exports[name];
assert.equal(fn(addBytes, 'add')(-2147483648, 2147483647), -1);
assert.throws(() => fn(addBytes, 'add')(2147483647, 1), WebAssembly.RuntimeError);
assert.throws(() => fn(subtractBytes, 'subtract')(-2147483648, 1), WebAssembly.RuntimeError);

// Extract the core lexer list, so additions there cannot silently diverge.
const lexer = readFileSync('src/compiler/lexer.laju', 'utf8');
const section = lexer.split('fn is_keyword(')[1].split('fn is_two_byte_symbol')[0];
const keywords = [...section.matchAll(/\/\/ ([a-z]+)\s*$/gm)].map((match) => match[1]);
assert.ok(keywords.includes('continue'));
keywords.push('i32');
for (const word of keywords) {
  invalid(`pub fn ${word}() i32 { return 0; }`);
  invalid(`pub fn arg(${word}: i32) i32 { return ${word}; }`);
  valid(`pub fn ${word}_x() i32 { return 0; }`, word + '_x', [], 0);
}
const edges = [-2147483648, -134217729, -1048577, -8193, -65, -64, -1, 0, 63, 64,
  8191, 8192, 1048575, 1048576, 134217727, 134217728, 2147483647];
for (const value of edges) {
  const source = `pub fn edge() i32 { return ${value}; }`;
  assert.deepEqual(valid(source, 'edge', [], value), valid(source, 'edge', [], value));
}
const prefix = 'pub fn edge() i32 { return 0; }';
valid(prefix.padEnd(512), 'edge', [], 0);
invalid(prefix.padEnd(513));
invalid('pub fn edge() i32 { return 2147483648; }');
invalid('pub fn edge() i32 { return -2147483649; }');
console.log(`Passed ${2 * keywords.length} reserved-name rejections, ${keywords.length} near misses, ${edges.length} deterministic edge pairs, and fixture and size checks (Node only).`);
EOF
```
