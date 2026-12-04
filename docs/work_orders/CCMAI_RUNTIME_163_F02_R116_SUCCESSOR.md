# R163 F02 repair and R116 historical compatibility successor

Status: CLOSED
Tranche: CCMAI-RUNTIME-163
Risk: R2
Worker: Sol 6.2 Medium IMPLEMENTATION_WORKER
Reviewer: Sol 6.2 High independent REVIEWER
Commit steward and closer: Root
workOrderStatusGrammar: cvf.workOrderStatusGrammar@1.0.0

## Intake and immutable baseline

Owner on 2026-12-04 approved one additional fixture (4/4 cumulative), 15 extra independent reviewer minutes and a test-only adaptation of the two historical R116 calls; Root directs autonomous completion. This DISPATCH_READY packet is preparation only, not execution authority. The R162 immutable seed, source SPEC and prior independent blocked review remain authoritative; R162 remains BUILD_BLOCKED and is not retroactively accepted. HEAD at preparation `7fe665aec3cb370beb67aa4f7b821b032fb66927`; the candidate below is currently dirty and exact-byte custody must be established by Root before release. Never overwrite, reset or discard this candidate. Hashes bind all 14 material files, including the historical test prior to its permitted edit:

- `backend/api/handlers/demo.go` SHA-256 `d72f856eb49ea32cc47aa9cf965aec83378fcbeb4e3f73c6ac77b61c0b511b64`
- `backend/api/handlers/demo_provenance.go` SHA-256 `53c4b48529ed2255ceb332f6d8028676d72833145337a14aa918a3d1ff5b61a8`
- `backend/api/handlers/demo_test.go` SHA-256 `e9d0e6fda4720186054cae11f16bc0a7a3d1fcd9f144de0255298c0ae0c89e27`
- `backend/api/handlers/demo_reset_contract_test.go` SHA-256 `636566f1ec5bd6e162b2c8e7a659c4deaf5747c0ca320dbcd71b735b63f4942c`
- `backend/api/handlers/jobs.go` SHA-256 `15f7703049cec371f75b39c651e6a2c84d137147ae1b67f3507e22abb6e47f0c`
- `backend/api/handlers/job_outputs_test.go` SHA-256 `dc8f83161551c779949c81fcb72cad21e35ff1d7f3a8ffcabf444a3e7dab097b`
- `frontend/src/views/Dashboard.vue` SHA-256 `06e30eee50a21b3f18de19066ff2530760b35589ea44464bd87f84d2de0b3d46`
- `frontend/src/i18n/vi.ts` SHA-256 `f72d0446c1083e5cf9053389ff2640dabe02de03794a078c752c6516d9c15cab`
- `frontend/src/i18n/en.ts` SHA-256 `90d47a6ade3d4e4b5bca642e7a1d31d75b9671ea106fef6e2e0fbed5a7a989ae`
- `frontend/src/__tests__/dashboard-demo-reset.spec.ts` SHA-256 `d3dec83f1716852087b647db7f2deb03c8362ae406b3161c8b8c5dc905601354`
- `docs/admin/demo-data.md` SHA-256 `cb11ff707cf1255c35f46b9faa4cd1bdeae43fcee5ef6a271c8925c6ab38ef4f`
- `backend/api/router.go` SHA-256 `30e93102668b27d66be6efe7d24c9c7ae24331aa420c51c86dbb88b6190277da`
- `backend/api/router_cors_test.go` SHA-256 `ded1c37e07b306ec7c8eb074b4d1819531f278b24bd30c24c2dead98089869d4`
- `backend/api/handlers/intervention_waitdata_executor_r116_test.go` SHA-256 `4b93696dc20fcc2323ff3bef9dbe107a269f9353935385497f9d1fbcbc998b22`

## Design, scope and guardrails

The original HTTP 500 has an unclassified MySQL 3569/HY000 event. Static MySQL 8.0.46 analysis supports duplicate table-function locking as a hypothesis, not established actual statement or stage. Review the archived `docs/reviews/probes/r162_f02_20261203/final_conditional/json_lock_1235.diff.txt` SHA-256 `31d4807dfdca46fb925ac8e897e102c2a9dbb0f62fb29b61833b1e3bdb0d2ea8` and its exact patch before use; apply only the narrowly reviewed physical-source alias lock change preserving parent locks, native collation, inbound-edge fencing and deletion scope, plus its synthetic child RawData and true in-flight reservation overlap regression corrections. The earlier branch predicate did not match and is not represented as having matched. Worker edits are confined to demo_provenance.go, demo_reset_contract_test.go and intervention_waitdata_executor_r116_test.go; exact final diffs require independent review. No other material edits.

The historical test adaptation sends one syntactically valid synthetic strong If-Match on each demo request in TestR116WaitDataNativeA1A2A8 and TestR116WaitDataNativeA3A4 (revoke and source), asserts 409 and JSON error demo_provenance_unavailable for that specific route, and retains all existing lineage, history, transport, concurrent timing and original state assertions. Preserve marker-only state and relevant records. No product behavior changes for this compatibility supplement.

One additional offline compile of API and handler binaries at most; count R162 original compile as 1/2 and new as 2/2. One owned local synthetic MySQL fixture only, fourth cumulative (prior 3/3 exhausted), using pinned `mysql@sha256:7dcddc01f13bab2f15cde676d44d01f61fc9f99fe7785e86196dfc07d358ae2b`; separate synthetic F02 and `r116_fixture` schemas on same continuously owned daemon. Run R162 scoped API/handler suites plus exactly the two R116 named functions including both subtests, zero skips. R116 DSN uses loopback inside a runner sharing the exact verified database container network namespace, internal isolated network, no published host ports, no unrelated mounts, synthetic credentials only. Verify Docker local context, pinned images, IDs, network isolation, namespace, ports, mount/binary/source identity, schema and loopback TCP readiness before execution. No provider keys, real data or external provider/network. Cleanup only exact owned IDs and verify absence; no retries. Capture sanitized test names, outcomes, source/binary hashes, time and cleanup, without secrets or raw database statements. The exact orchestrator `.cvf/runtime/r162-dec4-repair/verify_combined.py`, archived as `docs/reviews/probes/r163_f02_r116_20261204/verify_combined.py.txt`, SHA-256 `f9a428aa6ae4ca845bdda3a62eb699cf4ca268e936072fe21e690a1e0ef93ce8`; its 283-input manifest `docs/reviews/probes/r163_f02_r116_20261204/source_pins.json`, SHA-256 `d694725b947985946e8648aa982bfb6de8ae6d2947010c5d3b98d1efb0c66283`, bind exact source custody. Three complete proposed source bytes and diffs are archived alongside it. One Go compiler invocation compiles both packages, <=180 seconds. One fixture campaign <=600 seconds including >=120 seconds cleanup reserve. Run after release only: `python -B .cvf/runtime/r162-dec4-repair/verify_combined.py --dispatch-commit <released HEAD> --packet-sha256 4d09f5595a692e44bb20e34774dd9bb21b12fa921b78a2dd3f663a01b085a811 <exact-reviewed-R163-packet-sha256> --source-sha256 d694725b947985946e8648aa982bfb6de8ae6d2947010c5d3b98d1efb0c66283 --harness-sha256 f9a428aa6ae4ca845bdda3a62eb699cf4ca268e936072fe21e690a1e0ef93ce8`. The first packet hash is the unchanged blocked R162 work order. Native old versus source-only lock SQL controls execute last using product join and native metadata on the same fixture; they do not establish that the original failing statement was identified. Full script, all commands, staged files, isolation and control checks require independent review. This packet grants no runtime until activation and release.

Preserve initial 1/1 API and 8/14 handlers, diagnostic schema errno 3064, final unclassified 3569, all cleanup results, frontend 30/31 then 34/34 and typecheck, frontend repair 1, backend repair 0, all cumulative costs and UNKNOWN active timing. This new backend repair is a distinct activity, not reset by successor naming. If this completed repair fails its declared outcome, record its actual pinned evidence in existing CR7 repairControls and complete the independent causal audit before dependent implementation; finite separately bounded verification only. Stop on any unexpected error, bad pin, skipped test, unsafe isolation, timing exhaustion, cleanup uncertainty or unsupported premise. Existing R139, R151, R154/RC-01, F03–F07, and Facebook/Zalo parking remain.

Independent reviewer has 15 additional minutes authorized beyond original 45, with original usage UNKNOWN and explicitly retained; no inference of unused prior budget. The prior independently documented conservative backend observed windows were at most 30m30s plus 3m plus approximately 6m; a further bounded 15 minutes gives approximately 54m30s, below the original 60-minute backend allocation. Frontend observed window was at most 419.332s, below 40 minutes. Exact active time and billing remain UNKNOWN; these are conservative windows, not measured active time. Stop if newly measured work or return administration exceeds the original allocation. Independent review, exact activation, canonical doctor and relevant gates, committed seed and continuity, and Root release must precede execution. Product/tranche acceptance requires independent result review.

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
| dispatch_continuity | IMPLEMENTATION | session-sync-steward | IMPLEMENTATION | CVF_SESSION/handoffs/AGENT_HANDOFF_R163_F02_R116_2026-12-04.md material-SHA marker | EXACT_PATHS | session-sync-steward | DISPATCH_CONTINUITY_COMMIT | pre_dispatch_gate |
| focused_checker_tests | WORKER_RETURN | implementation-worker | WORKER_RETURN | isolated application and CORS tests | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| adif_integrity | WORKER_RETURN | implementation-worker | WORKER_RETURN | provenance scope and unknowns | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests |
| pre_implementation_autorun | IMPLEMENTATION | implementation-worker | IMPLEMENTATION | source pin and continuity acknowledgment | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| worker_return_fast | WORKER_RETURN | implementation-worker | WORKER_RETURN | source tests and worker return | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests,adif_integrity,pre_implementation_autorun |
| reviewer_fast | REVIEW | reviewer | REVIEW | independent source and test review | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | worker_return_fast |
| pre_commit | PRE_MATERIAL_COMMIT | reviewer | PRE_MATERIAL_COMMIT | reviewed artifact scope | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | reviewer_fast |
| terminal_completion_review | POST_MATERIAL | reviewer | POST_MATERIAL | F02 outcome and F03 through F07 remainder | EXACT_PATHS | commit-steward | CONTINUITY_COMMIT | pre_commit |
| continuity | CONTINUITY_COMMIT | session-sync-steward | CONTINUITY_COMMIT | state handoff status and catalog | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | terminal_completion_review |
| committed_range_closure | POST_MATERIAL_CLOSURE | reviewer | POST_MATERIAL_CLOSURE | committed R163 range | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | continuity |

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
      "F02"
    ],
    "owner": "Sol 6.2 High independent REVIEWER",
    "output": "docs/reviews/R163_F02_R116_COMMITTED_MATERIAL_READBACK_2026-12-04.md",
    "budgetMinutes": 15,
    "stop": "Stop on source, test, evidence, range or cleanup mismatch.",
    "next": "Retain F02 scoped result and prepare F03 under independent authority."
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
    "tranche": "COMPLETE",
    "trancheSummary": "F02 scoped material and named R116 tests independently accepted and committed.",
    "trancheEvidence": [
      {
        "path": "docs/reviews/R163_F02_R116_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
        "sha256": "06dce2f2ee1f3fd74f32a3a1af9eb243040a8ed35b37ddcaf2c2f0ea1fca77be"
      },
      {
        "path": "docs/reviews/R163_F02_R116_COMMITTED_MATERIAL_READBACK_2026-12-04.md",
        "sha256": "37d69a7d6aa3e8ff1dc6d4efdee3913b4890bd3bdc607fd525e5562364be1f50"
      }
    ],
    "product": "BLOCKED",
    "productSummary": "CR7 F03 through F07 remain open and independently owned.",
    "acceptance": [],
    "owner": "Root ORCHESTRATOR"
  }
}
```

## Terminal disposition

Scoped F02 and named R116 synthetic compatibility evidence accepted by independent review at material `f6446d5e71449d1e4309af9df749143292359efb`; independent committed material readback `docs/reviews/R163_F02_R116_COMMITTED_MATERIAL_READBACK_2026-12-04.md` SHA-256 `37d69a7d6aa3e8ff1dc6d4efdee3913b4890bd3bdc607fd525e5562364be1f50`. R162 original 3/3 fixture attempts, frontend failure and repair, setup errno 3064, unclassified 3569 and exact original statement/stage UNKNOWN remain historical facts. Total fixture attempts 4/4, Go compile invocations 2/2. No live governance, production deployment or whole-product acceptance. F03–F07 remain open; proceed to a separately reviewed F03 SPEC and authority.
