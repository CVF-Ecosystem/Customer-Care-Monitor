# R169 F06 integration preparation (read-only)

Status: DESIGN note only. No source, fixture, runtime or authority effect. R168 material commit `20be12a26d5989fecee0e5ba91faffecc4c19bcf` matches all 448 combined compiler and UI input pins. Draft SPEC and 26-path seed remain subject to independent review and current-disposition readback before R169 authority. F03 `svc.123` product issue remains blocked. R171 settled its mock case.

## Proposed nonoverlapping ownership

- **Durable delivery worker (8 paths):** `backend/db/models/notification_delivery.go`, `backend/notifications/delivery_attempt.go`, `backend/notifications/delivery_manifest.go`, `backend/notifications/dispatcher.go`, `backend/notifications/output_schedule.go`, `backend/notifications/scheduled_delivery.go`, `backend/notifications/scheduled_delivery_test.go`, `backend/notifications/dispatcher_delivery_test.go`. Owns additive versioned receipt/manifest data, stable-output identity and claim/cancel/transport interfaces, due/catch-up semantics, and bounded existing SMTP fixture instrumentation. Existing delivery attempt logic currently treats `failed` as claimable; isolate new version rules and retain legacy semantics. Existing manifest currently freezes on send and uses prior keying: do not silently reinterpret legacy rows.
- **Backend integration worker (8 paths):** `backend/api/handlers/jobs.go`, `backend/api/handlers/tenants.go`, `backend/engine/analyzer.go`, `backend/engine/analyzer_incremental.go`, `backend/engine/scheduler.go`, `backend/engine/scheduled_delivery_test.go`, `backend/api/job_output_schedule_test.go`, `backend/go.mod`. Owns typed schedule create/update and workspace-zone projection, transaction enrollment wiring, scheduler lifecycle and integration tests. `go.mod` may only move already-pinned cron requirement indirect→direct if required. Analyzer finalization currently calls immediate `sendJobNotifications` from a terminal tail; replace only admitted F06 flow after atomic enrollment while retaining F05 identity checks, run ownership/cancellation and existing failure boundaries. Resolve finalizer transaction and package import shape with durable worker before either implements cross-package calls; avoid import cycles and nested/reentrant transactions.
- **Frontend worker (10 paths):** `frontend/src/components/JobWizard/StepOutputSchedule.vue`, `frontend/src/views/Jobs/JobCreate.vue`, `frontend/src/views/Jobs/JobEdit.vue`, `frontend/src/stores/jobs.ts`, `frontend/src/utils/outputSchedule.ts`, `frontend/src/i18n/en.ts`, `frontend/src/i18n/vi.ts`, `frontend/src/__tests__/job-output-schedule.spec.ts`, `frontend/src/__tests__/job-outputs.spec.ts`, `frontend/src/__tests__/jobs-screens.spec.ts`. Owns workspace-zone consumption, safe wall-time conversion, schedule editing and focused UI cases. Existing Create and Edit already marshal output fields; shared analysis picker must retain its existing behavior. Keep existing tests and assertions when adapting zone read.

No worker shares a source file. Agree exact exported function signatures and transaction ownership first: backend integration calls enrollment using its existing checked job/run transaction; durable package supplies due calculation/enrollment, post-commit instant claim and bounded startup sweep interfaces without claiming delivery during a transaction. Backend integration supplies tenant response zone and schedule validation contract; frontend consumes the agreed shape and error/unavailable states. Synthetic fixture worker responsibilities remain with owners of their respective test paths, and the campaign verifier/counters require independent candidate review before any attempt.

## Proposed exported contracts for the three workers

The durable worker owns these contracts in `backend/notifications`. Backend integration is the caller. References to `*gorm.DB` distinguish the caller's existing transaction `tx` from the ordinary connection `db`. Keep the package dependency `api/handlers` and `engine` → `notifications` → `db/models`; the durable package receives typed inputs and has no dependency on engine, handlers or HTTP. Names are pinned for cross-worker implementation once independently reviewed.

```go
type OutputSchedule struct {
	Mode string
	At   *time.Time
	Cron string
}

type DeliveryRunKey struct {
	TenantID string
	JobID    string
	RunID    string
}

type RunEnrollment struct {
	State        DeliveryState // none, pending or held at enrollment
	ScheduleMode string
	ManifestHash string       // versioned durable enrollment identity, empty for none
}

type DeliveryState string
type DeliveryReason string

type RunDeliveryState struct {
	State  DeliveryState  `json:"state"`
	DueAt  *time.Time     `json:"due_at,omitempty"`
	Reason DeliveryReason `json:"reason,omitempty"`
}

type DueSweep struct {
	Now       time.Time
	StartedAt time.Time
	Limit     int
}

func ValidateOutputSchedule(schedule OutputSchedule) (OutputSchedule, error)
func ReadOutputTimezone(ctx context.Context, db *gorm.DB, tenantID string) (*time.Location, error)
func (schedule OutputSchedule) DueAt(finishedAt time.Time, zone *time.Location) (time.Time, error)

func EnrollFinalizedRun(tx *gorm.DB, current models.Job, terminal models.JobRun) (RunEnrollment, error)
func VerifyRunEnrollment(tx *gorm.DB, key DeliveryRunKey, expected RunEnrollment) (bool, error)
func CancelPendingForJobEdit(tx *gorm.DB, before, after models.Job, at time.Time) error
func CancelPendingForRunRemoval(tx *gorm.DB, tenantID, jobID string, runIDs []string, reason DeliveryReason, at time.Time) error

func (d *Dispatcher) SendDueRun(ctx context.Context, db *gorm.DB, key DeliveryRunKey, now time.Time) error
func (d *Dispatcher) SweepDue(ctx context.Context, db *gorm.DB, sweep DueSweep) error
func ListDeliveryStates(ctx context.Context, db *gorm.DB, tenantID, jobID string, runIDs []string) (map[string]RunDeliveryState, error)
```

`ValidateOutputSchedule` normalizes the complete tuple, checks mode and companion fields and parses the five-field expression with the pinned parser. `DueAt` uses the actual persisted finish time and explicit validated zone, permits an exact matching minute, and rejects a valid parse with no discoverable next time. A disabled schedule has no due instant. Check discoverability at validation time for a submitted cron expression and again from the committed finish at enrollment. A present malformed zone, the special process-local `Local` value, and a query failure never become the default. `ReadOutputTimezone` works with an existing transaction as well as an ordinary connection. It returns the Vietnam default only on the missing row case, `ErrInvalidOutputTimezone` for an unreadable configured zone name, and `ErrOutputScheduleUnavailable` for failed reads. Tuple or cron validation returns `ErrInvalidOutputSchedule` and existing handlers map that to bounded `invalid_output_schedule`.

`EnrollFinalizedRun` is the seam after terminal/result checks in the locked finalizer. The input `current` is the fully loaded, tenant-scoped job from inside the job lock. `terminal` carries this exact run's validated final status and persisted UTC millisecond finish. The helper checks that scope and captures the durable result IDs that rendering expects. It returns `none` for no deliverable work or an intentional disable, `held` with a durable bounded reason for a known invalid legacy schedule/configuration or zone, or `pending` with an immutable enrollment digest. A DB read/write error rolls back the caller's terminal, checkpoint and enrollment transaction. The helper reads and writes only through `tx` and performs no notification transport.

The engine keeps the existing `finalizeOrdinaryRun(... ) error` interface for current ownership and early-error callers. Add a private result-bearing finalizer for the Analyzer call site. On ambiguous commit the engine takes the same Job → Run locks and verifies the intended persisted terminal fields and any analysis checkpoint, then calls `VerifyRunEnrollment` with the expected disposition/digest. That helper checks exact versioned manifest integrity and the full expected receipt inventory, or exact absence for `none`. A verified prior commit may return the original enrollment without repeating writes. Partial/mismatching evidence leaves delivery held. Both helpers return bounded errors and never initiate transport. A fresh instant fast path calls `SendDueRun` only when the returned and verified enrollment is pending/instant for this run, never on a stale job value. Preserve the existing `sendJobNotifications` observer contract for retained tests, wrapping only its real F06 dispatch target.

`SendDueRun` and `SweepDue` own their short DB claim transactions and join the same per-output conditional claim path. The single-run path can only claim a new versioned instant output for its exact run key. The sweep queries due IDs with the limit, then checks scope, due, status, identity and captured results again under the locks. `StartedAt` is fixed for that scheduler instance and `Now` is observed once per tick. A previously overdue pending row or a recently persisted, conclusively unsent terminal attempt can enter the startup cohort only when it predates the fixed startup cutoff and the durable catch-up flag is still unused. A successful new normal claim after startup does not spend the next startup allowance. A failed current-process attempt cannot use that same process's fixed cutoff. Spend the catch-up flag atomically at claim. Legacy, unknown, stale sending or missing/ambiguous acceptance never claim. After known committed claim send with that claim's captured recipient/template/results and current admissible credential, then finish the existing attempt ID without recreating a missing row. Scheduled worker startup and shutdown are asynchronous and bounded by the existing scheduler lifecycle.

## Lock sequence and edit data ownership

Take the existing optional demo/tenant guard first where the route already uses it, then lock the tenant-scoped Job, then each affected JobRun by stable order, then versioned manifest/receipt rows by stable run and output order, then scoped captured results when needed. Finalization, claim, cancellation and reconciliation follow this order. The existing legacy receipt-first helper stays out of scheduled paths. Do not nest its transaction or use the ordinary connection while `tx` holds these locks. Update or recover durable state under a fresh transaction after transport returns; never hold locks during SMTP/Telegram actions. Scope must survive each refetch. No new quota or approval is delegated by these signatures.

`UpdateJob` continues to distinguish field presence using its existing `map[string]json.RawMessage`. Decode schedule fields strictly from `raw`, separately from analysis schedule. On create, use `CreateJobRequest.OutputAt` with the existing RFC3339 decoding and validate the complete tuple before write. On edit, copy the locked `current` job to an `after` value, merge explicit fields, preserve omitted compatible fields and allow canonical `null` to clear `output_at` and `""` to clear `output_cron`. On an explicit mode switch, clear incompatible omitted fields before complete tuple validation. Skip schedule rewrite and validation for unrelated edits of legacy rows when none of the three schedule fields were provided. Use SQL nullable updates when clearing the persisted pointer; do not call `Updates(after)` with zero-value skipping.

For `outputs` omitted, `after.Outputs` and `after.OutputsVersion` remain the exact stored values and neither goes through public readback or JSON re-encoding. If `outputs` is present, invoke `notifications.MergeJobOutputs(current, inputOutputsVersion, rawOutputs)` under the job lock, then put its returned stored JSON string and one fresh revision in `after` and the update map. That string is already marshaled into the on-disk format; do not `json.Marshal` it again. Pass only these complete internal before/after jobs to cancellation, after successful validation and version check and before the same transaction commits. Never decode public projection data for the comparison. Existing output IDs, `secret_action`, unchanged secret handling and `409 job_outputs_conflict` remain authoritative. Disable (job inactive, mode none), remove, changed recipient or changed render template cancel only scheduled unclaimed or conclusively unsent rows, with distinct fixed reasons. An ordinary timing-only edit retains due instants. `CancelPendingForRunRemoval` uses explicit run IDs after their parent locks. An empty slice is a no-op. Deletion and clear paths pass `job_deleted` or `results_removed`; missing captured results also fail the claim recheck. No disable/re-enable or A→B→A edit reactivates an already cancelled receipt.

## Public tenant and pending-state projection

`GET /api/v1/tenants/:tenantId` adds only `output_timezone` on that membership-scoped detail DTO. Use a local detail response embedding the existing `TenantResponse` plus `OutputTimezone *string` tagged `json:"output_timezone"`. It is a validated IANA name or `null` when unavailable. Existing tenant list and settings-role contracts stay untouched. The jobs store may expose `fetchOutputTimezone(tenantId): Promise<string | null>` and the form uses this one field; no settings fetch. Modes with no wall-time input need no browser-zone synthesis. An unavailable value prevents a new browser-local scheduled time; an unchanged stored time survives an unrelated edit.

`ListJobRuns` first retrieves up to 50 runs within the existing tenant/job scope. Pass only those job run IDs and the original tenant/job scope to `ListDeliveryStates`. It queries only scheduled manifests/receipts and returns a map keyed by scoped run ID. Keep the array and existing run fields. The handler appends only optional `delivery: {state, due_at?, reason?}` via a local DTO for each new enrollment. A legacy or unenrolled run has no `delivery` property. An unavailable query returns a bounded `job_runs_unavailable` error rather than a false empty or sent state. Do not expose result IDs, output IDs, data captures, raw errors, attempt identifiers, render payload or credentials.

Use the fixed projection states `pending`, `sending`, `sent`, `cancelled`, `held`, `unknown`. `pending` requires an eligible queued or known-unsent retryable output. Only `pending` includes the earliest next due instant in UTC. `sent` requires every output's accepted durable receipt. Mixed results use the conservative priority `unknown`, `sending`, `held`, `pending`, `cancelled`, with `sent` only for the complete case. For equal priority choose a stable output-key order for selecting a fixed reason. Held includes invalid legacy enrollment, permanently unclaimable outcomes and exhausted known-unsent catch-up. A non-accepted mixed run cannot be marked sent. A distinct stored reason allowlist prevents forwarding the contents of `SafeError`.

## Interface ordering and review hazards

1. Inspect final R168 commit and re-inventory tests/imports before naming exact interfaces. Specify schema migration defaults and stable ID/output version mapping first, with legacy receipt version untouched and no backfill. Confirm SQL lock order job → run → manifest/receipt → captured results across update, clear/delete, finalization and claim; defer network until known committed claim.
2. Set the terminal/enrollment contract next: deliverable partial versus no-work/error/cancel, current job/schedule under lock, exact result capture and rollback/ambiguous-commit readback. Do not use stale job copy or start a second transaction under an already held lock. Integrate instant and scheduled work through one durable claim path; startup cutoff and catch-up flag distinguish known-unsent from unknown/sending without automatic retries on recurring ticks.
3. Agree one membership-scoped tenant response with valid zone or bounded unavailable indicator; never assume settings read permission. Both frontend and API must use the same schedule tuple semantics: omitted versus explicit clear, valid custom cron preservation and invalid legacy edits. Browser-local time, DST gaps/overlaps and exact boundary handling must follow the existing SPEC, not browser zone assumptions.
4. Verify edit/claim winner cases: disable/remove/recipient/template change before claim cancels only affected unclaimed obligations; claim-before-edit uses captured destination; timing edits preserve existing due, no A→B→A reactivation. Credential rotation/reorder uses F01 stable identity and version controls. Old receipt failure status alone cannot prove pre-accept and must never gain a new retry without the typed evidence the SPEC names.
5. The existing local SMTP helper and F01 delivery regression are reused rather than adding a production sender. Keep fixtures scoped to the reviewed matrix and observe actual accept versus ambiguous transport, zero external recipients, exact attempts and cleanup. Recheck scheduler startup/drain behavior, unknown terminal writes and marker-only reconciliation; no full product, vendor or live governance inference follows.
