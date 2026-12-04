# R169 F06 final fixture repair and integrated verification

Status: ACTIVE
Tranche: CCMAI-RUNTIME-169
Risk: R2
Worker: Assigned R169 notification fixture REPAIR_WORKER
Reviewer: Independent R169 R2 REVIEWER
Commit steward and closer: Root
workOrderStatusGrammar: cvf.workOrderStatusGrammar@1.0.0

This ACTIVE action grants no effects until exact independent review, activation, gates, committed continuity and separate Root releases. Integrated base `7d09f58950253394dd3acd42c9f5ec45aff8104c` contains original immutable R169 seed first committed `e1f060acc5302aa04ef47f2233ae2bd2e45d4a99`, original F06 source material `465ffbc565a85fdd9a08273e3a6dec8b872b1b61`, scoped R172 UTC precision and scoped R170 invitation acceptance. The 457-entry integrated backend/frontend inventory is archived as `docs/reviews/probes/r169_f06_20261204/final_repair_baseline.json` SHA `4e565f6e1060f4722ea91fca42894286a6816b94d7d4fead0d91c486226c3d59`. Preserve seven repair history entries, original compiled/launch failures, R169 native failure and UNKNOWN operands. Historical native receipt raw SHA-256 `3044433775fc3d42acbaa48f9daed31e2946cf3b61302f4997c8491e81e04daf` is retained under `docs/reviews/probes/r169_f06_20261204/worker_native_only_receipt.json`. No new product or dependency edits.

Worker edits only `backend/notifications/scheduled_delivery_test.go` and `backend/notifications/dispatcher_delivery_test.go`. Worker-authored retained-source causal analysis `docs/reviews/probes/r169_f06_20261204/final_fixture_causal_worker_analysis.md.txt` SHA `a28115bfed11e9e160317b0e6be14cc6064871a57dd1a571904c7aa9c3402029` identifies stale recipient-only DATA event and connection-global rotation accounting; it does not identify the failed operands or prove the product result. Bind typed connection, recipient and per-recipient ordinal to the same gate; preserve releases and joins, count rotated credential only on that recipient's DATA, and split AUTH, durable receipt ID and marker assertions without removing prior cases or protections. Stop on a product failure for new review.

The exact verifier `docs/reviews/probes/r169_f06_20261204/verify_f06_final_repair.py.txt` SHA `684dfaa601ebf0e2f1ac247e6241a5f4e5944ab173908565b4d6513504c558c5`, recipe `docs/reviews/probes/r169_f06_20261204/FINAL_REPAIR_VERIFIER_REVIEW.md.txt` SHA `f713bfc783f9d3117dcd5085b4b5ade1d7b71d69d31bd25f470485d49b02ad65`, original matrix `0b4266a5276360604b5828fc3db4ada02736319cef978872ef74a379dbfe9250`, and exact archived baseline bind separate native and UI arms. Candidate fixture diff and inventory require independent review before any runtime; Root releases each arm separately.

Root allocates at most 45 additional worker and 20 reviewer minutes, nested within original 320/150 ceilings when known; historical cumulative time remains UNKNOWN, no implied remaining capacity. At most one offline compile (240 seconds), one newly owned no-pull internal native fixture (1140 seconds including 300 cleanup, original 14 top-level/62 case matrix and bounded synthetic SMTP/listeners), one guarded offline Vitest (150 seconds), and one originally unspent typecheck (120 seconds). Native and UI outcomes remain separate. UI after native requires classified completed native termination, exact source/binary and known ownership and full cleanup, not simply effectsMatch. If compile fails, UI requires independent classification of every diagnostic as known ordinary, zero fixture effects, unchanged pins and explicit Root UI release; unknown, filtered or truncated output holds UI. Unknown/timeout, effect or guard divergence, pin drift or unsafe cleanup stops dependent work. No retries, real credentials, external services or production data. The recipe provides exact invocation and sanitized receipts.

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
| pre_commit | PRE_MATERIAL_COMMIT | reviewer | PRE_MATERIAL_COMMIT | two fixture paths, exact verified R169 evidence and unchanged product source | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | reviewer_fast |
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
  "phase": "DISPATCH",
  "action": {
    "kind": "IMPLEMENT",
    "selected": [
      "F06"
    ],
    "owner": "Assigned R169 notification fixture REPAIR_WORKER",
    "budgetMinutes": 45,
    "output": "docs/reviews/R169_F06_FINAL_REPAIR_WORKER_RETURN_2026-12-04.md",
    "stop": "Stop on unclassified diagnostics, source or locality drift, unsafe effect, unknown ownership or cleanup, timeout or cap exhaustion.",
    "next": "Independently review exact fixture candidate before separate native and UI releases."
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
      "state": "BLOCKED",
      "gap": "Two original native notification assertion operands remain unknown; UI and typecheck are unrun. R172 UTC precision passed separately.",
      "owner": "Assigned R169 notification fixture REPAIR_WORKER",
      "destination": "Repair only the two native fixtures, then independently verify separate native and UI outcomes.",
      "evidence": [
        {
          "path": "docs/reviews/probes/r169_f06_20261204/worker_resume_receipt.json",
          "sha256": "b629622479f0051d40e76f62a11bc1881e0ffa73829173bbdf0ba40cc690f277"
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
    "tranche": "PENDING",
    "trancheSummary": "F06 fixture repair and independent native/UI verification await release.",
    "trancheEvidence": [],
    "product": "PENDING",
    "productSummary": "F06 remains blocked; F07 and prior scoped results remain accepted.",
    "acceptance": [],
    "owner": "Root ORCHESTRATOR"
  }
}
```
