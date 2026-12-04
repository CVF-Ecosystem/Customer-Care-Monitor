# R165 F04 committed material readback

Date: 2026-12-04
Risk: R2
Worker: Assigned storage and native fixture IMPLEMENTATION_WORKER
Reviewer: Sol 6.2 High independent R2 REVIEWER
Disposition: COMMITTED_MATERIAL_MATCHES_INDEPENDENT_ACCEPTANCE

I verified material commit `ff02f105e27d327f31fc91beccd7a3be9b3a95a5` against its parent and source release `ac868aca901a1f5d59c050998c27186bedb11936` and against base `5c3cc11446f9b932ed65f6ee5a023953912b32ea`. The material commit changes 27 paths, including 12 seeded worker paths. The base-to-material range has 46 paths, all within seed authority. The seed bytes match their original commit. The range preserves the coverage registry and does not change frontend paths. R165 remains in committed REVIEW_PENDING at this material checkpoint. [Outcome review](R165_F04_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md) · [Authority seed](../../CVF_SESSION/authority/CCMAI-RUNTIME-165.json)

I matched all 297 committed source inputs to the candidate source inventory. Of these, 294 committed blobs match raw candidate bytes. `backend/go.mod`, `backend/go.sum`, and `docs/guide/s3-storage.md` differ only by Git line-ending conversion. The committed receipt and manifest text reproduces both attempt receipts and the accepted manifest at their retained CRLF archive hashes. Attempt 1 remains failed. Attempt 2 preserves the six CLI witnesses, 21 storage and 25 CLI passing nodes, all three binary pins, and confirmed cleanup. The worker return's count wording refers to both binary pins, while the receipt and independent review confirm three binary artifacts. [Failed receipt](probes/r165_f04_20261204/worker_attempt_01_receipt.json) · [Passing receipt](probes/r165_f04_20261204/worker_attempt_02_receipt.json) · [Source inventory](probes/r165_f04_20261204/worker_attempt_02_source_pins.json)

The material product paths passed Git's whitespace check. The complete material commit has one carriage return flagged as trailing whitespace at the added F04 review index row. That documentation line ending has no source or evidence content effect. The reviewed result remains limited to the local Linux substrate and controlled S3 protocol. Vendor, non-Linux, deployment and live governance claims remain unverified, F03 remains held, and this readback grants no replay or terminal closure. I performed no native execution.
