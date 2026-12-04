# R170 F07 invitation atomicity worker return

Status: COMPLETE_PENDING_REVIEW
Risk: R2
Worker: Assigned R170 invite and password IMPLEMENTATION_WORKER
Reviewer: Independent R170 R2 REVIEWER distinct from implementation worker

## Source and release

Root released the four worker paths from `2823eef5ef7905a7649c1ed9cda217489cebdc1b`, then released a single native campaign under ACTIVE packet SHA-256 `3d669780b60781b748d8446aede8825346cf5b58d5d5051219e0d2429e952393` after independent candidate review. The 304-input [frozen source manifest](probes/r170_f07_20261204/worker_attempt_01_source_pins.json) SHA-256 `6af87ff8132c06b46cf6dea99accfa9ff39634f0bd29ab94336a62090e1dd341` matches the original release inventory and post-run source readback.

| Worker path | Frozen raw SHA-256 |
| --- | --- |
| `backend/api/handlers/users.go` | `d24723471f53dd007c913fea9f673c79a61976c3c3631a9b9a92015e35b0614c` |
| `backend/pkg/password/password.go` | `e4f65978c59c2071533641842d026ad9ca43168d30e6bb5e18a50fa0a721ec16` |
| `backend/pkg/password/password_test.go` | `98121b228089536a0aeb3e62a341af41661489bc621d231436ddae604d8f2f98` |
| `backend/api/users_invite_atomicity_test.go` | `5bc6863d7ed13204a8e45076f4a5dbbeaa14cdeebfc2c970ad984a190598d912` |

The mounted invite now uses one request-context transaction for the account and membership. It reports success with committed fields after commit and returns bounded errors for validation, native conflicts and storage failures. Existing accounts keep their stored identity and credentials. The shared new-password validator bounds bcrypt inputs at 72 UTF-8 bytes and applies the existing complexity requirements.

## Actual evidence and custody

The [attempt 01 native receipt](probes/r170_f07_20261204/worker_attempt_01_receipt.json) SHA-256 `ab0b6aa588bd701f976697cc656a425603649d4370ad7df61bb25f4b04dc4fcb` matches the owned original byte for byte. The single offline Go compile exited 0 in 9.453 seconds. The campaign took 29.703 seconds on one uniquely owned MySQL fixture. Both serial runner processes and containers exited 0.

| Native evidence | Actual |
| --- | --- |
| Shared password and retained hash cases | 14/14 selected nodes passed, including four exact ASCII/UTF-8 boundary effects |
| Mounted API and retained reset hierarchy | 26/26 selected nodes passed |
| Invite effects | 20 exact rows, 24 in-process invite requests, six named witnesses |
| Native 1062 conflict counters | One target-account collision and one target-membership collision |
| Injected faults | Six exercised scopes, including a native rollback after membership insertion before the attempted commit |
| Scope and cleanup | Zero failed, skipped, or unexpected test nodes, zero HTTP listeners, zero external requests, no unsafe output categories, all four owned resources removed and verified absent |

Binary SHA-256 values were `09f4334eca488954510746310d4c681f3cc4846f791401730551e8861b07935d` for `password.test` and `5ecef34fad5df5e1e3c761538f939afd08d5a45c6b7ab2f0769becf9a12fb617` for `api.test`. The receipt records matching protected inventory and post-run pins. One compile and one native campaign are consumed. Active worker and reviewer time outside the recorded process measurements is UNKNOWN.

The known-abort witness covers an observed SQL rollback and the failed commit response. Ambiguous network acknowledgment was untested. Evidence is limited to the local invitation and new-password behavior. The broader F06 delivery and UI hold remains open. Production, live governance, and product-wide acceptance remain outside this result.

## Return-Time Closeability Recheck

closeabilityDisposition: CLOSEABLE
outsideAuthorityBlockers: NONE
nextRepairRoute: REVIEWER_LOCAL_REPAIR
workerRedispatchAllowed: NO

Independent outcome disposition and Root-owned material and continuity decisions follow the worker return.
