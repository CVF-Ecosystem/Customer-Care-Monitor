# R167 F03 raw identity repair worker return

Status: COMPLETE_PENDING_REVIEW
Risk: R2
Worker: Terra frontend REPAIR_WORKER
Reviewer: Sol independent R2 REVIEWER

Disposition: TEST_FAILURE_PENDING_INDEPENDENT_REVIEW. Root renewed release `fb0f9ea99ac5457493faae6eaced0c0a5d7e0794`, exact ACTIVE packet `7d60247a2e9f4cab53b5aa0d3f28bf56cc5890778af8e07ae2a1e31351215b54`. Exactly two seed paths changed. UI now stores server effective identity on guarded GET/PUT and uses exact raw identity or limited variants for same-target checks; new valid destinations remain saveable with explicit key. Existing tenant and stale request guards retained.

The one owner-approved additional offline batch exited 1: 24/25 tests passed; unusual saved custom address/default toggle assertion failed. At most one allowed typecheck ran and exited 0. Evidence `docs/reviews/probes/r167_f03_identity_20261204/frontend_batch.txt` SHA-256 `53b5bb912466dedddac6b93f875277d3bed37ba8289d66870a29573751350c8a`. UI batches now 4/4 including the owner extension; typechecks 3/3. There was no retry or post-failure source edit.

Worker hypothesis only: test beforeEach constructs the successful PUT response with the default effective URL before the individual test changes its setup to a custom saved URL; therefore the component receives the default from the simulated server and recognizes the later default toggle as unchanged. The assertion requires independently checking the fixture and actual product contract. The failure is not a pass and no complete F03 claim is made.

All 290 inherited backend source pins matched after the batch. No backend source edit, native compilation, DB/fixture, provider, browser, external network, package installation or deployment effect. The release commit timestamp 09:59:38+07 to return preparation 10:04:44+07 gives <=5m06s conservative wall window, not measured active time; cumulative activity and billing remain UNKNOWN. Source SHA-256:

- `frontend/src/views/Settings.vue`: `9d99194164cea8810609b717cfa4260fc93bb1a1a4feb88fea7a46ed3b11a544`
- `frontend/src/__tests__/ai-settings-binding.spec.ts`: `2e86f8894a73792341e10afb6050eeba81e2a86a09d092cdb4eaf41ccd596b3c`

## Return-Time Closeability Recheck

closeabilityDisposition: CLOSEABLE
outsideAuthorityBlockers: NONE
nextRepairRoute: REVIEWER_LOCAL_REPAIR
workerRedispatchAllowed: NO

Independent review determines the actual defect, outcome and causal controls. R164/R166 unmet attempts, reviewer limits and all F04–F07 holds remain.
