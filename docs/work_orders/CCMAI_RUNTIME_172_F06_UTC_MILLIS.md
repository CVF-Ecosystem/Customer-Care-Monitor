# R172 F06 UTC-millisecond persistence successor

Status: CLOSED
Tranche: CCMAI-RUNTIME-172
Risk: R2
Worker: Assigned F06 UTC persistence IMPLEMENTATION_WORKER
Reviewer: Independent R2 REVIEWER distinct from implementation worker
Commit steward and closer: Root
workOrderStatusGrammar: cvf.workOrderStatusGrammar@1.0.0

This CLOSED record grants no further source or runtime effects. Owner explicitly authorized UTC milliseconds for new/edited jobs and legacy unchanged on 2026-12-04. R169 native diagnostic recorded two unknown notification failures and unrun UI; its seed, original campaign and consumed limits remain separate; no co-binding or replacement of its source manifest. Base `89f4c06d47b29f28f51f5cd79a881c640b07c7c0`; seed first commit `1afbd4679cc313287cae6ffef7b576fb4099d1b4`, seed SHA `9676eeb083b5e532af00bd76c83bfee98d1a8498cead16d0ef46d138bf96b2f5`. Exact 302-input baseline, final R169 disposition and independent F01/F03/F06 dependency review are required before source-only dispatch; independently review the final candidate manifest and fixture before separate native release.

Five exact worker paths: `backend/db/models/job.go`, `backend/api/handlers/jobs.go`, `backend/notifications/job_outputs.go`, `backend/notifications/delivery_manifest.go`, `backend/api/job_output_absolute_target_test.go`. Bind the independently reviewed `CR7_F06_ABSOLUTE_OUTPUT_TARGET_2026-12-04.md` exactly: nullable signed `output_at_utc_ms` and a shared `EffectiveOutputAt` accessor, no custom Job JSON marshaler, existing public `ProjectJob` copy and F01 redacted output projection unchanged. New and explicitly target-edited scheduled jobs atomically populate normalized UTC epoch and legacy datetime; old null rows retain driver-decoded fallback without backfill, unrelated edit preserves both, explicit change out of scheduled clears both. Use accessor in public projection and enrollment, preserve committed receipt due times, and retain scoped lock/cancellation behavior.

Exact SPEC `docs/specs/CR7_F06_ABSOLUTE_OUTPUT_TARGET_2026-12-04.md` SHA `6d213d5777fe48d52326ad997e427d15de42b574348f1701409249942e13949b`; verifier `.cvf/runtime/r172-f06-prepare/verify_r172.py` SHA `3a92baa8c7defd3cbae55af32245c037dce97667b70bde807a3183d813a22ea8`, matrix `5f57861e80ee135bf8f355ce33040efb5483b3faeaed9d67d409446830ae8c26`, and verifier recipe `ead20fa0bba501b4902773f2acc934819511edbb1a2f4ceda4bc8e73b0fef401`. Archive exact bytes and verify before release. The verifier invocation is pinned in that recipe; a fresh source manifest is independently reviewed.

One offline compile `go test -mod=readonly -c -o <owned-bin> ./api`, no network or installation, maximum 180 seconds. One fresh owned internal no-pull local MySQL fixture and one nonroot API runner, no external/provider/browser or SMTP effects, no HTTP listener or host published ports; 600 seconds including 240-second cleanup reserve and a 90-second API runner limit. Exactly one top-level `TestR172AbsoluteOutputTargetAcrossMySQLLocations`, parallelism one, with two subcases `new_target_survives_driver_location` and `legacy_nil_keeps_current_fallback`. The pinned evidence matrix and short adapter bind exact source, process counts, isolated timezone connections, six sanitized witnesses and owned cleanup; independent action and candidate review remain required. No retry; failure consumes the slot.

Acceptance requires the plan's real native API/DB proof across two checked driver locations: `.321` DST-overlap offset inputs and one-hour epoch delta, timezone-independent public GET/list and common `ProjectJobs` redacted F01 output projection, exact future due enrollment and fixed existing due, omitted-target persistence, required target on mode transition, rejected edit atomicity and SQL null clear, legacy null fallback unchanged without backfill and explicit conversion. Serial connection swapping must restore and close only owned handles. No production schema operation or old-worker deployment; mixed-version deployment and rollback remain independently owned. Preserve all R169 outcomes and spend; F03 scoped repaired flow is accepted; preserve its evidence and historical failures. Proposed separate cap 90 worker minutes and 45 independent reviewer minutes; stop on any scope, source, SQL, cleanup or effect ambiguity.


## Gate-To-Role Closeability Contract

closeabilityContractVersion: cvf.gate-role-closeability@1.0.0
closeabilityDisposition: CLOSEABLE
returnTimeRecheck: REQUIRED_BEFORE_REPAIR
implementationTopologyPolicy: EXACT_PATHS_WITH_NO_FORESEEABLE_SPLIT
foreseeableFileSplitDisposition: NOT_REQUIRED_UNDER_SIZE_BUDGET

| gateId | mustPassBy | repairOwner | repairPhase | mutationSurface | topology | commitOwner | commitPhase | dependsOn |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| authorization_review | PRE_DISPATCH | orchestrator | PRE_DISPATCH | immutable R172 seed, epoch SPEC, exact material baseline and two-location fixture | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | NONE |
| pre_dispatch_gate | PRE_DISPATCH | orchestrator | PRE_DISPATCH | R172 work order, independence and exact activation | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | authorization_review |
| dispatch_continuity | IMPLEMENTATION | session-sync-steward | IMPLEMENTATION | CVF_SESSION/handoffs/AGENT_HANDOFF_R172_F06_2026-12-04.md material-SHA marker | EXACT_PATHS | session-sync-steward | DISPATCH_CONTINUITY_COMMIT | pre_dispatch_gate |
| focused_checker_tests | WORKER_RETURN | implementation-worker | WORKER_RETURN | one mounted API test with two epoch, legacy, projection and due cases | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| adif_integrity | WORKER_RETURN | implementation-worker | WORKER_RETURN | nullable epoch and legacy compatibility, frozen enrollment due and scoped fixture | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests |
| pre_implementation_autorun | IMPLEMENTATION | implementation-worker | IMPLEMENTATION | seed-path acknowledgment, pinned candidate and authorized attempt | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| worker_return_fast | WORKER_RETURN | implementation-worker | WORKER_RETURN | scoped API binary, exact two-case receipts and cleanup | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests,adif_integrity,pre_implementation_autorun |
| reviewer_fast | REVIEW | reviewer | REVIEW | independent epoch/legacy persistence, redacted projection and due witnesses | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | worker_return_fast |
| pre_commit | PRE_MATERIAL_COMMIT | reviewer | PRE_MATERIAL_COMMIT | seeded F06 source and exact reviewed evidence | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | reviewer_fast |
| terminal_completion_review | POST_MATERIAL | reviewer | POST_MATERIAL | scoped native UTC persistence outcome and CR7 remainder | EXACT_PATHS | commit-steward | CONTINUITY_COMMIT | pre_commit |
| continuity | CONTINUITY_COMMIT | session-sync-steward | CONTINUITY_COMMIT | R172 handoff, status, index and catalog | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | terminal_completion_review |
| committed_range_closure | POST_MATERIAL_CLOSURE | reviewer | POST_MATERIAL_CLOSURE | exact R172 committed range and scoped claim | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | continuity |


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
    "outcome": "Resolve the seven approved code-review findings while preserving real customer data and credentials.",
    "checkpoint": {
      "trigger": "Before each implementation dispatch",
      "owner": "ORCHESTRATOR",
      "decision": "Admit only reviewed R172 UTC persistence and preserve all other criteria."
    }
  },
  "phase": "REVIEW",
  "action": {
    "kind": "REVIEW",
    "selected": [
      "F06"
    ],
    "owner": "Independent R2 REVIEWER",
    "output": "docs/reviews/R172_F06_COMMITTED_MATERIAL_READBACK_2026-12-04.md",
    "budgetMinutes": 15,
    "stop": "Stop on source, receipt, evidence, range or cleanup mismatch.",
    "next": "Preserve scoped UTC target result and address F07 and remaining F06."
  },
  "rows": [
    {
      "id": "F01",
      "state": "VERIFIED",
      "gap": "Scoped job-output credential handling accepted. Frontend edit helper wording remains separately owned.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Preserve scoped F01 material and follow-up wording.",
      "evidence": [
        {
          "path": "docs/reviews/R161_F01_TERMINAL_MATERIAL_REVIEW_2026-12-03.md",
          "sha256": "6bcb348ab4b3a360fa032dfdf2206c02ada893d918543154d9026b0b83fc1443"
        },
        {
          "path": "docs/reviews/R161_F01_COMMITTED_CLOSURE_READBACK_2026-12-03.md",
          "sha256": "41bb4dc708e22936ae384325d5b0a3882c8a31bc301978e08e1853ff6cb1dfa3"
        }
      ],
      "independence": {
        "reviewer": "Independent R2 REVIEWER",
        "reason": "R172 changes only absolute target projection on a copy; existing F01 redaction and secret/version behavior are a dependency and a named synthetic witness.",
        "evidence": [
          {
            "path": "docs/reviews/R172_F06_SPEC_SEED_AND_AFFECTED_CRITERIA_INDEPENDENT_REVIEW_2026-12-04.md",
            "sha256": "42e6206f5f1d8d6ff99f886981b190f084f681b618da897c7d6ea865f1d16d6b"
          }
        ]
      }
    },
    {
      "id": "F02",
      "state": "VERIFIED",
      "gap": "Scoped demo reset and named R116 compatibility accepted. Original failing SQL statement remains unknown.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Preserve the committed scoped outcome and retained failure history.",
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
      "state": "VERIFIED",
      "gap": "Scoped R173 repaired flow accepted, prior failures retained; no full present-tree suite claim.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Preserve independently accepted F03 material and history.",
      "evidence": [
        {
          "path": "docs/reviews/R173_F03_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
          "sha256": "2411daa8821526b5a59fbc0bffd3ce4be2eaa5942fb6a49154dbd89a1ead1284"
        },
        {
          "path": "docs/reviews/R173_F03_COMMITTED_MATERIAL_READBACK_2026-12-04.md",
          "sha256": "a1b35b46817a5c0ebfaed74b72535b8d4832840a836dfa0640d4b9758c0ca41f"
        }
      ]
    },
    {
      "id": "F04",
      "state": "VERIFIED",
      "gap": "Scoped Linux synthetic storage migration accepted; vendor conformance and other substrates remain unverified.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Preserve committed local outcome and operator maintenance and attestation boundaries.",
      "evidence": [
        {
          "path": "docs/reviews/R165_F04_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
          "sha256": "8b95018e4ccd47e1069682adf4dea175bf1288570ef7842834dd071119c05d5e"
        },
        {
          "path": "docs/reviews/R165_F04_COMMITTED_MATERIAL_READBACK_2026-12-04.md",
          "sha256": "4d30b521a7e3b99dd2c1724a5387348f9317036643f9a1b8c0c386ecf622b906"
        }
      ]
    },
    {
      "id": "F05",
      "state": "VERIFIED",
      "gap": "Scoped F05 result-to-conversation identity and application persistence are independently accepted, with the reviewed material verified in its commit.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Preserve exact F05 Analyzer, usage, source snapshot and publish contracts. Read back terminal disposition without importing F05 effects into F06.",
      "evidence": [
        {
          "path": "docs/reviews/R168_F05_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
          "sha256": "2f6eeb59c7c262ffcfaee64464316d146250ed374f61d6d39823dd8bf5660f33"
        },
        {
          "path": "docs/reviews/probes/r168_f05_20261204/worker_attempt_02_receipt.json",
          "sha256": "ba5d991bae4e4881953ed30cf62f9e2de578e119b7ea3f37b11b51e02216133e"
        }
      ]
    },
    {
      "id": "F06",
      "state": "BLOCKED",
      "gap": "UTC target slice accepted; separate R169 notification assertions and UI evidence remain open.",
      "owner": "Assigned F06 UTC persistence IMPLEMENTATION_WORKER",
      "destination": "Preserve UTC result and separately repair/review R169 delivery.",
      "evidence": [
        {
          "path": "docs/reviews/R169_F06_NATIVE_ONLY_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
          "sha256": "14375ed07c81a2bf8fdd1e27f881a618ea7db72e3cd2b4f3ec45a1d5ab5fa7e9"
        },
        {
          "path": "docs/reviews/R172_F06_UTC_MILLIS_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
          "sha256": "fc030e44a957fc2775fc7855305540bd0c24113cdf3f92eb1a7c5260b86eb6a3"
        },
        {
          "path": "docs/reviews/R172_F06_COMMITTED_MATERIAL_READBACK_2026-12-04.md",
          "sha256": "89332a9cf9d3c2b1c2cfccec4abffc4890495f7834888ddb8a0bed4fd4f87dfb"
        }
      ]
    },
    {
      "id": "F07",
      "state": "NOT_STARTED",
      "gap": "Invitation transaction atomicity and password byte limit await release and verification.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Separate bounded invitation work order and native acceptance.",
      "evidence": []
    }
  ],
  "supportingWork": [],
  "conclusions": {
    "tranche": "COMPLETE",
    "trancheSummary": "R172 UTC target slice independently reviewed and committed.",
    "trancheEvidence": [
      {
        "path": "docs/reviews/R172_F06_UTC_MILLIS_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
        "sha256": "fc030e44a957fc2775fc7855305540bd0c24113cdf3f92eb1a7c5260b86eb6a3"
      },
      {
        "path": "docs/reviews/R172_F06_COMMITTED_MATERIAL_READBACK_2026-12-04.md",
        "sha256": "89332a9cf9d3c2b1c2cfccec4abffc4890495f7834888ddb8a0bed4fd4f87dfb"
      }
    ],
    "product": "BLOCKED",
    "productSummary": "F06 remains blocked on R169 delivery and UI evidence; F07 remains open.",
    "acceptance": [],
    "owner": "Root ORCHESTRATOR"
  }
}
```

The exact 302-backend-input integration inventory is `docs/reviews/probes/r172_f06_20261204/BASELINE_BACKEND_PINS.json` SHA `69f6ce145d42253899acf7aa230ed649697c4eae6472538a6608f1ce37354596`, matched at `89f4c06d47b29f28f51f5cd79a881c640b07c7c0`. The separate R169 receipt remains raw `3044433775fc3d42acbaa48f9daed31e2946cf3b61302f4997c8491e81e04daf`, normalized machine digest `d726674f89bf92c30d06b443937e98e7e8d871ed052a6d4ad08b86f582de749d`; this action does not repair or classify those failures.

Independent seed, SPEC and affected-criteria review `docs/reviews/R172_F06_SPEC_SEED_AND_AFFECTED_CRITERIA_INDEPENDENT_REVIEW_2026-12-04.md` SHA `42e6206f5f1d8d6ff99f886981b190f084f681b618da897c7d6ea865f1d16d6b`: F01 existing redacted projection is a tested dependency; F03 remains scoped accepted; R169 unknown failures remain unclassified.

## Terminal disposition

Scoped UTC target material `ddcdabf0d1a9d92c957043a5a055fb9f637957f8` independently accepted and read back. This slice does not resolve F06 criterion: all seven repair history entries remain, spent action audit cleared, and R169 delivery/UI hold persists. No current full suite or production migration claim.
