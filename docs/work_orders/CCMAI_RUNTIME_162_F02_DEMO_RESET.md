# R162 — F02 safe demo reset

Status: DISPATCH_READY
Tranche: CCMAI-RUNTIME-162
Authority: dispatcher seed `CVF_SESSION/authority/CCMAI-RUNTIME-162.json` committed at `1370970073d98b1d23b449b46fdc885d16a34ce0`
Risk: R2
Workers: Sol 6.2 Medium backend and Terra 6.1 High frontend IMPLEMENTATION_WORKER
Reviewer: Sol 6.2 High independent REVIEWER
Commit steward and closer: Root
workOrderStatusGrammar: cvf.workOrderStatusGrammar@1.0.0

## Intake, design and scope

The owner-approved CR7 roadmap selects F02 to ensure deletion reaches only demonstrably owned demo-import records and preserves real channels, conversations, jobs and settings. Proposed SPEC: `docs/specs/CR7_F02_DEMO_RESET_2026-12-03.md`. Source baseline is scoped F01 material `59ab03fad8e72a0db65a93861bcbb1a996e73dff` with F01 closure at `b2d8b28730021c4a25aa987a667c8f1a071568a8`. The exact proposed implementation paths, native MySQL concurrency and all acceptance cases are described in the SPEC; this draft is not a dispatch or permission to edit source.

Independent SPEC review `docs/reviews/R162_F02_SPEC_AND_SEED_REVIEW_2026-12-03.md` SHA-256 `6f38dd0f7a92ce6f945edef62e2be2c9cb68a5d795f555a6040344075df3a053` binds SPEC SHA-256 `6015e90e54e3c36d9c8e286c3ff6a9073b4b9afeb71ece5b826c8c45d3988f82` and the 13 exact implementation paths for seed preparation only. Its clarifications are binding: reject duplicate If-Match field lines; preserve existing input-channel bytes on an unchanged legacy dangling set; use the existing scoped intervention guard plus soft-edge inventory; verify current native DDL and all listed fences. Independent review must assess the committed immutable seed, final exact ACTIVE packet and activation before BUILD. Only synthetic data and an owned local isolated MySQL fixture may be used. No real credentials, customer data, real provider, outbound delivery, remote Docker daemon, external storage effects, deployment or publication. No mock provider output is governance evidence. Existing R139/M3, R151, R154/RC-01 and account parking remain.

## Proposed bounded execution — subject to independent review

One initial candidate and at most one consolidated same-scope repair. Measured worker ceiling 100 minutes total (60 backend, 40 frontend) and separate independent reviewer ceiling 45 minutes. Proposed cumulative ceilings: two backend offline worker compile invocations (each compiling both `./api` and `./api/handlers` binaries); three fixture/campaign attempts including any reviewer replay; three focused frontend batches and three typechecks including any reviewer verification. Record each attempt and UNKNOWN before any continuation. Any independently needed backend compile must be explicitly accounted before dispatch. Stop on any failed source/DDL/locking premise, scope or identity drift, fixture isolation or cleanup uncertainty, ambiguous commit result, unexpected failure, or exhausted ceiling; no hidden retry. Review and pin the exact fixture image, command and local Docker endpoint before creation; use no egress and preserve owned resource IDs and cleanup.

## Gate-To-Role Closeability Contract

closeabilityContractVersion: cvf.gate-role-closeability@1.0.0
closeabilityDisposition: CLOSEABLE
returnTimeRecheck: REQUIRED_BEFORE_REPAIR
implementationTopologyPolicy: EXACT_PATHS_WITH_NO_FORESEEABLE_SPLIT
foreseeableFileSplitDisposition: NOT_REQUIRED_UNDER_SIZE_BUDGET

| gateId | mustPassBy | repairOwner | repairPhase | mutationSurface | topology | commitOwner | commitPhase | dependsOn |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| authorization_review | PRE_DISPATCH | orchestrator | PRE_DISPATCH | immutable seed and scoped source paths | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | NONE |
| pre_dispatch_gate | PRE_DISPATCH | orchestrator | PRE_DISPATCH | work order and activation evidence | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | authorization_review |
| dispatch_continuity | IMPLEMENTATION | session-sync-steward | IMPLEMENTATION | CVF_SESSION/handoffs/AGENT_HANDOFF_R162_F02_2026-12-03.md material-SHA marker | EXACT_PATHS | session-sync-steward | DISPATCH_CONTINUITY_COMMIT | pre_dispatch_gate |
| focused_checker_tests | WORKER_RETURN | implementation-worker | WORKER_RETURN | isolated application and CORS tests | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| adif_integrity | WORKER_RETURN | implementation-worker | WORKER_RETURN | provenance scope and unknowns | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests |
| pre_implementation_autorun | IMPLEMENTATION | implementation-worker | IMPLEMENTATION | source pin and continuity acknowledgment | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| worker_return_fast | WORKER_RETURN | implementation-worker | WORKER_RETURN | source tests and worker return | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests,adif_integrity,pre_implementation_autorun |
| reviewer_fast | REVIEW | reviewer | REVIEW | independent source and test review | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | worker_return_fast |
| pre_commit | PRE_MATERIAL_COMMIT | reviewer | PRE_MATERIAL_COMMIT | reviewed artifact scope | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | reviewer_fast |
| terminal_completion_review | POST_MATERIAL | reviewer | POST_MATERIAL | F02 outcome and F03 through F07 remainder | EXACT_PATHS | commit-steward | CONTINUITY_COMMIT | pre_commit |
| continuity | CONTINUITY_COMMIT | session-sync-steward | CONTINUITY_COMMIT | state handoff status and catalog | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | terminal_completion_review |
| committed_range_closure | POST_MATERIAL_CLOSURE | reviewer | POST_MATERIAL_CLOSURE | committed R162 range | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | continuity |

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
    "outcome": "Resolve seven approved code-review findings while preserving real customer data and credentials.",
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
      "F02"
    ],
    "owner": "Sol 6.2 Medium backend and Terra 6.1 High frontend IMPLEMENTATION_WORKER",
    "output": "docs/reviews/R162_F02_DEMO_RESET_WORKER_RETURN_2026-12-03.md",
    "budgetMinutes": 100,
    "stop": "Stop on unresolved lock or DDL assumption, scope drift, fixture mismatch, ambiguous deletion, failed tests, exhausted budget or unsafe cleanup.",
    "next": "Independent SPEC and exact work-order review, immutable seed commit and exact activation precede BUILD."
  },
  "rows": [
    {
      "id": "F01",
      "state": "VERIFIED",
      "gap": "Scoped local F01 accepted; frontend edit helper copy remains separately owned.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Preserve reviewed material and carry edit-helper wording separately.",
      "evidence": [
        {
          "path": "docs/reviews/R161_F01_TERMINAL_MATERIAL_REVIEW_2026-12-03.md",
          "sha256": "6bcb348ab4b3a360fa032dfdf2206c02ada893d918543154d9026b0b83fc1443"
        }
      ]
    },
    {
      "id": "F02",
      "state": "NOT_STARTED",
      "gap": "Exact demo import provenance, safe reset, compatibility, and concurrent writer safety are not implemented or verified.",
      "owner": "Root ORCHESTRATOR",
      "destination": "R162 independently reviewed SPEC and bounded work order.",
      "evidence": []
    },
    {
      "id": "F03",
      "state": "NOT_STARTED",
      "gap": "F03 implementation and acceptance remain open.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Separate governed work order and independent review.",
      "evidence": []
    },
    {
      "id": "F04",
      "state": "NOT_STARTED",
      "gap": "F04 implementation and acceptance remain open.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Separate governed work order and independent review.",
      "evidence": []
    },
    {
      "id": "F05",
      "state": "NOT_STARTED",
      "gap": "F05 implementation and acceptance remain open.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Separate governed work order and independent review.",
      "evidence": []
    },
    {
      "id": "F06",
      "state": "NOT_STARTED",
      "gap": "F06 implementation and acceptance remain open.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Separate governed work order and independent review.",
      "evidence": []
    },
    {
      "id": "F07",
      "state": "NOT_STARTED",
      "gap": "F07 implementation and acceptance remain open.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Separate governed work order and independent review.",
      "evidence": []
    }
  ],
  "supportingWork": [],
  "conclusions": {
    "tranche": "PENDING",
    "trancheSummary": "R162 F02 draft awaiting independent SPEC, immutable seed and exact dispatch review.",
    "trancheEvidence": [],
    "product": "PENDING",
    "productSummary": "F02–F07 remain open; F01 accepted only within scoped evidence.",
    "acceptance": [],
    "owner": "Root ORCHESTRATOR"
  }
}
```

## Fixture prerequisite — subject to exact action review

Before any worker fixture effect confirm `DOCKER_HOST` and `DOCKER_CONTEXT` unset, selected Docker context `desktop-linux` at the local named-pipe endpoint, and exact owned-resource identity. Use separate R162-owned names and labels for an internal-only network and MySQL container, tmpfs database with synthetic credentials, no published ports, no egress, and image `mysql@sha256:7dcddc01f13bab2f15cde676d44d01f61fc9f99fe7785e86196dfc07d358ae2b`. Verify image, IDs, network isolation, ports, tmpfs, ownership and current native InnoDB/DDL before deletion tests. Reuse the verified JSON-inspection approach, record exact commands, monotonic budget and cleanup reserve, fail closed on ambiguity and clean only matching owned IDs with final readback. This paragraph is preparation, not a release.
