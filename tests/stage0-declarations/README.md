# Experimental declaration stream checks

With an already approved development builder, build
`bootstrap/stage0-declaration-pass.laju` using its
`compile-stage0-stdio` test harness. With the resulting executable
path in `LAJU_DECLARATIONS`, from the repository root:

```bash
scratch="$(mktemp -d)"
trap 'rm -rf -- "$scratch"' EXIT
"${LAJU_DECLARATIONS}" < tests/stage0-declarations/mixed.laju > "$scratch/mixed.ldt"
od -An -tx1 -N8 "$scratch/mixed.ldt"
```

Expect the bytes `4c 44 54 31 02 00 00 00`: two declaration records.
The duplicate fixture must exit 65 and produce no bytes under the same
development adapter. This code emits metadata, not executable output.
See the [tape format and scope](../../docs/stage0-declaration-pass.md).
