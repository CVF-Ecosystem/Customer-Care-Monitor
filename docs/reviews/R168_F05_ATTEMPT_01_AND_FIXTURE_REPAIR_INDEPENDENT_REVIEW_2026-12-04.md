# R168 F05 attempt 1 and consolidated fixture correction review

Date: 2026-12-04
Risk: R2
Worker: Assigned F05 parser and native fixture IMPLEMENTATION_WORKER
Reviewer: Sol 6.2 High independent R2 REVIEWER
Disposition: ATTEMPT_1_FAILED_FIXTURE_CORRECTION_ACCEPTED_FOR_EXACT_ATTEMPT_2_RELEASE_DECISION

Attempt 1 receipt SHA-256 `c9fb63f07794eef81fa3bebd384c44edc1fde06244dd8bee6f5c9011480904b5` matches the local receipt. The offline compile passed, both AI tests passed, and 81 of 84 engine nodes passed with zero skips. Both SDK subcases stopped at the same setup assertion before an SDK request was observed. The parent and its final sink report failed with them. Twenty-eight effect rows recorded 30 provider-interface responses, and seven other witnesses appeared. Four owned resources were absent after cleanup, protected inventory matched, and post-pins passed. One compile batch and one campaign were consumed. Root recorded the preceding mistaken matrix argument, which the verifier rejects before attempt reservation and effects. [Attempt 1 receipt](probes/r168_f05_20261204/worker_attempt_01_receipt.json)

The failing predicate expected `BatchMode` and `BatchSize` in the successful return of `aisettings.Save`. The existing transaction writes those fields, while its returned `Snapshot` literal omits them. Even successful Save therefore fails that part of the predicate. The retained assertion location does not identify the rest of the predicate's runtime values. The earlier static candidate review missed this fixture mismatch. The correction keeps the Save checks for effective base, model, ready state and nonempty revision. It separately reads the durable snapshot and checks tenant/provider/endpoint/model, the same revision and ready state, and true/2 batch settings. Starting from false/1 proves the batch settings changed while preserving two seeded conversations. The actual bound SDK and SQL oracles remain required. [Save and read contract](../../backend/aisettings/configuration.go:239) · [Corrected fixture](../../backend/engine/analyzer_result_identity_db_test.go:656)

The exact corrected fixture SHA-256 `8885d4929bc02c37074a559bd8da81dd63d21d1bff905727c541672d5d8631f9` reverses in two fixture-only hunks to original fixture `f65d86432426e547049e25f1434a6067115cc8c52f86ad616912975d32fc3e7d`. Replacing the sole manifest entry recovers the attempt 1 manifest byte-for-byte. All 297 current pins match `d9690dd8a4dfcd3820d2f175420f94138fa3586b64c4945cf235be06e57860fc`, the verifier and matrix are unchanged, and attempt 2 output and ordinal reservation were absent during review. Root owns the explicit distinct attempt release. The initial candidate failure remains retained and the correction's outcome remains pending. [Work order](../work_orders/CCMAI_RUNTIME_168_F05_RESULT_IDENTITY.md)

## Return-time closeability recheck

closeabilityDisposition: CLOSEABLE
outsideAuthorityBlockers: NONE
nextRepairRoute: REVIEWER_LOCAL_REPAIR
workerRedispatchAllowed: NO

The scoped fixture correction is independently reviewed. No native invocation occurred during this review.
