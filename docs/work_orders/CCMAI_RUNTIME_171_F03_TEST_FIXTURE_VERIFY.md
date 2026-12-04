# R171 — F03 test fixture verification

Status: CLOSED
Risk: R2
Worker: Assigned test-only VERIFICATION_WORKER
Reviewer: Independent R2 REVIEWER distinct from worker
Commit steward: Root

This CLOSED diagnostic record grants no further edit or execution. Maximum elapsed action time is eight minutes, including test process termination and evidence capture; stop on expiry. Exact seed, causal record and action must be independently reviewed, committed with current integrated baseline and canonically activated before Root releases the worker. R165 storage activity is an independent effect class; do not touch or bind mutable in-flight F04 candidate sources. Common post-R165 base is `9581889593c6bdefdc0170888d19aa06e3cdf72b`; the R165 terminal readback was reported to Root without a separately tracked artifact. Pin this committed base and verify the R167 UI blobs below remain exact. Preserve all historical F03 failures, REVIEW_COST_ESCALATION_REQUIRED, prior effect accounting and F04/F05–F07 dispositions.

Only worker-editable path `frontend/src/__tests__/ai-settings-binding.spec.ts`, baseline SHA-256 `2e86f8894a73792341e10afb6050eeba81e2a86a09d092cdb4eaf41ccd596b3c`. Read-only `frontend/src/views/Settings.vue` SHA-256 `9d99194164cea8810609b717cfa4260fc93bb1a1a4feb88fea7a46ed3b11a544`. In the single case `keeps an exact unusual saved custom address and treats default toggle as changed`, add a one-time successful PUT response with `ai_config_revision: 'r2'`, `ai_key_state: 'ready'`, and `ai_effective_base_url: effectiveBase` after the case sets the custom value and before save. Preserve all existing assertions unchanged; add no other test edits. Exact independently reviewed candidate bytes are `.cvf/runtime/r171-f03-verify/candidate-test.ts` SHA-256 `a74cb477a2361a27465b3b10a665d6dcd14ea69cb1f65a785a55db5cd3fe0f62`, a one-line mock insertion; verify the raw diff before applying. No production edit, other test change, test config, typecheck, full suite, browser, provider, network, DB, install or fixture effect.

From `frontend/` with `npm_config_offline=true`, exactly once:

```sh
npm test -- --run --reporter=verbose --retry=0 src/__tests__/ai-settings-binding.spec.ts -t '^AI settings destination binding keeps an exact unusual saved custom address and treats default toggle as changed$'
```

Require exit 0, exactly one selected test passed and no selected-case failure or skip. The selected file has 18 expanded cases: one run and 17 filtered/skipped; the separate seven-case file is not invoked. Thus the 24 other original batch cases are not rerun. Record command, cwd, offline setting, original complete bounded output, exit, counts, test file before/after hashes, exact diff, time and no other effects. If Vitest reports filter counts differently, stop and independently reconcile exact execution; never rerun. Guard against environment-caused external traffic and installs. Single authorized invocation includes failure; no retries.

Independent review checks exact isolated edit, backend success projection, output, unchanged `Settings.vue` and scope. Passing addresses only this test fixture's custom-path response and selected assertion; it does not clear the F03 hold, three unmet repairs or the separate `https://svc.123/v1` static finding. F03 remains BLOCKED. No product/live governance/hosted CI/deployment claim. Only the exact case-local mock and one selected invocation are authorized after release.

Tranche: CCMAI-RUNTIME-171
workOrderStatusGrammar: cvf.workOrderStatusGrammar@1.0.0
Causal assessment `docs/reviews/R171_F03_TEST_FIXTURE_CAUSAL_ASSESSMENT_2026-12-04.md` SHA `90f66163c91e8dfac0b2466a48142404b900e4f454079c50f5e61a09affcd173`. Immutable seed first committed `9581889593c6bdefdc0170888d19aa06e3cdf72b`.

## Gate-To-Role Closeability Contract

closeabilityContractVersion: cvf.gate-role-closeability@1.0.0
closeabilityDisposition: CLOSEABLE
returnTimeRecheck: REQUIRED_BEFORE_REPAIR
implementationTopologyPolicy: EXACT_PATHS_WITH_NO_FORESEEABLE_SPLIT
foreseeableFileSplitDisposition: NOT_REQUIRED_UNDER_SIZE_BUDGET

| gateId | mustPassBy | repairOwner | repairPhase | mutationSurface | topology | commitOwner | commitPhase | dependsOn |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| authorization_review | PRE_DISPATCH | orchestrator | PRE_DISPATCH | exact seed, causal assessment and one test scope | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | NONE |
| pre_dispatch_gate | PRE_DISPATCH | orchestrator | PRE_DISPATCH | exact packet and activation evidence | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | authorization_review |
| dispatch_continuity | IMPLEMENTATION | session-sync-steward | IMPLEMENTATION | CVF_SESSION/handoffs/AGENT_HANDOFF_R171_F03_FIXTURE_VERIFY_2026-12-04.md material-SHA marker | EXACT_PATHS | session-sync-steward | DISPATCH_CONTINUITY_COMMIT | pre_dispatch_gate |
| focused_checker_tests | WORKER_RETURN | implementation-worker | WORKER_RETURN | one selected offline test | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| adif_integrity | WORKER_RETURN | implementation-worker | WORKER_RETURN | fixture diff and bounded output | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests |
| pre_implementation_autorun | IMPLEMENTATION | implementation-worker | IMPLEMENTATION | exact test file and candidate pins | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| worker_return_fast | WORKER_RETURN | implementation-worker | WORKER_RETURN | selected result and worker return | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests,adif_integrity,pre_implementation_autorun |
| reviewer_fast | REVIEW | reviewer | REVIEW | independent fixture and result review | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | worker_return_fast |
| pre_commit | PRE_MATERIAL_COMMIT | reviewer | PRE_MATERIAL_COMMIT | reviewed test and evidence | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | reviewer_fast |
| terminal_completion_review | POST_MATERIAL | reviewer | POST_MATERIAL | bounded fixture-only disposition | EXACT_PATHS | commit-steward | CONTINUITY_COMMIT | pre_commit |
| continuity | CONTINUITY_COMMIT | session-sync-steward | CONTINUITY_COMMIT | state and handoff | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | terminal_completion_review |
| committed_range_closure | POST_MATERIAL_CLOSURE | reviewer | POST_MATERIAL_CLOSURE | exact committed R171 range | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | continuity |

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
      "decision": "Admit only R171's selected F03 diagnostic and preserve the product hold."
    }
  },
  "phase": "REVIEW",
  "action": {
    "kind": "REVIEW",
    "selected": [
      "F03"
    ],
    "owner": "Independent R2 REVIEWER",
    "output": "docs/reviews/R171_F03_COMMITTED_MATERIAL_READBACK_2026-12-04.md",
    "budgetMinutes": 8,
    "stop": "Stop on fixture, selected test, material or evidence mismatch.",
    "next": "Retain fixture-only result and keep F03 product blocked pending separate audit and authority."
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
      ]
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
      "gap": "R164, R166 and R167 completed F03 repairs are UNMET; R167 fourth UI batch failed due stale mock and separate exact saved-URL parser issue remains. Review cost escalation and extra verification authority are pending.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Preserve all F03 history and hold; separate reviewed causal action and authority before dependent work.",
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
      "state": "NOT_STARTED",
      "gap": "Per-item analysis result binding has no admitted implementation evidence.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Separate source-pinned work order after dependency readback.",
      "evidence": []
    },
    {
      "id": "F06",
      "state": "NOT_STARTED",
      "gap": "Per-run notification delivery schedule remains unimplemented and unproved.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Separate work order and independent review of scheduling and delivery receipt semantics.",
      "evidence": []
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
    "trancheSummary": "One-case fixture correction and result independently accepted and committed.",
    "trancheEvidence": [
      {
        "path": "docs/reviews/R171_F03_TEST_FIXTURE_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
        "sha256": "492f786511208640cff85e2a09b283556c62706944fca33bb6ec5c2b25e0510b"
      },
      {
        "path": "docs/reviews/R171_F03_COMMITTED_MATERIAL_READBACK_2026-12-04.md",
        "sha256": "4ce0db709652ef8559d015a2a7ec9514dfbbaac027d862d77e4df2807680a0a3"
      }
    ],
    "product": "BLOCKED",
    "productSummary": "F03 product exact saved URL edge remains blocked; F05–F07 remain open.",
    "acceptance": [],
    "owner": "Root ORCHESTRATOR"
  }
}
```

## Terminal disposition

Fixture-only material `ac385cb791b080a689f692c72e56834043464daa` accepted and read back. One selected case passed, 17 filtered, and prior failures remain. The spent DIAGNOSTIC_ONLY audit pointer is cleared, preserving both audit artifacts and all five history entries; future F03 implementation requires a new independently reviewed causal audit. The `https://svc.123/v1` product issue remains open.
