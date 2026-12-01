# R159 synchronous MCP intervention-job rejection

Status: COMPLETE_PENDING_REVIEW
Tranche: CCMAI-RUNTIME-159
Authority: `CVF_SESSION/authority/CCMAI-RUNTIME-159.json`
Risk: R2
Worker: Terra implementation worker
Reviewer: Root independent reviewer
workOrderStatusGrammar: cvf.workOrderStatusGrammar@1.0.0

## Intake and design

R158 identified a source-level gap. The tenant-scoped MCP `trigger_job` path could hand an `intervention` job to ordinary dispatch and return a run ID before the asynchronous Analyzer rejected that type. R159 covers one preventive correction at the synchronous boundary and a focused regression. No runtime diagnosis or newly observed external effect follows from R158.

## Specification and worker boundary

- Preserve authorization and the tenant-scoped job lookup, not-found behavior, and existing invalid-argument precedence. A valid same-tenant MCP `trigger_job` request for an `intervention` job must return the existing MCP tool-error shape with `intervention_manual_only` synchronously before config, reservation, worker admission or scheduling. It must return no run ID. Keep ordinary analysis/classification dispatch behavior and manual intervention handling.
- Apply the guard in `backend/mcp/handlers.go` after existing authorization, tenant-scoped lookup and argument validation and before shared `jobdispatch`. Use `backend/mcp/trigger_execution_test.go` for the focused regression. No worker edits to other source, seeds, policy, workflow, continuity, activation or catalog.
- Add one focused native component regression through the ordinary MCP entry point with a synthetic same-tenant job. Check no configuration load, startup, reservation record or success acknowledgement. Existing valid ordinary-job, argument and scoped lookup regression checks retain their expected results. Root independently runs the targeted component tests with one owned isolated MySQL instance. No live backend process, provider, customer data, provider credentials, browser, external network, dependency download, production, push, merge or deployment. Local component checks support the MCP control, and live AI governance requires its own evidence.
- Terra reports exact changed paths, source/authorization pin, test commands and outcomes, negative observations and stop reasons in `docs/reviews/R159_MCP_INTERVENTION_WORKER_RETURN_2026-12-01.md`. Root independently checks the location and ordering and the focused regression. Stop within 30 active minutes, on a fixture/identity blocker, or when a needed remedy exceeds the seed. M2-04 broader runtime/effect acceptance and the separate Product Owner VN-15 decision remain open. Keep R139/M3, R151, R154/RC-01 and Facebook/Zalo OA dispositions.

## Gate-To-Role Closeability Contract

closeabilityContractVersion: cvf.gate-role-closeability@1.0.0
closeabilityDisposition: CLOSEABLE
returnTimeRecheck: REQUIRED_BEFORE_REPAIR
implementationTopologyPolicy: EXACT_PATHS_WITH_NO_FORESEEABLE_SPLIT
foreseeableFileSplitDisposition: NOT_REQUIRED_UNDER_SIZE_BUDGET

| gateId | mustPassBy | repairOwner | repairPhase | mutationSurface | topology | commitOwner | commitPhase | dependsOn |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| authorization_review | PRE_DISPATCH | orchestrator | PRE_DISPATCH | immutable R159 seed and exact source and test paths | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | NONE |
| pre_dispatch_gate | PRE_DISPATCH | orchestrator | PRE_DISPATCH | exact packet and static activation evidence | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | authorization_review |
| dispatch_continuity | IMPLEMENTATION | session-sync-steward | IMPLEMENTATION | CVF_SESSION/handoffs/AGENT_HANDOFF_R159_MCP_INTERVENTION_REJECTION_2026-12-01.md material-SHA marker | EXACT_PATHS | session-sync-steward | DISPATCH_CONTINUITY_COMMIT | pre_dispatch_gate |
| focused_checker_tests | WORKER_RETURN | implementation-worker | WORKER_RETURN | focused MCP component regression | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| adif_integrity | WORKER_RETURN | implementation-worker | WORKER_RETURN | provenance, scope and owned unknowns | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests |
| pre_implementation_autorun | IMPLEMENTATION | implementation-worker | IMPLEMENTATION | exact source pin and rehydration | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| worker_return_fast | WORKER_RETURN | implementation-worker | WORKER_RETURN | exact source/test diff and scoped worker return | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests,adif_integrity,pre_implementation_autorun |
| reviewer_fast | REVIEW | reviewer | REVIEW | independent source and regression review | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | worker_return_fast |
| pre_commit | PRE_MATERIAL_COMMIT | reviewer | PRE_MATERIAL_COMMIT | reviewed artifact scope | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | reviewer_fast |
| terminal_completion_review | POST_MATERIAL | reviewer | POST_MATERIAL | finite outcome and owned M2 remainder | EXACT_PATHS | commit-steward | CONTINUITY_COMMIT | pre_commit |
| continuity | CONTINUITY_COMMIT | session-sync-steward | CONTINUITY_COMMIT | state, handoff, status and catalog | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | terminal_completion_review |
| committed_range_closure | POST_MATERIAL_CLOSURE | reviewer | POST_MATERIAL_CLOSURE | committed R159 range | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | continuity |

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
    "outcome": "Close the diagnosed synchronous MCP acknowledgement gap for intervention jobs",
    "checkpoint": {
      "trigger": "Independent review of source and focused regressions",
      "owner": "Root",
      "decision": "Disposition the one MCP boundary and preserve wider M2 remainder"
    }
  },
  "phase": "DISPATCH",
  "action": {
    "kind": "IMPLEMENT",
    "selected": [
      "M2-04"
    ],
    "owner": "Terra implementation worker",
    "output": "docs/reviews/R159_MCP_INTERVENTION_WORKER_RETURN_2026-12-01.md",
    "budgetMinutes": 30,
    "stop": "Exact scope complete, 30 active minutes, unsupported fixture, source drift or need for external effects",
    "next": "Root independently reviews synchronous error and zero product-effect component assertions"
  },
  "rows": [
    {
      "id": "M2-01",
      "state": "IMPLEMENTED_UNPROVED",
      "gap": "Permission, disclosure and tenant controls need wider evidence",
      "owner": "Root and Data Owner",
      "destination": "Separate M2-01 evidence decision",
      "evidence": []
    },
    {
      "id": "M2-02",
      "state": "IMPLEMENTED_UNPROVED",
      "gap": "Wait owner, deadline and gaps beyond empty history remain open",
      "owner": "Root",
      "destination": "Separate M2-02 evidence decision",
      "evidence": []
    },
    {
      "id": "M2-03",
      "state": "IMPLEMENTED_UNPROVED",
      "gap": "Eligibility, execution and disposition need full acceptance coverage",
      "owner": "Root",
      "destination": "Separate M2-03 review",
      "evidence": []
    },
    {
      "id": "M2-04",
      "state": "IMPLEMENTED_UNPROVED",
      "gap": "R158 diagnosed asynchronous rejection after synchronous acknowledgement/reservation in MCP trigger_job; no runtime acceptance for the broader entry set",
      "owner": "Terra implementation worker; Root owns remaining M2-04",
      "destination": "R159 bounded patch and independent component review; Product Owner decides the remaining enabled-path scope",
      "evidence": [
        {
          "path": "docs/reviews/R158_M2_ENTRY_PATH_SOURCE_REVIEW_2026-12-01.md",
          "sha256": "56efa8032376f39912a750965a3b64038cd48a5afa0e7e8acc43778027e69b15"
        }
      ]
    },
    {
      "id": "M2-05",
      "state": "IMPLEMENTED_UNPROVED",
      "gap": "Budget concurrency, settlement and crash or timeout reconciliation remain open",
      "owner": "Root",
      "destination": "Separate M2-05 evidence decision",
      "evidence": []
    },
    {
      "id": "M2-06",
      "state": "IMPLEMENTED_UNPROVED",
      "gap": "Proposal output and evidence fidelity are open beyond R157; VN-15 rubric is a supporting decision",
      "owner": "Terra and Product Owner; Root retains criterion",
      "destination": "R158 VN-15 rubric and separate M2-06 evidence decision",
      "evidence": []
    },
    {
      "id": "M2-07",
      "state": "IMPLEMENTED_UNPROVED",
      "gap": "Retry, cancel and idempotency effects outside bounded campaign remain open",
      "owner": "Root",
      "destination": "Separate M2-07 evidence decision",
      "evidence": []
    },
    {
      "id": "M2-08",
      "state": "IMPLEMENTED_UNPROVED",
      "gap": "Audit and receipt cost-state coverage outside bounded campaign remain open",
      "owner": "Root",
      "destination": "Separate M2-08 evidence decision",
      "evidence": []
    },
    {
      "id": "M2-09",
      "state": "VERIFIED",
      "gap": "R157 admitted synthetic manual route only",
      "owner": "Root",
      "destination": "Preserve R157 receipt and reviewed scope",
      "evidence": [
        {
          "path": "docs/reviews/R157_M2_OPENAI_INDEPENDENT_REVIEW_2026-12-01.md",
          "sha256": "31f6ca80b329803355ac8f2326f3e7f56bdba1925ff2dbf0ec3872a7ea2f0348"
        }
      ]
    }
  ],
  "supportingWork": [],
  "conclusions": {
    "tranche": "PENDING",
    "trancheSummary": "One narrow M2-04 source correction awaiting dispatch and review",
    "trancheEvidence": [],
    "product": "PENDING",
    "productSummary": "M2-04 broader paths, VN-15 business decision and M2 product acceptance remain open. R157 accepted M2-09 on its synthetic manual route.",
    "acceptance": [],
    "owner": "Root technical disposition; Product Owner holds business acceptance"
  }
}
```
