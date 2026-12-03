# R162 — F02 safe demo reset

Status: BLOCKED_WITH_REASON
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
    "owner": "Sol 6.2 Medium backend IMPLEMENTATION_WORKER",
    "output": "docs/reviews/R162_F02_FINAL_CONDITIONAL_WORKER_RETURN_2026-12-03.md",
    "budgetMinutes": 15,
    "stop": "Stop on unclassified or non-reproducing original error, unsupported or multiple branches, unsafe fixture, failed control, pin drift, failed checks, time/cleanup limit or scope drift; no retry.",
    "next": "Independent review of exact final candidate, full results and cleanup before any F02 acceptance."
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
      "state": "IMPLEMENTED_UNPROVED",
      "gap": "Initial reset 500 remains unclassified; diagnostic fixture schema seed failed before product stages.",
      "owner": "Root ORCHESTRATOR",
      "destination": "One pre-reviewed conditional final fixture attempt and independently assessed full application regression.",
      "evidence": [
        {
          "path": "docs/reviews/R162_F02_DIAGNOSTIC_WORKER_RETURN_2026-12-03.md",
          "sha256": "c1dd24ff8b8d4cf0decca611fe369160d91a2dbc98d1f2ec42b35be8960e5bac"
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
    "tranche": "PENDING",
    "trancheSummary": "Last bounded conditional F02 attempt pending independent exact review and activation",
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

## Initial backend campaign hold

Original worker return archived byte-identically as `docs/reviews/probes/r162_f02_20261203/initial_worker_return_original.txt` SHA-256 `39f6e764a1684ac4716cd29455223a1c4e8a1f898c48f4c9d0f23d306f4a41e4`; corrected role-field-only return `docs/reviews/R162_F02_DEMO_RESET_WORKER_RETURN_2026-12-03.md` SHA-256 `55724610e760d86c0ca64c06b1c018b885821e768e7c2ea102178d7f03ed2652` records one compile exit 0 and one native fixture campaign: API 1/1 passed; handlers 8/14 passed, six groups failed, zero skips, cleanup verified. Valid reset returned HTTP 500 before deletion; SQL/collation cause remains hypothesis, not established. Stop dependent implementation; a separately reviewed finite diagnostic may use existing remaining fixture budget. Frontend first batch 30/31 and grouped repair 34/34/typecheck pass are retained; no failed completed frontend repair outcome is established. No F02 acceptance.

## Finite native diagnostic amendment — pending review and activation

This is a separate VERIFY diagnostic, not a repair or F02 acceptance. No fixture or test starts before independent exact packet/harness review, action activation, gates, dispatch continuity commit and Root release. Preserve initial return, one backend compile, first fixture 1/3, frontend 30/31 failure followed by one frontend grouped repair 34/34 and one typecheck. Backend repair rounds remain zero; if later repair conflicts with the original one-consolidated-round wording, review an explicit cumulative amendment first. No Go compile, product/test source change, provider or external effect in this diagnostic.

Use exactly one new owned local internal MySQL fixture, pinned image and local endpoint as above; second of three cumulative fixture attempts. Exact independently reviewed runtime harness `.cvf/runtime/r162-f02-prepare/diagnose_native.py` SHA-256 `3bff4cf8f1f5e693dc8d1ab2f6d5ba85b8a03aafd912ba0f7874599c83d7326d`, byte-identical archived copy `docs/reviews/probes/r162_f02_20261203/diagnose_native_reviewed.py.txt`; pin and compare prior source/binary/fixture harness, and invoke once via `python -B .cvf/runtime/r162-f02-prepare/diagnose_native.py` only after explicit release. Monotonic ceiling 300 seconds including 90 seconds cleanup reserve, readiness <=60 seconds, up to 11 synthetic SQL CLI stages plus 2 conditional Performance Schema stages; no retry, no raw SQL arguments, database messages, SQL_TEXT, credentials or package streams in retained evidence. Capture only fixed stage, numeric errno, SQLSTATE and counts; retain at most 128 allowlisted RUN/PASS/FAIL/SKIP package verdict lines, and stop on overflow.

If the direct probes do not reproduce a deterministic metadata or exact job locking error with a positive control, one conditional invocation of the original unchanged handlers binary `8ff3470bfba09815f26c3669e04215699b61cd40763d4837bf3ab4d74477811a`, anchored exactly to `TestR162DemoMixedPreservesRowsAndIdempotence`, may run in a fresh empty logical schema on the same owned daemon, only after verifying Performance Schema and all pin/identity/time controls. It executes the original synthetic test setup and may delete owned synthetic records if the 500 does not recur; it cannot touch external or real data. If safe instrumentation cannot be verified, skip fallback and return BLOCKED/UNKNOWN. Only fixed query-stage signatures and errno/SQLSTATE/count are retained; no raw statement text. Stop on any unexpected error, identity drift, time limit, unsafe environment or cleanup uncertainty; confirm exact owned resources absent. A successful SQL control alone proves neither actual app behavior nor concurrency safety. Independent review decides the evidence and a separately bounded cumulative repair plan; no automatic repair follows.

## Diagnostic outcome hold

Finite diagnostic return `docs/reviews/R162_F02_DIAGNOSTIC_WORKER_RETURN_2026-12-03.md` SHA-256 `c1dd24ff8b8d4cf0decca611fe369160d91a2dbc98d1f2ec42b35be8960e5bac`: schema_seed failed errno 3064 / HY000 after 9.953s, before metadata, product predicate, fallback or handler case. Exact cause of original reset 500 remains UNKNOWN; no specific schema-seed failing statement is proven. Owned cleanup and exact post-pins passed. Two of three fixture attempts, one of two backend compiles and one frontend grouped repair consumed; no backend repair yet. Remaining attempt cannot automatically fund separate diagnosis and final regression; Root and independent reviewer own any cumulative successor amendment. No F02 acceptance.

## Cumulative final conditional attempt — pending review and activation

Root authorizes preparation only. Independent exact packet, harness, manifest, both branch diffs and fixture review, action activation, passing gates, committed dispatch continuity and Root release precede every effect. This supersedes only the earlier diagnostic's no-repair/no-compile terms for this one combined action. Preserve initial backend failure, diagnostic schema_seed errno 3064 without attributing it to product, all evidence, frontend repair round 1/backend repair round 0, and all prior overages and UNKNOWNs. One additional backend conditional correction is permitted only under the observed exact branch predicates below; it is a second distinct repair activity and no round or budget is reset.

One owned local internal MySQL fixture, third and final original attempt (3/3 cumulative); no host ports, external data/provider/network, browser, deployment or publication. One additional offline compile at most (2/2 cumulative); no retry. The exact runtime orchestrator `.cvf/runtime/r162-f02-final/conditional_final.py` SHA-256 `73743529bd8998441fbbaf916d0c09a25f5a363c7e5c3a36a214a4c583a4649e`; branch manifest `.cvf/runtime/r162-f02-final/branches.json` SHA-256 `62f39bcadaec2405f30fbe30810819a1dd376b1dbf7a1e3ae8cb6b144e5e0d42`. Corrected harness archived at `docs/reviews/probes/r162_f02_20261203/final_conditional/conditional_final_v2.py.txt`; the earlier held harness remains archived. Manifest bytes, both branch diffs and full replacement bytes are archived under the same directory. Verify all pins and committed packet/release SHA before effect. Run only `python -B .cvf/runtime/r162-f02-final/conditional_final.py --packet-sha256 <exact-reviewed-raw-sha> --dispatch-commit <Root-release-commit>`. Monotonic total <=900 seconds including >=120 seconds cleanup reserve, one compile <=180 seconds; stop if fewer than 450 seconds remain after final schema/identity and before source replacement, or if remaining time cannot cover compile and all final checks. Up to nine SQL CLI commands after readiness; zero raw SQL, server errors, credential material or package streams in retained telemetry.

Preenable and verify MySQL 8 Performance Schema statement history capacity 20,000, both history consumers, SELECT and prepared-statement instrumentation on the owned fixture, including verified safe-error errno 1054/42S22 positive control and cleared history. FIRST run unchanged original pinned handlers binary on exactly `TestR162DemoMixedPreservesRowsAndIdempotence` in an empty synthetic app DB. Classify only approved fixed statement stage and errno/SQLSTATE without persisting query text. If initial error is absent, multiple/ambiguous, any positive unclassified `other_error` exists, or any positive errno lies outside the one exact branch tuple, stop inconclusive and clean up; no product edit or compile.

Conditional branches require independent review of exact diff and matching source hashes before release. `metadata_alias_1064`: observed `metadata_json_target` / errno 1064 / SQLSTATE 42000 with paired aliased failure and unaliased positional metadata success including channel/reference collation equality; apply only manifest-pinned replacements. `json_lock_1235`: observed `jobs_json_lock` / errno 1235 / SQLSTATE 42000 with valid metadata, successful nonlocking JSON projection, failing exact general lock and successful `FOR UPDATE OF src` control; apply only manifest-pinned replacements. Both require stage, errno and positive control; no substitution or second branch. Exact candidate corrections touch only manifest-listed files inside committed seed. Then compile both API and handler binaries exactly once offline, run full scoped API and handler suites including F02, R018 and F01 in a second empty schema on the same continuously owned fixture, preserve raw sanitized test results/source/binary pins and require zero skips, failures or cleanup uncertainty. Failing final verification stops and records actual repair outcome and triggers repairControls causal audit before any dependent implementation. Conditional cleanup/deletion is confined to owned synthetic fixture resources and records.

Original measured active time and billing are UNKNOWN. Conservative backend observed windows are <=30m30s from original release through first diagnostic draft handoff, <=3m diagnostic execution and worker return, and approximately 6m through final preparation; independently reviewed waiting interval excluded. Adding the proposed 15-minute process gives approximately 54m30s upper envelope before final return administration, subject to independently verified clocks and additional worker time. Diagnostic process alone was 9.953s; frontend worker wall bounds <=419.332s. Exact active and reviewer intervals remain UNKNOWN. New 15-minute ceiling is an incremental monotonic cap, not a claim of cumulative measured total or permission to exceed original role budgets. Frontend batches 2/3, frontend typechecks 1/3; no frontend test or typecheck here. Reviewer has separately bounded 45 minutes across the tranche and must retain sufficient time for terminal evidence review; stop if remaining review capacity cannot be evidenced. All existing F03–F07 and parked/held checkpoints remain open.

## Final conditional hard hold

Worker return `docs/reviews/R162_F02_FINAL_CONDITIONAL_WORKER_RETURN_2026-12-03.md` SHA-256 `32e31e1ee7cea82a65d6bb8720b5371938b4f9b800f167f56cba83d1c9fa8290`: fixture attempt 3/3 reproduced original HTTP 500 and one unclassified MySQL 3569/HY000 event, without an approved stage or recorded product DELETE. No branch matched, no product edit, new compile or final suite. Exact owned cleanup and post-pins passed. Original product SQL stage and cause remain UNKNOWN. Original fixture cap is exhausted: no further R162 fixture or implementation under this packet. Independent outcome review and a newly bounded authority decision are required before any dependent action; F02 remains unaccepted. F03–F07 may progress as independent design only under their own owned criteria and authority.

Reopening requires static diagnosis of the duplicate-locking-clause hypothesis, independent repair review, and owner-approved additional fixture and reviewer budget before dependent F02 implementation or runtime. The native 3569 error class does not identify the unclassified product statement. F03–F07 remain separately owned and require demonstrated independence before any new implementation.
