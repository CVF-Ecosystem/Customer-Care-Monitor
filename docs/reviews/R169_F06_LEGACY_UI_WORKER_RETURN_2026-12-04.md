# R169 F06 focused legacy API and durable UI worker return

Status: COMPLETE_PENDING_REVIEW
Risk: R2
Worker: Assigned R169 API fixture REPAIR_WORKER
Reviewer: Independent R169 R2 REVIEWER

## Source and custody

Root released the single fixture correction and separately released the native and UI arms from `0294d1f224ef3f7bf9dde241c3621a574e358e30` under ACTIVE packet SHA-256 `051471768f20646e9c75e71274080a1933e44e061a98a5f1f6dc6ee363023bff`. The [457-input candidate](probes/r169_f06_20261204/focused_api_source_pins.json) SHA-256 `c8b04480066f86a5cc986d13ca6f392cac07a153d5d6dca962217c2cfcf4cfda` changes only `backend/api/job_output_schedule_test.go`, raw SHA-256 `df1f16c925fe205e7e09daf669876f57146071ed877fae5af07b9e54512c54bd`, relative to the previously tested integrated inventory `016e4148283c6b228d5fbaad86b9f81f47626cff0eb65f42a108c74ae5ba8970`. The fixture clears both timestamp columns for the exact synthetic tenant and job, checks that both raw fields and the effective value stay absent through the unrelated mounted edit, and requires the held `invalid_output_schedule` reason, nil due time and existing privacy assertions.

## Focused native API result

The [focused API receipt](probes/r169_f06_20261204/focused_api_receipt.json) SHA-256 `ef693a4581a8a1ea14f5bb9c4d17730d4c664d9d91d197c7f1685fe7867720e9` records one offline `./api` compile, exit 0 in 4.297 seconds, and one isolated MySQL/API fixture lasting 13.828 seconds. The native executable SHA-256 was `5beb9ba4e0c32d50ab3cfc50ae564fafe9c5d182ec46a0493d2ef60fae4e379e`. The single anchored `legacy_invalid_schedule_visible` child and its Go parent passed, 2/2 selected nodes. Both runner and container exited 0 with no failures, skips, diagnostics or unexpected nodes. The two parent marker lines arose from normal Go control flow and do not provide new evidence for sibling cases. The receipt records no SMTP or listener markers and zero external requests. All three owned resources were removed and verified absent, protected inventory matched and post-run pins matched.

## Durable offline UI result

The [durable UI receipt](probes/r169_f06_20261204/durable_ui_receipt.json) SHA-256 `2bd76659a1f98a9c43eab964b6de0f9e87fdea7728e76ac78cfc540ad43cb4d9` records all 22 exact Vitest cases passed in 9.640 seconds and one `vue-tsc --noEmit -p tsconfig.app.json` pass in 42.937 seconds. Both phases recorded ordinary terminal exit 0, zero guard denials, zero unclassified guard markers, no diagnostics or timeouts, and owned-process absence. Vitest recorded two default and two verbatim in-memory localhost lookups. The receipt binds the prior integrated native receipt `f20d48d5e99409b01cec865875b9db9a3ac638824972f6ec42e6a67548bccd0d` and the same 153 frontend files from the prior integrated inventory. Frontend files are byte-identical in the 457-input focused API candidate. Post-run pins matched and zero external requests were authorized.

The [owner census](probes/r169_f06_20261204/durable_ui_owner_census.json) SHA-256 `77469ffb6f83d6759716324ba1559517a5d27b2d0673bf3ed05349a2455ee16b` binds the UI receipt and owner, records zero matching processes before and after, and confirms that both phase job-process counts reached zero.

## Retained results and disposition

The prior integrated native receipt remains the source for API 13/15, engine 21/21 and notifications 40/40. Its failed API child and parent remain recorded. The focused recheck supplies subsequent evidence for those two nodes only. The earlier lost UI launch still has a consumed Vitest opportunity and UNKNOWN actual subprocess and typecheck results. Retain all eight prior repair-history entries, prior failures and the independently accepted R172 and R170 scope. This continuation consumed one API compile, one isolated API fixture, one focused Vitest run and one typecheck. Cumulative active worker/reviewer time and billing remain UNKNOWN.

Independent outcome review and Root material disposition remain pending. The evidence concerns the scoped local F06 behavior. Production deployment, live governance, and product-wide acceptance are outside this return.

## Return-Time Closeability Recheck

closeabilityDisposition: CLOSEABLE
outsideAuthorityBlockers: NONE
nextRepairRoute: REVIEWER_LOCAL_REPAIR
workerRedispatchAllowed: NO
