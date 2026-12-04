# R169 F06 final frozen candidate independent review

Risk: R2
Worker: Assigned R169 notification fixture REPAIR_WORKER
Reviewer: Sol 6.2 High independent R2 REVIEWER distinct from the fixture worker
Disposition: Accepted for one separately released offline compile and native fixture campaign. The offline UI arm remains separately gated by its actual native terminal receipt.

Independent live readback matched all 457 inputs in exact candidate manifest `016e4148283c6b228d5fbaad86b9f81f47626cff0eb65f42a108c74ae5ba8970` against integrated baseline `4e565f6e1060f4722ea91fca42894286a6816b94d7d4fead0d91c486226c3d59` and source-only release `2d913d6adc26a3c7f2f4669da8abc6b4c30f7434`. Exactly two reviewed paths differ. `backend/notifications/dispatcher_delivery_test.go` is `a49698528d4acb49afcbe5716423db958763f8ea622af61db8b50953bb5e53f0` and `backend/notifications/scheduled_delivery_test.go` is `01a72a6d8c20c7fc717108d6343408b8fdc7b649df90b91dc10c4dc6b033e746`. Go formatting and backend whitespace checks passed. No product or dependency code changed.

The new typed DATA event carries the actual connection, exact synthetic recipient, recipient-specific ordinal and the gate that blocks that connection. The second `spent` DATA case verifies a new connection and the active attempt, catches conflicting sweep writes, and releases and joins on both success and failure. The first recipient-only DATA event can no longer satisfy that check. Existing `dataReady` and reply indexing remain available for legacy fixture callers. Rotated AUTH evidence is linked to each accepted DATA connection for the intended recipient, with distinct connections, original durable receipt IDs and distinct attempt IDs. The result marker is checked separately. Two-worker synchronization uses its own recipient and gate. Named tests, original matrix and effect limits remain. No reviewer compile, native fixture, UI, external service or application effect occurred.
