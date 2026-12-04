# R169 F06 legacy fixture and durable UI continuation

Status: CLOSED
Tranche: CCMAI-RUNTIME-169
Risk: R2
Worker: Assigned R169 legacy fixture REPAIR_WORKER
Reviewer: Independent R169 R2 REVIEWER
Commit steward and closer: Root
workOrderStatusGrammar: cvf.workOrderStatusGrammar@1.0.0

This CLOSED review grants no further source or runtime effects. Integrated base `a4ccc51a50042e0bc72fab38ec88c2734035e12e` contains original immutable R169 seed and all prior failures. The exact 457-input baseline `docs/reviews/probes/r169_f06_20261204/legacy_successor_baseline.json` SHA `016e4148283c6b228d5fbaad86b9f81f47626cff0eb65f42a108c74ae5ba8970` matches `final_repair_source_pins.json`. Retained final native receipt SHA `f20d48d5e99409b01cec865875b9db9a3ac638824972f6ec42e6a67548bccd0d` records notifications 40/40, engine 21/21, API one failed leaf and parent; all owned fixture resources absent. The UI owner exited without a receipt: one Vitest opportunity charged, actual test and typecheck outcomes UNKNOWN. Preserve all eight repair records, original evidence and cumulative UNKNOWNs.

Only worker path `backend/api/job_output_schedule_test.go`: in existing `legacy_invalid_schedule_visible` create, require both modern timestamp values, clear `output_at` and `output_at_utc_ms` together for that exact tenant/job, reload and assert raw columns and EffectiveOutputAt nil before enrollment and after unrelated edit. Preserve every existing hold, nil due, reason and privacy assertion. Independent source analysis proves the old fixture clears only the compatibility timestamp after R172 writes the canonical epoch; the failed historical composite operand remains UNKNOWN. No product, schema, notification fixture or other test edits.

Exact native verifier `verify_f06_api_recheck.py` SHA `358c2adeaba32bebfa7c5fdb292b6af2bf75c1bc81cea37c83cbca939a5fc5cb` and recipe `docs/reviews/probes/r169_f06_20261204/FOCUSED_API_RECHECK_DRAFT.md.txt` SHA `819175d96d471645b33f17e27d01a087df59224341932afd592eea450d347279` pin original source `016e4148283c6b228d5fbaad86b9f81f47626cff0eb65f42a108c74ae5ba8970`, prior receipt `f20d48d5e99409b01cec865875b9db9a3ac638824972f6ec42e6a67548bccd0d`, and one selected Go parent/child. One offline API compile up to 240 seconds, one fresh owned internal MySQL/API fixture with no SMTP, no listener or external calls. Exact candidate and source inventory require independent review before runtime release.

Exact durable UI verifier `verify_f06_durable_ui.py` SHA `b39c1c12b098fc708c029b620c948379351bb47d0dc9dc87f07f5791136c867c` pins prior native receipt and same 153 frontend inputs, tools, matrix and guarded offline selector. Use a hidden owned parent, persistent phase journals and a bounded outer owner watchdog. Root records exact Python owner PID/start and Node direct descendants with reviewed phase argv before and after, including a possible suspended child before job assignment; on timeout or recovery, kill and reap only validated owned PIDs and verify absence before any further effect. At most one Vitest and one typecheck, each with bounded captured diagnostics; retain prior unknown UI owner reservation and do not infer its subprocess usage. Root separately releases native and UI arms, independently once source frozen and reviewed. Owner allocates incremental maximum 45 worker and 20 reviewer minutes, original cumulative totals UNKNOWN and no budget reset. Stop on unknown diagnostics, ownership, cleanup, source drift, unsafe effect, guard or timeout. No retries, real recipients, production data, external providers, installs or browser.

## Gate-To-Role Closeability Contract

closeabilityContractVersion: cvf.gate-role-closeability@1.0.0
closeabilityDisposition: CLOSEABLE
returnTimeRecheck: REQUIRED_BEFORE_REPAIR
implementationTopologyPolicy: EXACT_PATHS_WITH_NO_FORESEEABLE_SPLIT
foreseeableFileSplitDisposition: NOT_REQUIRED_UNDER_SIZE_BUDGET

| gateId | mustPassBy | repairOwner | repairPhase | mutationSurface | topology | commitOwner | commitPhase | dependsOn |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| authorization_review | PRE_DISPATCH | orchestrator | PRE_DISPATCH | original R169 seed and SPEC, retained cause, exact integrated source and bounded repair | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | NONE |
| pre_dispatch_gate | PRE_DISPATCH | orchestrator | PRE_DISPATCH | R169 work order, independence and exact activation | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | authorization_review |
| dispatch_continuity | IMPLEMENTATION | session-sync-steward | IMPLEMENTATION | CVF_SESSION/handoffs/AGENT_HANDOFF_R169_F06_2026-12-04.md material-SHA marker | EXACT_PATHS | session-sync-steward | DISPATCH_CONTINUITY_COMMIT | pre_dispatch_gate |
| focused_checker_tests | WORKER_RETURN | implementation-worker | WORKER_RETURN | time, durable enrollment, SMTP claims, mounted and form tests | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| adif_integrity | WORKER_RETURN | implementation-worker | WORKER_RETURN | due claims, receipt and marker, no replay, bounded and owned fixture | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests |
| pre_implementation_autorun | IMPLEMENTATION | implementation-worker | IMPLEMENTATION | seed-path acknowledgment, pinned candidate and authorized attempt | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| worker_return_fast | WORKER_RETURN | implementation-worker | WORKER_RETURN | scoped API, engine, notifications, forms and exact case receipts | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests,adif_integrity,pre_implementation_autorun |
| reviewer_fast | REVIEW | reviewer | REVIEW | independent timezone, outcome, crash and edit ordering, F01/F03/F05 integration | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | worker_return_fast |
| pre_commit | PRE_MATERIAL_COMMIT | reviewer | PRE_MATERIAL_COMMIT | one API fixture path, exact verified R169 evidence and unchanged product source | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | reviewer_fast |
| terminal_completion_review | POST_MATERIAL | reviewer | POST_MATERIAL | separate native and UI results and CR7 remainder | EXACT_PATHS | commit-steward | CONTINUITY_COMMIT | pre_commit |
| continuity | CONTINUITY_COMMIT | session-sync-steward | CONTINUITY_COMMIT | R169 handoff, status, index and catalog | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | terminal_completion_review |
| committed_range_closure | POST_MATERIAL_CLOSURE | reviewer | POST_MATERIAL_CLOSURE | exact R169 committed range and scoped claim | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | continuity |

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
      "decision": "Admit one native-only and one separately gated offline UI evidence arm for unchanged F06 material."
    }
  },
  "phase": "REVIEW",
  "action": {
    "kind": "REVIEW",
    "selected": [
      "F06"
    ],
    "owner": "Independent R169 R2 REVIEWER",
    "output": "docs/reviews/R169_F06_LEGACY_UI_COMMITTED_MATERIAL_READBACK_2026-12-04.md",
    "budgetMinutes": 15,
    "stop": "Stop on source, receipt, evidence, range or cleanup mismatch.",
    "next": "Preserve scoped F06 and seven-finding local remediation evidence; separate product release decisions remain open."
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
        "reviewer": "Independent R169 R2 REVIEWER",
        "reason": "Reuse the accepted F01 contract as a dependency. The historical affected output projection and credential edit repair is settled within its scoped evidence and is preserved; its residual helper wording is separate.",
        "evidence": [
          {
            "path": "docs/reviews/R169_F06_SPEC_AND_SEED_INDEPENDENT_REVIEW_2026-12-04.md",
            "sha256": "424add1347768dd1420e5c560dcd3fba0640d5556575f96d8b38dce19e3592b3"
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
      "gap": "Scoped F03 saved-identity correction and earlier bounded F03 outcomes are independently accepted. Overall current suite and live provider claims remain outside this evidence.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Keep the R173 terminal commit, two-case evidence and all original failed attempts.",
      "evidence": [
        {
          "path": "docs/reviews/R164_F03_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
          "sha256": "b4174f6bc481dcd6bb62c8527bb035a4c6437fccc7010552dd8d98ee69961330"
        },
        {
          "path": "docs/reviews/R166_F03_UI_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
          "sha256": "d8c9a0951822771b1fb9e2de994a535f673663d6af2651afe85a7db35ea606dd"
        },
        {
          "path": "docs/reviews/R167_F03_ACTIVE_AND_CAUSAL_AUDIT_INDEPENDENT_REVIEW_2026-12-04.md",
          "sha256": "80559df2b1e33abd1b89f2a2bdd7ee829c7d64d6439dde897fca543921358e2a"
        },
        {
          "path": "docs/reviews/R167_F03_RAW_IDENTITY_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
          "sha256": "75db4f282222cd8990f13cb82f975c581d739fc70ee8747de0157968662f4bbd"
        },
        {
          "path": "docs/reviews/R167_F03_EXACT_SAVED_URL_STATIC_FINDING_2026-12-04.md",
          "sha256": "a8c3ab4ebede83a19a3300e31cf98b929fe82864a445e51a2ebba56b8a786f30"
        },
        {
          "path": "docs/reviews/R171_F03_TEST_FIXTURE_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
          "sha256": "492f786511208640cff85e2a09b283556c62706944fca33bb6ec5c2b25e0510b"
        },
        {
          "path": "docs/reviews/R171_F03_CLOSED_TERMINAL_INDEPENDENT_REVIEW_2026-12-04.md",
          "sha256": "4dd61f0aa484c6f3c851beb5d3150e1a665427ddbab446b2f1096869da977dd2"
        },
        {
          "path": "docs/reviews/R173_F03_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
          "sha256": "2411daa8821526b5a59fbc0bffd3ce4be2eaa5942fb6a49154dbd89a1ead1284"
        },
        {
          "path": "docs/reviews/R173_F03_COMMITTED_MATERIAL_READBACK_2026-12-04.md",
          "sha256": "a1b35b46817a5c0ebfaed74b72535b8d4832840a836dfa0640d4b9758c0ca41f"
        }
      ],
      "independence": {
        "reviewer": "Independent R169 R2 REVIEWER",
        "reason": "The affected Settings frontend URL behavior and mock are outside F06. Preserve bound backend configuration and provider reads at the shared Analyzer source.",
        "evidence": [
          {
            "path": "docs/reviews/R169_F06_SPEC_AND_SEED_INDEPENDENT_REVIEW_2026-12-04.md",
            "sha256": "424add1347768dd1420e5c560dcd3fba0640d5556575f96d8b38dce19e3592b3"
          }
        ]
      }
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
      "state": "VERIFIED",
      "gap": "Integrated native notification and engine, focused API legacy recheck, 22-case offline UI and typecheck independently passed; prior failed and unknown attempts preserved.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Preserve scoped local F06 evidence and operational exclusions.",
      "evidence": [
        {
          "path": "docs/reviews/R169_F06_LEGACY_UI_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
          "sha256": "ef8cc969487064f79f62d9b0e6bfbb5077f8d229d393a19d757ae1bada24d6e8"
        },
        {
          "path": "docs/reviews/R169_F06_LEGACY_UI_COMMITTED_MATERIAL_READBACK_2026-12-04.md",
          "sha256": "5a86830e5c07e2bc315b5f79cfa314d85b6c9130af88ee2dcf18e8a8b58a746c"
        },
        {
          "path": "docs/reviews/R169_F06_CR7_INTEGRATED_EVIDENCE_SYNTHESIS_2026-12-04.md",
          "sha256": "d825c00439c8f37ca2325ffbf06ba8c74ac159893a9012965351212725aed00f"
        }
      ]
    },
    {
      "id": "F07",
      "state": "VERIFIED",
      "gap": "Scoped invitation atomicity and password byte limit independently accepted using local synthetic native evidence.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Preserve exact F07 outcome and separately address F06.",
      "evidence": [
        {
          "path": "docs/reviews/R170_F07_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
          "sha256": "b8bc36fbc65d4dcfab2a2f355accb2b87fda05c43dc7ce5b238799e9f5560942"
        },
        {
          "path": "docs/reviews/R170_F07_COMMITTED_MATERIAL_READBACK_2026-12-04.md",
          "sha256": "77b56152f447ea3472edd20dd043a3fd8f48a0e51fc12dcd5a54b2467e73bd32"
        }
      ]
    }
  ],
  "supportingWork": [],
  "conclusions": {
    "tranche": "COMPLETE",
    "trancheSummary": "R169 F06 scoped local flow independently reviewed and committed.",
    "trancheEvidence": [
      {
        "path": "docs/reviews/R169_F06_LEGACY_UI_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
        "sha256": "ef8cc969487064f79f62d9b0e6bfbb5077f8d229d393a19d757ae1bada24d6e8"
      },
      {
        "path": "docs/reviews/R169_F06_LEGACY_UI_COMMITTED_MATERIAL_READBACK_2026-12-04.md",
        "sha256": "5a86830e5c07e2bc315b5f79cfa314d85b6c9130af88ee2dcf18e8a8b58a746c"
      },
      {
        "path": "docs/reviews/R169_F06_CR7_INTEGRATED_EVIDENCE_SYNTHESIS_2026-12-04.md",
        "sha256": "d825c00439c8f37ca2325ffbf06ba8c74ac159893a9012965351212725aed00f"
      }
    ],
    "product": "COMPLETE",
    "productSummary": "Seven CR7 code-review remedies have scoped local evidence on the integrated source; external provider, real delivery, vendor conformance, production migration and product release remain outside this conclusion.",
    "acceptance": [
      {
        "path": "docs/reviews/R169_F06_CR7_INTEGRATED_EVIDENCE_SYNTHESIS_2026-12-04.md",
        "sha256": "d825c00439c8f37ca2325ffbf06ba8c74ac159893a9012965351212725aed00f"
      }
    ],
    "owner": "Root ORCHESTRATOR"
  }
}
```
