# R157 — CCM M2-09 OpenAI verification

Status: COMPLETE_PENDING_REVIEW
workOrderStatusGrammar: cvf.workOrderStatusGrammar@1.0.0
Tranche: CCMAI-RUNTIME-157
Risk: R2
Authority: `CVF_SESSION/authority/CCMAI-RUNTIME-157.json`
Technical worker: Sol 6.2 Medium
Corpus worker: Terra 6.1 High
Independent reviewer and commit steward: Root

## Intake, design and verification contract

The Owner authorized a synthetic-only test using the parent CVF web OpenAI credential. A 1 December billing screenshot shows USD 50.81 expiring 2 December. Root confirmed the sole key in the designated local CVF web file matches the Owner-provided suffix. No key, screenshot identifiers or headers are retained as evidence. The screenshot gives a date, not an exact time. All requests must finish before local midnight on 1 December (17:00 UTC). No account changes, automatic retries or reusing historical campaign budgets. Product source is the clean Git archive of e389026e7486904c01547c8e9c9706626bd83513. Governance-only commits are permitted descendants; compare backend tree hashes.

A. Use a dedicated Docker MySQL 8.0 (sha256:7dcddc01f13bab2f15cde676d44d01f61fc9f99fe7785e86196dfc07d358ae2b) and isolated bridge, app startup via CCM CLI, normal authentication, manual Pancake fake complaint and empty conversation. Scope names to ccm-m2 resources, tmpfs for new DB or owned disposable volume, no exposed host DB, bind app only on loopback. Keep the provider closed during negatives. The technical worker's request observer records attempted outgoing traffic without credentials. A reader without jobs write must receive 403 for the same eligible conversation; an owner processing the empty case must receive WAIT_DATA/NOT_RUN. Require zero external requests, zero provider attempts and no reserved call before positive admission. Preserve actual failure if any; after a local pre-request harness failure, fix the proven cause in scope without resetting effects or public claims.

B. Only after Root validates the negative receipt, allow the single synthetic complaint via native backend with gpt-5.4-mini-2026-03-17, official Chat Completions, at most 6000 input bytes, 768 output tokens and 60 seconds per call. Secret from CVF web only, no complete dotenv source/mount, temporary access-controlled file outside worktree or memory-backed per-process key delivery. No retries. Reserve call before sending. Record the sanitized exact wire request/response and observed token counts. Validate the native proposal, source ID, text quotes and DB readback, or record failure/unknown with actual counts. Root reviews genuine receipts. Pricing reference https://developers.openai.com/api/docs/models/gpt-5.4-mini (standard text USD 0.75/4.50 per million input/output tokens). Projected cost is separate from final billing. Keep the combined request count below or equal to 40 and aggregate worst-case cost below or equal to USD 5. Stop on uncertainty about effects or spend.

C. Terra authors 24 Vietnamese cases, four in each agreed group. Root independently inspects labels and evidence before observing outputs. Keep eight holdout cases separate. Once subphase B has settled and Root releases the tester input, OpenAI may assess four batches of four development conversations, up to 1200 output tokens per batch. Prompts receive only invented turns and IDs, with no gold or holdout. Pin the model, cumulative ledger, token limits, no retries and expiry as above. Distinguish provider-side tester agreement from CCM production quality. Unused budget stays unused. Persist sanitized wire and label comparisons and evidence under docs/reviews/probes/r157_m2_openai_20261201. Reviewer independently checks roles, caps, source, receipts, raw statuses and cleanup. Preserve failures and separately own unmet criteria. No changes to app, core, provider credentials, M3 or pilot. No external publication.

## Gate-To-Role Closeability Contract

closeabilityContractVersion: cvf.gate-role-closeability@1.0.0
closeabilityDisposition: CLOSEABLE
returnTimeRecheck: REQUIRED_BEFORE_REPAIR
implementationTopologyPolicy: EXACT_PATHS_WITH_NO_FORESEEABLE_SPLIT
foreseeableFileSplitDisposition: NOT_REQUIRED_UNDER_SIZE_BUDGET

| gateId | mustPassBy | repairOwner | repairPhase | mutationSurface | topology | commitOwner | commitPhase | dependsOn |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| authorization_review | PRE_DISPATCH | orchestrator | PRE_DISPATCH | reviewed exact seed packet and effects | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | NONE |
| pre_dispatch_gate | PRE_DISPATCH | orchestrator | PRE_DISPATCH | exact packet and activation evidence | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | authorization_review |
| dispatch_continuity | IMPLEMENTATION | session-sync-steward | IMPLEMENTATION | CVF_SESSION/handoffs/AGENT_HANDOFF_R157_M2_VERIFY.md material-SHA marker | EXACT_PATHS | session-sync-steward | DISPATCH_CONTINUITY_COMMIT | pre_dispatch_gate |
| focused_checker_tests | WORKER_RETURN | implementation-worker | WORKER_RETURN | bounded source and evidence checks | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| adif_integrity | WORKER_RETURN | implementation-worker | WORKER_RETURN | observed evidence and consumption ledger | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests |
| pre_implementation_autorun | IMPLEMENTATION | implementation-worker | IMPLEMENTATION | admission pin and runtime preconditions | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| worker_return_fast | WORKER_RETURN | implementation-worker | WORKER_RETURN | redacted receipts and corpus assessment | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests,adif_integrity,pre_implementation_autorun |
| reviewer_fast | REVIEW | reviewer | REVIEW | independent evidence and corpus review | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | worker_return_fast |
| pre_commit | PRE_MATERIAL_COMMIT | reviewer | PRE_MATERIAL_COMMIT | reviewed final allowed evidence scope | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | reviewer_fast |
| terminal_completion_review | POST_MATERIAL | reviewer | POST_MATERIAL | bounded question disposition and remainder | EXACT_PATHS | commit-steward | CONTINUITY_COMMIT | pre_commit |
| continuity | CONTINUITY_COMMIT | session-sync-steward | CONTINUITY_COMMIT | exact handoff status memory and index | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | terminal_completion_review |
| committed_range_closure | POST_MATERIAL_CLOSURE | reviewer | POST_MATERIAL_CLOSURE | reviewed committed range | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | continuity |

## Canonical M2 coverage

```cvf-milestone-coverage-json
{
  "schemaVersion": "cvf.milestoneCoverage@1.0.0",
  "authority": {
    "path": "docs/reviews/planning/CCMA_PRODUCT_DELIVERY_ROADMAP_2026-10-13.md",
    "heading": "## 6. M2 — Nguồn → gate → AI → đề xuất",
    "sha256": "2843a0bdbd233923cb5da3a0b1f36450efef9fc4ffd1df094605ba99942186e3"
  },
  "milestone": {
    "id": "M2",
    "consumer": "Product Owner and Customer-Care-Monitor operators",
    "outcome": "Accepted current-source evidence for M2-01 through M2-09",
    "checkpoint": {
      "trigger": "Independent review of this finite verification and remaining milestone gaps",
      "owner": "Root orchestrator and independent reviewer",
      "decision": "Preserve open product disposition and choose next separately admitted action"
    }
  },
  "phase": "DISPATCH",
  "action": {
    "kind": "VERIFY",
    "selected": [
      "M2-09"
    ],
    "owner": "Sol implementation-worker and Terra implementation-worker for corpus preparation; Root independent corpus reviewer",
    "output": "Bounded redacted M2-09 technical and corpus assessment returns to Root",
    "budgetMinutes": 90,
    "stop": "Stop on unmet admission, source, effect-specific account, budget, isolation, instrumentation, safety or time requirements",
    "next": "Root independently reviews actual evidence and retains remaining M2 dispositions",
    "question": "Can current source produce bounded allowed real-call and denied/WAIT zero-call evidence, and is the invented corpus suitable for candidate evaluation?",
    "sourceBoundary": "Reviewed clean source e389026e resolved to full SHA, isolated MySQL 8, invented corpus and at most one first positive physical attempt"
  },
  "rows": [
    {
      "id": "M2-01",
      "state": "UNKNOWN",
      "gap": "Current-source tenant permission and disclosure controls lack accepted complete evidence",
      "owner": "Root ORCHESTRATOR and Product/Data Owner as applicable",
      "destination": "Independently reviewed current-source M2-01 evidence and disposition",
      "evidence": []
    },
    {
      "id": "M2-02",
      "state": "UNKNOWN",
      "gap": "WAIT_DATA missing-data fields and handling lack accepted current-source evidence",
      "owner": "Root ORCHESTRATOR and Product/Data Owner as applicable",
      "destination": "Independently reviewed current-source M2-02 evidence and disposition",
      "evidence": []
    },
    {
      "id": "M2-03",
      "state": "UNKNOWN",
      "gap": "Eligibility, execution mode and disposition across all stages lack complete current-source evidence",
      "owner": "Root ORCHESTRATOR and Product/Data Owner as applicable",
      "destination": "Independently reviewed current-source M2-03 evidence and disposition",
      "evidence": []
    },
    {
      "id": "M2-04",
      "state": "UNKNOWN",
      "gap": "All enabled entry paths need shared admission proof or specifically accepted disabled or out-of-scope disposition",
      "owner": "Root ORCHESTRATOR and Product/Data Owner as applicable",
      "destination": "Independently reviewed current-source M2-04 evidence and disposition",
      "evidence": []
    },
    {
      "id": "M2-05",
      "state": "UNKNOWN",
      "gap": "Budget reservation, reconciliation, concurrency and failure lifecycle need current-source proof",
      "owner": "Root ORCHESTRATOR and Product/Data Owner as applicable",
      "destination": "Independently reviewed current-source M2-05 evidence and disposition",
      "evidence": []
    },
    {
      "id": "M2-06",
      "state": "UNKNOWN",
      "gap": "Proposal source and message identity binding and malformed or stale evidence rejection need proof",
      "owner": "Root ORCHESTRATOR and Product/Data Owner as applicable",
      "destination": "Independently reviewed current-source M2-06 evidence and disposition",
      "evidence": []
    },
    {
      "id": "M2-07",
      "state": "UNKNOWN",
      "gap": "Retry and cancel lifecycle and duplicate or unknown outcome handling need current-source proof",
      "owner": "Root ORCHESTRATOR and Product/Data Owner as applicable",
      "destination": "Independently reviewed current-source M2-07 evidence and disposition",
      "evidence": []
    },
    {
      "id": "M2-08",
      "state": "UNKNOWN",
      "gap": "Complete current-source audit identity, redacted usage and cost treatment need proof",
      "owner": "Root ORCHESTRATOR and Product/Data Owner as applicable",
      "destination": "Independently reviewed current-source M2-08 evidence and disposition",
      "evidence": []
    },
    {
      "id": "M2-09",
      "state": "UNKNOWN",
      "gap": "Fresh real allowed request and response with usage and measured denied and WAIT zero-call evidence are not yet accepted",
      "owner": "Root ORCHESTRATOR and Product/Data Owner as applicable",
      "destination": "Independently reviewed current-source M2-09 evidence and disposition",
      "evidence": []
    }
  ],
  "supportingWork": [],
  "conclusions": {
    "tranche": "PENDING",
    "trancheSummary": "Finite verification awaits admission and execution",
    "trancheEvidence": [],
    "product": "PENDING",
    "productSummary": "All nine M2 criteria remain open until accepted current-source proof and disposition",
    "acceptance": [],
    "owner": "Root owns aggregate disposition; Product Owner retains product acceptance"
  }
}
```
