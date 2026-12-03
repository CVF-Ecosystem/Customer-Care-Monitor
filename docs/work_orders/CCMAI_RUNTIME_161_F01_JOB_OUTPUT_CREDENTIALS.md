# R161 — Job output credentials

Status: ACTIVE
Tranche: CCMAI-RUNTIME-161
Authority: `CVF_SESSION/authority/CCMAI-RUNTIME-161.json` (seed commit `08158eab75bab0c41a883885ce6e727f45fb2519`)
Risk: R2
Workers: Sol 6.2 Medium backend and Terra 6.1 High frontend IMPLEMENTATION_WORKER
Reviewer: Sol 6.2 High independent REVIEWER
Commit steward and closer: Root
workOrderStatusGrammar: cvf.workOrderStatusGrammar@1.0.0

## Intake and design

F01 is one of seven owner-approved findings in `docs/roadmaps/CCMA_CODE_REVIEW_REMEDIATION_2026-12-03.md`. Normal job read surfaces return output configuration that can contain Telegram tokens and SMTP passwords. This work is limited to protecting those credentials while retaining correct internal delivery behavior. The F01 SPEC is `docs/specs/CR7_F01_JOB_OUTPUT_CREDENTIALS_2026-12-03.md`; independently reviewed at SHA-256 `d7d62ea616ec6caa34889c2828a74790cd0e25f4731f53845369b2c170ce4916` in `docs/reviews/R161_F01_SPEC_REVIEW.md`. Pre-dispatch review was accepted for dispatch commit `633c6f93f446d1c19faa1e4703de599201fc85e5`. BUILD begins only after this ACTIVE packet receives independent action-specific activation and passes gates.

## Intended bounded verification

Use only synthetic secrets and isolated local fixtures. Exercise job list, detail, create, MCP list and every nested job serializer; inspect entire responses including JSON strings and errors for synthetic markers. Verify legacy arrays and string-wrapped JSON, stable identity across reorder, duplicate output types, omission and preserve/replace/delete, changed destination/authentication identity, stale edits, cross-job references and atomic failure. Verify internal delivery and unchanged manifest using local isolated sinks. Assert before/after source revision and exact commands, data isolation, outcomes and remaining uncertainty in worker return. No provider calls, credentials, production data, live external recipients, network egress, browser, deployment or publication. No mock output is evidence of CVF governance.

Worker edits are restricted to exact `workerAllowedPaths` in the immutable R161 seed. Use an owned disposable MySQL and loopback/internal-only synthetic notification sinks; Root reports SELECT 1 passed on owned internal network and container `ccma-r161-local-20261203`, endpoint `ccma-r161-local-20261203:3306`, ephemeral tmpfs database `r161`, image `mysql@sha256:7dcddc01f13bab2f15cde676d44d01f61fc9f99fe7785e86196dfc07d358ae2b`. Root handled the prerequisite image download; backend integration uses compiled Linux test binaries on that network and workers remain offline. Verify exact fixture identity and cleanup before use; if unavailable, independent source work may proceed with integration evidence explicitly HELD and cannot support full acceptance. Go toolchain is `.cvf/runtime/toolchain/go/bin/go.exe`. Maximum six focused test batches, two integration runs, one build/typecheck per layer, one repair round before review and 120 minutes of worker assessment. No dependency downloads or external egress. Record invocation counts, failures and fixture cleanup; stop when any cap is reached. Stop on missing capability, failed isolation, unresolved legacy identity or revision conflict; do not expand scope or silently weaken acceptance. F02–F07, existing M2/M3 holds, R151, R154/RC-01 and Facebook/Zalo OA remain independently owned and open.

## Gate-To-Role Closeability Contract

closeabilityContractVersion: cvf.gate-role-closeability@1.0.0
closeabilityDisposition: CLOSEABLE
returnTimeRecheck: REQUIRED_BEFORE_REPAIR
implementationTopologyPolicy: EXACT_PATHS_WITH_NO_FORESEEABLE_SPLIT
foreseeableFileSplitDisposition: NOT_REQUIRED_UNDER_SIZE_BUDGET

| gateId | mustPassBy | repairOwner | repairPhase | mutationSurface | topology | commitOwner | commitPhase | dependsOn |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| authorization_review | PRE_DISPATCH | orchestrator | PRE_DISPATCH | immutable R161 seed and scoped source paths | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | NONE |
| pre_dispatch_gate | PRE_DISPATCH | orchestrator | PRE_DISPATCH | work order and activation evidence | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | authorization_review |
| dispatch_continuity | IMPLEMENTATION | session-sync-steward | IMPLEMENTATION | CVF_SESSION/handoffs/AGENT_HANDOFF_R161_F01_2026-12-03.md material-SHA marker | EXACT_PATHS | session-sync-steward | DISPATCH_CONTINUITY_COMMIT | pre_dispatch_gate |
| focused_checker_tests | WORKER_RETURN | implementation-worker | WORKER_RETURN | synthetic isolated component tests | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| adif_integrity | WORKER_RETURN | implementation-worker | WORKER_RETURN | provenance scope and unknowns | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests |
| pre_implementation_autorun | IMPLEMENTATION | implementation-worker | IMPLEMENTATION | source pin and continuity acknowledgment | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| worker_return_fast | WORKER_RETURN | implementation-worker | WORKER_RETURN | source tests and worker return | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests,adif_integrity,pre_implementation_autorun |
| reviewer_fast | REVIEW | reviewer | REVIEW | independent source and test review | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | worker_return_fast |
| pre_commit | PRE_MATERIAL_COMMIT | reviewer | PRE_MATERIAL_COMMIT | reviewed artifact scope | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | reviewer_fast |
| terminal_completion_review | POST_MATERIAL | reviewer | POST_MATERIAL | F01 outcome and F02 through F07 remainder | EXACT_PATHS | commit-steward | CONTINUITY_COMMIT | pre_commit |
| continuity | CONTINUITY_COMMIT | session-sync-steward | CONTINUITY_COMMIT | state handoff status and catalog | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | terminal_completion_review |
| committed_range_closure | POST_MATERIAL_CLOSURE | reviewer | POST_MATERIAL_CLOSURE | committed R161 range | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | continuity |

## CR7 coverage

```cvf-milestone-coverage-json
{
  "schemaVersion": "cvf.milestoneCoverage@1.0.0",
  "authority": {
    "path": "docs/roadmaps/CCMA_CODE_REVIEW_REMEDIATION_2026-12-03.md",
    "heading": "## Tiêu chí nghiệm thu đề xuất",
    "sha256": "678bf3d624a7fd2bf8c2554ff6f3a96f5909096d41109aff7d0ddc2f72e56f92"
  },
  "milestone": {
    "id": "CR7",
    "consumer": "Workspace owner and operators",
    "outcome": "Protect job-output credentials on reads and preserve correct output credentials on edits",
    "checkpoint": {
      "trigger": "Before each implementation dispatch",
      "owner": "ORCHESTRATOR",
      "decision": "Admit bounded scope and retain ownership of remaining criteria"
    }
  },
  "phase": "DISPATCH",
  "action": {
    "kind": "IMPLEMENT",
    "selected": [
      "F01"
    ],
    "owner": "Sol 6.2 Medium backend and Terra 6.1 High frontend IMPLEMENTATION_WORKER",
    "output": "docs/reviews/R161_JOB_OUTPUT_CREDENTIALS_WORKER_RETURN_2026-12-03.md",
    "budgetMinutes": 120,
    "stop": "Stop on scope drift or unresolved SPEC and authority",
    "next": "Independent pre-dispatch review and action-specific activation, then bounded BUILD"
  },
  "rows": [
    {
      "id": "F01",
      "state": "NOT_STARTED",
      "gap": "F01 implementation and acceptance evidence remain open",
      "owner": "ORCHESTRATOR",
      "destination": "Separate governed F01 work order and independent review",
      "evidence": []
    },
    {
      "id": "F02",
      "state": "NOT_STARTED",
      "gap": "F02 implementation and acceptance evidence remain open",
      "owner": "ORCHESTRATOR",
      "destination": "Separate governed F02 work order and independent review",
      "evidence": []
    },
    {
      "id": "F03",
      "state": "NOT_STARTED",
      "gap": "F03 implementation and acceptance evidence remain open",
      "owner": "ORCHESTRATOR",
      "destination": "Separate governed F03 work order and independent review",
      "evidence": []
    },
    {
      "id": "F04",
      "state": "NOT_STARTED",
      "gap": "F04 implementation and acceptance evidence remain open",
      "owner": "ORCHESTRATOR",
      "destination": "Separate governed F04 work order and independent review",
      "evidence": []
    },
    {
      "id": "F05",
      "state": "NOT_STARTED",
      "gap": "F05 implementation and acceptance evidence remain open",
      "owner": "ORCHESTRATOR",
      "destination": "Separate governed F05 work order and independent review",
      "evidence": []
    },
    {
      "id": "F06",
      "state": "NOT_STARTED",
      "gap": "F06 implementation and acceptance evidence remain open",
      "owner": "ORCHESTRATOR",
      "destination": "Separate governed F06 work order and independent review",
      "evidence": []
    },
    {
      "id": "F07",
      "state": "NOT_STARTED",
      "gap": "F07 implementation and acceptance evidence remain open",
      "owner": "ORCHESTRATOR",
      "destination": "Separate governed F07 work order and independent review",
      "evidence": []
    }
  ],
  "supportingWork": [],
  "conclusions": {
    "tranche": "PENDING",
    "trancheSummary": "F01 prepared for independent pre-dispatch review",
    "trancheEvidence": [],
    "product": "PENDING",
    "productSummary": "All seven findings require implementation and acceptance",
    "acceptance": [],
    "owner": "ORCHESTRATOR"
  }
}
```
