# R167 — F03 raw destination identity causal repair

Status: BLOCKED_WITH_REASON
Tranche: CCMAI-RUNTIME-167
Risk: R2
Worker: Terra frontend REPAIR_WORKER
Reviewer: Sol 6.2 High independent R2 REVIEWER
Commit steward and closer: Root
workOrderStatusGrammar: cvf.workOrderStatusGrammar@1.0.0

## Scope, observed cause and retained effects

R164 and R166 completed F03 repairs remain UNMET; R166 independent outcome `docs/reviews/R166_F03_UI_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md` SHA-256 `d8c9a0951822771b1fb9e2de994a535f673663d6af2651afe85a7db35ea606dd` confirmed explicit empty userinfo can be erased by browser URL normalization and compare as unchanged although backend rejects it. Both failed F03 projections and prior F01 history are retained in CR7 repairControls. `REVIEW_COST_ESCALATION_REQUIRED` was recorded before a third F03 corrective repair. The owner explicitly approved one additional offline UI batch on 2026-12-04; this is a fourth total batch, not a reset. Causal narrative `docs/reviews/R167_F03_RAW_IDENTITY_CAUSAL_ASSESSMENT_2026-12-04.md` SHA-256 `ea253ef994f5779927c2b087499a836eb9c13da2bf951eabf88f213236a1dbab` and narrow seed were independently reviewed for preparation by `docs/reviews/R167_F03_RAW_IDENTITY_SEED_AND_CAUSAL_INDEPENDENT_REVIEW_2026-12-04.md` SHA-256 `a23bf49c326a2856b889157d836838e0fa341a7d7a8e598d8cbb504ee3127631`. Immutable seed was committed at `ba9cc5fe24e497f1726c1e6a083dcbaeb8bf8951`. This ACTIVE packet remains subject to independent exact action and audit review, activation and Root release. R165 F04 seed is parked independently.

Observed committed source baseline `677d50275a4c1ce565c6992e51a5629afc44511f`; exact input bytes and read-only domains:

- `frontend/src/views/Settings.vue` SHA-256 `6f88fcda0611a9dde48c745110d5fe0ad7923b51ac8d83093930a418f9f39dea` (worker edit)
- `frontend/src/__tests__/ai-settings-binding.spec.ts` SHA-256 `e1277d22a14ac0a69bef5379a9ebdae30754112a82116c9d70ccbc4e864baad7` (worker edit)
- `frontend/src/i18n/vi.ts` SHA-256 `b7dcb73891302a3ea18bf993157ba65a5ea78659e9f75441cb4bfe19c20b1853` (read-only)
- `frontend/src/i18n/en.ts` SHA-256 `deef9cb2ef487fd69d1642557d977fd527636725e844c47057c5a20630238b52` (read-only)
- `docs/usage/ai-settings.md` SHA-256 `0df38ebc05ee5832c4ea8645bfdad29af511833d5e56039834e67a41eaee88ff` (read-only)

Backend source inventory `docs/reviews/probes/r164_f03_20261204/worker_repair_source_pins.json` SHA-256 `4806c255bf17086f60b7929eda5e919b70b88c72ed70b330260237c254aaa44f`, all 290 hashes must match before and after; inherited native receipt `docs/reviews/probes/r164_f03_20261204/worker_corrected_native_receipt.json` SHA-256 `6cf09fa65184278ed1a830eb8939441960e739e7600fa5ddef62c10301931cf5` must remain unchanged. No backend source, database, fixture, provider, browser, network, deployment or publication.

## Bounded correction and proof

Change only Settings.vue and its focused test file. Update saved `ai_effective_base_url` only from guarded current-tenant GET/PUT responses. Keep same-target identity comparison separate from validation and saving of a legitimate changed custom endpoint with a freshly re-entered key; a valid changed endpoint remains saveable. Compare the raw user draft against the exact saved server `ai_effective_base_url` and narrowly generated, independently reviewed variants; never equate browser-normalized user drafts to the saved identity. Preserve exact server-authorized saved custom endpoints, including unusual previously valid forms, and model-only key retention. Nonexact raw inputs may match only proven scheme/ASCII-host case, default port, one trailing slash and provider-default vs explicit-default variants. Reject lexical `@` including empty userinfo, query/fragment, controls, backslashes, malformed ports and ambiguous path/authority forms before variant comparison. Numeric IPv4, IPv4-mapped IPv6, IDN/punycode and encoded host/path must not collapse into a different saved destination. A default toggle from saved nondefault is dirty; missing server effective identity fails closed for same-target reuse and saved-key probes instead of local reconstruction; valid first setup or changed endpoint with an explicitly entered key remains saveable. Retain generation/loading and tenant guard corrections.

One owner-approved additional offline frontend batch, from `frontend/` with `npm_config_offline=true`: `npm test -- --run src/__tests__/ai-settings-binding.spec.ts src/__tests__/settings-users-auth.spec.ts`. No install. At most one remaining original typecheck, same cwd/environment: `npx --no-install vue-tsc -b --pretty false`. New component-level tests require empty and nonempty userinfo, numeric/IDN/encoded host, malformed and ambiguous paths, exact saved unusual custom URL, missing server identity, default toggle vs nondefault, and positive proven raw equivalences; explicitly exercise fresh-key first setup and valid changed endpoint with missing identity, then guarded PUT returning the exact effective base and re-enabling saved-key checks. Retain all existing async/tenant/auth tests. Zero skips/failures. One batch only, no retry under this action. Record exact output and all source hashes.

Original R164 release `4e3645fdfb9286616200fb0c13652fd1890740f8` to blocked baseline `500076e51f5267a1a670840bf180a696611fdd67` gives 42m27s wall; pessimistically charge three concurrent workers for <=127m21s, plus the R166 worker-reported <=3m55s wall window, plus proposed <=30m R167 = <=161m16s under the original 180m worker cap, leaving 18m44s. This is a conservative timestamp-derived envelope, not measured active time; actual worker time and billing remain UNKNOWN. Preserve UI batches 3/3 prior to the explicit one-batch owner extension; typechecks 2/3, backend compiles 2/3, fixture 1/3, all failures and prior holds. Stop if remaining capacity or independent reviewer allocation cannot be evidenced, source drift, scope/effect changes, test failure/skip or 30 minutes. A failed completed R167 repair requires another independently reviewed audit and applicable authorization.

Immutable seed commit, independent causal and exact action review, machine repair assessment matching this exact action, activation, predispatch gates, continuity commit and Root release precede any code or tests. Product/live governance acceptance is separate.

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
| dispatch_continuity | IMPLEMENTATION | session-sync-steward | IMPLEMENTATION | CVF_SESSION/handoffs/AGENT_HANDOFF_R167_F03_IDENTITY_2026-12-04.md material-SHA marker | EXACT_PATHS | session-sync-steward | DISPATCH_CONTINUITY_COMMIT | pre_dispatch_gate |
| focused_checker_tests | WORKER_RETURN | implementation-worker | WORKER_RETURN | one focused offline settings UI batch and optional offline typecheck | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| adif_integrity | WORKER_RETURN | implementation-worker | WORKER_RETURN | provenance scope and unknowns | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests |
| pre_implementation_autorun | IMPLEMENTATION | implementation-worker | IMPLEMENTATION | source pin and continuity acknowledgment | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| worker_return_fast | WORKER_RETURN | implementation-worker | WORKER_RETURN | source tests and worker return | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests,adif_integrity,pre_implementation_autorun |
| reviewer_fast | REVIEW | reviewer | REVIEW | independent source and test review | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | worker_return_fast |
| pre_commit | PRE_MATERIAL_COMMIT | reviewer | PRE_MATERIAL_COMMIT | reviewed artifact scope | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | reviewer_fast |
| terminal_completion_review | POST_MATERIAL | reviewer | POST_MATERIAL | F03 UI outcome and F04 through F07 remainder | EXACT_PATHS | commit-steward | CONTINUITY_COMMIT | pre_commit |
| continuity | CONTINUITY_COMMIT | session-sync-steward | CONTINUITY_COMMIT | state handoff status and catalog | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | terminal_completion_review |
| committed_range_closure | POST_MATERIAL_CLOSURE | reviewer | POST_MATERIAL_CLOSURE | committed R167 range | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | continuity |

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
    "output": "docs/reviews/R167_F03_RAW_IDENTITY_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
    "budgetMinutes": 30,
    "stop": "Stop dependent implementation and verification until independently reviewed causal audit and explicit bounded additional test authority.",
    "next": "Retain third unmet repair, review cost escalation and request separately bounded verification; F04 may proceed independently."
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
      "gap": "R167 UI batch failed 24/25 because PUT mock returned wrong saved effective URL; static review also found valid server-authorized exact URL may be rejected by browser parsing.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Independently reviewed causal audit and separately authorized bounded verification before F03 completion.",
      "evidence": [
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
    "trancheSummary": "Third F03 repair remains unmet after failed fourth UI batch; cause and static boundary retained.",
    "trancheEvidence": [
      {
        "path": "docs/reviews/R167_F03_RAW_IDENTITY_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
        "sha256": "75db4f282222cd8990f13cb82f975c581d739fc70ee8747de0157968662f4bbd"
      },
      {
        "path": "docs/reviews/R167_F03_EXACT_SAVED_URL_STATIC_FINDING_2026-12-04.md",
        "sha256": "a8c3ab4ebede83a19a3300e31cf98b929fe82864a445e51a2ebba56b8a786f30"
      }
    ],
    "product": "BLOCKED",
    "productSummary": "F03 blocked; F04–F07 remain independently owned and open.",
    "acceptance": [],
    "owner": "Root ORCHESTRATOR"
  }
}
```

## Independent outcome and renewed convergence hold

Independent review `docs/reviews/R167_F03_RAW_IDENTITY_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md` SHA-256 `75db4f282222cd8990f13cb82f975c581d739fc70ee8747de0157968662f4bbd` confirms the 24/25 failing assertion used a stale default PUT mock after a custom GET; this is the observed test-fixture cause, not proof of a product failure for that case. Separate static finding `docs/reviews/R167_F03_EXACT_SAVED_URL_STATIC_FINDING_2026-12-04.md` SHA-256 `a8c3ab4ebede83a19a3300e31cf98b929fe82864a445e51a2ebba56b8a786f30` identifies a real unproven exact-saved-address boundary: browser URL parsing rejects some authority forms accepted by backend, before exact server identity comparison. Both require distinct assessment; no full F03 acceptance. Third F03 repair UNMET projection `docs/reviews/probes/r167_f03_identity_20261204/repair_attempt_unmet.json` SHA-256 `bf538a17f8e065b6914215a13baa8e00ed540e1a0e7e3769df2459c3a33731b8` appended without erasing prior history. REVIEW_COST_ESCALATION_REQUIRED and consumed UI 4/4, typecheck 3/3 remain; independently reviewed causal audit and explicit bounded new test authority precede dependent work. F04 remains separately independent.
