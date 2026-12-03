# R161 F01 job output credentials worker return

Status: BLOCKED_WITH_REASON
Risk: R2
Worker: Sol 6.2 Medium backend and Terra 6.1 High frontend
Reviewer: Sol 6.2 High independent reviewer
Self-declared worker-return artifact: yes

## Scope and authority

The worker return covers CR7-F01 on active dispatch commit `4d1ba54292ad8d1f40f6e4572bb0165bd7f9d869`. The committed seed, reviewed SPEC and active work order define the binding. The current Core pin is `5e31218cb0942839d075a324f8696e84b004d7ee`. The resumed workspace doctor reports 29/29 checks. [Active handoff](../../CVF_SESSION/handoffs/AGENT_HANDOFF_R161_F01_2026-12-03.md) · [Work order](../work_orders/CCMAI_RUNTIME_161_F01_JOB_OUTPUT_CREDENTIALS.md) · [SPEC](../specs/CR7_F01_JOB_OUTPUT_CREDENTIALS_2026-12-03.md)

## Backend

HTTP job list, detail and create, and MCP job list use a shared public projection. The projection returns public destination and template fields, credential-presence booleans, stable destination IDs and an output configuration version. The model excludes internal output JSON from default serialization, including when embedded in a job run. Create and update keep credential-bearing SQL parameters off application logs.

Edits with omitted outputs preserve the stored configuration. Edits carrying outputs lock the tenant's job row, check the version and destination IDs, validate the complete list, and write the new version and configuration atomically. Legacy IDs remain stable through the first edit and reorder. A destination change requires a new credential where required. Clearing a password applies to email without an SMTP username. Existing dispatcher identity, manifest and receipt logic was reused.

| Native evidence | Observation |
| --- | --- |
| `TestR161OutputProjectionAndMerge` | Passed all eight named negative subtests and positive controls for legacy wrapper, optional clearing, replacement and reordering. Direct and nested model JSON excluded the credential markers. |
| `TestR161JobOutputHTTP` | Passed with real JWT, tenant and jobs-permission middleware around HTTP handlers. Verified create/list/detail, unchanged bytes on omission, cross-tenant lookup, cross-job IDs, a concurrent 200/409 pair, atomic rollback and bounded errors without credential markers in application SQL logs. |
| `TestR161MCPJobOutputs` | Passed mounted bearer-authenticated MCP tests for member/owner output projection, cross-tenant denial and corrupt-record error. |
| `TestR161OutputDeliverySMTP` | Passed loopback SMTP. Both fresh manifests contain the same output identity keys across reorder. Two recipients with the same delivery identity used the expected per-entry synthetic authentication in the new order. Four sent receipts were observed across two fresh runs. |

Two offline Linux test-binary compilations exited 0. The second built the delivered files after recipient-set deduplication and strengthening the mounted HTTP coverage. The single sequential integration campaign invoked the three package binaries with `-test.run=^TestR161 -test.v -test.timeout=80s`. Each exited 0 with zero failures or skips. The condensed receipt records exact hashes, package exits, names and test environment. [Backend test receipt](probes/r161_f01_20261203/backend_test_receipt.json)

Worker test containers used read-only mounts and `--pull never`. The MySQL container used the owned internal Docker bridge and tmpfs. Root later removed the MySQL container, network and local fixture DSN. SMTP stayed on the test container's loopback interface. There were no live AI provider calls or sends to external recipients. [Cleanup handoff](../../CVF_SESSION/handoffs/AGENT_HANDOFF_R161_F01_2026-12-03.md)

## Frontend

Editing an existing destination starts with a blank credential field and separate credential-presence status. The form sends the current version and stable destination IDs only for an output edit. Destination changes invalidate prior tests. Output reordering preserves the row identity attached to the credential action.

The frontend worker reported 12/12 focused Vitest tests and a passing typecheck before the final reorder adjustment. After that adjustment, the retained Vitest cache marked both `job-outputs.spec.ts` and `jobs-screens.spec.ts` successful. That cache records suite results without a test count or process exit. The final worker typecheck exit was unreported. Root independently ran Vitest with `--root frontend`, both files and `--reporter=json` on the final worktree. It exited 0 with 12 passed and zero failures or skips. Root also ran `vue-tsc -b frontend/tsconfig.json --force` and observed exit 0. [Frontend test receipt](probes/r161_f01_20261203/frontend_test_receipt.json) · [Verification checkpoint](../../CVF_SESSION/handoffs/AGENT_HANDOFF_R161_F01_2026-12-03.md)

## Invocation accounting

| Work order limit | Observed use and disposition |
| --- | --- |
| Six focused test batches | Four batches identifiable in the handoff and receipts. One backend package group, two frontend worker groups before and after the reorder change, and one final frontend group by Root. The backend group launched the three package binaries sequentially. |
| Two integration runs | One owned MySQL/loopback SMTP campaign. Three package containers, all exit 0, with zero failures or skips. Root checked MySQL readiness separately and removed the owned fixture afterward. |
| One build/typecheck per layer | The worker invoked Linux test-binary compilation twice, exceeding a one-invocation interpretation of the backend limit. Both exited 0. The first compiled the earlier candidate. The frontend worker invoked typecheck before and after the reorder adjustment, and Root performed one further exact-content typecheck. Three invocations and two confirmed exits of 0 against the one-typecheck limit. The second worker exit is unknown. These counts remain visible for reviewer and orchestrator disposition. |
| One repair round before review | One narrow backend recipient-set correction after pre-return feedback, plus the frontend adjustment incorporated before return. No additional implementation is dispatched by this artifact. |
| 120 minutes of worker assessment | Exact active minutes were not independently instrumented. Source and binary timestamps are retained, without treating elapsed wall time as measured worker assessment. |

Neither the preliminary compile nor pre-reorder frontend pass substitutes for final-content evidence. The interim exact-material review was interrupted by reviewer authentication failures, separately from the test outcomes.

The standalone return-time closeability guard reported zero violations. The first package-profile worker-return check reported 6/7 because the simultaneously created independent review was missing its top-level risk declaration. The reviewer added the field. A second invocation with the active work order and the canonical worker-return packet reported 7/7, including the role control on both artifacts. The gate verifies repository checks. The review findings and cap disposition remain open.

## Evidence boundary

The frontend proof uses component tests. Fresh delivery evidence covers the reordered configuration and fresh manifests. Retry against a historical manifest after reordering duplicate delivery identities remains outside this proof. The version guarantee assumes cooperating upgraded writers. The product owner retains any credential rotation, and F06 owns notification scheduling. The independent review returned CHANGES_REQUIRED for the first candidate. This return preserves that candidate and its observations for the orchestrator's repair disposition. [Independent review](R161_F01_INDEPENDENT_IMPLEMENTATION_REVIEW_2026-12-03.md)

## Return-Time Closeability Recheck

closeabilityDisposition: UNCLOSEABLE_PACKET_CONTRADICTION
outsideAuthorityBlockers: Independent review returned CHANGES_REQUIRED with five findings. The current invocation cap cannot support exact repaired-candidate evidence.
nextRepairRoute: CONSOLIDATED_ORCHESTRATOR_AMENDMENT
workerRedispatchAllowed: NO

Source and test edits stay inside the R161 worker paths. This return and condensed evidence use the authorized R161 review paths. A consolidated repair packet can keep the existing objective, owners, source scope and R2 ceiling. It must account for the spent invocations, explicitly bound the additional compile, typecheck and verification, and record the reviewer findings before any worker redispatch. Workers made no commits.
