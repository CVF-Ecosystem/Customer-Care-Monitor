# R166 F03 UI causal repair worker return

Status: COMPLETE_PENDING_REVIEW
Risk: R2
Worker: Terra frontend REPAIR_WORKER
Reviewer: Sol independent R2 REVIEWER

Disposition: SELF_IDENTIFIED_UNMET_PENDING_INDEPENDENT_REVIEW. Root release `e31d54c22c0259a3923afe8708e66225a584be63`, exact ACTIVE packet `d3bc01a467a7c8070a17f75b234332aba7964cc256f1cdb6ec226a1f2d7af4ab`. Changed only the three reviewed paths. Save now settles older loading state, stale completion remains generation guarded, invalid destination classes and tenant/loading admission are guarded, and the guide is reconciled.

One authorized offline grouped UI batch passed 17/17, zero skips; one typecheck exited 0. Retained `docs/reviews/probes/r166_f03_ui_20261204/frontend_batch.txt` SHA-256 `25b9e13dd0e534671041159ef4794ee2afefbad07c87f680559e12210bd01d4f`. Backend 290/290 source pins remained exact. No backend edit, native compile, database, fixture, external provider or browser effect. UI batch cumulative 3/3, typechecks 2/3; R164 native compiles 2/3 and fixtures 1/3 remain retained.

After the batch, a separate local read-only Node URL parsing check found a missing hard-negative: `https://@api.openai.com/v1` parses with empty username and password and the same origin/path; the current UI may regard it as unchanged although backend rejects any userinfo. The local check `docs/reviews/probes/r166_f03_ui_20261204/empty_userinfo_self_check.json` SHA-256 `9450d1df6bd6d1e378803c20f4cdfd872fc7424e2a672cd8f782c417b7162892` sent no application request. The new tests did not exercise empty userinfo. No further code or rerun was made. The repair therefore cannot claim the complete invalid-userinfo acceptance condition; independent reviewer must decide actual disposition and causal-enrollment consequences.

Release commit timestamp 09:28:24+07 to self-check by 09:32:19+07 gives <=3m55s wall bound for this worker window, not measured active time; prior role time and billing remain UNKNOWN. Exact changed-file hashes:

- `frontend/src/views/Settings.vue` SHA-256 `6f88fcda0611a9dde48c745110d5fe0ad7923b51ac8d83093930a418f9f39dea`
- `frontend/src/__tests__/ai-settings-binding.spec.ts` SHA-256 `e1277d22a14ac0a69bef5379a9ebdae30754112a82116c9d70ccbc4e864baad7`
- `docs/usage/ai-settings.md` SHA-256 `0df38ebc05ee5832c4ea8645bfdad29af511833d5e56039834e67a41eaee88ff`

## Return-Time Closeability Recheck

closeabilityDisposition: CLOSEABLE
outsideAuthorityBlockers: NONE
nextRepairRoute: REVIEWER_LOCAL_REPAIR
workerRedispatchAllowed: NO

Independent R2 outcome and causality review are required. No F03, CR7 or live governance acceptance.
