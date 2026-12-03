# R162 F02 independent SPEC and proposed seed review

Status: ACCEPTED_FOR_SEED_PREPARATION

Risk: R2

Worker: Root ORCHESTRATOR / WORK_ORDER_AUTHOR, Sol 6.2 Medium backend and Terra 6.1 High frontend

Reviewer: Sol 6.2 High independent REVIEWER

I accept the [exact F02 SPEC](../specs/CR7_F02_DEMO_RESET_2026-12-03.md) at raw SHA-256 `6015e90e54e3c36d9c8e286c3ff6a9073b4b9afeb71ece5b826c8c45d3988f82` and the proposed implementation surface for seed preparation. The [draft work order](../work_orders/CCMAI_RUNTIME_162_F02_DEMO_RESET.md) at raw SHA-256 `24c7719735da3197046d94968da688ef6d06737df4b650e6094dedc5c1e72b33` has the corresponding two-package compile budget and complete role-to-gate graph. The pinned graph validator reported zero violations when evaluating the draft body with `DISPATCH_READY` status in memory. The on-disk work order remained DRAFT, without execution authority.

## Product and safety review

- **Exact reset and lifecycle.** A server-owned manifest for the seven importer-owned tables supplies exact ID, parent and content checks. One Tenant transaction protects manifest publication and reset. An opaque strong `If-Match` witness binds deletion to the confirmed import even if another import replaces it. Capture the witness and workspace generation when the modal opens. The old A retry after B reimport must conflict and preserve B. Repeat reset with no current batch remains a no-op. Reject duplicate field-lines as well as comma lists, weak and wildcard header forms on an active import. CORS keeps its existing header support and gains `If-Match` without changing route RBAC. The status DTO provides no manifest, record IDs or digests.
- **Deletion bounds and schema.** Historical MySQL fixture output records five conventional foreign keys without an explicit cascade policy. This cannot establish current DDL. The exact owned native fixture must establish InnoDB, applicable indexes and delete rules before deletion tests. Lock and validate the complete target and inbound edges before the first delete. Filter reads of incoming edges by the parent IDs first so a physically present child with the wrong tenant still blocks. Delete child-first by exact IDs and tenant, check every affected count, preserve unrelated settings and activity history, and roll back on mismatches. The SQL logger must suppress values in the bounded transaction. Fixture failure triggers belong outside the request transaction and require normal foreign-key enforcement. [Historical DDL](probes/r061_independent_positive.jsonl)
- **Concurrency and compatibility.** Existing job admission locks Job before inserting a running row, ordinary result publication locks Conversation then JobRun, sync publication holds the Channel ownership lock, and notification delivery freezes Job then Run before a send. Reset's Tenant→Job→Channel→Conversation→JobRun order lets it fence the relevant existing writers without holding locks across external operations. The coverage must use real job reservation without launching the analyzer, the sync fence, both reset/job-write lock orders, and scoped intervention checks. Existing `GuardWaitDataLineage` with exact job/channel arguments can be reused, augmented by the scoped soft-edge inventory. This preserves unrelated intervention activity without weakening the guard. Changing or adding an input edge validates the channel under the same Tenant transaction, while an identically resubmitted legacy dangling list allows an unrelated job edit. When such a list is unchanged, retain its stored bytes and avoid making it a new write dependency. Independent ordinary channel creation stays outside the reset set and must be preserved, including import overlap. Native fixture evidence is still pending. Direct SQL, mixed binaries and concurrent special synthetic CLI or offline prune maintenance remain excluded writer classes.

## Exact product and test paths

- `backend/api/handlers/demo.go`, `backend/api/handlers/demo_provenance.go`, `backend/api/handlers/demo_test.go`, `backend/api/handlers/demo_reset_contract_test.go`
- `backend/api/handlers/jobs.go`, `backend/api/handlers/job_outputs_test.go`
- `backend/api/router.go`, `backend/api/router_cors_test.go`
- `frontend/src/views/Dashboard.vue`, `frontend/src/i18n/vi.ts`, `frontend/src/i18n/en.ts`, `frontend/src/__tests__/dashboard-demo-reset.spec.ts`, `docs/admin/demo-data.md`

The 13 proposed paths suffice for the documented design. The two router paths are required for the new browser precondition. Preserve existing F01 output transaction and credential tests. No current finding requires modifying the engine, notifier, DB model or migration for this design. Stop the dependent action if exact DDL, a writer fence, the bounded inbound scan or the targeted intervention guard cannot meet the recorded premise. Any newly needed path requires a reviewed authority decision before editing it.

Seed preparation may proceed, with the exact accepted spec pinned and the reviewer record discoverable. Before BUILD, independently check the committed immutable seed, final ACTIVE work order, fixture prerequisites and exact action activation. No sources, tests, fixture, provider or external operation ran in this review.
