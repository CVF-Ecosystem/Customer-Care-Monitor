# R161 F01 independent implementation review

Status: CHANGES_REQUIRED

Risk: R2

Worker: Sol 6.2 Medium backend and Terra 6.1 High frontend IMPLEMENTATION_WORKER

Reviewer: Independent REVIEWER, Sol 6.2 High, separate from both implementation workers.

Baseline: `4d1ba54292ad8d1f40f6e4572bb0165bd7f9d869`. Candidate: exact worktree source listed below. This review used the active R161 work order, immutable authority and F01 SPEC. The project remained at BUILD during the review. The resumed workspace doctor reported 29/29 checks passed and the Core HEAD and `origin/main` both resolved to `5e31218cb0942839d075a324f8696e84b004d7ee`.

## Findings

| ID | Impact and source observation | Repair and verification |
| --- | --- | --- |
| F01-R1 | **Blocking, legacy compatibility.** `readStoredJobOutputs` requires the stored form to begin with `[` after unwrapping (`backend/notifications/job_outputs.go:88,143`). The earlier create route persisted the raw JSON value, including JSON `null` when supplied, and the unchanged dispatcher parses direct and once-wrapped JSON `null` as an empty output list (`backend/notifications/delivery_manifest.go:36`). One such legacy row can now make every job in its tenant unavailable in HTTP and MCP lists. | Project existing empty values in both legacy encodings as `"[]"`; keep malformed configurations and explicitly non-array updates rejected. Exercise the legacy null values and empty arrays through the public projection. |
| F01-R2 | **Blocking, credential validation.** `backend/notifications/job_outputs.go:228` considers a replacement blank only if it contains exclusively a short ASCII whitespace set or selected mask characters. Other whitespace, including Unicode spaces and mixed whitespace/mask values, passes and can be stored as a required credential. | Apply the full whitespace test alongside the mask characters. Verify both credential types reject blank/masked values and retain the exact bytes of valid replacement values. |
| F01-R3 | **Blocking, storage contract.** `storedJobOutput` embeds the shared `OutputConfig` with unconditional JSON fields (`backend/notifications/job_outputs.go:22,176`; `backend/notifications/dispatcher.go:16`). A type switch removes the old secret value, while the old type's fields remain present as empty keys. The SPEC requires removing the old type's internal fields entirely. | Encode only the chosen type's configuration fields, preserving the existing dispatcher decoder. Verify both switch directions and raw JSON key absence. |
| F01-R4 | **Frontend correctness.** `frontend/src/components/JobWizard/StepOutput.vue:260` marks every saved output as test-passed on hydration, including email. The user has evidence of saved configuration at that point. The badge says the destination was tested. | Hydrate the saved-credentials status separately from test success and verify opening a saved output produces only the intended indicators. |
| F01-R5 | **Frontend correctness.** The conflict button calls `load` on `frontend/src/views/Jobs/JobEdit.vue:51`. A successful load replaces the version and form, while `saveError` and `saveConflict` remain true (`:115–145`). The screen continues to request a reload after obtaining the current version. | Reset stale save feedback when reload succeeds. Exercise a 409, retry through the UI, then verify the alert clears and a subsequent changed-output save uses the refreshed version. |

The F01 frontend test changes the component array directly to verify reorder serialization (`frontend/src/__tests__/job-outputs.spec.ts:42`). It does not exercise the rendered move buttons or the conflict-reload flow. A focused rerun should cover these controls after repair.

## Retained evidence

- Backend receipt `docs/reviews/probes/r161_f01_20261203/backend_test_receipt.json`, SHA-256 `a6e6c562caffc9f4c324c2a614a5e87ebe01b15e4c274fa1b9be1a4a58b599b8`. All seven listed worktree file hashes and all three retained test binary and log hashes matched. The receipt records two compiles, one isolated MySQL campaign, all three focused test groups passing, zero skips and synthetic SMTP tests confirming credential-to-output order on fresh runs and unchanged manifest identity. The receipt defers fixture cleanup to Root. The active handoff subsequently records Root's cleanup.
- Source review confirmed credential-field projection through HTTP and MCP, default nested model serialization suppression, position-derived per-job legacy IDs, version validation under the row lock, rollback of invalid mixed updates and suppression of interpolated SQL on credential writes. The tested SMTP path exercises fresh manifests. A historical manifest retry after changing credentials or order remains outside the acceptance contract.
- The early frontend worker runs and cache predate a separately retained final-content verification from Root. The later receipt `docs/reviews/probes/r161_f01_20261203/frontend_test_receipt.json` has SHA-256 `233d0888a8ccfaeba82690da05c2726e52ea9d1673e09939515a583a296d2b40`. All seven source and test hashes match the reviewed worktree. The raw Vitest JSON SHA-256 matches the receipt, records 12 passed, zero failed or skipped, and covers `job-outputs.spec.ts` and `jobs-screens.spec.ts`. Root records exit 0 for Vitest and for `vue-tsc -b frontend/tsconfig.json --force` on this candidate. This review made no new test, provider, browser or database calls.

## Repair budget review

The worker return accounts for four identifiable focused batches of six, one of two isolated integration campaigns, two backend test-binary compile invocations against a one-invocation build cap, and three frontend typecheck starts against a one-invocation cap. Both backend compiles and two frontend typechecks have confirmed exit 0. The second worker typecheck exit is unknown. The preliminary backend recipient-set correction and frontend reorder adjustment stay in the history. Exact active worker assessment against the 120-minute limit is unknown. The return-time closeability check confirms a role and path are available. The original compile and typecheck caps have been exceeded, so Root must resolve the overage and explicitly bound any further verification before dispatch.

Recommended repair packet for Root decision. Batch F01-R1 through F01-R5 in one repair with up to 45 measured minutes for the increment, one offline backend compile, one frontend typecheck and two focused batches. Run the three backend package binaries in one owned isolated MySQL/SMTP campaign and run the two frontend suites in one invocation on the same final source. Retain cumulative totals at maximum authorized use of six focused batches, two integration campaigns, three backend compile invocations and four frontend typecheck starts. Preserve the earlier unknowns and record new exits and elapsed time independently. Stop on a failed final check, unexpected fixture identity or exhausted increment, preserve the result, and return to independent review. A completed repair that misses its declared outcome triggers the repair-controls history and causal audit before any dependent implementation.

## Reviewed source hashes (SHA-256)

| Path | SHA-256 |
| --- | --- |
| `backend/api/handlers/jobs.go` | `34d78a7a1aa20ba7b8ada88304c11d56ac59e277450b0eb96104dace7986774b` |
| `backend/api/handlers/job_outputs_test.go` | `0c2324c0317ab16ca191ffe9267c72f6b38deec2975a0aa4e3f30228942f1ca2` |
| `backend/db/models/job.go` | `7bd1c569a524580c128375dcc982f05f68fc9fc99deb2d03523122569f5e3be6` |
| `backend/mcp/handlers.go` | `8b0e68d35b713fc15a6f47546702df7bfae7cbbdd7a3c284da80df1ba1e8e138` |
| `backend/mcp/job_outputs_test.go` | `1e80436ee30f76f4ab760913f409d24581817a1697cc4132e6d387fe8ceb0f44` |
| `backend/notifications/job_outputs.go` | `aa100e4af65aa7db4aef13b046582e4162617aa7a2ed24cc2bb943d8ee321940` |
| `backend/notifications/job_outputs_test.go` | `6cb2b06f75b74f850c6eb110d1d4167e11d1e2515775a0a6c7abb741a7e1606e` |
| `frontend/src/__tests__/job-outputs.spec.ts` | `9f4af04ef2efd8fa33c1f55c081d52f767d7642858d6b701399f1a9e4ced3e6d` |
| `frontend/src/components/JobWizard/StepOutput.vue` | `7ec6ac1a5370f3fb2431b3cae3ab31b2c0e235ec30441f709f44173c2ffa523e` |
| `frontend/src/i18n/en.ts` | `f532326d94e323827fe5e0e819da6419aec52d76596583837565f6a1b3215740` |
| `frontend/src/i18n/vi.ts` | `f36b28db5ad412b59315c5bca6dc5269e3082c2115d7b30d8228ea790ea3ad11` |
| `frontend/src/stores/jobs.ts` | `3ec630313c848c10f96da1f52105a6ca2243faf4316698aebba17a47286ba176` |
| `frontend/src/views/Jobs/JobEdit.vue` | `b0d90cd201f99268fbb25a6cee1ea4298726e1d87c729a0eb04bf7d0fb918d55` |

Root owns the repair decision and return-time closeability recheck. R161 F01 stays open until the findings and verification are resolved. F02–F07 remain separately owned. Review scope is application credential handling with synthetic fixtures. Runtime CVF governance, hosted CI and product readiness were outside this review.
