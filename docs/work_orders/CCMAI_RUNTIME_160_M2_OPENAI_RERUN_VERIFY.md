# R160 current-source single OpenAI rerun verification

Status: COMPLETE_PENDING_REVIEW
Tranche: CCMAI-RUNTIME-160
Authority: `CVF_SESSION/authority/CCMAI-RUNTIME-160.json`
Risk: R2
Reviewer: Root independent reviewer of fixture and evidence worker materials
workOrderStatusGrammar: cvf.workOrderStatusGrammar@1.0.0

## Intake and design

Owner approved one real OpenAI rerun on source `0f3a1057a8c9db3b247800a5874cc4a93e0d489b`, with existing parent CVF web credential reuse, aggregate ceiling USD 10 and no retry. R159 accepted MCP synchronous rejection. R157 supplied a live OpenAI receipt for the synthetic manual route. R117 supplied exact historical Alibaba rerun evidence under its already-consumed scope. R160 asks only whether the current backend REST rerun route produces the specified observation. No R139 or M3 integrated/browser work is selected. Product Owner retains enabled-path scope and the proposed VN-15 rule. Holdout, after-sync, production, hosted, channels and additional provider effects remain outside this action.

## Specification and finite procedure

- Pin source, app image and exact reviewed observer against the clean Git archive at `0f3a1057a8c9db3b247800a5874cc4a93e0d489b` and verify each effect-owning artifact. Use one new isolated synthetic fixture, dedicated owned MySQL, no host DB port, app bound to loopback, no existing data, initial egress closed, app job cap one and no product/source/config edits beyond temporary fixture settings. Confirm deterministic cleanup ownership and numerical effect caps before launch. Support fixture needs only the incumbent native seams and the measured no-output-change transport observation, with credentials absent during offline checks.
- Use the tenant-scoped native [REST routes](../../backend/api/router.go#L218), [handler fields](../../backend/api/handlers/intervention_waitdata.go#L32), [executor](../../backend/engine/intervention_waitdata_executor.go#L181) and [synthetic CLI](../../backend/cli/intervention_synthetic.go#L260). Create an empty synthetic case and observe WAIT_DATA with its original snapshot persisted. Add synthetic complaint data, retain the exact revision/version/digest, and persist the rerun request. Read readiness without grant and observe the denial. Issue the one grant through the narrow synthetic path for the correct tenant, actor, request, revision/version, permitted model/config and expiry. Submit the intentionally wrong case version before enabling egress, observe its expected conflict and verify intact grant, budget, request and original lineage. If the fixture supports the ungranted and authorization negatives without additional scope, retain them too. Before live release, reconcile all negative observations against both DB and wire boundaries: zero provider attempts, zero consumption/debit, no new proposal, grant still unconsumed and correct-version readiness affirmative. A required missing observation blocks the positive.
- Root separately authorizes physical release with exact source/image, reviewed denied/WAIT/no-grant/wrong-version evidence SHA, current readiness, provider/model/grant/snapshot identifiers, trusted UTC deadline and a cap reservation. Reconcile the parent CVF web billing/key binding without disclosing or persisting the key in evidence. Existing credential only. Use `gpt-5.4-mini-2026-03-17` and fixed official OpenAI endpoint. The owner aggregate cap is USD 10 including known prior shared campaign consumption; retain the plan's stricter USD 0.02 new-effect ceiling, request body at most 6000 bytes and completion at most 768 tokens. The plan's conservative 8048 input-token allowance and 0.75/4.50 per-million rates yield a USD 0.009492 estimated ceiling, subject to Root verifying applicability and aggregate headroom before release. Record billed cost separately and mark UNKNOWN where not observed. Require completion before 2026-12-01T17:00:00Z, local midnight entering 2 December, with sufficient time for the configured bound. Claim the sole physical slot durably before transmission and keep it consumed on timeout, ambiguous transport or other error. No retry, alternate provider/model, tester or key check request. Keep the key out of copies, console, command-line arguments and tracked outputs.
- Execute exactly one correct-version POST after release, then only GET status and read durable state. Require one real wire request/response and request ID, actual usage, one consumed grant, attempt and debit, correct proposal awaiting review, matching referenced message/quote and original plus revised source lineage, and terminal connected IDs. HTTP 202 is intermediate. Verify isolated cleanup by identity. Record exact counters, result and any unknown in `docs/reviews/R160_M2_OPENAI_RERUN_WORKER_RETURN_2026-12-01.md` and scoped redacted probe evidence. Preserve unsuccessful outcomes and all consumed effects. No full M2-04, M2, M3, live claim beyond this exact path, release or deployment follows.

## Gate-To-Role Closeability Contract

closeabilityContractVersion: cvf.gate-role-closeability@1.0.0
closeabilityDisposition: CLOSEABLE
returnTimeRecheck: REQUIRED_BEFORE_REPAIR
implementationTopologyPolicy: EXACT_PATHS_WITH_NO_FORESEEABLE_SPLIT
foreseeableFileSplitDisposition: NOT_REQUIRED_UNDER_SIZE_BUDGET

| gateId | mustPassBy | repairOwner | repairPhase | mutationSurface | topology | commitOwner | commitPhase | dependsOn |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| authorization_review | PRE_DISPATCH | orchestrator | PRE_DISPATCH | immutable R160 seed and exact independently reviewed finite runtime boundary | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | NONE |
| pre_dispatch_gate | PRE_DISPATCH | orchestrator | PRE_DISPATCH | exact packet and static activation evidence | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | authorization_review |
| dispatch_continuity | IMPLEMENTATION | session-sync-steward | IMPLEMENTATION | CVF_SESSION/handoffs/AGENT_HANDOFF_R160_M2_OPENAI_RERUN_2026-12-01.md material-SHA marker | EXACT_PATHS | session-sync-steward | DISPATCH_CONTINUITY_COMMIT | pre_dispatch_gate |
| focused_checker_tests | WORKER_RETURN | implementation-worker | WORKER_RETURN | isolated negative, single-call and terminal-readback evidence | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| adif_integrity | WORKER_RETURN | implementation-worker | WORKER_RETURN | provenance, scope and owned unknowns | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests |
| pre_implementation_autorun | IMPLEMENTATION | implementation-worker | IMPLEMENTATION | exact source pin and rehydration | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| worker_return_fast | WORKER_RETURN | implementation-worker | WORKER_RETURN | scoped rerun worker evidence and cleanup receipt | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests,adif_integrity,pre_implementation_autorun |
| reviewer_fast | REVIEW | reviewer | REVIEW | independent observed request and durable-state review | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | worker_return_fast |
| pre_commit | PRE_MATERIAL_COMMIT | reviewer | PRE_MATERIAL_COMMIT | reviewed artifact scope | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | reviewer_fast |
| terminal_completion_review | POST_MATERIAL | reviewer | POST_MATERIAL | finite outcome and owned M2 remainder | EXACT_PATHS | commit-steward | CONTINUITY_COMMIT | pre_commit |
| continuity | CONTINUITY_COMMIT | session-sync-steward | CONTINUITY_COMMIT | state, handoff, status and catalog | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | terminal_completion_review |
| committed_range_closure | POST_MATERIAL_CLOSURE | reviewer | POST_MATERIAL_CLOSURE | committed R160 range | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | continuity |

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
    "outcome": "Determine the bounded current-source OpenAI rerun path result",
    "checkpoint": {
      "trigger": "One verified terminal result or an earlier stop",
      "owner": "Root ORCHESTRATOR",
      "decision": "Disposition the admitted REST rerun slice and keep the broader M2-04 remainder owned"
    }
  },
  "phase": "DISPATCH",
  "action": {
    "kind": "VERIFY",
    "selected": [
      "M2-04"
    ],
    "owner": "Admitted fixture worker; Root separately releases the provider effect and independently reviews worker materials",
    "output": "docs/reviews/R160_M2_OPENAI_RERUN_WORKER_RETURN_2026-12-01.md",
    "budgetMinutes": 50,
    "stop": "50 active minutes, midnight local, pin drift, mismatched zero checks, ambiguity, unavailable isolation or price/key/billing prerequisites, or first physical attempt",
    "next": "Read terminal state after any sole launch, finalize independent evidence and cleanup, and disposition remaining M2 paths",
    "question": "Can the admitted current-source REST rerun reach one provider-backed proposal from a changed synthetic source revision with durable grant/debit lineage and verified zero-attempt preconditions?",
    "sourceBoundary": "CCM backend archive 0f3a1057a8c9db3b247800a5874cc4a93e0d489b, new isolated synthetic MySQL case, actual API router and operator CLI, one approved OpenAI request and read-only terminal polling"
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
      "gap": "R159 accepted synchronous MCP type rejection at component scope. Current REST rerun requires independent verification, while after-sync and wider enabled paths stay open",
      "owner": "Root and Product Owner",
      "destination": "R160 bounded REST rerun evidence and separate enabled-path and after-sync disposition",
      "evidence": [
        {
          "path": "docs/reviews/R158_M2_ENTRY_PATH_SOURCE_REVIEW_2026-12-01.md",
          "sha256": "56efa8032376f39912a750965a3b64038cd48a5afa0e7e8acc43778027e69b15"
        },
        {
          "path": "docs/reviews/R159_MCP_INTERVENTION_INDEPENDENT_REVIEW_2026-12-01.md",
          "sha256": "0c04cb29677451138e23efa98708103dc507ded194e04cd1e5338e1d3c542829"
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
    "trancheSummary": "Single bounded current-source REST rerun awaiting exact action and effect admission",
    "trancheEvidence": [],
    "product": "PENDING",
    "productSummary": "Full M2 and broader M2-04 remain open. R157 manual synthetic acceptance and R159 MCP component acceptance retain their respective scope.",
    "acceptance": [],
    "owner": "Root technical disposition; Product Owner holds business acceptance"
  }
}
```
