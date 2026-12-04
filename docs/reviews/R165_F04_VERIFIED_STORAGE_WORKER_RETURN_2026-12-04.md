# R165 F04 verified storage worker return

Status: COMPLETE_PENDING_REVIEW
Risk: R2
Worker: Assigned storage and native fixture IMPLEMENTATION_WORKER
Reviewer: Independent R2 REVIEWER distinct from workers

Root released source work and two separately authorized native attempts from `ac868aca901a1f5d59c050998c27186bedb11936` under ACTIVE packet SHA `38256f2faa15a39a86882e103edf8bbedb8cb30c7f1aadc87ae858f3f25d6270`. Root read and archived the second receipt after the worker turn ended; this return consolidates that readback and the retained worker evidence. Independent review is pending.

Attempt 1 receipt `docs/reviews/probes/r165_f04_20261204/worker_attempt_01_receipt.json` SHA `ffe22fa08390c3f68c27ebf511e01bf078e80b5e6d2d8cc0bbfa9e65a161cbe0`: both compile subprocesses passed, all 15 storage tests and six subcases passed, and CLI had 23/24 subcases with preview_same failed. Resources were absent and post-pins matched. Independent review `docs/reviews/R165_F04_ATTEMPT_01_AND_FIXTURE_REPAIR_INDEPENDENT_REVIEW_2026-12-04.md` SHA `cd46ed79383ef862a24d1cb2be644c62b4711b620d8bbd0051ef4c0d9e329a82` accepted one exact fixture whitespace expectation correction; the original failure and receipt remain.

Attempt 2 receipt `docs/reviews/probes/r165_f04_20261204/worker_attempt_02_receipt.json` SHA `f60519f238aa8956aa1400608ea69141318c07b3a5071df505abab50db0850d1` reports pass. Both offline compile subprocesses exited 0 (2.672s and 2.594s); native fixture duration 32.407s. Storage had 21/21 test nodes including six subcases and CLI had 25/25 nodes including 24 subcases; both runners exit 0, no failed, skipped or unexpected tests, and scoped effect records match. Six CLI witnesses and the storage shared-lock witness appeared; the controlled CLI reports one listener with peak one and peak two child processes. This receipt reports the expected 26 CLI starts and two writer helpers through its case-effect matrix.

The 297 source pins matched after the run, manifest SHA `52507b9d28c2b09d74aef8862704659af64c1d2ed3bdfa3e7cca635236df675f`. Both binary pins and protected inventory matched, four owned resources were absent, and zero external requests or published ports were reported. Two compile batches and two fixture campaigns were consumed; at most one independently authorized reviewer replay remains within each cap. Exact active/billing time across workers is UNKNOWN; receipt native durations are measured execution only. Synthetic local protocol evidence does not establish vendor conformance, unsupported platform behavior, real-provider governance, hosted CI, deployment, full CR7 completion or F03 repair. F03 remains blocked with its own static saved-URL finding and review-cost escalation.

## Return-Time Closeability Recheck

closeabilityDisposition: CLOSEABLE
outsideAuthorityBlockers: NONE
nextRepairRoute: REVIEWER_LOCAL_REPAIR
workerRedispatchAllowed: NO

Independent review and Root material disposition remain required; no FREEZE is claimed.
