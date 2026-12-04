# R173 F03 exact saved destination repair

Status: COMPLETE_PENDING_REVIEW
Tranche: CCMAI-RUNTIME-173
Risk: R2
Worker: Assigned F03 frontend REPAIR_WORKER
Reviewer: Independent R2 REVIEWER distinct from worker
Commit steward and closer: Root
workOrderStatusGrammar: cvf.workOrderStatusGrammar@1.0.0

No execution before independently reviewed causal machine assessment, committed immutable seed, exact ACTIVE action/binding, canonical gates and Root release.

Only `frontend/src/views/Settings.vue` and `frontend/src/__tests__/ai-settings-binding.spec.ts` are worker-editable. Base source must be pinned to `db765ba2a57e16f5522383b1e231e1570715114f` after R169 disposition; do not copy dirty F06 changes. The F05 accepted and F06 held dispositions are pinned below. Current pre-R169 raw source Settings SHA `9d99194164cea8810609b717cfa4260fc93bb1a1a4feb88fea7a46ed3b11a544`, test SHA `a74cb477a2361a27465b3b10a665d6dcd14ea69cb1f65a785a55db5cd3fe0f62`; recheck against the final base. Preserve exact earlier R171 fixture hunk and F03 controls.

Implement only the reviewed raw exact server-authorized identity prevalidation exception and matching guarded model-only save, with no fallback identity or loosened validation for changed/unsaved inputs. Add exactly two named discriminating cases `exact_saved_unusual_authority_retains_key` and `changed_unusual_authority_requires_reentry`; their first assertions exercise returned server base and revision, test/save controls and empty-key model-only PUT; the second demonstrates the different destination does not reuse stored credentials and cannot be saved without explicit key. Keep prior tests unchanged. No backend or provider call.

From `frontend/` with `npm_config_offline=true`, exactly once: `npm test -- --run --reporter=verbose --retry=0 src/__tests__/ai-settings-binding.spec.ts -t '^AI settings destination binding (exact_saved_unusual_authority_retains_key|changed_unusual_authority_requires_reentry)$'`. Require 2/2 selected pass, the preexisting 18 cases filtered (not run), zero selected failures/skips and exact file inventory; no retries, full suite, typecheck, browser or external calls. Record exact output, original exit, elapsed, hashes and diff. Use a finite eight-minute cap including process termination and evidence. A failure/timeout consumes the invocation. Confirm local test enumeration against candidate before effects using source inspection, not a separate execution.

Owner 2026-12-04 explicitly approved the product repair plus this one two-case invocation. Prior F03 batch 4/4, typecheck 3/3 and R171 one-case diagnostic remain separate consumed effects; no budget reset. Keep separate `svc.123` product edge until independent outcome review. No hosted CI, provider, live governance or whole-product claim.

Immutable seed `CVF_SESSION/authority/CCMAI-RUNTIME-173.json` SHA `89abe55a4300c28a22b718bd52bc6508d5c989c2d0b91d590e8247d7d9ed2316`, first committed at `9533c43b7810bc65224ae1da1b64b51c1485c519`. Causal assessment `docs/reviews/R173_F03_EXACT_SAVED_IDENTITY_CAUSAL_ASSESSMENT_2026-12-04.md` SHA `9fa3f6a7c6921a0e0ae0f5c10052441705776e0c1a47decc71043ae9e87fae66`. Preserve bounded F03 wall/worker/reviewer capacity and UNKNOWN actual billing; Root and independent reviewer must record remaining capacity before release.

## Gate-To-Role Closeability Contract

closeabilityContractVersion: cvf.gate-role-closeability@1.0.0
closeabilityDisposition: CLOSEABLE
returnTimeRecheck: REQUIRED_BEFORE_REPAIR
implementationTopologyPolicy: EXACT_PATHS_WITH_NO_FORESEEABLE_SPLIT
foreseeableFileSplitDisposition: NOT_REQUIRED_UNDER_SIZE_BUDGET

| gateId | mustPassBy | repairOwner | repairPhase | mutationSurface | topology | commitOwner | commitPhase | dependsOn |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| authorization_review | PRE_DISPATCH | orchestrator | PRE_DISPATCH | exact seed, causal assessment and two test scope | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | NONE |
| pre_dispatch_gate | PRE_DISPATCH | orchestrator | PRE_DISPATCH | exact packet and activation evidence | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | authorization_review |
| dispatch_continuity | IMPLEMENTATION | session-sync-steward | IMPLEMENTATION | CVF_SESSION/handoffs/AGENT_HANDOFF_R173_F03_EXACT_IDENTITY_2026-12-04.md material-SHA marker | EXACT_PATHS | session-sync-steward | DISPATCH_CONTINUITY_COMMIT | pre_dispatch_gate |
| focused_checker_tests | WORKER_RETURN | implementation-worker | WORKER_RETURN | two selected offline tests | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| adif_integrity | WORKER_RETURN | implementation-worker | WORKER_RETURN | frontend repair diff and bounded output | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests |
| pre_implementation_autorun | IMPLEMENTATION | implementation-worker | IMPLEMENTATION | exact test file and candidate pins | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| worker_return_fast | WORKER_RETURN | implementation-worker | WORKER_RETURN | selected result and worker return | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests,adif_integrity,pre_implementation_autorun |
| reviewer_fast | REVIEW | reviewer | REVIEW | independent source and result review | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | worker_return_fast |
| pre_commit | PRE_MATERIAL_COMMIT | reviewer | PRE_MATERIAL_COMMIT | reviewed test and evidence | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | reviewer_fast |
| terminal_completion_review | POST_MATERIAL | reviewer | POST_MATERIAL | bounded exact-identity disposition | EXACT_PATHS | commit-steward | CONTINUITY_COMMIT | pre_commit |
| continuity | CONTINUITY_COMMIT | session-sync-steward | CONTINUITY_COMMIT | state and handoff | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | terminal_completion_review |
| committed_range_closure | POST_MATERIAL_CLOSURE | reviewer | POST_MATERIAL_CLOSURE | exact committed R173 range | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | continuity |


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
      "decision": "Admit only the reviewed R173 F03 repair and preserve every other criterion."
    }
  },
  "phase": "DISPATCH",
  "action": {
    "kind": "IMPLEMENT",
    "selected": [
      "F03"
    ],
    "owner": "Assigned F03 frontend REPAIR_WORKER",
    "output": "docs/reviews/R173_F03_EXACT_SAVED_IDENTITY_WORKER_RETURN_2026-12-04.md",
    "budgetMinutes": 8,
    "stop": "Stop on source or baseline drift, unauthorized effect, selected test failure, ambiguity or eight-minute cap.",
    "next": "Independent exact F03 source and two-case outcome review."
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
        "reviewer": "Sol independent R2 REVIEWER",
        "reason": "F03 Settings exact identity does not exercise job output credential projection, merge or notification delivery.",
        "evidence": [
          {
            "path": "docs/reviews/R173_F03_SEED_PREPARATION_INDEPENDENT_REVIEW_2026-12-04.md",
            "sha256": "d4ecced3c072a8396ccc66f0dce8b4478b52d3e72e41aae86e8c366348daa2c9"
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
      "state": "BLOCKED",
      "gap": "Three prior repairs remain UNMET; R171 fixed the separate mock. Exact saved svc.123 product identity remains open.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Review bounded R173 repair and retain all prior evidence.",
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
      "destination": "Preserve independently accepted committed F05 result and avoid unrelated effects.",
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
      "gap": "Committed db765ba2: resumed guarded UI launch stopped before report, operation unlocalized; native and typecheck unrun. Six repair histories retained.",
      "owner": "Assigned R169 backend and frontend IMPLEMENTATION_WORKERs",
      "destination": "Preserve held R169 source, receipts and unspent native effects; separately diagnose before any F06 replay.",
      "evidence": [
        {
          "path": "docs/reviews/R169_F06_RESUME_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
          "sha256": "62bd5269662afb0bc97ff6f1b6524bb35d766395076331df684cdc79940b662d"
        }
      ],
      "independence": {
        "reviewer": "Sol independent R2 REVIEWER",
        "reason": "F03 UI exact saved identity does not edit job output credentials or delivery scheduling, invoke F06 workers, SMTP or native fixture; shared backend remains at committed held baseline.",
        "evidence": [
          {
            "path": "docs/reviews/R173_F03_SEED_PREPARATION_INDEPENDENT_REVIEW_2026-12-04.md",
            "sha256": "d4ecced3c072a8396ccc66f0dce8b4478b52d3e72e41aae86e8c366348daa2c9"
          }
        ]
      }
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
    "tranche": "PENDING",
    "trancheSummary": "R173 repair and two-case check await reviewed release.",
    "trancheEvidence": [],
    "product": "PENDING",
    "productSummary": "F03 remains blocked pending outcome; preserve other current criterion states.",
    "acceptance": [],
    "owner": "Root ORCHESTRATOR"
  }
}
```

Exact pre-reviewed candidate archive `docs/reviews/probes/r173_f03_20261204/candidate-Settings.vue.txt` SHA `b32165a4f855d290898d92b2148d222b40d8722fe6aebadce349824d2e18f5e8`; focused test `docs/reviews/probes/r173_f03_20261204/candidate-ai-settings-binding.spec.ts.txt` SHA `75fc3a06788209f41b5dd35a35ccc0a5f0bd86d8c7c1a1c81dcd383706e6ab94`. Verify exact candidate hashes and diff before applying; no fallback or widening. The owner-approved new R173 review allocation is at most 20 measured active minutes including preparation; retain original F03 conservative ≤81m53s and separately authorized R171 ≤10m24s, do not reset or conflate limits, actual billing UNKNOWN. Worker action is capped at eight minutes.
