# R171 F03 committed fixture material readback

Date: 2026-12-04
Risk: R2
Worker: Assigned test-only VERIFICATION_WORKER
Reviewer: Sol 6.2 High independent R2 REVIEWER
Disposition: COMMITTED_ONE_CASE_FIXTURE_RESULT_ACCEPTED_F03_PRODUCT_BLOCKED

I read back committed material `ac385cb791b080a689f692c72e56834043464daa` against release parent `214a55f12d51c88d89b41a9da91e21443f39ffb6` and baseline seed commit `9581889593c6bdefdc0170888d19aa06e3cdf72b`. The material commit has 14 paths and the baseline-to-material range has 30, all covered by the immutable seed. The sole frontend or backend path in the range is the authorized test. The committed edit is one case-local PUT mock insertion and reproduces the approved raw candidate hash `a74cb477a2361a27465b3b10a665d6dcd14ea69cb1f65a785a55db5cd3fe0f62` in the observed CRLF checkout form. `Settings.vue` is byte-identical between both committed revisions. [Seed](../../CVF_SESSION/authority/CCMAI-RUNTIME-171.json) · [Accepted fixture change](../../frontend/src/__tests__/ai-settings-binding.spec.ts:187)

The committed blobs match the accepted one-case output, command receipt and outcome review hashes. The record preserves one selected pass and 17 same-file cases filtered, with the original fourth full batch and its failed case retained. The return audit remains DIAGNOSTIC_ONLY and all five CR7 historical entries match the baseline. The CLOSED transition may clear the spent registry audit pointer while retaining both audit files and all prior history. The `svc.123` exact saved-URL product issue remains held, and no new implementation or invocation is authorized by this readback. [Outcome review](R171_F03_TEST_FIXTURE_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md) · [Command receipt](probes/r171_f03_verify_20261204/single_case_receipt.json) · [Return audit](probes/r171_f03_verify_20261204/repair_chain_assessment_return.json)
