# Bounded Windows target fixtures

The root imports from the explicit `dep` module and does not change.
The library changes the returned value, 42 or 137. These are the inputs
for the two PE fixtures embedded in the separate Windows loader replay.

These are not tests of building the compiler or reading source files
on Windows. The Windows job runs pinned PE outputs generated on Linux.
