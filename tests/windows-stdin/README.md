# Experimental Windows pipe stdin

`pipe-echo.laju` echoes at most one byte. It exercises a computed
input result, two early-return guards, and raw stdout. Input EOF exits
0 without output. A read error exits 74; a failed output write exits 101.
This is not a calculator or a Windows-hosted compiler.

Generated PE SHA-256: `b4231dd83dfed066377129987113dfbd09c8465ec37a0eb8bf32934e10569b72`.
See [the bootstrap experiment](../../bootstrap/PE64-experiment.md).
