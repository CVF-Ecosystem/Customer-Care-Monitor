# R171 F03 independent fixture verification outcome

Date: 2026-12-04
Risk: R2
Worker: Assigned test-only VERIFICATION_WORKER
Reviewer: Sol 6.2 High independent R2 REVIEWER
Disposition: ACCEPTED_ONE_SELECTED_FIXTURE_CASE_F03_PRODUCT_BLOCKED

The sole worker material change from release `214a55f12d51c88d89b41a9da91e21443f39ffb6` is the exact reviewed model-only PUT mock insertion. The test matches candidate SHA-256 `a74cb477a2361a27465b3b10a665d6dcd14ea69cb1f65a785a55db5cd3fe0f62`. Its original assertions and unrelated cases are intact. `Settings.vue` matches its unchanged pin `9d99194164cea8810609b717cfa4260fc93bb1a1a4feb88fea7a46ed3b11a544`. The selected test path is clean under `git diff --check`. [One-line change](../../frontend/src/__tests__/ai-settings-binding.spec.ts:187) · [Exact release review](R171_F03_ACTIVE_VERIFY_INDEPENDENT_REVIEW_2026-12-04.md)

I matched command receipt `c2c8e7f7225b374c4570809af6dc02f431499efcc073628587d42469bfd3b69f`, raw output `5b0feec9fe9166dc3443612094a6f7251fdb76954a3615a746fd47b4e28e4cbb`, and worker return `42f2515158777327e87385ebbbb3229649fbc4ff336aa42430f1cbf7aa5d0071`. The receipt records the exact offline command with retries disabled, exit 0 and 56.125 seconds. Verbose output names the expected test as the sole pass, with 17 other cases in the file filtered. The seven cases in the second prior-batch file were outside the invocation. This consumes the one authorized targeted invocation. I performed no rerun or typecheck. [Command receipt](probes/r171_f03_verify_20261204/single_case_receipt.json) · [Original output](probes/r171_f03_verify_20261204/single_case_output.txt) · [Worker return](R171_F03_TEST_FIXTURE_WORKER_RETURN_2026-12-04.md)

The result verifies the custom toggle case when the model-only mock returns the saved custom effective URL. The failed fourth F03 batch and all three prior unmet repairs remain in the record. The separate exact saved-URL product defect, including `https://svc.123/v1`, remains open and F03 stays blocked. Root owns the material commit and terminal readback. [F03 product finding](R167_F03_EXACT_SAVED_URL_STATIC_FINDING_2026-12-04.md)
