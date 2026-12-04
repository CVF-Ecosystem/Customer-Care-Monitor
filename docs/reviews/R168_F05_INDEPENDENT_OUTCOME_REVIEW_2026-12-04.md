# R168 F05 independent outcome review

Risk: R2
Worker: Assigned F05 parser and native fixture IMPLEMENTATION_WORKER
Reviewer: Sol 6.2 High independent R2 REVIEWER
Disposition: PASS — scoped local F05 material; Root owns material commit and terminal disposition.

Reviewed the nine material paths against the immutable seed at `5c2fb8f55fb55410fe1a0202ab7855facb2aff06` and the released action at `ff2a197ec59c5d50234d42fc69408e6f87ba6975`. Recomputed all 297 current source hashes. The baseline comparison yields the nine seed-authorized backend paths. The attempt 1 to attempt 2 comparison yields only `backend/engine/analyzer_result_identity_db_test.go`, SHA-256 `8885d4929bc02c37074a559bd8da81dd63d21d1bff905727c541672d5d8631f9`. The attempt 2 manifest is `d9690dd8a4dfcd3820d2f175420f94138fa3586b64c4945cf235be06e57860fc`. The reviewed consolidated return is [R168 worker return](./R168_F05_RESULT_IDENTITY_WORKER_RETURN_2026-12-04.md), SHA-256 `e6cf1909e090180293b85c1137de2fbdfd7340eca846fc98f873a2db50a3f7c3`.

## Material behavior

- The Analyzer derives expected IDs and ordinal positions from the inputs and snapshots it actually prepares. Before any member write, the returned payload must have the expected count and ordered identities. The parser reads decoded top-level key tokens before typed unmarshalling, rejects duplicate and case-alias spellings, and returns fixed diagnostics with ordinal positions. A model value cannot select a different prepared snapshot.
- Single-object and singleton-array paths preserve omitted-ID compatibility and reject invalid explicit identity. Multi-member identity rejection occurs after returned-response usage accounting and before the first evaluation or snapshot INSERT. Success still runs per-member semantic validation and the existing publish and cancellation fences. The retained concurrency, cancellation, backoff and snapshot regressions passed. Synthetic helper edits supply actual IDs to previously positive batch results and preserve their other assertions.
- Actual fixture assertions compare distinct typed PASS scores and reviews, empty-tag SKIP summaries, raw identities and linked snapshots with different content digests. Independent GORM create observers count attempted result/snapshot writes. Stored ledger queries check actual response token counts, local price estimate and attribution. The retry case checks exact eligibility and a subsequent no-work result, with zero sends.
- The bound SDK case uses the existing settings writer, then verifies committed same-revision configuration before ordinary Analyzer invocation. The loopback sink checks actual path, authority, synthetic credential, configured model and input order. Both valid and late-invalid responses reach the application in the final attempt. The F03 bound-provider reader and transport are inherited dependencies. F05 changes the Analyzer result boundary and does not reach the held F03 browser Settings path or the F01 projection, merge or delivery paths.

## Retained attempts

| Attempt | Offline compile | Native campaign | Exact native outcomes | Receipt SHA-256 |
| --- | --- | --- | --- | --- |
| 1 | Exit 0, 6.234s | 23.609s | AI 2/2, engine 81/84, zero skips. Two SDK subcases stopped at the fixture setup assertion and their parent failed. 28 effect rows, 30 responses and seven witnesses. | `c9fb63f07794eef81fa3bebd384c44edc1fde06244dd8bee6f5c9011480904b5` |
| 2 | Exit 0, 4.063s | 24.062s | AI 2/2, engine 84/84, zero failures, skips or unexpected nodes. Both runner exits 0. | `5c5ae7fe8509c3d22e641e3ae8f4542fad56e1dbac79e5129ad4fe637a5f5b5e` |

Independently compared each archive with the original attempt receipt byte for byte and recomputed both binary hashes for each attempt. In attempt 2 the actual passed names equal all 18 top-level tests and their subcases in the pinned matrix. The 30 effect rows match one for one. Summed in matrix order, they show 32 application responses, 32 usage rows, 15 persisted evaluations, 15 snapshots, zero rejected publication attempts, two loopback SDK requests and zero notification attempts. Eight witnesses match and the sink report is one listener, peak one and two requests. The SDK negative case adds one actual response and usage row with zero publications.

Each attempt used a fresh owner-labelled internal Docker network, one no-pull tmpfs MySQL and two nonroot read-only runners, with zero published host ports. All four resource names and IDs were confirmed absent by the verifier. Both receipts report matching protected inventories and source post-pins. Two offline compiles and two native campaigns are consumed. The pre-reservation mistyped matrix argument consumed no compile or fixture. Actual aggregate worker active and billing time remain UNKNOWN. The first failed setup is retained with its [independent correction review](./R168_F05_ATTEMPT_01_AND_FIXTURE_REPAIR_INDEPENDENT_REVIEW_2026-12-04.md).

The accepted claim is scoped local ordinary Analyzer result identity. Historical stored associations, live provider behavior, AI quality, live CVF governance, hosted CI and deployment were outside the observed evidence. F03 product remains held on `svc.123`. F06 and F07 remain separate criteria and full CR7 acceptance is open. The reviewer ran no new tests or fixtures. Root material commit, committed readback, and terminal review remain pending.
