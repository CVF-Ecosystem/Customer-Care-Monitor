# R166 — F03 UI causal repair

Status: BLOCKED_WITH_REASON
Tranche: CCMAI-RUNTIME-166
Risk: R2
Worker: Terra frontend REPAIR_WORKER
Reviewer: Sol 6.2 High independent R2 REVIEWER
Commit steward and closer: Root
workOrderStatusGrammar: cvf.workOrderStatusGrammar@1.0.0

## Scope and retained facts

F03 integrated outcome is UNMET after completed R164 repair. Blocked baseline `500076e51f5267a1a670840bf180a696611fdd67` retains review `docs/reviews/R164_F03_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md` and the actual CR7 UNMET repair projection `docs/reviews/probes/r164_f03_20261204/repair_attempt_unmet.json`. Causal narrative `docs/reviews/R164_F03_CAUSAL_ASSESSMENT_DRAFT_2026-12-04.md` SHA-256 `a6d808aad5025ec3cea3f205f5722cbdd19b9f1043a97b32430f35987acc4224` was independently accepted for successor preparation by `docs/reviews/R164_F03_CAUSAL_ASSESSMENT_INDEPENDENT_REVIEW_2026-12-04.md`, SHA-256 `4e668743c9fa2b6f09f0dc3ff17cccf0fc1c5417511b1b2e0c290bdc990ee370`. Immutable seed `CVF_SESSION/authority/CCMAI-RUNTIME-166.json` was committed at `208b13a2495ad76b1c6ec1b700a5e1bb8e0c86ba`, after independent seed review `docs/reviews/R166_F03_UI_CAUSAL_REPAIR_SEED_INDEPENDENT_REVIEW_2026-12-04.md` SHA-256 `26e8e57d2abb89a3d8fa45db77fd3fdec785c95cc0d1ce002ca2b009fb95ff18`. This DISPATCH_READY action does not itself activate the machine audit or release work. Prior F01 and F03 repair history, initial failures and every effect and UNKNOWN remain.

Exact worker input bytes (Root baseline and reviewer to verify before release):

- `frontend/src/views/Settings.vue` SHA-256 `99fcb5d2fbfb2760baca03459b1a0be95f8ef220bdfd76e7137c2fd90767502e`
- `frontend/src/__tests__/ai-settings-binding.spec.ts` SHA-256 `491e34f7c10d81b3a1c378150a6115c502178c57e4cf322616e9c9287c162e64`
- `docs/usage/ai-settings.md` SHA-256 `1ab47736602cb1b98f2f9a26467b7f7df121af08fe75e68b5c82f2ba2bb1f14a`

The backend inventory `docs/reviews/probes/r164_f03_20261204/worker_repair_source_pins.json` SHA-256 `4806c255bf17086f60b7929eda5e919b70b88c72ed70b330260237c254aaa44f` and the native receipt SHA-256 `6cf09fa65184278ed1a830eb8939441960e739e7600fa5ddef62c10301931cf5` remain unchanged. No backend source, database, fixture, provider, browser, network, native compile or deployment is admitted.

## Corrective contract and finite discriminator

Edit only the three seed paths. On successful save, invalidate stale test/refresh work and settle its own loading flags without letting stale success/error/finally clear or repaint a newer request. Explicitly reject or treat as dirty all backend-invalid URL inputs including userinfo, query, fragment, malformed forms, repeated or empty interior path segments, dot segments, ambiguous escapes and backslashes; preserve equivalent default endpoint behavior. Test/refresh remain disabled during unresolved destination edits. At save entry require loaded state and current tenant equal to the saved tenant; avoid writes during tenant change/load. Correct older operator guide mask/re-entry and bounded-error wording. Use existing localized messages; no locale path changes.

The single remaining focused UI batch runs from `frontend/` with `npm_config_offline=true`: `npm test -- --run src/__tests__/ai-settings-binding.spec.ts src/__tests__/settings-users-auth.spec.ts`. No installs. Test held test and refresh independently: complete same-destination save first, verify old pending states settle, start a new action and release the old completion, and verify old success/error/finally cannot clear or repaint current state. Exercise invalid URL forms and explicit/default equivalence, tenant transition while loading (no wrong-context write), stale response/revision, unmount and guide consistency. Require zero skips/failures. At most one remaining typecheck from the same `frontend/` directory with `npm_config_offline=true`: `npx --no-install vue-tsc -b --pretty false`. No installs. Record original stdout/exit, exact source hashes and backend inventory comparison. Mocked UI tests are not CVF governance evidence.

Cumulative R164: backend compile 2/3, fixture 1/3, frontend batches 2/3, typechecks 1/3, and one completed failed integrated repair; no reset. The prior release `4e3645fdfb9286616200fb0c13652fd1890740f8` timestamp 08:32:31+07 through blocked baseline `500076e51f5267a1a670840bf180a696611fdd67` timestamp 09:14:58+07 is 42m27s wall. Conservatively charging three workers for this entire interval yields <=127m21s; adding this successor's proposed <=30m gives <=157m21s against the original 180m aggregate worker ceiling, with 22m39s margin. This is a conservative timestamp-derived envelope, not measured active time; actual role activity and billing remain UNKNOWN. Reviewer must validate the bound; stop if evidence or capacity fails. Independent review time uses the original 90m allocation and must be evidenced; no new budget granted by renaming.

No implementation before committed immutable seed, independently reviewed machine causal assessment binding this exact action and accepted audit, exact action review, activation, gates, continuity commit and Root release. On a failed completed correction retain actual result and audit the new causal chain before dependent work. The backend native receipt is inherited only if all 290 backend source hashes remain exact and independent reviewer accepts. CR7 F04–F07, M2/M3, R139, R151, R154/RC-01 and account parking stay open.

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
| dispatch_continuity | IMPLEMENTATION | session-sync-steward | IMPLEMENTATION | CVF_SESSION/handoffs/AGENT_HANDOFF_R166_F03_UI_2026-12-04.md material-SHA marker | EXACT_PATHS | session-sync-steward | DISPATCH_CONTINUITY_COMMIT | pre_dispatch_gate |
| focused_checker_tests | WORKER_RETURN | implementation-worker | WORKER_RETURN | isolated application and CORS tests | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| adif_integrity | WORKER_RETURN | implementation-worker | WORKER_RETURN | provenance scope and unknowns | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests |
| pre_implementation_autorun | IMPLEMENTATION | implementation-worker | IMPLEMENTATION | source pin and continuity acknowledgment | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| worker_return_fast | WORKER_RETURN | implementation-worker | WORKER_RETURN | source tests and worker return | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests,adif_integrity,pre_implementation_autorun |
| reviewer_fast | REVIEW | reviewer | REVIEW | independent source and test review | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | worker_return_fast |
| pre_commit | PRE_MATERIAL_COMMIT | reviewer | PRE_MATERIAL_COMMIT | reviewed artifact scope | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | reviewer_fast |
| terminal_completion_review | POST_MATERIAL | reviewer | POST_MATERIAL | F03 UI outcome and F04 through F07 remainder | EXACT_PATHS | commit-steward | CONTINUITY_COMMIT | pre_commit |
| continuity | CONTINUITY_COMMIT | session-sync-steward | CONTINUITY_COMMIT | state handoff status and catalog | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | terminal_completion_review |
| committed_range_closure | POST_MATERIAL_CLOSURE | reviewer | POST_MATERIAL_CLOSURE | committed R166 range | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | continuity |

## Complete milestone coverage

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
  "phase": "REVIEW",
  "action": {
    "kind": "REVIEW",
    "selected": [
      "F03"
    ],
    "owner": "Sol independent R2 REVIEWER",
    "output": "docs/reviews/R166_F03_UI_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
    "budgetMinutes": 30,
    "stop": "Stop dependent implementation: completed R166 repair remains unmet; audit, review cost escalation and new UI verification authority required.",
    "next": "Preserve both unmet repairs and complete independent causal audit and bounded authority before further dependent work."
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
      "state": "VERIFIED",
      "gap": "Scoped F02 application and named R116 compatibility accepted; original failing statement remains unknown.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Preserve committed material and integrate with future CR7 work.",
      "evidence": [
        {
          "path": "docs/reviews/R163_F02_R116_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
          "sha256": "06dce2f2ee1f3fd74f32a3a1af9eb243040a8ed35b37ddcaf2c2f0ea1fca77be"
        },
        {
          "path": "docs/reviews/R163_F02_R116_COMMITTED_MATERIAL_READBACK_2026-12-04.md",
          "sha256": "37d69a7d6aa3e8ff1dc6d4efdee3913b4890bd3bdc607fd525e5562364be1f50"
        }
      ]
    },
    {
      "id": "F03",
      "state": "BLOCKED",
      "gap": "R166 remains unmet because raw empty userinfo normalizes away while backend rejects it; all 3/3 UI batches are consumed.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Independently reviewed causal audit, cost escalation and bounded verification authority before dependent repair.",
      "evidence": [
        {
          "path": "docs/reviews/R166_F03_UI_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
          "sha256": "d8c9a0951822771b1fb9e2de994a535f673663d6af2651afe85a7db35ea606dd"
        }
      ]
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
    "tranche": "BLOCKED",
    "trancheSummary": "R166 completed UI repair remains unmet; review cost escalation and new test authority required.",
    "trancheEvidence": [
      {
        "path": "docs/reviews/R166_F03_UI_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
        "sha256": "d8c9a0951822771b1fb9e2de994a535f673663d6af2651afe85a7db35ea606dd"
      }
    ],
    "product": "BLOCKED",
    "productSummary": "F03 blocked, F04–F07 remain independently owned and open.",
    "acceptance": [],
    "owner": "Root ORCHESTRATOR"
  }
}
```

## Independent outcome and renewed convergence hold

Independent outcome review `docs/reviews/R166_F03_UI_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md` SHA-256 `d8c9a0951822771b1fb9e2de994a535f673663d6af2651afe85a7db35ea606dd` confirms the explicit empty-userinfo form remains unguarded despite 17/17 passing UI checks. R166 completed repair is UNMET and enrolled in existing CR7 repairControls as `docs/reviews/probes/r166_f03_ui_20261204/repair_attempt_unmet.json` SHA-256 `7174c5040f1c4ccbeebba64adf91c2bc2784370cd1951366f3ff3b5071d3e5cc`; original F01 and R164 history remain intact. REVIEW_COST_ESCALATION_REQUIRED: 3/3 original UI batches are consumed and the next corrective repair approaches the third F03 repair activity. Do not make dependent source changes until the cause, cost, exact future action and any additional bounded UI verification capacity are independently reviewed and admitted under appropriate authority. No product acceptance; independent F04 design may proceed only under separately demonstrated independence.
