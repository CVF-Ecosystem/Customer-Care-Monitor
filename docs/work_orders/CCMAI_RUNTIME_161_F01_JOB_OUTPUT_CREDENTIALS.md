# R161 — Job output credentials

Status: CLOSED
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
  "phase": "REVIEW",
  "action": {
    "kind": "REVIEW",
    "selected": [
      "F01"
    ],
    "owner": "Sol 6.2 High independent REVIEWER",
    "output": "docs/reviews/R161_F01_TERMINAL_MATERIAL_REVIEW_2026-12-03.md",
    "budgetMinutes": 10,
    "stop": "Preserve scoped limits and stop on missing committed material or review evidence.",
    "next": "Close scoped F01 continuity; separately govern remaining CR7 criteria.",
    "question": "Can the exact retained repaired backend binaries pass all three focused package tests on a verified owned isolated fixture with complete cleanup?",
    "sourceBoundary": "Exact source and three binaries pinned by backend repair receipt; owned local MySQL on an internal bridge and loopback SMTP only; no production data, provider, rebuild or product edits."
  },
  "rows": [
    {
      "id": "F01",
      "state": "VERIFIED",
      "gap": "Scoped local F01 criteria accepted; historical manifest re-delivery remains outside acceptance.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Preserve committed material, review and separately owned frontend copy follow-up.",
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
    "tranche": "COMPLETE",
    "trancheSummary": "Scoped local F01 repaired, verified and independently reviewed at material commit 59ab03fa.",
    "trancheEvidence": [
      {
        "path": "docs/reviews/R161_F01_TERMINAL_MATERIAL_REVIEW_2026-12-03.md",
        "sha256": "6bcb348ab4b3a360fa032dfdf2206c02ada893d918543154d9026b0b83fc1443"
      }
    ],
    "product": "PENDING",
    "productSummary": "F02 through F07 remain separately owned and open; CR7 product completion is not claimed.",
    "acceptance": [],
    "owner": "ORCHESTRATOR"
  }
}
```

## Blocked disposition

Independent implementation review returned CHANGES_REQUIRED; the verification hard cap was reached and exceeded. No further implementation or tests are authorized by this packet. Actual counts, unknowns and a proposed cumulative successor ceiling are retained in `docs/reviews/R161_F01_BOUNDED_SUCCESSOR_REPAIR_PROPOSAL_2026-12-03.md`. Immutable seed remains unchanged.

## Consolidated R161 repair amendment — pending action review and activation

This amendment supersedes only the original numerical limits and stop condition for the one combined F01-R1–R5 repair below. It retains R161, the original immutable seed, exact allowed worker paths, risk R2, prohibited effects, previous results, costs and UNKNOWNs. It does not release BUILD until independent review of these exact packet bytes, action-specific activation and the exact gate pass. The original blocked disposition and failed preflight remain historical evidence.

Reviewed source candidate and findings: independent review `docs/reviews/R161_F01_INDEPENDENT_IMPLEMENTATION_REVIEW_2026-12-03.md` SHA-256 `f7e5339646ef6d8bb772a57c7caf311acb509d400d1c10b057c85e45987c5395` binds exact candidate source hashes and five findings. Worker return `docs/reviews/R161_JOB_OUTPUT_CREDENTIALS_WORKER_RETURN_2026-12-03.md` SHA-256 `87333553ab3e3a148e30be4954c858b1a2fa85c63d9fe84bd246ee29e2cb2e09`; backend receipt `docs/reviews/probes/r161_f01_20261203/backend_test_receipt.json` SHA-256 `a6e6c562caffc9f4c324c2a614a5e87ebe01b15e4c274fa1b9be1a4a58b599b8`; frontend receipt `docs/reviews/probes/r161_f01_20261203/frontend_test_receipt.json` SHA-256 `233d0888a8ccfaeba82690da05c2726e52ea9d1673e09939515a583a296d2b40`. Accepted preparation proposal `docs/reviews/R161_F01_BOUNDED_SUCCESSOR_REPAIR_PROPOSAL_2026-12-03.md` SHA-256 `2ab0ccfb39fd25c77b524a77b740a6c89eaa31bd66700698886f7ad79d95962f`.

One combined repair addresses the review's legacy null compatibility, Unicode whitespace/mask validation, type-specific storage key removal, saved-versus-tested frontend state and conflict reload state. Add meaningful focused regressions including rendered move controls and refreshed-version save. Also mark only the two independently confirmed invented fixture literals at lines 18–19 of `backend/mcp/job_outputs_test.go` with the line-local `cvf-allow-secret-fixture` marker; retain the initial scan failure. Never mark actual secrets as fixtures.

Prior use: four identifiable focused batches, one integration campaign, two backend binary compilations, three frontend typecheck starts (two confirmed exit 0, one exit UNKNOWN), one narrow backend correction and a frontend adjustment; worker active minutes and billing UNKNOWN. Original one build/typecheck per layer exceeded; do not erase. Cumulative ceilings, inclusive of all prior attempts: six focused batches, two integration campaigns, three backend binary compilation invocations, four frontend typecheck starts and two repair rounds. Maximum 45 independently measured additional worker minutes; unknown previous active minutes mean cumulative time UNKNOWN. One offline backend compile invocation builds all three test binaries; one backend batch runs those binaries sequentially in a single integration campaign; one frontend batch runs both focused suites; one frontend typecheck. Stop immediately on failed final check, exhausted increment, unexpected identity, scope drift or failed isolation and return evidence for independent review. No retries or budget reset. A completed repair that misses its declared outcome requires pinned repairControls history and independent causal audit before dependent IMPLEMENT.

The initial fixture was removed; it cannot be treated as still running. A fresh owned fixture may use name `ccma-r161-local-20261203`, new internal-only Docker network `ccma-r161-repair-internal`, no published ports, tmpfs database `r161`, image `mysql@sha256:7dcddc01f13bab2f15cde676d44d01f61fc9f99fe7785e86196dfc07d358ae2b`, and synthetic local credentials only. Verify exact identity and internal isolation before use, record startup and cleanup, and remove only these owned resources afterward. No real provider, external recipient, browser, production data, deployment or publication. Independent reviewer verifies final source, regressions, receipts, cleanup and scope; F01 and product acceptance remain open until reviewed.

## Repair outcome hold

Consolidated repair returned BLOCKED_WITH_REASON: the exact compiled backend candidate was not executed because fixture identity inspection failed; owned resources were cleaned. F01 outcome is UNMET/UNPROVED, not a proven source failure. The first repair attempt and cumulative UNKNOWNs are enrolled in existing CR7 repairControls. No dependent implementation; a separately reviewed finite VERIFY-only amendment may be prepared.

## Finite VERIFY-only amendment — pending audit review and activation

This action supersedes earlier execution instructions only for the next finite verification. It grants no effect until the causal audit and exact action packet are independently reviewed, action-specific activation passes, dispatch continuity is committed and Root releases. No product source edits, recompiles, frontend tests, provider calls, browser, production data, external delivery, deployment or publication. Preserve all historical attempts, results, overages and UNKNOWNs.

Question: Can the exact retained repaired backend binaries pass all three focused package tests on a verified owned isolated fixture with complete cleanup? Owner: Sol 6.2 Medium VERIFY_WORKER. Output: `docs/reviews/R161_F01_VERIFY_WORKER_RETURN_2026-12-03.md`. One invocation, at most 600 seconds wall/monotonic, with 120 seconds reserved for cleanup. Exact command: `python -B docs/reviews/probes/r161_f01_20261203/verify_backend.py`; SHA-256 `67163327fb2e3a41a4d90abca6b815c0f22015273a869effc877556992a9ef04`. Verify the pinned harness and reviewed unchanged source and binary hashes before invocation. Before harness launch, confirm `DOCKER_HOST` and `DOCKER_CONTEXT` are both unset and the selected Docker context is `desktop-linux` with its local named-pipe endpoint; stop without creating resources otherwise. Only that verified local Docker endpoint may be used. The harness must use one owned internal-only bridge, one exact pinned MySQL image and isolated local credentials, no published ports, and loopback SMTP. Verify JSON metadata and exact returned IDs against inspected IDs before use. Run each of the three pinned compiled binaries once sequentially, with no skips; retain raw redacted logs, request-free metadata, original exits, pre/post source and binary hashes including on failures, exact resource cleanup and absence readback. Stop on first failed check, test, timeout, hash mismatch, unsafe endpoint, unexpected identity, or cleanup uncertainty; no retry.

Cumulative ceilings: three fixture attempts including original campaign and stopped repair fixture; at most two campaigns with tests executed; six focused test batches (five executed before this action); three backend compile invocations and four frontend typecheck starts (none added); two consumed repair rounds, no further repair admitted. Original active assessment minutes and billing UNKNOWN; previous typecheck exit UNKNOWN; measured wall upper bounds and earlier overages remain retained. Initial return, blocked repair return, independent post-repair review and receipts remain immutable. The test fixture and internal loopback traffic are synthetic application evidence and never evidence of runtime CVF governance. The edit-mode misleading hint is separately owned, outside VERIFY.
