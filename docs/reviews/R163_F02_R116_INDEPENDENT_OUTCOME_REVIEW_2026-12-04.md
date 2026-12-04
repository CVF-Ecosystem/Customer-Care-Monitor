# R163 F02 and R116 independent outcome review

Risk: R2
Worker: Sol 6.2 Medium IMPLEMENTATION_WORKER
Reviewer: Sol 6.2 High independent R2 REVIEWER
Disposition: REVIEW_PASS_SCOPED_MATERIAL

I reviewed the exact released ACTIVE packet `8182100606bdf5015adcc7fe8db4c76e133277031a9ccb9e6b8f241768de9e44` at release commit `3e66f2de57327df751a5ee928de64659d6cbcc0d`. The worktree matches the 283-entry Go inventory and all 14 admitted material paths. The three changes from the held baseline match the approved replacement bytes. The archived native receipt matches the original receipt, SHA-256 `9d2fe84c7c2d4bfe5a9fa29e847fec0a8df5c573d14929844ac44e14f9911b44`. Both original compiled binaries match the native receipt. The worker return SHA-256 is `126cbd1a177469f66f27741a2a244f145229dd6535b68eba0651d38be9f7538a`. [Native receipt](probes/r163_f02_r116_20261204/worker_native_receipt.json) · [Worker return](R163_F02_R116_WORKER_RETURN_2026-12-04.md)

## F02 demo reset

| Spec criterion | Independent finding |
| --- | --- |
| F02-01 and F02-02 | The MySQL handler suite verified the seven exact import groups, a successful owner reset, idempotent repeat, and row-equality preservation outside the manifest in mixed data. The JWT/tenant/role route fixture rejected member and invalid JWT requests, and the synthetic settings logger control remained effective. |
| F02-03 | Legacy and invalid manifests, modified or missing rows, wrong-tenant children, extra consumers, and collation-equivalent job references refused before deletion. The alias repair preserved current reads, parent locks, exact predicates and native collation. The fixture checked InnoDB and the applicable restrictive foreign keys. |
| F02-04 | The native cases exercised concurrent import, stale witness rejection, create and edit on both sides of reset, the ordinary reservation on both sides, and a concurrently admitted child that survived the failed reset. The product job routes keep tenant/parent fencing and allow unchanged legacy inputs while rejecting new references to missing channels. |
| F02-05 | All four trigger-injection subcases passed and retained the pre-transaction state after each failed insert, delete or settings write. |
| F02-06 | The exact API CORS regression passed. The handler suite checked malformed/multiple witnesses, cache posture and existing F01 job output behavior. Retained frontend evidence matches the five current frontend and admin-doc pins, with 34/34 tests, including eight dashboard reset checks, and a passing typecheck. The sole production dashboard reset caller sends the quoted witness from the confirmation snapshot. |

Both controlled comparisons were reconstructed from the exact product query template and the native target collations. The four recomputed SQL hashes match the receipt. The old broad form returned 3569/HY000 in both query shapes and the source-specific form succeeded in both. This identifies a real failure mode and verifies the bounded repair. The exact statement and phase of the prior unclassified 3569 event remain unknown. Retain initial 8/14 handler results, the 3064 fixture setup failure, the later 3569 event and earlier frontend 30/31 before the corrected 34/34 run. [F02 specification](../specs/CR7_F02_DEMO_RESET_2026-12-03.md) · [Original blocked review](R162_F02_FINAL_CONDITIONAL_BLOCKED_INDEPENDENT_REVIEW_2026-12-03.md) · [Retained frontend evidence](probes/r162_f02_20261203/frontend_repair_execution.json)

## Historical R116 compatibility

The two named native tests and both revoke/source subcases passed exactly once. The strong-witness change reaches the legacy provenance conflict with its specific HTTP 409 response. Assertions verify marker settings, original run and snapshot, receipt, revision, request and event history, and retain the separate destructive-route lineage assertions and transport overlap. No other historical test or provider path is included in this acceptance. [Native verdicts](probes/r163_f02_r116_20261204/worker_native_receipt.json)

The original offline compile exited 0 at 108.578 seconds. The native runs recorded one API test, 14 handler tests with 30 subcases, and two historical tests with two subcases. There were zero skips or nonzero test exits. One additional MySQL daemon ran for 170.125 seconds including cleanup, with two synthetic schemas and three readonly test runners sharing its exact internal namespace. The receipt confirms removal and absence of the three runners, database and network with no owner-label residue. Cumulative budgets are 4/4 MySQL fixtures and 2/2 offline compile invocations. Exact historical active time and billing remain unknown. This review did not start a fixture or run application tests. [Native receipt](probes/r163_f02_r116_20261204/worker_native_receipt.json)

I accept the scoped F02 application behavior and the named R116 compatibility supplement for the reviewed source set. The independent reviewer-fast invocation passed seven applicable controls and reported routing inapplicable. CR7 product acceptance remains pending with F03 through F07 owned by Root. Production, browser, live governance and deployment evidence are outside this review. Root's exact material commit, independent committed-range verification and closure continuity remain required. [Reviewer-fast receipt](probes/r163_f02_r116_20261204/reviewer_fast_active_receipt.txt)
