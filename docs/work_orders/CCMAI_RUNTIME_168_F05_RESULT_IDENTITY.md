# R168 F05 ordinary Analyzer result identity

This CLOSED record grants no further source or fixture effects.

Status: CLOSED
Tranche: CCMAI-RUNTIME-168
Risk: R2
Worker: Assigned F05 parser and native fixture IMPLEMENTATION_WORKER
Reviewer: Independent F05 R2 REVIEWER
Commit steward and closer: Root
workOrderStatusGrammar: cvf.workOrderStatusGrammar@1.0.0

## Intake, design and bounded scope

CR7 F05 binds each ordinary Analyzer result to its exact prepared input before the first evaluation or snapshot write for the response. Multi-conversation responses require one top-level array, an exact member count and order, and exactly one matching canonical `conversation_id` key in each member object. Reject identity omission, null, wrong type, emptiness, duplicates, aliases, reordering, unknown IDs and invalid shape. Decode escaped keys for duplicate detection. Retain one-input compatibility with omitted identity and validate any explicit identity. Keep raw identity from selecting or changing the prepared snapshot. Keep valid-identity per-conversation semantic validation, cancellation and transaction behavior. Retain accounting for invalid returned responses and eligible retries, with no implicit retry or singleton fallback.

Review the F05 SPEC `docs/specs/CR7_F05_RESULT_IDENTITY_2026-12-04.md` SHA-256 `558cb4b3a9ddfdf5626315a7c463ba35355e2c85050f82c3a4bd8750e716c4ae`. Candidate immutable dispatcher seed `CVF_SESSION/authority/CCMAI-RUNTIME-168.json` SHA-256 `8001ef38ca4ed044556078da70c127d5307043a47954e9f64de3aad91ba323d2`. The seed was first committed `5c2fb8f55fb55410fe1a0202ab7855facb2aff06`; it is also the common dispatch base. Confirm final integration source and introduce no unrelated package or dependency.

| Observed baseline input | Raw SHA-256 |
| --- | --- |
| `backend/engine/result_validation.go` | `64a35ea0fd311307300f99ee0dce7f0cbdb8f86deabea084277cde6de7477113` |
| `backend/engine/analyzer.go` | `f08b7eaa2b21dfa8fb5f686e918456e5e33fc71e14e519c0c9a09e5adb5f3837` |
| `backend/engine/analyzer_incremental.go` | `3a58cb686d1b8c61d073f62b180a4be4ee2ee1b049fff096c068840df3944430` |
| `backend/engine/job_run_ownership.go` | `b9a8f8a3b5a23e32c3e9ce8e64243276b76fc8e5247537bf6e6cfdc430629b71` |
| `backend/ai/prompts.go` | `3f3035d2476a3d139bc2ffa0b072e2177b648c6f9f5e019375f81dde4f0a51d6` |
| `backend/ai/destination.go` | `26534ded38b474331defebaf60dbb0f054e2ec17ce030eeae7fcc4b147938e37` |
| `backend/ai/openai_compatible.go` | `5010840848a8c83188f1846f3c2487af9e400bd97da627026c3a77ac5151ecfd` |
| `backend/aisettings/configuration.go` | `f1ce7469689b05d61092bd9491cbf6ab3ac175212e9f954642967ae9371a2641` |
| `backend/api/handlers/settings.go` | `29764a13fedf185c32950d374f27fbb196bb3234948df19901ee93f111185eb9` |
| `backend/go.mod` | `15fe056859327cce63780c0390c82f93a7fa3c421adaffc9c289cd5961e24716` |
| `backend/go.sum` | `a7a5ba1e28e08702c104401b436cb139db1cea922fd07fdec27f99fa8308d67b` |

The observed backend baseline `4c5bf254a6c411621fe658a53474d2725af9d403` has all 296 pins identical at integrated base `5c2fb8f55fb55410fe1a0202ab7855facb2aff06`. Its 296 compiler inputs are pinned in `BASELINE_GO_PINS.json` SHA-256 `7369c92794bca3b6fe78606411583c2566359e7fd15a2dc82f84247a2ff83c18`. Archive the exact manifest with the work order. It is a baseline readback. Once candidate source is ready, generate and independently review a separate `source_pins.json` and its full digest before compilation.

The nine worker-allowed paths are the seed's exact prompt, Analyzer and parser implementation, focused tests and three existing positive fixture helpers. Preserve their failure behavior and other assertions. No transport, credential handler, controller, admission, job output, notification or schema edits. The shared Analyzer edit is limited to deriving prepared identity and controlling parser/publish boundaries. Existing backend transport remains an explicit inherited dependency. The bound SDK native case creates separate synthetic settings through the actual backend writer. Historical F01 credential redaction/merge/delivery and held F03 browser saved-base state are outside the F05 application criterion. The dependency assessment for review is `docs/reviews/R168_F05_REPAIR_CRITERIA_INDEPENDENCE_2026-12-04.md`. The independent decision has SHA `e1d236e8ec091b44e55a1b4521d1d82cb56a4adcd0b04cdda5a4ce6a41f086fe`. Preserve `getProvider` and `aisettings.Read` single immutable bound snapshot, scoped client, the existing F03 single-mode concurrency fixture, and zero F01 scheduler sends. Split ownership: one worker owns parser/prompt and existing tests; the other owns the new native fixture and coordinated harness; no overlapping material edits. Carry all repair histories, spent effects and open findings forward. R171 is separate and grants no F05 execution or F03 disposition.

## Exact finite action

- Use `.cvf/runtime/r168-f05-prepare/verify_f05.py` SHA-256 `fa0089d134d4f818cf077c57627439ef6bb798b71bf4b0b833cff3c48c220d11` and `matrix.json` SHA-256 `97c7da37366327c6c211108feae9761d7d00a0eaa65f10a415537c49d9319f9b`. The fixture marker instructions `VERIFIER_REVIEW.md` SHA-256 `7b4d2b455a8810e41e10a175643f8ae541c678ab9e1772d47efcb5afba6caf13` bind the named tests, witnesses and failure diagnostics. Archive the verifier, matrix, marker instructions and both inventory digests under `docs/reviews/probes/r168_f05_20261204/`. Independent review binds exact packet, SPEC, immutable seed, candidate manifest, fixture source, effect ceiling and F01/F03 independence before any effect.
- The verifier reuses the pinned R163 locality helper SHA-256 `f9a428aa6ae4ca845bdda3a62eb699cf4ca268e936072fe21e690a1e0ef93ce8` and its R162 fixture helper SHA-256 `acfc1dfa3edf26a2a3a5091c5d6e220ccca0548389280a189553fd5c3a7b6139`. Use Go executable SHA-256 `c2f0bc63168a96e854e6e5dd32493cc00a415ddcd4bf94580e302c103b23adfe`. Use verified local Docker desktop-linux named pipe and only present Linux amd64 images MySQL 8.0.46 `sha256:7dcddc01f13bab2f15cde676d44d01f61fc9f99fe7785e86196dfc07d358ae2b` and runner `sha256:157302a8dde318c1053041ea962ce46edb97952b3493f98c5181b0c85957441a`.
- Each released attempt compiles exactly once offline from backend with `go test -mod=readonly -c -o <owned-empty-bin> ./ai ./engine` in at most 240 seconds. The native campaign uses one owner-labelled internal bridge, one fresh tmpfs MySQL daemon, two sequential nonroot read-only runner containers, one synthetic loopback SDK listener with peak one and two local requests. Verify zero published host ports, no pulls and no external provider/network, production data, secrets or notifications. Use at most 900 native seconds including a 300-second cleanup reserve, 60 seconds DB readiness, 45 seconds ai and 300 seconds engine. The unique ordinal and UUID remain in each attempt receipt.
- Require the exact 2 ai and 16 engine top-level tests with all named subcases, zero unexpected or skipped tests, all 30 case counters, 32 new application responses, one usage row per response, eight witnessed properties and one sink report. Actual tests verify two distinct semantic contents and source snapshots, empty-tag classification, whole-response reject before an attempted INSERT, usage and checkpoint persistence, same-job selected retry and no-work, single versus singleton routing, and two actual bound SDK applications. Inspect no notification attempts through the existing observation seam. A named regression source review preserves its prior checks and effect bounds. Synthetic application work does not establish live governance.
- Run the reviewed verifier after explicit release from project root using `python -B .cvf/runtime/r168-f05-prepare/verify_f05.py --attempt <released-ordinal> --tranche CCMAI-RUNTIME-168 --dispatch-commit <released-head> --packet-path docs/work_orders/CCMAI_RUNTIME_168_F05_RESULT_IDENTITY.md --packet-sha256 <raw-active-sha> --spec-path docs/specs/CR7_F05_RESULT_IDENTITY_2026-12-04.md --spec-sha256 558cb4b3a9ddfdf5626315a7c463ba35355e2c85050f82c3a4bd8750e716c4ae --seed-sha256 8001ef38ca4ed044556078da70c127d5307043a47954e9f64de3aad91ba323d2 --harness-sha256 fa0089d134d4f818cf077c57627439ef6bb798b71bf4b0b833cff3c48c220d11 --matrix-sha256 97c7da37366327c6c211108feae9761d7d00a0eaa65f10a415537c49d9319f9b --source-sha256 <reviewed-candidate-manifest-sha>`.
- Preserve original digests, exact passes/failures/skips and elapsed/cumulative counts. Compile diagnostics retain allowlisted reason and pinned source coordinates. Native diagnostics retain only named test, fixed categories and known source locations. Candidate evidence requires checked pins before and after, matching persisted witnesses and verified scoped cleanup. Preserve failed attempts, resource digests and UNKNOWNs before any rerun.

Proposed cumulative limits for explicit review are 180 measured worker minutes and 90 independent reviewer minutes. The initial attempt has one compile and one native campaign. A separately reviewed same-scope repair can receive at most one additional compile and campaign after the return-time closeability check and source/effect rebind. No automatic replay. A failed compile spends its invocation and no fixture if no fixture started. Up to 15 worker minutes within the existing cap may diagnose retained evidence and source without effects. An additional replay or scope needs separate authority. After a completed repair fails the outcome, record actual failure and accepted causal assessment under the existing repair controls before dependent implementation. Stop on drift, unauthorized source/effect, missing or wrong witnesses, unverified isolation or cleanup, failed evidence or elapsed cap.

Core `../.Controlled-Vibe-Framework-CVF` at `5e31218cb0942839d075a324f8696e84b004d7ee`, CORE_ONLY / PINNED_CORE. Profile `cvf.downstreamGateProfile@1.4.0` lock raw SHA-256 `113d319324457d19d6e494ec7b2bdcf103447029daf8ce7c7a393ab108fdbb7e`. Trusted profile, runner and bundle pins are `cef123ab02f3c4610e14c8b610ef9f2c00d8312d28ff8b72bd3968cb70d09998`, `6b608a8a138f54b5dfc0462f5845fcf6a5bc916270ada5b0bf6d6909a153b3bd` and `234e1cccd3a5f69ce2809a515c802c67825cacefe92435290068b343f14901c3`. Manifest and policy SHA-256 are `3f96c33251cfa054d06fbb5d28fdc774b9a6ec78eceecd2caa5d134ae385769b` and `50de7545834e44bd3ea6b53c80fc60eb853d78cc6793c18f286bd3a78b2578d3`. Root verifies exact activation, canonical doctor, installed and trusted pre-dispatch receipts, committed continuity and effect release. No older workspace, F01, F03, R139, R151, R154/RC-01, VN-15 or Facebook/Zalo OA hold changes through this packet.

## Gate-To-Role Closeability Contract

closeabilityContractVersion: cvf.gate-role-closeability@1.0.0
closeabilityDisposition: CLOSEABLE
returnTimeRecheck: REQUIRED_BEFORE_REPAIR
implementationTopologyPolicy: EXACT_PATHS_WITH_NO_FORESEEABLE_SPLIT
foreseeableFileSplitDisposition: NOT_REQUIRED_UNDER_SIZE_BUDGET

| gateId | mustPassBy | repairOwner | repairPhase | mutationSurface | topology | commitOwner | commitPhase | dependsOn |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| authorization_review | PRE_DISPATCH | orchestrator | PRE_DISPATCH | immutable F05 seed, parser SPEC, baseline and fixture scope | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | NONE |
| pre_dispatch_gate | PRE_DISPATCH | orchestrator | PRE_DISPATCH | R168 work order, independence and exact activation | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | authorization_review |
| dispatch_continuity | IMPLEMENTATION | session-sync-steward | IMPLEMENTATION | CVF_SESSION/handoffs/AGENT_HANDOFF_R168_F05_2026-12-04.md material-SHA marker | EXACT_PATHS | session-sync-steward | DISPATCH_CONTINUITY_COMMIT | pre_dispatch_gate |
| focused_checker_tests | WORKER_RETURN | implementation-worker | WORKER_RETURN | prompt, parser and exact isolated Analyzer tests | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| adif_integrity | WORKER_RETURN | implementation-worker | WORKER_RETURN | identity SQL and usage witnesses, bounded failure and fixture ownership | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests |
| pre_implementation_autorun | IMPLEMENTATION | implementation-worker | IMPLEMENTATION | seed-path acknowledgment, pinned candidate and authorized attempt | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| worker_return_fast | WORKER_RETURN | implementation-worker | WORKER_RETURN | scoped parser, Analyzer diff and named native case receipts | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests,adif_integrity,pre_implementation_autorun |
| reviewer_fast | REVIEW | reviewer | REVIEW | independent result identity, usage, retry and integrated backend compatibility | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | worker_return_fast |
| pre_commit | PRE_MATERIAL_COMMIT | reviewer | PRE_MATERIAL_COMMIT | seeded F05 source and exact reviewed evidence | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | reviewer_fast |
| terminal_completion_review | POST_MATERIAL | reviewer | POST_MATERIAL | scoped F05 native outcome, CR7 remainder and compatibility | EXACT_PATHS | commit-steward | CONTINUITY_COMMIT | pre_commit |
| continuity | CONTINUITY_COMMIT | session-sync-steward | CONTINUITY_COMMIT | R168 handoff, status, index and catalog | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | terminal_completion_review |
| committed_range_closure | POST_MATERIAL_CLOSURE | reviewer | POST_MATERIAL_CLOSURE | exact R168 committed range and scoped claim | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | continuity |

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
      "decision": "Admit F05 only after review of the current integrated backend and criteria independence."
    }
  },
  "phase": "REVIEW",
  "action": {
    "kind": "REVIEW",
    "selected": [
      "F05"
    ],
    "owner": "Independent F05 R2 REVIEWER",
    "output": "docs/reviews/R168_F05_COMMITTED_MATERIAL_READBACK_2026-12-04.md",
    "budgetMinutes": 15,
    "stop": "Stop on source, material, evidence, range or cleanup mismatch.",
    "next": "Preserve F05 scoped outcome and prepare separately governed F06."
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
        "reviewer": "Independent F05 R2 REVIEWER",
        "reason": "Ordinary Analyzer SQL on empty-output synthetic jobs does not consume job projection, delivery credentials or send routes.",
        "evidence": [
          {
            "path": "docs/reviews/R168_F05_REPAIR_CRITERIA_INDEPENDENCE_2026-12-04.md",
            "sha256": "e1d236e8ec091b44e55a1b4521d1d82cb56a4adcd0b04cdda5a4ce6a41f086fe"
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
      "gap": "F03 product remains blocked at the svc.123 exact saved URL edge; R171 passed only the separate fixture case.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Preserve the held frontend criterion and recorded effects. Keep the reviewed R171 action separate.",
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
        }
      ],
      "independence": {
        "reviewer": "Independent F05 R2 REVIEWER",
        "reason": "The affected Settings frontend path is outside F05. Shared backend Analyzer configuration and bound SDK transport are pinned and exercised separately.",
        "evidence": [
          {
            "path": "docs/reviews/R168_F05_REPAIR_CRITERIA_INDEPENDENCE_2026-12-04.md",
            "sha256": "e1d236e8ec091b44e55a1b4521d1d82cb56a4adcd0b04cdda5a4ce6a41f086fe"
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
      "gap": "Scoped ordinary Analyzer identity and persistence accepted; historical associations and live provider behavior remain unverified.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Preserve committed scoped outcome and existing integration boundaries.",
      "evidence": [
        {
          "path": "docs/reviews/R168_F05_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
          "sha256": "2f6eeb59c7c262ffcfaee64464316d146250ed374f61d6d39823dd8bf5660f33"
        },
        {
          "path": "docs/reviews/R168_F05_COMMITTED_MATERIAL_READBACK_2026-12-04.md",
          "sha256": "f95472921b23fd93c5206afeea91b159182658807cd9c25ad5f278d75187e816"
        }
      ]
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
    "trancheSummary": "F05 scoped ordinary Analyzer source and native evidence independently reviewed and committed.",
    "trancheEvidence": [
      {
        "path": "docs/reviews/R168_F05_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
        "sha256": "2f6eeb59c7c262ffcfaee64464316d146250ed374f61d6d39823dd8bf5660f33"
      },
      {
        "path": "docs/reviews/R168_F05_COMMITTED_MATERIAL_READBACK_2026-12-04.md",
        "sha256": "f95472921b23fd93c5206afeea91b159182658807cd9c25ad5f278d75187e816"
      }
    ],
    "product": "BLOCKED",
    "productSummary": "F03 remains blocked; F06 and F07 remain open. Historical F05 associations are unverified.",
    "acceptance": [],
    "owner": "Root ORCHESTRATOR"
  }
}
```

## Terminal disposition

F05 scoped material `20be12a26d5989fecee0e5ba91faffecc4c19bcf` independently accepted and read back. First failed native attempt and both consumed campaigns remain recorded. Historical associations, F03 frontend product issue and F06/F07 remain open; no live governance or deployment claim.
