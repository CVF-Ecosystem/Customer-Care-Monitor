# R164 — F03 AI credential destination binding

Status: BLOCKED_WITH_REASON
Tranche: CCMAI-RUNTIME-164
Risk: R2
Worker: two Sol backend IMPLEMENTATION_WORKERs (persistence and transport) and Terra frontend IMPLEMENTATION_WORKER
Reviewer: Sol 6.2 High independent REVIEWER
Commit steward and closer: Root
workOrderStatusGrammar: cvf.workOrderStatusGrammar@1.0.0

## Intake, design, and bounded scope

CR7 F03 addresses saved AI credentials being paired with a different provider or effective endpoint and independently read settings causing mixed versions. Proposed SPEC `docs/specs/CR7_F03_AI_DESTINATION_BINDING_2026-12-04.md` SHA-256 `8333cad9d6ed3adc5b3e35d47777e012024452442280060f758da2044bb568da` sets testable behavior, source paths, local synthetic checks, staged legacy re-entry and rollout. Baseline material `f6446d5e71449d1e4309af9df749143292359efb`, R163 closure `34787be25d7007135599c4bb66286278b8655bb5`, committed closure readback `6314648a1a441a7009340d4f2d11ecb212aa9efc`; actual baseline and exact spec/seed require independent review and re-pin before dispatch. `CVF_SESSION/authority/CCMAI-RUNTIME-164.json` was committed as immutable seed at `3f23bea5f9a15e3da90230457e7e160dc0526544` after independent SPEC/seed review `docs/reviews/R164_F03_SPEC_AND_SEED_INDEPENDENT_REVIEW_2026-12-04.md`, SHA-256 `39f052541a8f7b8662abc5356503b6ffba93f180363b320ce3726df98fb698fe`. The existing product resolver, encryption, clients and database are reused; no unrelated intervention, validation, schedule or storage implementation is admitted. Generic settings allowlist and all reserved-key writers are re-inventoried; unknown bypass or conflicting supported version blocks dispatch. Legacy ciphertext and plaintext both require deliberate re-entry where destination provenance is unproved. Save model alone on same proven destination preserves ciphertext; explicit unmasked new input can match old bytes. Record user-facing rollover and common-version operation as part of SPEC before BUILD.

## Worker ownership and integration

Persistence worker `/root/repair` owns `backend/aisettings/`, settings/ai_models/dashboard handlers, `backend/engine/analyzer.go` and their authorized tests. Transport worker `/root/transport` owns the authorized `backend/ai/` SDK, retry, destination and catalog files and associated tests. Terra frontend worker owns Settings.vue, vi/en locale files, focused UI test and operator guide. The workers agree API signatures before edits, maintain nonoverlapping source ownership and report any required cross-owner integration to Root. Existing two exact analyzer regression files are limited to the approved fixture/observer adaptations. All edits await a reviewed exact action and release.

The native concurrency matrix separately exercises both the saved-key test route and an eligible Analyzer operation across A-to-B snapshot changes, as well as cache miss, stale-background and manual refresh. Settings GET and PUT return top-level ai_config_revision, ai_key_state and ai_effective_base_url; test/catalog success and snapshot-available errors return top-level ai_config_revision, while a pre-snapshot read failure omits it. The unchanged settings key field remains a presence-only mask. A fake transport may exercise offline negatives but is not evidence of actual wire isolation, redirect refusal or endpoint correctness. Include actual wire checks that an Anthropic 302 with a valid success-shaped JSON body remains a bounded failure and that a Gemini HTTP 401 carrying a spoofed JSON 429 still classifies by actual HTTP status. No redirect target receives the key. All sink identities, listener creation counts, local-only topology and cleanup are explicitly admitted and independently reviewed in the exact action before use.

## Proposed finite execution; no release

One initial candidate plus one consolidated repair if independently required. Proposed maximum 180 measured implementation-worker minutes across backend and frontend, plus 90 independent reviewer minutes; original and repair time and UNKNOWN billing are retained. At most three scoped offline backend compile batches including reviewer replay, three owned synthetic fixture campaigns including reviewer replay, three focused frontend batches and three typechecks including reviewer replay. One combined MySQL daemon and at most two named loopback-only synthetic HTTP sink identities concurrently per case; ephemeral listeners may be recreated between serial cases under a cap of 26 starts per campaign: 12 upper bound from pinned retained tests and 14 instrumented new starts, with peak two live. Harness checks expected instrumented reports and pinned retained source; total includes the retained upper bound rather than claiming independently observed starts. No external traffic, host-published ports or unisolated network. The exact harness `.cvf/runtime/r164-f03-prepare/verify_f03.py`, archived `docs/reviews/probes/r164_f03_20261204/verify_f03.py.txt`, SHA-256 `1e53f244136aa98ae2482e2f1ed437f5076ccd782d65bdfc23f0365f22cca6ac`, binds its 31 named tests, required subcases, witness labels, MySQL image/context, serial runners, identity checks, redaction, source/binary pins and cleanup. Compile once offline for six packages with 240s cap; one owned internal fixture campaign <=1200s including >=300s cleanup reserve. The candidate backend source manifest is generated by the worker after authorized edits using the audited inventory helper, with its SHA retained and checked before compile, after compile and after run; the independent return reviewer checks its bytes and scope. Invocation only after Root release: `python -B .cvf/runtime/r164-f03-prepare/verify_f03.py --dispatch-commit <released HEAD> --packet-sha256 <exact ACTIVE SHA> --harness-sha256 1e53f244136aa98ae2482e2f1ed437f5076ccd782d65bdfc23f0365f22cca6ac --source-sha256 <generated candidate manifest SHA>`. No secrets, raw wire payloads or external provider output in retained evidence. Exact helper, test inventory and all effects require independent review before activation. Synthetic sink traffic exercises application behavior; no real provider or CVF governance proof. Network, provider, secrets, browser, production data, remote Docker, storage effects, release or deployment remain prohibited.

Worker paths are exactly those in the independently reviewed immutable seed. Existing analyzer_provider_initialization_test.go and analyzer_f06_r2_test.go are limited to fixture and observer adaptations needed to retain existing positive/negative intent; no weakening or unrelated regression edit. Initial and corrected case verdicts, exact native requests to local sinks, output hashes, resource IDs, controls, post-run cleanup and protected settings must be retained without secret values. Stop on any unexpected error, missing case/skip, isolation or source drift, uncompensated cleanup, unresolved SDK default or unreviewed writer. If a completed repair fails its outcome, enroll actual evidence and prior attempts in existing CR7 repairControls and require an independently reviewed causal audit before dependent implementation. Existing R139, R151, R154/RC-01, VN-15, other CR7 findings and Facebook/Zalo OA stay open.

This packet is DISPATCH_READY for independent exact action review, not a release: independent review, committed immutable seed, exact scoped work order/harness, action activation, canonical and portable gates, committed transition continuity and Root release precede source or fixture effects. Product acceptance is separate from this tranche.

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
| dispatch_continuity | IMPLEMENTATION | session-sync-steward | IMPLEMENTATION | CVF_SESSION/handoffs/AGENT_HANDOFF_R164_F03_2026-12-04.md material-SHA marker | EXACT_PATHS | session-sync-steward | DISPATCH_CONTINUITY_COMMIT | pre_dispatch_gate |
| focused_checker_tests | WORKER_RETURN | implementation-worker | WORKER_RETURN | isolated application and CORS tests | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| adif_integrity | WORKER_RETURN | implementation-worker | WORKER_RETURN | provenance scope and unknowns | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests |
| pre_implementation_autorun | IMPLEMENTATION | implementation-worker | IMPLEMENTATION | source pin and continuity acknowledgment | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| worker_return_fast | WORKER_RETURN | implementation-worker | WORKER_RETURN | source tests and worker return | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests,adif_integrity,pre_implementation_autorun |
| reviewer_fast | REVIEW | reviewer | REVIEW | independent source and test review | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | worker_return_fast |
| pre_commit | PRE_MATERIAL_COMMIT | reviewer | PRE_MATERIAL_COMMIT | reviewed artifact scope | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | reviewer_fast |
| terminal_completion_review | POST_MATERIAL | reviewer | POST_MATERIAL | F03 outcome and F04 through F07 remainder | EXACT_PATHS | commit-steward | CONTINUITY_COMMIT | pre_commit |
| continuity | CONTINUITY_COMMIT | session-sync-steward | CONTINUITY_COMMIT | state handoff status and catalog | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | terminal_completion_review |
| committed_range_closure | POST_MATERIAL_CLOSURE | reviewer | POST_MATERIAL_CLOSURE | committed R164 range | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | continuity |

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
    "output": "docs/reviews/R164_F03_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
    "budgetMinutes": 180,
    "stop": "Stop dependent implementation until the actual unmet repair is enrolled and causal audit independently reviewed.",
    "next": "Assess the causal chain, finite discriminating checks and remaining budget before any dependent repair."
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
      "gap": "Completed combined repair and synthetic native success did not satisfy F03-E: independent review found stale pending flags, unsafe URL comparison and tenant/save readiness gaps.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Autonomously enroll failed repair, independently audit cause and authorize bounded corrective work.",
      "evidence": [
        {
          "path": "docs/reviews/R164_F03_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
          "sha256": "b4174f6bc481dcd6bb62c8527bb035a4c6437fccc7010552dd8d98ee69961330"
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
    "trancheSummary": "F03 failed integrated UI acceptance after a completed repair; independent causal audit required.",
    "trancheEvidence": [
      {
        "path": "docs/reviews/R164_F03_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
        "sha256": "b4174f6bc481dcd6bb62c8527bb035a4c6437fccc7010552dd8d98ee69961330"
      }
    ],
    "product": "BLOCKED",
    "productSummary": "F03 blocked and F04–F07 remain open.",
    "acceptance": [],
    "owner": "Root ORCHESTRATOR"
  }
}
```

## Independent outcome and repair convergence hold

Independent review `docs/reviews/R164_F03_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md` SHA-256 `b4174f6bc481dcd6bb62c8527bb035a4c6437fccc7010552dd8d98ee69961330` found F03-E unmet after the completed consolidated repair, despite scoped backend native pass. Retained failed repair projection `docs/reviews/probes/r164_f03_20261204/repair_attempt_unmet.json` SHA-256 `f96a29f9a41d414abbac7e0d93bbca38d730fc2dce6f72fa0d8dfd64927a418e` is enrolled in CR7 repairControls without erasing F01 history. Dependent implementation is held until an independently reviewed causal audit is admitted. Preserve prior initial compile failure, frontend batch failure, 2/3 compile attempts, 1/3 fixture attempts, frontend 2/3 batches, 1/3 typecheck and UNKNOWNs. This review action grants no source, fixture or provider effects.
