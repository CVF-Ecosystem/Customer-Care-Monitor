# R170 F07 invitation atomicity and password byte limit

CLOSED terminal review grants no further implementation or runtime effects.

Status: CLOSED
Tranche: CCMAI-RUNTIME-170
Risk: R2
Worker: Assigned R170 invite and password IMPLEMENTATION_WORKER
Reviewer: Independent R170 R2 REVIEWER
Commit steward and closer: Root
workOrderStatusGrammar: cvf.workOrderStatusGrammar@1.0.0

## Bounded scope

CR7 F07 applies the shared 72-byte bcrypt limit to existing new-password validation and makes invitation success reflect a committed membership. Preserve existing JWT, tenant and role admission, admin/member permissions and the response shape. Keep target account and membership lookup and writes in one request-context GORM transaction. Only record-not-found means absence. Check the existing hash helper. Let actual MySQL keys arbitrate races, with stage-aware native duplicate handling. Return bounded failure on unexpected query, write or commit error. Return 200 only after transaction success with committed fields including permissions. Preserve existing account fields and login credential. Suppress invite-context SQL and raw error details. A known-aborted test does not establish an ambiguous commit outcome.

SPEC `docs/specs/CR7_F07_INVITE_ATOMICITY_2026-12-04.md` SHA-256 `8c2a4da275d61358a92473495ef54caedda9c02153a9cb76fd6a21207cca6634`. Immutable dispatcher seed `CVF_SESSION/authority/CCMAI-RUNTIME-170.json` SHA-256 `61bf39d2d5cd9a9dd1ae3624c7611a0af4a5c3f54ae7ab74989d2acbf55653d9`. First committed at `41f89b40f8797a2d9b7b9581fc16a9f65a1d60d3`. Dependency assessment `docs/reviews/R170_F07_REPAIR_CRITERIA_INDEPENDENCE_2026-12-04.md` SHA-256 `b82a59d217d6bc9fa0ac561db6ac61af6506e4c60d405dbe308af65adb4a14bd` accepts F07 independence from the affected F01, F03 and F06 outcomes on the reviewed baseline. Preserve their history, holds and separately owned actions.

The integrated base is `2aaccb189ba8e44f60a790e8c4d57c90e18cf92b`, including R172 scoped UTC acceptance and held R169 delivery. `docs/reviews/probes/r170_f07_20261204/POST_R172_CANDIDATE_PINS.json` pins all 303 backend Go/module inputs, raw SHA-256 `c223d993098e4e2860120b85605039beb729b27453aff35933ce9b15b1aa7776`. Generate a separate exact candidate manifest and obtain independent fixture review before native release.

| Source | Raw SHA-256 |
| --- | --- |
| `backend/api/handlers/users.go` | `26740d180b0c8ac2c0071fcaa7e713c2848f7566eb9d75ad7c75370a0971c005` |
| `backend/pkg/password/password.go` | `aceb90e08f0a3bc8d280bfde429bc9e2eff80956107c795763fba5bc0fd06590` |
| `backend/pkg/password/password_test.go` | `6d982645065f04a20ce4e6f88dfe9f252d6e034867f74364544c4b5f72b2c009` |
| `backend/api/router.go` | `30e93102668b27d66be6efe7d24c9c7ae24331aa420c51c86dbb88b6190277da` |
| `backend/api/router_permissions_test.go` | `ca2ac6647fafe5f9c61f87fa6e7029aa2db4162e6bd0ce8be1c03b2c818885af` |
| `backend/api/handlers/auth.go` | `5af3b266110e8db24a4bd18951c3223d2ea89057089ef56d0fbf5bdc0f51e574` |
| `backend/api/middleware/tenant.go` | `29e1a15d647ba48254665bc5cafd8f48a334e8244244d3ce4443aeaabaeedd4e` |
| `backend/db/models/user.go` | `c944faa9ec32e57dedba2d5020b66c1bd37795d8f80bc4ab2424fc37b735118b` |
| `backend/db/mysql.go` | `8f7120ba208bceb48fdce1e162315e2db6de8380af57dfb6976dbf957625b6b7` |
| `backend/go.mod` | `15fe056859327cce63780c0390c82f93a7fa3c421adaffc9c289cd5961e24716` |
| `backend/go.sum` | `a7a5ba1e28e08702c104401b436cb139db1cea922fd07fdec27f99fa8308d67b` |

Worker authority has four exact paths. Production changes are confined to `InviteUser` in `backend/api/handlers/users.go` and the shared validator in `backend/pkg/password/password.go`. `backend/api/users_invite_atomicity_test.go` and `backend/pkg/password/password_test.go` hold the focused verification. Router, auth, schema, generic reset behavior, middleware, dependencies and frontend stay read-only. Shared imports are covered by the pinned builds, and mounted requests use synthetic accounts.

## Exact finite action

- Verifier `.cvf/runtime/r170-f07-prepare/verify_f07.py` SHA-256 `aeae3f906d4a0964ece181dd293333414a2cf6e6983e5c2370171e031c4f36f1`, `matrix.json` SHA-256 `6a5156c6d37c55c7c8db8715c49e318214771f1f64975b9fdc870a61c5126303`, and `VERIFIER_REVIEW.md` SHA-256 `94332e117b66693a1262c94afc7ad87d893a7ec16d59890c53bd674480b63a64` define the cutoff, fixture, witness semantics and safe diagnostics. Archive exact reviewed bytes and both source inventories under `docs/reviews/probes/r170_f07_20261204/`. Use the reviewed R163 locality helper SHA-256 `f9a428aa6ae4ca845bdda3a62eb699cf4ca268e936072fe21e690a1e0ef93ce8` and pinned R162 fixture helper `acfc1dfa3edf26a2a3a5091c5d6e220ccca0548389280a189553fd5c3a7b6139` with fresh R170 identity. Prior resources and budgets remain under their own authority.
- One offline compile invocation from backend, `go test -mod=readonly -c -o <owned-empty-bin> ./pkg/password ./api`, at most 180 seconds. Go binary SHA-256 `c2f0bc63168a96e854e6e5dd32493cc00a415ddcd4bf94580e302c103b23adfe`. Use the verified local Docker Desktop Linux endpoint and only present Linux amd64 MySQL 8.0.46 image `sha256:7dcddc01f13bab2f15cde676d44d01f61fc9f99fe7785e86196dfc07d358ae2b` and runner `sha256:157302a8dde318c1053041ea962ce46edb97952b3493f98c5181b0c85957441a`, with no pulls.
- One newly owned internal bridge, one synthetic tmpfs MySQL, two serial nonroot runner containers and read-only binary mounts. Supply a fresh DB DSN to the API runner only. Use actual mounted `ServeHTTP` with no HTTP listener, host port, external network, browser, real provider or production/customer data. Allow 600 native seconds including 240 cleanup and up to 60 DB readiness. Password/API outer limits 35/190 seconds, Go timeouts 25/180 seconds. Verify fixture identity, source and binaries before effect and retained effects and cleanup afterwards.
- Require four password and six API top-level tests, all named subcases, zero unexpected tests or skips, four password case witnesses, 20 invite case witnesses with 24 in-process invite requests and six named checks plus the zero-listener report. Verify both real MySQL collision types, actual schema and collations, one matched success per race, no partial state, scoped read/write faults and known-aborted commit. Inspect exact mounted login and permission outcomes and full 72-byte hashing for both UTF-8 and ASCII. R090 and password regressions remain in the exact matrix.
- From project root after explicit release, use `python -B .cvf/runtime/r170-f07-prepare/verify_f07.py --attempt <released-ordinal> --tranche CCMAI-RUNTIME-170 --dispatch-commit <released-head> --packet-path docs/work_orders/CCMAI_RUNTIME_170_F07_INVITE_ATOMICITY.md --packet-sha256 <raw-active-sha> --spec-path docs/specs/CR7_F07_INVITE_ATOMICITY_2026-12-04.md --spec-sha256 8c2a4da275d61358a92473495ef54caedda9c02153a9cb76fd6a21207cca6634 --seed-sha256 61bf39d2d5cd9a9dd1ae3624c7611a0af4a5c3f54ae7ab74989d2acbf55653d9 --harness-sha256 aeae3f906d4a0964ece181dd293333414a2cf6e6983e5c2370171e031c4f36f1 --matrix-sha256 6a5156c6d37c55c7c8db8715c49e318214771f1f64975b9fdc870a61c5126303 --source-sha256 <reviewed-candidate-manifest-sha>`.

Proposal limits are 90 measured worker minutes and 45 independent reviewer minutes. One released compile and one fresh fixture campaign. A failed compile spends its invocation. Up to 10 minutes of read-only diagnosis from retained evidence and source fits the worker budget. A repair rerun or independent replay requires separate bounded authority and retains original effects and UNKNOWNs. Stop on unexpected effect, pin or source drift, unsupported fixture, failed or missing witnesses, unsafe output, unknown cleanup or time exhaustion. Retain the original receipt, process digests, bounded diagnostics, fixture IDs and cleanup without raw credentials, hashes, driver SQL or request/response bodies. Apply existing return-time closeability and autonomous repair convergence. The evidence is scoped to local invite/password application behavior.

Core `../.Controlled-Vibe-Framework-CVF` at `5e31218cb0942839d075a324f8696e84b004d7ee`, CORE_ONLY / PINNED_CORE. Profile `cvf.downstreamGateProfile@1.4.0`, lock SHA-256 `113d319324457d19d6e494ec7b2bdcf103447029daf8ce7c7a393ab108fdbb7e`. Trusted profile, runner and bundle pins `cef123ab02f3c4610e14c8b610ef9f2c00d8312d28ff8b72bd3968cb70d09998`, `6b608a8a138f54b5dfc0462f5845fcf6a5bc916270ada5b0bf6d6909a153b3bd`, `234e1cccd3a5f69ce2809a515c802c67825cacefe92435290068b343f14901c3`. Manifest SHA-256 `3f96c33251cfa054d06fbb5d28fdc774b9a6ec78eceecd2caa5d134ae385769b`, policy SHA-256 `50de7545834e44bd3ea6b53c80fc60eb853d78cc6793c18f286bd3a78b2578d3`. Exact independent review, doctor, action activation, trusted pre-dispatch controls, committed continuity and Root release precede execution. R139, R151, R154/RC-01, VN-15 and Facebook/Zalo OA remain parked or governed separately.

## Gate-To-Role Closeability Contract

closeabilityContractVersion: cvf.gate-role-closeability@1.0.0
closeabilityDisposition: CLOSEABLE
returnTimeRecheck: REQUIRED_BEFORE_REPAIR
implementationTopologyPolicy: EXACT_PATHS_WITH_NO_FORESEEABLE_SPLIT
foreseeableFileSplitDisposition: NOT_REQUIRED_UNDER_SIZE_BUDGET

| gateId | mustPassBy | repairOwner | repairPhase | mutationSurface | topology | commitOwner | commitPhase | dependsOn |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| authorization_review | PRE_DISPATCH | orchestrator | PRE_DISPATCH | immutable F07 seed, invite SPEC, baseline and fixture scope | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | NONE |
| pre_dispatch_gate | PRE_DISPATCH | orchestrator | PRE_DISPATCH | R170 work order, independence and exact activation | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | authorization_review |
| dispatch_continuity | IMPLEMENTATION | session-sync-steward | IMPLEMENTATION | CVF_SESSION/handoffs/AGENT_HANDOFF_R170_F07_2026-12-04.md material-SHA marker | EXACT_PATHS | session-sync-steward | DISPATCH_CONTINUITY_COMMIT | pre_dispatch_gate |
| focused_checker_tests | WORKER_RETURN | implementation-worker | WORKER_RETURN | shared password and exact native mounted invite tests | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| adif_integrity | WORKER_RETURN | implementation-worker | WORKER_RETURN | invite transaction and persisted RBAC witnesses, bounded failure and fixture ownership | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests |
| pre_implementation_autorun | IMPLEMENTATION | implementation-worker | IMPLEMENTATION | seed-path acknowledgment, pinned candidate and authorized attempt | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| worker_return_fast | WORKER_RETURN | implementation-worker | WORKER_RETURN | scoped invite/password source and named native cases | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests,adif_integrity,pre_implementation_autorun |
| reviewer_fast | REVIEW | reviewer | REVIEW | independent transaction, password, native races and access review | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | worker_return_fast |
| pre_commit | PRE_MATERIAL_COMMIT | reviewer | PRE_MATERIAL_COMMIT | seeded F07 source and exact reviewed evidence | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | reviewer_fast |
| terminal_completion_review | POST_MATERIAL | reviewer | POST_MATERIAL | scoped native invite outcome and CR7 remainder | EXACT_PATHS | commit-steward | CONTINUITY_COMMIT | pre_commit |
| continuity | CONTINUITY_COMMIT | session-sync-steward | CONTINUITY_COMMIT | R170 handoff, status, index and catalog | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | terminal_completion_review |
| committed_range_closure | POST_MATERIAL_CLOSURE | reviewer | POST_MATERIAL_CLOSURE | exact R170 committed range and scoped claim | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | continuity |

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
      "decision": "Admit F07 only after exact source, fixture and affected-criterion independence review."
    }
  },
  "phase": "REVIEW",
  "action": {
    "kind": "REVIEW",
    "selected": [
      "F07"
    ],
    "owner": "Independent R170 R2 REVIEWER",
    "output": "docs/reviews/R170_F07_COMMITTED_MATERIAL_READBACK_2026-12-04.md",
    "budgetMinutes": 15,
    "stop": "Stop on source, receipt, evidence, range or cleanup mismatch.",
    "next": "Preserve scoped F07 result and separately address held F06 delivery."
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
        "reason": "Jobs denial precedes the job handler; F07 invitation and channel controls use no job output secrets, projection, merge or send.",
        "evidence": [
          {
            "path": "docs/reviews/R170_F07_REPAIR_CRITERIA_INDEPENDENCE_2026-12-04.md",
            "sha256": "b82a59d217d6bc9fa0ac561db6ac61af6506e4c60d405dbe308af65adb4a14bd"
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
      "gap": "Scoped R173 saved-identity repair was independently accepted on its committed two-file material, with two selected UI cases and retained R171 fixture and existing F03 backend evidence. Wider product and real-provider claims remain outside this evidence.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Preserve scoped R173 closure and all earlier repair history.",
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
        "reviewer": "Sol independent R2 REVIEWER",
        "reason": "The mounted invite, password, login and tenant paths do not use affected Settings destination, provider, catalog or R173 frontend proof.",
        "evidence": [
          {
            "path": "docs/reviews/R170_F07_REPAIR_CRITERIA_INDEPENDENCE_2026-12-04.md",
            "sha256": "b82a59d217d6bc9fa0ac561db6ac61af6506e4c60d405dbe308af65adb4a14bd"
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
      "gap": "Scoped Analyzer result identity and application persistence independently accepted on committed R168 material.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Root preserves exact R168 result, usage, snapshot and publish evidence.",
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
      "state": "BLOCKED",
      "gap": "R169 native VERIFY retained two unknown notification assertion failures and unrun UI; R172 UTC precision passed its scoped native cases but does not resolve delivery.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Root retains the F06 hold and seven repair records; separately govern final R169 delivery repair.",
      "evidence": [
        {
          "path": "docs/reviews/R169_F06_RESUME_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
          "sha256": "62bd5269662afb0bc97ff6f1b6524bb35d766395076331df684cdc79940b662d"
        },
        {
          "path": "docs/reviews/R169_F06_RESUME_BLOCKED_ACTION_INDEPENDENT_REVIEW_2026-12-04.md",
          "sha256": "f9634770aab583f068d47f39647ace83ae4231f31b22c7402653545a43ab8373"
        },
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
      ],
      "independence": {
        "reviewer": "Sol independent R2 REVIEWER",
        "reason": "F07 never reaches job persistence, scheduling, enrollment, receipt or sender behavior. Shared compiled inputs and the distinct fixture are pinned.",
        "evidence": [
          {
            "path": "docs/reviews/R170_F07_REPAIR_CRITERIA_INDEPENDENCE_2026-12-04.md",
            "sha256": "b82a59d217d6bc9fa0ac561db6ac61af6506e4c60d405dbe308af65adb4a14bd"
          }
        ]
      }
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
    "trancheSummary": "R170 F07 scoped native material independently reviewed and committed.",
    "trancheEvidence": [
      {
        "path": "docs/reviews/R170_F07_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
        "sha256": "b8bc36fbc65d4dcfab2a2f355accb2b87fda05c43dc7ce5b238799e9f5560942"
      },
      {
        "path": "docs/reviews/R170_F07_COMMITTED_MATERIAL_READBACK_2026-12-04.md",
        "sha256": "77b56152f447ea3472edd20dd043a3fd8f48a0e51fc12dcd5a54b2467e73bd32"
      }
    ],
    "product": "BLOCKED",
    "productSummary": "F06 remains blocked on delivery and UI evidence; F07 local invite and password slice is accepted.",
    "acceptance": [],
    "owner": "Root ORCHESTRATOR"
  }
}
```

Source and fixture candidate require separate independent review before native release. F06 R169 remains held regardless of the separately reviewed R172 target slice until actual outcome states otherwise.
