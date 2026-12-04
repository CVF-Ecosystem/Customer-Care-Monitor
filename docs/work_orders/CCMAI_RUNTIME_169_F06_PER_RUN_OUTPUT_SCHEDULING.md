# R169 F06 per-run output scheduling

ACTIVE preparation grants no implementation or fixture effects before independent exact action review, activation, gates, committed continuity and Root release.

Status: ACTIVE
Tranche: CCMAI-RUNTIME-169
Risk: R2
Worker: Assigned R169 backend and frontend IMPLEMENTATION_WORKERs
Reviewer: Independent R169 R2 REVIEWER
Commit steward and closer: Root
workOrderStatusGrammar: cvf.workOrderStatusGrammar@1.0.0

## Scope and current dependency

Each eligible completed analysis run enrolls one durable delivery obligation for each stable output identity, including when two runs share a due minute. Validate and round-trip `none`, `instant`, explicit RFC3339 `scheduled`, and five-field workspace `cron`. Use the current tenant IANA zone from the existing setting, default to Vietnam only when absent, and preserve UTC due timestamps across later timing and timezone edits. Neither SMTP nor another sender runs before a known committed claim at or after due. Test workspace/browser timezone mismatch, DST gaps and overlaps and exact minute boundaries. Store due and fixed reasons without credentials or raw payload. Use existing manifest and receipt tables, unique keys and additive indexed columns, with no backfill. Enrollment shares Analyzer terminal/job/run lock and persisted result IDs. The startup sweep and optional instant fast path share one durable claim.

Claim startup catch-up once for demonstrably unsent due output and persist the allowance as spent in the claim. Stale sending, ambiguous acceptance and unclassified historical failure remain held. Disable/remove/changed destination and render template cancel eligible unclaimed output with scoped persisted reason. A winning claim keeps the validated pre-edit output; edit-first forbids an old send. Same F01 stable destination can retain the receipt across reorder and credential rotation. A timer edit alone keeps existing due dates. Marker reconciliation observes all accepted durable receipts and sends nothing. Retained review limits evidence to the scoped local application and simulated SMTP behavior.

SPEC `docs/specs/CR7_F06_PER_RUN_OUTPUT_SCHEDULING_2026-12-04.md` SHA-256 `a82ffa02fc0276447cf97a48c97ebe6f51a2e19cadb249d3ce495124bd538b1e`. Immutable dispatcher seed `CVF_SESSION/authority/CCMAI-RUNTIME-169.json` candidate SHA-256 `c7de10a64bd4f3ae4ee73944037c8755b3279b3e76600ff182859f2c2744e65a`. Seed first commit and common dispatch base are `e1f060acc5302aa04ef47f2233ae2bd2e45d4a99`. Independent SPEC, seed and affected-criteria review `docs/reviews/R169_F06_SPEC_AND_SEED_INDEPENDENT_REVIEW_2026-12-04.md` SHA `424add1347768dd1420e5c560dcd3fba0640d5556575f96d8b38dce19e3592b3`. The current source baseline is the verified F05 material commit `20be12a26d5989fecee0e5ba91faffecc4c19bcf`. Combined 448-entry `POST_F05_SOURCE_PINS.json` SHA-256 `20b3e455b893759484986161c5e58784197b5d4d33091df7deeda62b67faf493` matches all 297 accepted F05 backend pins and all prior 151 frontend pins. The nine changed raw Git blobs match the accepted F05 source manifest. The archived pre-F05 manifest remains historical. F03 remains held beyond R171's scoped fixture result. Preserve accepted F05 material and terminal commit `2b1eabd05f61645378f27ce9e2246d2511a7b55f`. Prepare a separate exact candidate manifest after edits.

| Source | Raw SHA-256 |
| --- | --- |
| `backend/api/handlers/jobs.go` | `15f7703049cec371f75b39c651e6a2c84d137147ae1b67f3507e22abb6e47f0c` |
| `backend/api/handlers/tenants.go` | `0a86c470fa11932843a3ffb9ab52d420d7abd51bce89d788a85dac9b714554cc` |
| `backend/db/models/notification_delivery.go` | `06d7c3933d58e7a595783750b1f086eb221c6c802f41efff1b085c619e808c54` |
| `backend/engine/analyzer.go` | `1cb7749ad5f31ff8f5d468307dfdf24ff151ee2588c816eb7bcbad9ff9af3ad4` |
| `backend/engine/analyzer_incremental.go` | `3a58cb686d1b8c61d073f62b180a4be4ee2ee1b049fff096c068840df3944430` |
| `backend/engine/scheduler.go` | `335c5fccf1d64c0b8fdfece4c19b7f6d2e51f49494ca7fe203c587376724ffc5` |
| `backend/notifications/job_outputs.go` | `5d59425b62ea4200c6a4240e815d893c4a00911bf775a1573ea58dd4479ef1cc` |
| `backend/notifications/delivery_attempt.go` | `224c8304f5c3bec3e1f0d481815d986dea67d073cc38a5d5e0809499da1d5611` |
| `backend/notifications/delivery_manifest.go` | `a1704cb1ab08d4e5f310805cf50177b12f4bbebfeebbeb4929b8d1187aa4e207` |
| `backend/notifications/dispatcher.go` | `3eb03ad33c5669e98ca520f47e82f6613890eb965275878cbb836149b8045fb9` |
| `frontend/src/components/JobWizard/StepOutputSchedule.vue` | `64547b316a78edee7e552a3862561c4bb8077d37b655ee3db022e04e99abafd7` |
| `frontend/src/stores/jobs.ts` | `3ec630313c848c10f96da1f52105a6ca2243faf4316698aebba17a47286ba176` |
| `frontend/package-lock.json` | `da41e1de5d5b853295a303092aab9433aeea8168fda2cf0420dd94e9f579fb00` |
| `backend/go.mod` | `15fe056859327cce63780c0390c82f93a7fa3c421adaffc9c289cd5961e24716` |
| `backend/go.sum` | `a7a5ba1e28e08702c104401b436cb139db1cea922fd07fdec27f99fa8308d67b` |

The seed allows 16 backend and ten frontend paths. Use the existing F01 output management and writer, receipt/manifest stores, scoped Analyzer finalizer and scheduler, mounted tenant detail and job endpoints and current editors. Backend owns validation, zone, due/enrollment, claim/receipt and scoped run projection; frontend owns timezone inputs, display and canonical API data without editing shared analysis scheduling. Allowed retained fixture edits only instrument native SMTP counts and adapt HTTP doubles for the new timezone read while retaining existing assertions. Preserve F01 secret projection and optimistic revisions, F03 bound backend configuration and provider reads, F05 result membership/usage, existing scheduler analysis semantics and intervention. Optional `go.mod` change only promotes the existing cron module to direct with an unchanged version. Reuse existing DB migration model registration.

The worker contract `F06-INTEGRATION.md` SHA-256 `82677020dd1f964b6c417bbb1c3321efd5df5b6dae336ac6087b7aad186108ce` fixes exported signatures, transaction and lock ownership, F01 outputs merge and wire projection. Commit readback `F05_TO_F06_REBIND.md` SHA-256 `a0e4f6c898555743f7d41ac4b6ea0d175dd1bce8bbcc190960897ffb0a796d4f` records the exact integrated boundary. Archive both ignored inputs as part of independent review if used in the eventual packet.

## Exact resumed verification action and stop

This ACTIVE packet authorizes a separately reviewed diagnostic continuation, not source editing or a new compile. The prior R169 action and both original receipts remain committed at `465ffbc565a85fdd9a08273e3a6dec8b872b1b61`; its completed repair was UNMET. Initial compile failed at missing logger; corrected compile passed; UI launch then failed before reporting. The retained Node no-op diagnostic `docs/reviews/probes/r169_f06_20261204/launcher_noop_diagnostic.json` raw SHA `741c927bd5f5ed157b9899c79d9991ec7d95d0ed2f0d81530ff185ad916189c6` supports Windows preload-path parsing as cause. No UI test result, typecheck, MySQL or SMTP was observed. Keep every original effect, source pin and UNKNOWN.

Use exact independently reviewed `.cvf/runtime/r169-f06-prepare/verify_f06_resume.py` SHA-256 `6807be631dec4d0057b6670017abd4583635055497af6f535be9f14f5ca571c1` and `RESUME_REVIEW.md` SHA-256 `6b4f64d5976849802244b8af30766354f0d8ede56e6da77466c583c993278a9a`; archive those bytes. The adapter requires historical receipt raw SHA `eb088d67e3d5bb90b67df86746a3dc8f8d373c54d929ec88bbb752c7e7bc593a`, 455-source manifest `86e0cc930d0a11932a896d74de1cabd88b66fa4d9f7e2c1613d74c5924210bc7`, original verifier `069f9604ade2c4bcf5c2d46860163c62d45cddde6f511b5e711d2fd0e5524e1d`, matrix `0b4266a5276360604b5828fc3db4ada02736319cef978872ef74a379dbfe9250`, exact SPEC/seed, guard, tools, three precompiled binary hashes and owner-controlled attempt-2 directory. Verify original receipt and bytes before and after the resumed action; copy binaries to a fresh owned directory for read-only mounts. No source mutation, compilation or reuse of original runtime resources.

After exact independent action, adapter and causal review, workspace activation and gates, committed continuity and Root release, run the exact command in `RESUME_REVIEW.md` with released HEAD and current packet SHA. One offline Vitest invocation, at most one typecheck, and at most the original one fresh owned native fixture are admitted; no SMTP or other effect beyond the original matrix. A complete exact Vitest file/case inventory containing only recognized bounded assertion failures can continue to typecheck and native; a typecheck may continue only when every nonblank diagnostic is a bounded pinned-source TypeScript error header. Any unrecognized, duplicate/missing/partial output, startup error, timeout, network/pin or guard error stops. Known UI or typecheck failure remains a FAIL for aggregate outcome. Native stops on matrix or locality divergence; keep per-phase incremental evidence and prior independent results. No extra compile, retry, provider, browser, external recipient, package install or deployment. Use the reviewed adapter's process and cleanup deadlines.

Preserve the original 320 measured worker / 150 reviewer minute ceilings including prior work; Root records conservative remaining capacity before release. One additional bounded UI launch is admitted as part of this action; original typecheck and native fixture remain unspent. Stop on any pin drift, ordinal reuse, unknown output, exhausted capacity, unauthorized effect or cleanup ambiguity. Independent outcome review must decide actual F06 state; no product or live governance claim follows. Core pinned `5e31218cb0942839d075a324f8696e84b004d7ee`; original gate, toolchain and image pins remain those of the committed predecessor.

## Gate-To-Role Closeability Contract

closeabilityContractVersion: cvf.gate-role-closeability@1.0.0
closeabilityDisposition: CLOSEABLE
returnTimeRecheck: REQUIRED_BEFORE_REPAIR
implementationTopologyPolicy: EXACT_PATHS_WITH_NO_FORESEEABLE_SPLIT
foreseeableFileSplitDisposition: NOT_REQUIRED_UNDER_SIZE_BUDGET

| gateId | mustPassBy | repairOwner | repairPhase | mutationSurface | topology | commitOwner | commitPhase | dependsOn |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| authorization_review | PRE_DISPATCH | orchestrator | PRE_DISPATCH | immutable F06 seed, scheduling SPEC, integrated baseline and fixture scope | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | NONE |
| pre_dispatch_gate | PRE_DISPATCH | orchestrator | PRE_DISPATCH | R169 work order, independence and exact activation | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | authorization_review |
| dispatch_continuity | IMPLEMENTATION | session-sync-steward | IMPLEMENTATION | CVF_SESSION/handoffs/AGENT_HANDOFF_R169_F06_2026-12-04.md material-SHA marker | EXACT_PATHS | session-sync-steward | DISPATCH_CONTINUITY_COMMIT | pre_dispatch_gate |
| focused_checker_tests | WORKER_RETURN | implementation-worker | WORKER_RETURN | time, durable enrollment, SMTP claims, mounted and form tests | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| adif_integrity | WORKER_RETURN | implementation-worker | WORKER_RETURN | due claims, receipt and marker, no replay, bounded and owned fixture | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests |
| pre_implementation_autorun | IMPLEMENTATION | implementation-worker | IMPLEMENTATION | seed-path acknowledgment, pinned candidate and authorized attempt | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| worker_return_fast | WORKER_RETURN | implementation-worker | WORKER_RETURN | scoped API, engine, notifications, forms and exact case receipts | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests,adif_integrity,pre_implementation_autorun |
| reviewer_fast | REVIEW | reviewer | REVIEW | independent timezone, outcome, crash and edit ordering, F01/F03/F05 integration | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | worker_return_fast |
| pre_commit | PRE_MATERIAL_COMMIT | reviewer | PRE_MATERIAL_COMMIT | seeded F06 source and exact reviewed evidence | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | reviewer_fast |
| terminal_completion_review | POST_MATERIAL | reviewer | POST_MATERIAL | scoped native scheduled output outcome and CR7 remainder | EXACT_PATHS | commit-steward | CONTINUITY_COMMIT | pre_commit |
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
      "decision": "Admit only F06 after exact source, action, F01/F03 repair criteria and accepted F05 integration review."
    }
  },
  "phase": "DISPATCH",
  "action": {
    "kind": "VERIFY",
    "selected": [
      "F06"
    ],
    "owner": "Assigned R169 backend and frontend IMPLEMENTATION_WORKERs",
    "output": "docs/reviews/R169_F06_RESUME_WORKER_RETURN_2026-12-04.md",
    "budgetMinutes": 40,
    "stop": "Stop on source/binary/packet drift, unknown output, unauthorized effect, exhausted cap or cleanup ambiguity.",
    "next": "Independent review of the resumed UI, typecheck and native evidence.",
    "question": "Can the pinned R169 candidate complete the reviewed local UI, typecheck and native evidence after correcting only the launcher path?",
    "sourceBoundary": "Previously compiled three binaries and exact 455 source inputs, guarded local UI, one fresh isolated MySQL fixture and original scoped SMTP matrix."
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
      "state": "BLOCKED",
      "gap": "R171 supported the fixture-only discriminator. The separately found exact saved URL frontend product boundary and F03 product claim remain held.",
      "owner": "Root ORCHESTRATOR",
      "destination": "Keep the existing causal and effect history and govern any authorized successor separately.",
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
      "gap": "Corrected compile passed; UI launcher failed before a report. F06 completed recovery is UNMET and requires independent causal assessment.",
      "owner": "Assigned R169 backend and frontend IMPLEMENTATION_WORKERs",
      "destination": "Preserve both attempts; review launcher cause and exact resumed verification before dependent effects.",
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
    "tranche": "PENDING",
    "trancheSummary": "Resumed diagnostic awaits independent release and outcome review.",
    "trancheEvidence": [],
    "product": "PENDING",
    "productSummary": "F03 and F06 remain held pending separately reviewed results; F07 remains open.",
    "acceptance": [],
    "owner": "Root ORCHESTRATOR"
  }
}
```

## Reviewed same-scope compile recovery

Initial attempt 1 receipt `docs/reviews/probes/r169_f06_20261204/worker_attempt_01_receipt.json` SHA-256 `97c9460e5e651d0f7f210f41ad5b0d77457cbd50b0276c143e9e27a6f7e8b378`: one offline compile exited 1 after 43.625 seconds at two undefined `logger` references in `backend/notifications/delivery_manifest.go`; no frontend, typecheck, database, listener or external effect began. Retain its original source manifest and receipt. A separately independently reviewed same-scope correction adds only the existing `gorm.io/gorm/logger` import. Root explicitly authorizes at most one corrected compile using the exact same pinned verifier and ordinal 2 after a fresh source inventory, independent exact candidate and action review, activation, gates, committed continuity and release. If successful, use the still-unspent original one UI batch, one typecheck and one native campaign through that same invocation. No separate diagnostic compile, additional runner, SMTP, provider, install, external network, retry or scope widening is implied. Existing 320 worker and 150 reviewer minute caps remain cumulative. This is the initial candidate failure; no completed repair outcome is inferred until the corrected attempt returns.

## Attempt 2 blocked disposition

Attempt 2 corrected compile passed, then the UI launcher failed before a report; exact receipt and causal facts are retained in `docs/reviews/R169_F06_ATTEMPT_02_UNMET_2026-12-04.md`. No typecheck, DB or SMTP effect began. The committed blocked predecessor granted no further implementation or runtime. This successor remains subject to the separately reviewed causal assessment, exact activation and Root release.
