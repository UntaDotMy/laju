# Experimental computed PE64 fixtures

These are inputs to the optional computed Windows target, not the frozen
Seed A gate. The loop crosses zero and reaches a signed bound; the returned
status multiplies the final value by six. Changing only the bound changes
the computed result from 42 to 54.

Both were emitted from Laju source by a Linux-hosted experimental Stage0 and
run on x86-64 with a test stand-in for the Windows exit import. Neither has
been run through the Windows loader. See [the experiment](../../bootstrap/PE64-experiment.md).
