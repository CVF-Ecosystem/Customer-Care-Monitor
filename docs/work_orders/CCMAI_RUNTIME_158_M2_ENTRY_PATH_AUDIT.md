# R158 M2 entry-path verification and VN-15 triage rubric

Status: COMPLETE_PENDING_REVIEW
Tranche: CCMAI-RUNTIME-158
Authority: `CVF_SESSION/authority/CCMAI-RUNTIME-158.json`
Risk: R2
Worker: Sol source verification and Terra rubric design
Reviewer: Root
workOrderStatusGrammar: cvf.workOrderStatusGrammar@1.0.0

## Intake and design

R153 supplied a bounded T0 source inventory and left entry-path gaps. R157 established the synthetic manual-path result for M2-09. Verify the current source paths at `864adb0d0f93e6f0ae75e9f8ce766296ca0910b5` and prepare a proposed, testable business decision for the observed VN-15 ambiguity. This work order admits two document returns. Worker execution requires Root's committed seed, matching continuity and exact ACTIVE action activation.

## Finite verification

- **Sol, M2-04 source map.** Trace manual/test-run, scheduled, after-sync, agent, MCP and rerun from registration or invocation to concrete handler/executor and admission or effect boundary. Reuse R153 as a lead and confirm current committed paths and lines. For each entry list its enabling condition, role/tenant input, decision point, first downstream effect and alternate or missing edges. Use `TRACED_TO_ADMISSION`, `DISABLED_WITH_SOURCE`, `DISTINCT_BOUNDARY_REVIEW_REQUIRED` or `UNKNOWN`, with evidence and an owner/destination for every open edge. A source-level disabled path needs exact flag/default or unreachable registration proof in the named configuration. Runtime enabledness, effect counts, no-bypass behavior and product acceptance stay open. Read at most 18 distinct implementation files and spend at most 25 active minutes. Count files opened, not search listings. Return `docs/reviews/R158_M2_ENTRY_WORKER_RETURN_2026-12-01.md`.
- **Terra, VN-15 rubric.** Use the R157 independently reviewed development example and brand-new invented contrast cases. In VN-15 the employee says “Em sẽ kiểm tra giúp mình.” and customer says “Dạ.” Record both existing readings, distinguish a vague promise from a concrete unresolved task and include positive, negative and ambiguous cases covering explicit pending work, explicit completion, negation and quoted speech. Supply exact evidence span or abstention, result, rationale, escalation trigger and assessor decision rule per case. Preserve source labels and R157 score. Keep the eight holdout cases unopened and unscored. The business owner owns adoption or revision of the proposed rule. Spend at most 20 active minutes. Return `docs/reviews/R158_VN15_RUBRIC_WORKER_RETURN_2026-12-01.md`.
- **Shared stop.** Stop on pin drift, caps, unresolved effects, runtime or credential dependency, or need for work outside the assigned path. Return observations, uncertainty and next owner. No provider/key access, runtime, test execution, container, browser, database, network, production, customer data, source/config edit, Git mutation by workers, public sync or deployment. Root independently checks both outputs and retains each provenance and claim boundary. M2 product acceptance and R139/M3, R151, R154/RC-01 and account parking retain their existing dispositions.

## Gate-To-Role Closeability Contract

closeabilityContractVersion: cvf.gate-role-closeability@1.0.0
closeabilityDisposition: CLOSEABLE
returnTimeRecheck: REQUIRED_BEFORE_REPAIR
implementationTopologyPolicy: EXACT_PATHS_WITH_NO_FORESEEABLE_SPLIT
foreseeableFileSplitDisposition: NOT_REQUIRED_UNDER_SIZE_BUDGET

| gateId | mustPassBy | repairOwner | repairPhase | mutationSurface | topology | commitOwner | commitPhase | dependsOn |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| authorization_review | PRE_DISPATCH | orchestrator | PRE_DISPATCH | immutable R158 seed and exact document paths | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | NONE |
| pre_dispatch_gate | PRE_DISPATCH | orchestrator | PRE_DISPATCH | exact packet and static activation evidence | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | authorization_review |
| dispatch_continuity | IMPLEMENTATION | session-sync-steward | IMPLEMENTATION | CVF_SESSION/handoffs/AGENT_HANDOFF_R158_M2_ENTRY_PATH_2026-12-01.md material-SHA marker | EXACT_PATHS | session-sync-steward | DISPATCH_CONTINUITY_COMMIT | pre_dispatch_gate |
| focused_checker_tests | WORKER_RETURN | implementation-worker | WORKER_RETURN | trace matrix and manual rubric checks | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| adif_integrity | WORKER_RETURN | implementation-worker | WORKER_RETURN | provenance, scope and owned unknowns | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests |
| pre_implementation_autorun | IMPLEMENTATION | implementation-worker | IMPLEMENTATION | exact source pin and rehydration | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| worker_return_fast | WORKER_RETURN | implementation-worker | WORKER_RETURN | two finite document returns | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests,adif_integrity,pre_implementation_autorun |
| reviewer_fast | REVIEW | reviewer | REVIEW | independent source and rubric review | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | worker_return_fast |
| pre_commit | PRE_MATERIAL_COMMIT | reviewer | PRE_MATERIAL_COMMIT | reviewed artifact scope | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | reviewer_fast |
| terminal_completion_review | POST_MATERIAL | reviewer | POST_MATERIAL | finite outcome and owned M2 remainder | EXACT_PATHS | commit-steward | CONTINUITY_COMMIT | pre_commit |
| continuity | CONTINUITY_COMMIT | session-sync-steward | CONTINUITY_COMMIT | state, handoff, status and catalog | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | terminal_completion_review |
| committed_range_closure | POST_MATERIAL_CLOSURE | reviewer | POST_MATERIAL_CLOSURE | committed R158 range | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | continuity |

## Canonical M2 coverage

```cvf-milestone-coverage-json
{
  "schemaVersion": "cvf.milestoneCoverage@1.0.0",
  "authority": {"path":"docs/reviews/planning/CCMA_PRODUCT_DELIVERY_ROADMAP_2026-10-13.md","heading":"## 6. M2 — Nguồn → gate → AI → đề xuất","sha256":"2843a0bdbd233923cb5da3a0b1f36450efef9fc4ffd1df094605ba99942186e3"},
  "milestone": {"id":"M2","consumer":"Product Owner and Customer-Care-Monitor operators","outcome":"Determine the current declared entry-path admission boundaries and the next owned verification gaps","checkpoint":{"trigger":"Finite source return and independent review","owner":"Root ORCHESTRATOR","decision":"Choose the next criterion-specific evidence action and route the VN-15 rubric to the Product Owner"}},
  "phase":"DISPATCH",
  "action":{"kind":"VERIFY","selected":["M2-04"],"owner":"Sol source verification worker; Root independent reviewer","output":"docs/reviews/R158_M2_ENTRY_WORKER_RETURN_2026-12-01.md","budgetMinutes":25,"stop":"18 distinct implementation files, 25 active minutes, pin drift, ambiguity or need for an effect","next":"Root independently reviews path matrix, owns remaining path gaps and decides the next separate action","question":"Where does each declared M2-04 entry class reach admission or its first effect on the pinned source, and which edges remain unknown?","sourceBoundary":"Committed 864adb0d0f93e6f0ae75e9f8ce766296ca0910b5 source, R153 inventory and R157 review; read-only"},
  "rows":[
    {"id":"M2-01","state":"IMPLEMENTED_UNPROVED","gap":"Permission, disclosure and tenant controls need wider evidence","owner":"Root and Data Owner","destination":"Separate M2-01 evidence decision","evidence":[]},
    {"id":"M2-02","state":"IMPLEMENTED_UNPROVED","gap":"Wait owner, deadline and gaps beyond empty history remain open","owner":"Root","destination":"Separate M2-02 evidence decision","evidence":[]},
    {"id":"M2-03","state":"IMPLEMENTED_UNPROVED","gap":"Eligibility, execution and disposition need full acceptance coverage","owner":"Root","destination":"Separate M2-03 review","evidence":[]},
    {"id":"M2-04","state":"UNKNOWN","gap":"R153 left runtime entry equivalence and specific current-source edges unresolved","owner":"Sol worker; Root owns remainder","destination":"R158 source matrix and later effect-specific verification","evidence":[]},
    {"id":"M2-05","state":"IMPLEMENTED_UNPROVED","gap":"Budget concurrency, settlement and crash or timeout reconciliation remain open","owner":"Root","destination":"Separate M2-05 evidence decision","evidence":[]},
    {"id":"M2-06","state":"IMPLEMENTED_UNPROVED","gap":"Proposal output and evidence fidelity are open beyond R157; VN-15 rubric is a supporting decision","owner":"Terra and Product Owner; Root retains criterion","destination":"R158 VN-15 rubric and separate M2-06 evidence decision","evidence":[]},
    {"id":"M2-07","state":"IMPLEMENTED_UNPROVED","gap":"Retry, cancel and idempotency effects outside bounded campaign remain open","owner":"Root","destination":"Separate M2-07 evidence decision","evidence":[]},
    {"id":"M2-08","state":"IMPLEMENTED_UNPROVED","gap":"Audit and receipt cost-state coverage outside bounded campaign remain open","owner":"Root","destination":"Separate M2-08 evidence decision","evidence":[]},
    {"id":"M2-09","state":"VERIFIED","gap":"R157 admitted synthetic manual route only","owner":"Root","destination":"Preserve R157 receipt and reviewed scope","evidence":[{"path":"docs/reviews/R157_M2_OPENAI_INDEPENDENT_REVIEW_2026-12-01.md","sha256":"31f6ca80b329803355ac8f2326f3e7f56bdba1925ff2dbf0ec3872a7ea2f0348"}]}
  ],
  "supportingWork":[{"criterionIds":["M2-06"],"reason":"Specify reproducible triage/output grading for the recorded VN-15 ambiguity before future assessment","budgetMinutes":20,"stop":"20 active minutes, need for operator judgment, holdout access or another effect","returnToProduct":"Return proposed rubric and example cases to Root and the Product Owner; retain existing labels and evidence"}],
  "conclusions":{"tranche":"PENDING","trancheSummary":"Finite source inventory and separate proposed VN-15 rubric awaiting admission and return","trancheEvidence":[],"product":"PENDING","productSummary":"M2 product acceptance remains open. Only the prior R157 admitted synthetic path has reviewed M2-09 evidence.","acceptance":[],"owner":"Root technical disposition; Product Owner holds business acceptance"}
}
```
