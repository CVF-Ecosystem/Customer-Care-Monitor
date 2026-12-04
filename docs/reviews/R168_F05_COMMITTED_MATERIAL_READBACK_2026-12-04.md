# R168 F05 committed material readback

Risk: R2
Worker: Assigned F05 parser and native fixture IMPLEMENTATION_WORKER
Reviewer: Sol 6.2 High independent R2 REVIEWER
Disposition: PASS for committed scoped local F05 material. Terminal action is separately reviewed.

Read back material `20be12a26d5989fecee0e5ba91faffecc4c19bcf`, its direct parent `ff2a197ec59c5d50234d42fc69408e6f87ba6975`, and the parent seed commit `5c2fb8f55fb55410fe1a0202ab7855facb2aff06`. The material delta contains 37 paths. The seed-to-material range contains 55 paths and no deletion. All belong to the immutable grant. The authority file's LF Git blob is identical at seed and material, and its raw checkout digest remains `8001ef38ca4ed044556078da70c127d5307043a47954e9f64de3aad91ba323d2`.

The product source delta contains exactly the nine authorized backend paths. All nine changed blobs match the accepted raw candidate pins. Independently streamed and compared all 297 committed backend inputs with the checkout and manifest `d9690dd8a4dfcd3820d2f175420f94138fa3586b64c4945cf235be06e57860fc`. Two inherited inputs use Git LF normalization and match their raw checkout versions after line-ending conversion. Both native receipts and corresponding manifests retain their exact checkout bytes after Git LF normalization. The [outcome review](./R168_F05_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md) and bound pending-review replay are exact committed blobs. The first failure remains retained alongside the accepted second attempt.

The lock-pinned local `pr-ci` gate passed the exact seed-to-material range. INST, CONT, RANGE, ROLE, CLAIM and COV passed. APPL and ROUTE were explicitly N/A under the pending-review work-order state. `git diff --check` on the material range flagged three carriage-return endings in generated `docs/INDEX.md` entries, with no source or evidence findings. Those index endings are assigned to continuity cleanup in the terminal change. This preserves the historical material-range check result.

The committed claim covers only local ordinary Analyzer result identity with synthetic isolated application fixtures. Current F03 product hold and other parked checkpoints remain. F06 and F07 still have separate acceptance. This readback granted and consumed zero native effects and records no FREEZE conclusion.
