# Windows pilot locals and signed division

Source fixtures for the restricted computed PE64 target. The loop fixture
uses four locals and two mutable updates. It distinguishes truncation
toward zero from flooring a negative quotient.

| Fixture | Exit | Stdout hex | Generated PE SHA-256 |
| --- | ---: | --- | --- |
| `local-loop-quotient.laju` | 42 | empty | `30e612c7a60f63911f0ee108e178af28ba55844325c436a7fccc399f0dde4e48` |
| `stdout-quotient.laju` | 0 | `41` | `fc562384d99c51eb80fd39b18f98c9f3293c0f64f50f4897107910aeb72abccf` |
| `divide-zero.laju` | 101 | empty | `71682408bfe220ac858986b998ec7c1beb59f3ca4aaae546a942096ec7f1ec32` |
| `divide-overflow.laju` | 101 | empty | `349c66bc3a57a2d2108272a85e82916822700a8bd0d35258225bf3f96582106c` |

Expected stderr is empty. See [the bootstrap experiment](../../bootstrap/PE64-experiment.md).
