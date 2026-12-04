# R172 absolute output target verifier candidate

Disposition: Proposed for independent review. No effect authority follows from this preparation.

`verify_r172.py` uses the reviewed R163 locality and pinned R162 fixture helpers with fresh R172 names and ownership. The intended immutable authority is `CVF_SESSION/authority/CCMAI-RUNTIME-172.json`. The proposed packet is `docs/work_orders/CCMAI_RUNTIME_172_F06_UTC_MILLIS.md` and the proposed SPEC is `docs/specs/CR7_F06_ABSOLUTE_OUTPUT_TARGET_2026-12-04.md`. Root binds the actual R169 disposition, final common source, exact reviewed packet and input pins before releasing any compile or fixture activity.

## Exact fixture contract

Implement `TestR172AbsoluteOutputTargetAcrossMySQLLocations` and the two exact matrix subcases in `backend/api/job_output_absolute_target_test.go`. Mount real API routes in-process through `newR090Rig(t)`, using this fixture's owned handles. Both connections use the same freshly owned `r172worker` and `r172f06` MySQL at `127.0.0.1:3306`, version 8.0.46, using explicit `UTC` and `America/New_York` parser locations. Check the connection metadata and the real DB schema/version. Scope SQL reads and API assertions to the synthetic tenant, job and run. No HTTP listening socket, SMTP session or provider call occurs. Follow the plan in `CR7_F06_ABSOLUTE_OUTPUT_TARGET_2026-12-04.md`, including both .321 DST-overlap instants, frozen prior enrolled due and preservation of legacy nil.

- Emit one `R172-CASE <case> 2` per completed subcase after proving both driver locations and its full native assertions. The count is observed driver locations, not DB connections created by the runtime helper.
- Emit each `R172-WITNESS <name>` in `matrix.json` once after its assertion. `epoch_survives_driver_location` covers stored canonical values after switching; `distinct_overlap_offsets` proves the one-hour absolute difference; `public_views_and_due_utc` covers mounted reads and common MCP projection, preserved secret redaction and actual native due calculation; `rejected_edit_and_mode_clear` covers atomic persistence on success and failure; the two legacy witnesses require nil-epoch behavior until an explicit accepted target change. The two cases can share a single listener-count marker `R172-HTTP-LISTENERS 0` after all tests.
- Use optional `R172-DIAG <case> <fixed-code>` before aborting a named case. Use only matrix names and diagnostic codes. Avoid logging fixture secrets or raw SQL. The verifier retains bounded test file/line coordinates, known outcomes, digests and diagnostic categories. It rejects absent, repeated or malformed scalar witnesses, skipped, unexpected or failed tests, and output matching JWT, DSN, bcrypt or known synthetic-secret shapes. Where a synthetic secret prefix is useful, use `R172Fixture9`. Independently review what the actual fixture emits.

## Reviewed execution proposal

One offline build, `go test -mod=readonly -c -o <owned-bin> ./api`, pinned Go and maximum 180 seconds. One owner-labelled internal Docker bridge, one tmpfs MySQL, and one unprivileged read-only-mounted API test runner in its checked loopback namespace. Both current local image IDs are required and `--pull never` applies. Total 600 native seconds with 240 reserved for cleanup and verified absence, and up to 60 seconds for DB readiness. The API outer deadline is 90 seconds and Go test timeout is 80 seconds. Use an exclusive attempt ordinal and new UUID ownership. No automatic replay. The active packet and separate release govern any rerun and use only actual remaining capacity. This recipe was prepared without compile, test, SQL, Node, Docker or fixture activity.

Generate the full candidate backend source inventory after any separately released R172 source edits from the project root:

```powershell
python -B -c "import subprocess, sys; from pathlib import Path; p=Path('.cvf/runtime/r172-f06-prepare'); data=subprocess.check_output([sys.executable,'-B',str(p/'verify_r172.py'),'--inventory'], timeout=45); (p/'source_pins.json').write_bytes(data)"
```

Exact planned command after independent review and Root release:

```text
python -B .cvf/runtime/r172-f06-prepare/verify_r172.py --attempt <released-ordinal> --tranche CCMAI-RUNTIME-172 --dispatch-commit <released-head> --packet-path docs/work_orders/CCMAI_RUNTIME_172_F06_UTC_MILLIS.md --packet-sha256 <raw-active-sha> --spec-path docs/specs/CR7_F06_ABSOLUTE_OUTPUT_TARGET_2026-12-04.md --spec-sha256 6d213d5777fe48d52326ad997e427d15de42b574348f1701409249942e13949b --seed-sha256 9676eeb083b5e532af00bd76c83bfee98d1a8498cead16d0ef46d138bf96b2f5 --harness-sha256 3a92baa8c7defd3cbae55af32245c037dce97667b70bde807a3183d813a22ea8 --matrix-sha256 5f57861e80ee135bf8f355ce33040efb5483b3faeaed9d67d409446830ae8c26 --source-sha256 <candidate-manifest-sha>
```
