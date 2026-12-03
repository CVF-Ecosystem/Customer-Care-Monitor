# R161 F01 consolidated same-tranche repair amendment proposal

Status: DRAFT_NOT_AUTHORITY
Risk: R2
Owner: Root ORCHESTRATOR.
Worker: Root WORK_ORDER_AUTHOR.
Reviewer: Sol 6.2 High independent REVIEWER.

R161 is BUILD_BLOCKED after independent CHANGES_REQUIRED; no F01 acceptance. This is a design proposal, not permission to execute, amend the immutable seed, reset counts or expand scope. The R161 work order hard cap has been reached and exceeded; an independently reviewed, action-specific amendment to the existing R161 packet and activation must explicitly admit any additional work.

## Findings and candidate repair

The exact-source independent review identifies F01-R1 legacy direct/wrapped JSON null compatibility; F01-R2 Unicode whitespace and mixed mask credential validation; F01-R3 selected-type storage keys; F01-R4 saved credentials incorrectly marked tested; and F01-R5 stale conflict alert after successful reload. Address all five together within existing source/test paths, with focused regressions covering both credential types, exact valid bytes, both output switch directions, legacy null encodings, rendered move controls and conflict/reload followed by a versioned save. Preserve all protected paths, destination identities, locking and manifest behavior. Verify no secrets in responses/logs. Review the retained backend and frontend receipts and final material against the SPEC; the historical manifest retry after credential/order changes remains outside the proven scope.

The first blocked-state legacy preflight also flagged two credential-like literals in `backend/mcp/job_outputs_test.go` lines 18–19; the gate did not print values. During the single admitted repair, the owning worker must verify these are deliberate synthetic fixtures and, only if verified synthetic, add the scoped `cvf-allow-secret-fixture` marker. Preserve the failed preflight evidence and rerun the scanner on the repaired candidate; never mark real secrets as fixtures.

## Accounting and proposed cumulative ceilings

Four focused batches identifiable, one MySQL/loopback SMTP integration campaign, two backend Linux binary compiles, three frontend typecheck invocations (two confirmed successful; second worker exit UNKNOWN), and one narrow backend recipient-set correction plus a frontend adjustment have already occurred. Worker active minutes were not independently measured; total active time and billing are UNKNOWN. The work order allowed six focused batches, two integration runs, one build/typecheck per layer, one repair round and 120 worker assessment minutes. Two backend compiles and three frontend typechecks exceed the one-per-layer interpretation; do not erase this deviation. The completed recipient-set correction had passing focused evidence; review defects are other initial-candidate defects, so failed-repair learning trigger is not established on current evidence. If contrary retained evidence establishes that the completed correction failed its declared outcome, enroll it in existing milestone repairControls and obtain independently reviewed causal audit before dependent IMPLEMENT.

Proposed ceiling, **cumulative**, not a reset: up to six focused batches total (two additional), two integration campaigns total (one additional), three backend binary compiles total (one additional), four frontend typechecks total (one additional), and two repair rounds total (one additional consolidated round). Additional active worker assessment at most 45 measured minutes; historical active time UNKNOWN prevents asserting a measured cumulative minute total. The two remaining focused batches are (1) all three backend package binaries in one sequential isolated MySQL/loopback SMTP campaign and (2) both frontend suites in one invocation on the same final source. One offline backend compile invocation builds the three package binaries; verify owned MySQL fixture identity and cleanup before and after integration. Stop on any cap, failed isolation, unexpected scope or failed repair outcome; no serial retries. A further new effect or ceiling requires explicit authority and independent review.

Root has adopted these increment limits in principle; this draft is not activation. Retain the original R161 tranche, authority seed, prior packet and all cumulative costs; no renamed or reset tranche. Record a reviewed exact amendment and its activation before implementation.

## Review and continuation

Independent reviewer must check proposal, acceptance coverage, source, regression results and exact hashes; separately resolve changed-worktree custody, source/test/receipt provenance and resource cleanup. If a completed repair fails its declared outcome, record pinned evidence, cumulative costs, UNKNOWNs, causal chain, finite discriminator and independent audit before dependent implementation. Return CHANGES_REQUIRED on unmet criteria. No real provider/network, production data, browser, deployment, publication, live governance claim or release is admitted by this proposal. F02-F07, M2-04, M3, VN-15, R139, R151, R154/RC-01 and Facebook/Zalo OA remain open or held as before.
