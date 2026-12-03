# R162 F02 safe demo reset worker return

Status: BLOCKED_WITH_REASON
Risk: R2
Worker: Sol 6.2 Medium backend and Terra 6.1 High frontend
Reviewer: Sol 6.2 High independent reviewer
Self-declared worker-return artifact: yes

## Authority and result

Root released backend implementation at `a4a3bf776b8943da748b77e2ff7d8e9c71e51009` against the ACTIVE work-order SHA-256 `10e0254469fa9dbc6dba1e2f434246a8f8dfb47446ccfbf0d8d2a9c127fc31a7` and the immutable seed at `1370970073d98b1d23b449b46fdc885d16a34ce0`. The exact backend source and frontend repair are awaiting material disposition. Native MySQL returned HTTP 500 during ordinary reset, so the work order's stop rule applies and CR7 F02 remains open. [Work order](../work_orders/CCMAI_RUNTIME_162_F02_DEMO_RESET.md) · [SPEC](../specs/CR7_F02_DEMO_RESET_2026-12-03.md)

## Backend source and native evidence

The source adds a tenant-locked import transaction, per-import witness and SHA-256 row provenance, a no-store status DTO, exact conditional reset, and owned-ID deletion after verification. Job creation and input edits take the tenant lock and validate newly added edges. Legacy edits with an unchanged canonical input set preserve the stored input bytes. The CORS preflight exposes the request header. The candidate leaves the existing intervention engine guard in place with job/channel scopes and checks inbound relationships against the exact manifest.

One offline `go test -c -o <fresh-runtime-bin-dir> ./api ./api/handlers` invocation compiled the Linux amd64 package binaries, exit 0 in 57.485 seconds. `GOOS=linux GOARCH=amd64 CGO_ENABLED=0 GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off` and the exact argv are retained. The candidate's eight backend file hashes match before compilation and after the native campaign. [Compile receipt](probes/r162_f02_20261203/backend_initial_compile_receipt.json)

The isolated campaign used the independently reviewed harness SHA-256 `acfc1dfa3edf26a2a3a5091c5d6e220ccca0548389280a189553fd5c3a7b6139`. Both Docker override variables were unset. The selected daemon was `desktop-linux` at `npipe:////./pipe/dockerDesktopLinuxEngine`. The runner validated the pinned MySQL and runner images, exact owned IDs, the internal bridge, DB tmpfs, zero port publication and the two read-only mounted binaries. The harness issued two serial package runs and exited 1 after 74.640 seconds. Cleanup confirmed both owned container/network IDs and unique ownership label absent. Source and binary postchecks passed. There were zero provider calls and zero outbound notification effects. [Exact harness bytes](probes/r162_f02_20261203/backend_initial_harness.py.txt) · [Native receipt](probes/r162_f02_20261203/backend_initial_native_receipt.json)

| Exact package run | Top-level pass | Exit | Skips |
| --- | ---: | ---: | ---: |
| API CORS | 1 of 1 | 0 | 0 |
| HTTP handlers | 8 of 14 | 1 | 0 |

The handlers ran native DDL checks on the initialized fixture. They confirmed InnoDB, the five expected restrictive parent foreign keys, the leading index columns, and matching collation for channel IDs and the consumer's `conversations.channel_id`. Observed passes included legacy/corrupt manifest handling, canonical JSON precision, three R018 fixture/sync regressions, both existing import confidence/time regressions and the F01 output test. Subcases passed for changed and missing owned rows, foreign-tenant child identity, active sync/run state, extra message/result/snapshot/case, and exact scoped intervention execution conflict. The import rollback subcases reached the injected insert/settings failures and verified rollback.

The six failing top-level groups were mixed-data reset, inbound conflicts, import race and stale witness, job input and run reservation, writer lock ordering, and native rollback. Otherwise-valid reset returned HTTP 500 with the static `reset_demo_data_failed` code. Plain and collation-equivalent legacy input edges and the delivery manifest JSON edge also returned that code where HTTP 409 was expected. Reset-first cases timed out waiting for the first DELETE and the two reset rollback injections were not reached. These observations narrow the first common failure to verification before deletion. The native JSON edge SQL or its collation metadata query is a hypothesis. Native driver detail was suppressed and the exact statement/error remains unverified. One channel-owned child fixture also failed before reset, with its exact cause unknown. This run provides no successful reset, stale A/B replacement proof, complete mixed-data preservation proof or reset-trigger rollback proof. [Sanitized assertions and raw-log hash references](probes/r162_f02_20261203/backend_initial_test_summary.txt)

The initial handler coverage did not reach both channel-create/import barrier subcases because their containing test stopped earlier. The mixed-data logger observation includes a functioning ordinary SQL trace and a sealed synthetic settings marker. Its final absence assertion was not reached. The product GORM credential/provenance paths continue to use discard logging.

## Frontend evidence

The first grouped Vitest batch reported 30/31 passed, zero skips and exit 1. The consolidated frontend repair addressed a real cancel snapshot guard gap and a DOM-presence test issue. The final grouped batch passed 34/34 with zero skips and exit 0 in 18.610 seconds. One `vue-tsc` typecheck exited 0 in 48.234 seconds. The receipts bind the five exact frontend/docs files. Independent feedback identifies a separate low-severity same-tenant Escape/backdrop dismissal path that can suppress a completion notice while the server witness remains tied to the operation. [Initial execution receipt](probes/r162_f02_20261203/frontend_first_vitest_receipt.json) · [Initial test log](probes/r162_f02_20261203/frontend_first_vitest.log) · [Final execution receipt](probes/r162_f02_20261203/frontend_repair_execution.json)

## Cumulative accounting

| Packet ceiling | Observed use |
| --- | --- |
| Two offline backend compile invocations | One worker invocation, exit 0, two package binaries. |
| Three fixture campaigns including reviewer replay | One initial native campaign with two serial package runs, exit 1. Cleanup verified. Zero reviewer replays. |
| Three focused frontend batches and three frontend typechecks including reviewer verification | Two grouped batches, exits 1 then 0. One typecheck, exit 0. |
| One initial candidate and up to one consolidated repair | Frontend used the consolidated repair. Backend initial candidate stopped at its first campaign. |
| 60 backend and 40 frontend measured worker minutes, 100 pooled | Release commit time `14:38:11Z` to backend native completion `14:59:24Z` gives a 21m13s conservative elapsed bound through the execution. Frontend’s recorded first and repair wall bounds sum to 419.332 seconds. Exact active worker minutes and billing are unknown. |

Two historical R116 test calls in `backend/api/handlers/intervention_waitdata_executor_r116_test.go` explicitly send witness-less DELETE requests and assert the old HTTP 409. The reviewed F02 contract rejects missing or malformed witnesses with HTTP 400 before mutation. The historical file is outside the R162 seed and was left untouched, with a separately owned test-only follow-up. The current R162 native test provided a valid witness for an intersecting execution and observed the scoped `intervention_history_in_use` code.

## Return-time closeability recheck

closeabilityDisposition: UNCLOSEABLE_PACKET_CONTRADICTION
outsideAuthorityBlockers: Native F02 acceptance failed and the work order requires stop on unexpected failure. The exact late inbound native SQL failure and the independent test fixture failure remain unclassified.
nextRepairRoute: CONSOLIDATED_ORCHESTRATOR_AMENDMENT
workerRedispatchAllowed: NO

Root owns the review and the next bounded action. A finite discriminator should isolate the precise failing inbound stage in an owned fixture and retain only a safe native error number or typed reason, then distinguish that cause from the child fixture's separate failure. This return authorizes no action. Workers made no commits.
