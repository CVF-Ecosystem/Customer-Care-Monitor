# R165 — F04 verified storage migration

This CLOSED packet records independent review of committed material. It grants no further implementation or fixture effects.

Status: CLOSED
Tranche: CCMAI-RUNTIME-165
Risk: R2
Worker: Assigned storage and native fixture IMPLEMENTATION_WORKER
Reviewer: Sol 6.2 High independent R2 REVIEWER
Commit steward and closer: Root
workOrderStatusGrammar: cvf.workOrderStatusGrammar@1.0.0

## Intake, design and bounded scope

CR7 F04 closes the byte and source-identity gap in the existing `migrate-files` command. Preview is read-only. An existing object must match an actual streaming byte count and digest. Equal size cannot establish equality, and conflicts preserve both copies. A missing key must remain unchanged without `-attest-conditional-create`. That operator assertion requires explicit `-tenant` and upward apply. On an admitted missing key, use one create-if-absent PUT with `If-None-Match: *` and multipart disabled, then read the stored object to verify exact bytes. A competing HTTP 412 requires fresh byte comparison. Cap a single conditional upload at 5 GiB inclusive before upload, keep the source above the cap or after any service rejection or uncertain read, and exercise over-limit metadata/reader handling without allocating a 5 GiB fixture. The operator assertion and local protocol fixture establish no vendor conformance.

Local removal requires verified remote bytes and a final confined source identity, byte count and digest check while holding the same native lock used by normal local Put/Delete and both migration directions. Use one canonical absolute storage root plus the full tenant/key and a non-reentrant locked mutation path. Preserve the source on unsafe root or link changes, identity replacement even at the same bytes, read/close failures, unsupported locks and cancellation. A distinct operator maintenance window excludes old processes and uncoordinated local and remote writers during real deletion. The native campaign uses only owned synthetic files. Reverse migration must preserve the remote object. Wider improvements to its conflict semantics remain open.

Canonical SPEC `docs/specs/CR7_F04_VERIFIED_STORAGE_MIGRATION_2026-12-04.md` SHA-256 `59722ba160a11d9cb40bae8aabc762047dd6167c5d4b66f0135efb0a5543d809`. Immutable dispatcher-owned seed `CVF_SESSION/authority/CCMAI-RUNTIME-165.json` first committed at `6615df17c8aa9e62638819dc8dcbcbda73832075`, raw SHA-256 `a444e92043e80d02af6fe3dd425860c503bc6dd17cff4d17425b4136df0ade8a`. Independent SPEC and seed review `docs/reviews/R165_F04_SPEC_AND_SEED_INDEPENDENT_REVIEW_2026-12-04.md` SHA-256 `00b6612d91f51259c59220d3d49d7cb282bcd3d47a19a41e6f93843a79e61970` authorizes seed preparation only. Independent repair-criteria separation `docs/reviews/R165_F04_REPAIR_CRITERIA_INDEPENDENCE_2026-12-04.md` SHA-256 `037ef0e0b590176424a228584853284af63770b00f08b15d0012097e59d674d2` supports F04 preparation independently of F01 and F03. The SPEC and both reviews have been restored byte-identically from the parked copies. The exact action, fixture and independence require separate independent review before activation.

The integrated blocked F03 baseline is `5c3cc11446f9b932ed65f6ee5a023953912b32ea`; relevant F04 storage/CLI/main/module paths have no changes relative to independently examined `677d50275a4c1ce565c6992e51a5629afc44511f` and earlier F03 release `4e3645fdfb9286616200fb0c13652fd1890740f8`. Root must verify that the immutable seed and approved source baseline are in the intended release ancestry and the final integrated source scope is unchanged or reviewed. Do not release from a baseline merely because an independent work order finished. Preserve R164/R166/R167 F03 history and effects and retain the independently reviewed current F03 disposition in the coverage row. No F01 or F03 budget, credentials, or fixture evidence is used for F04 acceptance. R167 adds a third unmet F03 repair, an independently identified saved-URL parser boundary and retained review-cost escalation; F04 remains independent, and no F03 acceptance is inferred.

| Observed source | Raw SHA-256 | Usage |
| --- | --- | --- |
| `backend/main.go` | `5a0698fcfb2a3399723c1c0911b165b064897c2f338cbf46c656eee65a118ab0` | Read-only actual CLI entry |
| `backend/go.mod` | `15fe056859327cce63780c0390c82f93a7fa3c421adaffc9c289cd5961e24716` | Read-only module and pinned minio-go v7.3.0 |
| `backend/go.sum` | `a7a5ba1e28e08702c104401b436cb139db1cea922fd07fdec27f99fa8308d67b` | Read-only dependency integrity |
| `backend/storagecfg/loader.go` | `eb8d7f3988fed252604fb76eb5c9d746ccb34211eaef74db35aa331557477e95` | Read-only storage configuration activation |
| `backend/storage/s3.go` | `5f62d1f7a65c16b8fd45d6fa37d84a4ba41657fc52865a610187c6aebe887115` | Candidate edit baseline |
| `backend/storage/local.go` | `8fc41a7c17244039aa52209be2ae44f152546221f5675fa1d54f022aeb3cc16a` | Candidate edit baseline |
| `backend/storage/migrate.go` | `c16b4a36a8aaf9af7463c4f2a1cb09701f7720db2e03607126d015d63f8def25` | Candidate edit baseline |
| `backend/cli/migrate_files.go` | `7d7ce2a5949252df07e400aeee8a8921e8e6b6a93af9d666cd5a426d7ed51b73` | Candidate edit baseline |

Worker material scope is precisely the seed's 13 paths: storage migration, local and S3 paths, four native lock helper paths, two scoped storage test files, CLI implementation and two scoped tests, and `docs/guide/s3-storage.md`. Root owns exact evidence publication, seed, continuity and commits. Neither test prep nor implementation adds a dependency, changes main, reads production configuration, publishes or deploys. Validate the candidate from the real CLI entry and actual pinned minio-go using native Linux file operations. Review OS-specific helper source in scope and document what remains unverified outside the authorized Linux filesystem. If the selected production substrate requires unverified functionality, hold activation separately.

## Exact action, finite evidence and stop

Core `../.Controlled-Vibe-Framework-CVF` at `5e31218cb0942839d075a324f8696e84b004d7ee`, CORE_ONLY / PINNED_CORE. Canonical profile lock raw SHA-256 `113d319324457d19d6e494ec7b2bdcf103447029daf8ce7c7a393ab108fdbb7e`, profile `cvf.downstreamGateProfile@1.4.0`. Trusted invocation pins are profile `cef123ab02f3c4610e14c8b610ef9f2c00d8312d28ff8b72bd3968cb70d09998`, runner `6b608a8a138f54b5dfc0462f5845fcf6a5bc916270ada5b0bf6d6909a153b3bd`, bundle `234e1cccd3a5f69ce2809a515c802c67825cacefe92435290068b343f14901c3`. Workspace manifest `3f96c33251cfa054d06fbb5d28fdc774b9a6ec78eceecd2caa5d134ae385769b` and policy `50de7545834e44bd3ea6b53c80fc60eb853d78cc6793c18f286bd3a78b2578d3` require live evidence for governance claims. This action makes no live governance claim and authorizes no real provider call.

- Verifier `.cvf/runtime/r165-f04-prepare/verify_f04.py` and byte-identical proposed archive `docs/reviews/probes/r165_f04_20261204/verify_f04.py.txt` SHA-256 `591d865b198976092d900f4f544ac618751c2e5cb4656646b37a2052eef1bf4c`. Exact CLI matrix `.cvf/runtime/r165-f04-prepare/cli_matrix.json` SHA-256 `57eecb71770bc060a46f8a42b4e32b2f42dfcbcee69a396a4127fc769bf16de0`. Preparation recipe `.cvf/runtime/r165-f04-prepare/PREPARATION.md` SHA-256 `3b6dd128cd7ada6be0eb08adcdfdb7011bcc8efebbbb64e9a6fd78fe4f02c7e5`. Root retains exact matrix and verifier archive bytes as reviewed evidence. An independently reviewed adaptation requires new pins and an updated exact action.
- Locality helpers are `.cvf/runtime/r162-dec4-repair/verify_combined.py` SHA-256 `f9a428aa6ae4ca845bdda3a62eb699cf4ca268e936072fe21e690a1e0ef93ce8` and its pinned base `.cvf/runtime/r162-f02-prepare/verify_backend.py` SHA-256 `acfc1dfa3edf26a2a3a5091c5d6e220ccca0548389280a189553fd5c3a7b6139`. Reusing helpers grants no access to prior resources or budgets. Go executable `.cvf/runtime/toolchain/go/bin/go.exe` SHA-256 `c2f0bc63168a96e854e6e5dd32493cc00a415ddcd4bf94580e302c103b23adfe`. Pinned local Linux amd64 images are MySQL 8.0.46 `sha256:7dcddc01f13bab2f15cde676d44d01f61fc9f99fe7785e86196dfc07d358ae2b` and runner `sha256:157302a8dde318c1053041ea962ce46edb97952b3493f98c5181b0c85957441a`, using only `desktop-linux` at the verified local named pipe.
- One offline compile batch per authorized attempt, exactly two Go subprocesses and one 300-second shared deadline. From backend, build the real `ccma-f04` executable and compile `storage.test` and `cli.test` with the pinned toolchain and module cache. No fetch or installation. Preserve both subprocess exits, bounded source-relative compile diagnostics and output hashes on failure. Candidate source manifest comes from the reviewed `--inventory` route after authorized edits. The verifier checks whole Go source and candidate operator guide byte pins before compilation, after compilation and at return. Candidate manifest and independently reviewed hashes of the exact Go fixture sources become release inputs before fixture effects.
- One owned synthetic fixture per authorized attempt with one internal bridge, one owned tmpfs MySQL, two sequential nonroot runner containers, one loopback S3 protocol listener with peak one, and zero external, browser, provider, production, host-published-port, deployment or publication effects. The CLI runner may start exactly 26 real `migrate-files` invocations and two local ordinary writer helpers across 24 cases with peak two child processes. The storage runner executes one top-level storage fault test with six named subcases and fourteen retained top-level tests, without listener or subprocess effects. The existing `multi_chunk` subcase must also exercise over-limit metadata without allocating 5 GiB, assert that no upload reader or PUT is opened above the cap, and cover the read/close guard while preserving the source. `migration_lock` requires an upward holder and a real downward contender using `-down -apply`, with observed common-key contention. The ordinary writer and byte/identity cases use the same owned root. Record exact exits, scope of the simulated storage protocol, bounded observation counters, resource identity, teardown, protected-state comparison and any uncertainty. Native elapsed cap is 900 seconds including 300 seconds reserved for cleanup, 60 seconds MySQL readiness, 130 seconds storage runner and 300 seconds CLI runner.
- After release from the project root use `python -B .cvf/runtime/r165-f04-prepare/verify_f04.py --attempt <admitted-attempt> --dispatch-commit <released-HEAD> --packet-sha256 <exact-ACTIVE-raw-SHA> --harness-sha256 591d865b198976092d900f4f544ac618751c2e5cb4656646b37a2052eef1bf4c --matrix-sha256 57eecb71770bc060a46f8a42b4e32b2f42dfcbcee69a396a4127fc769bf16de0 --source-sha256 <reviewed-candidate-manifest-SHA>`. Root separately authorizes the unused attempt number and retains its directory and receipt. Use Go fixture tests to observe actual CLI exit and both sides' bytes. The verifier joins audited scalar witnesses against its pinned matrix and accepts zero unexpected tests, skips or failures. No raw credentials, paths outside scope, file payloads, SQL/CLI streams or private endpoint values enter evidence.

Proposed cumulative maximum is 180 measured worker minutes and 90 independent reviewer minutes, three compile batches including at most one independent replay, and three fixture campaigns including at most one independent replay. Attempt 1 is the initial candidate. Attempt 2 is available only under a separately released, independently reviewed consolidated repair with the same seeded paths and effect class. Attempt 3 is available only for the independently authorized reviewer after original effects and remaining capacity are recorded. A failed compile still consumes its batch and does not consume a fixture if none started. Broader scope, unplanned runtime or an extra batch requires new authority. On a failure, a read-only diagnostic within 15 measured minutes of the existing worker budget may examine pinned source, original compiler categories/digest, and already retained receipts without rerunning a compiler, tests, subprocess fixtures or Docker. An inadequately diagnosed failure remains UNKNOWN. A completed repair that fails its outcome enrolls actual failure and bounded evidence in the existing CR7 repair controls, followed by an independently reviewed causal chain assessment before dependent implementation. Preserve existing histories, costs, prior effects and UNKNOWNs.

Stop on source or scope drift, invalid attestation, unsafe lock/root behavior, unverifiable result/bytes/delete/cleanup, unexpected fixture or protocol operation, any missing/wrong witness or test, unknown writer, failed check, elapsed cap or capacity exhaustion. Root and the independent reviewer must bind this exact work order, immutable seed, action hashes, candidate harness/fixture design, the reviewed latest integrated baseline, planned counter allocations and machine coverage before any effect. Canonical workspace doctor, trusted and installed pre-dispatch controls, committed BUILD continuity and explicit Root release are mandatory. Before a corrective effort, record the return-time closeability recheck, consolidated defects and independent disposition. Receipt joins and scoped local evidence establish only tested application behavior. Vendor conformance, unsupported substrates, live CVF governance, hosted CI, release and full CR7 closure remain outside this action. No existing R139, R151, R154/RC-01, VN-15, or Facebook/Zalo OA hold is reopened.

## Gate-To-Role Closeability Contract

closeabilityContractVersion: cvf.gate-role-closeability@1.0.0
closeabilityDisposition: CLOSEABLE
returnTimeRecheck: REQUIRED_BEFORE_REPAIR
implementationTopologyPolicy: EXACT_PATHS_WITH_NO_FORESEEABLE_SPLIT
foreseeableFileSplitDisposition: NOT_REQUIRED_UNDER_SIZE_BUDGET

| gateId | mustPassBy | repairOwner | repairPhase | mutationSurface | topology | commitOwner | commitPhase | dependsOn |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| authorization_review | PRE_DISPATCH | orchestrator | PRE_DISPATCH | immutable F04 seed, storage SPEC, isolation and exact fixture scope | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | NONE |
| pre_dispatch_gate | PRE_DISPATCH | orchestrator | PRE_DISPATCH | R165 storage work order, action-specific activation and prerequisite evidence | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | authorization_review |
| dispatch_continuity | IMPLEMENTATION | session-sync-steward | IMPLEMENTATION | CVF_SESSION/handoffs/AGENT_HANDOFF_R165_F04_2026-12-04.md material-SHA marker | EXACT_PATHS | session-sync-steward | DISPATCH_CONTINUITY_COMMIT | pre_dispatch_gate |
| focused_checker_tests | WORKER_RETURN | implementation-worker | WORKER_RETURN | pinned Linux storage tests, real migrate-files CLI and storage protocol fixture | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| adif_integrity | WORKER_RETURN | implementation-worker | WORKER_RETURN | storage bytes, lock and source identity, fixture custody and retained unknowns | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests |
| pre_implementation_autorun | IMPLEMENTATION | implementation-worker | IMPLEMENTATION | seeded CLI and storage path acknowledgment, pinned candidate source and authorized fixture attempt | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| worker_return_fast | WORKER_RETURN | implementation-worker | WORKER_RETURN | storage source diff, CLI matrix, synthetic fixture and cleanup evidence, R165 worker return | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests,adif_integrity,pre_implementation_autorun |
| reviewer_fast | REVIEW | reviewer | REVIEW | independent storage condition, verified remote readback, same-key locking and deletion review | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | worker_return_fast |
| pre_commit | PRE_MATERIAL_COMMIT | reviewer | PRE_MATERIAL_COMMIT | reviewed seeded storage/CLI changes and R165 evidence | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | reviewer_fast |
| terminal_completion_review | POST_MATERIAL | reviewer | POST_MATERIAL | F04 local storage outcome, qualified substrate and assigned CR7 remainder | EXACT_PATHS | commit-steward | CONTINUITY_COMMIT | pre_commit |
| continuity | CONTINUITY_COMMIT | session-sync-steward | CONTINUITY_COMMIT | R165 handoff, state, status and catalog pointers | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | terminal_completion_review |
| committed_range_closure | POST_MATERIAL_CLOSURE | reviewer | POST_MATERIAL_CLOSURE | exact committed R165 seed-to-closure range and F04 bounds | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | continuity |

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
      "decision": "Admit F04 only and preserve every unresolved criterion and hold."
    }
  },
  "phase": "REVIEW",
  "action": {
    "kind": "REVIEW",
    "selected": [
      "F04"
    ],
    "owner": "Independent R2 REVIEWER",
    "output": "docs/reviews/R165_F04_COMMITTED_MATERIAL_READBACK_2026-12-04.md",
    "budgetMinutes": 15,
    "stop": "Stop on material, source, evidence, range, cleanup or continuity mismatch.",
    "next": "Retain scoped F04 outcome and prepare separate R171 fixture-only verification."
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
        "reviewer": "Sol 6.2 High independent R2 REVIEWER",
        "reason": "F04 CLI storage configuration, digest verification and local key locking have no dependency on F01 output projection, credential merge or notification transport.",
        "evidence": [
          {
            "path": "docs/reviews/R165_F04_REPAIR_CRITERIA_INDEPENDENCE_2026-12-04.md",
            "sha256": "037ef0e0b590176424a228584853284af63770b00f08b15d0012097e59d674d2"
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
      ],
      "independence": {
        "reviewer": "Sol 6.2 High independent R2 REVIEWER",
        "reason": "The mounted migration command uses independent synthetic storage credentials and no Settings, ordinary Analyzer, AI catalog, provider requests or F03 fixture effects. Shared build imports are bound by the exact integrated source inventory.",
        "evidence": [
          {
            "path": "docs/reviews/R165_F04_REPAIR_CRITERIA_INDEPENDENCE_2026-12-04.md",
            "sha256": "037ef0e0b590176424a228584853284af63770b00f08b15d0012097e59d674d2"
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
    "trancheSummary": "F04 scoped storage material independently reviewed and committed.",
    "trancheEvidence": [
      {
        "path": "docs/reviews/R165_F04_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md",
        "sha256": "8b95018e4ccd47e1069682adf4dea175bf1288570ef7842834dd071119c05d5e"
      },
      {
        "path": "docs/reviews/R165_F04_COMMITTED_MATERIAL_READBACK_2026-12-04.md",
        "sha256": "4d30b521a7e3b99dd2c1724a5387348f9317036643f9a1b8c0c386ecf622b906"
      }
    ],
    "product": "BLOCKED",
    "productSummary": "F03 remains blocked; F05 through F07 remain open. F04 vendor conformance remains unverified.",
    "acceptance": [],
    "owner": "Root ORCHESTRATOR"
  }
}
```

## Terminal disposition

Scoped local Linux F04 material `ff02f105e27d327f31fc91beccd7a3be9b3a95a5` independently accepted and read back. The second receipt records three matched binary hashes; the earlier worker return incorrectly says two, and remains unchanged. The initial failed attempt and correction, both fixture campaigns and compile batches remain retained. Vendor conformance, other substrates, F03 and F05–F07 remain open.
