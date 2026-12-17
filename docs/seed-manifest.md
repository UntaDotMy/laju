# Seed manifest and exit42 gate

Status: contract only. No seed artifact is published, no seed has been
accepted for execution, and the exit42 gate remains unpassed.

## Bootstrap route

The temporary seed is a bootstrap bridge, not a runtime, backend, wrapper,
daily compiler, or permanent release component. The accepted route is:

1. Qualify and pin a temporary seed with complete provenance.
2. Use the seed only to build Stage0 from Laju compiler source.
3. Build Stage1 with Stage0 from a pinned compiler source snapshot.
4. Build Stage2 with Stage1 from the same snapshot, flags, and dependencies.
5. Require Stage1 and Stage2 to be byte-identical, repeat the chain in two
   independent clean workspaces, and prove the ordinary CI build path no
   longer needs the temporary seed.
6. Retire the temporary seed at that point or 90 days after formal
   acceptance, whichever occurs first.

Self-hosting is a separate claim. It requires the repeated chain, pinned
inputs and environment, byte comparison, matching output hashes, and
functional tests including exit42. Byte identity alone does not prove
semantic correctness for every program, absence of compromise, complete
language support, safety, performance, portability, or bootstrap from an
empty machine.

## Manifest schema

The manifest identifier is `laju.seed-manifest/v1`, with a machine-readable schema at `bootstrap/seed-manifest.schema.json`. A candidate manifest
with a required field missing or null is rejected before execution.

| Group | Required content |
| --- | --- |
| Identity | Schema, immutable seed identifier derived from artifact hash, role `temporary-bootstrap`, creation time in UTC |
| Artifact | File name, format, host and target, byte size, full SHA-256 |
| Source | Complete source revision, tree hash, licence, audit record |
| Contract | Bootstrap subset, LIR, and ABI versions |
| Build | Recipe, flags, environment, runner image hash, dependency hashes |
| Toolchain | Every tool name, version, source, and hash |
| Provenance | Builder identity, build invocation, materials, attestation reference and verification result |
| Verification | Schema, signature, hash, source, toolchain, recipe, and fixture checks with results |
| Gate | Exit42 and canary inputs, output hashes, byte diff, sandbox exit statuses, timing, CPU, peak memory, compiler size, output size, logs |
| Lifecycle | Scope, expiry, immutable status, superseded manifest hash when replaced |
| Claims | Explicit unpassed claims and permitted public wording |

Corrections create a new manifest version with a new hash and a
`supersedes` reference. Continuous integration pins the manifest hash, not
a mutable URL.

## Exit42 acceptance

The gate is fail-closed:

- Verify manifest schema, attestation, artifact hash, source hash,
  toolchain, recipe, fixture, and contract versions before the seed runs.
- Reject pending status, disable network access, and use a clean workspace.
- Run three clean builds on three independent Linux workers with pinned
  runner images.
- Do not make the golden bytes available to the compiler process. Compare
  the pinned digest and byte sequence in a separate verification job.
- Require three byte-identical 132-byte outputs with SHA-256
  `de7c40a2373b1f7e6c4a42113cea1a4c3d2f19aabd9ce559cb535c70e0453179`,
  an empty byte-for-byte diff, empty standard output and error, and sandbox
  exit status 42.
- Run the canary program `return 41;` in `tests/canary/return41.laju` through the same
  protocol and require exit status 41. The canary prevents a compiler that
  always emits the exit42 fixture from passing.
- Error programs produce no new executable and do not overwrite an existing
  sentinel output.
- Record wall time, CPU time, peak resident memory, compiler size, output
  size, logs, and exit status. These are baseline metadata, not performance
  evidence.
- A Linux gate does not support a cross-platform claim. Windows and macOS
  require separate target slices, outputs, and results.

## Permitted wording before acceptance

Continuous integration audits the pinned 132-byte exit42 fixture. It does
not yet compile or execute the Laju compiler, no seed or manifest is
available, the exit42 gate is unpassed, and self-hosting is not proven.
