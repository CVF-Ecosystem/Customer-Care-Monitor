# R171 F03 bounded fixture verification causal draft

Risk: R2
Worker: Assigned test-only VERIFICATION_WORKER
Reviewer: Independent R2 REVIEWER distinct from worker
Disposition: DIAGNOSTIC_ONLY_PENDING_INDEPENDENT_REVIEW

R164, R166 and R167 completed repairs remain UNMET. R167 retained fourth UI batch 24/25, one failure, no skips; typecheck passed. UI batches 4/4 and typechecks 3/3 are consumed; retain all prior evidence, elapsed limits and UNKNOWN active/billing time. Owner separately authorized correction of the custom-test mock and exactly one selected test, not another suite or typecheck. REVIEW_COST_ESCALATION_REQUIRED remains recorded; this bounded DIAGNOSTIC_ONLY / VERIFY does not clear F03 causal audit or grant dependent implementation.

Observed fixture mechanism: beforeEach captures default effective base in the PUT response before the case changes the GET effective base to custom. Backend projects the saved effective base on successful model-only PUT. Independent review `docs/reviews/R167_F03_RAW_IDENTITY_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md` SHA 75db4f282222cd8990f13cb82f975c581d739fc70ee8747de0157968662f4bbd. Correct the case-local one-shot PUT response to return its custom effective base and retain all existing assertions without adding any. The selected case discriminates the mock mismatch. The real source behavior for this synthetic custom URL is all that can be evaluated.

Separately, independent static finding `docs/reviews/R167_F03_EXACT_SAVED_URL_STATIC_FINDING_2026-12-04.md` SHA a8c3ab4ebede83a19a3300e31cf98b929fe82864a445e51a2ebba56b8a786f30 describes Go-accepted `https://svc.123/v1` rejected by browser URL validation. It is not the observed test failure and is not tested or repaired by this action. F03 and exact saved URL preservation remain BLOCKED, independent of a passing selected case. Reopen any product fix only with separately reviewed causal assessment, scope and appropriate test authority. Preserve earlier native backend receipt and 290 pins as historical, not as evidence for this separate product edge.

Owner: Root. Stop on unexpected diff, wrong selected case/count, skipped selected case, failed assertion, unexpected effects, source drift or missing independent review. Reviewer independently checks baseline and mock/API semantics, exact diff and receipt; one invocation cannot be retried. A pass permits only fixture-defect scoped disposition; failure is retained without retry. No real provider or governance claim.
