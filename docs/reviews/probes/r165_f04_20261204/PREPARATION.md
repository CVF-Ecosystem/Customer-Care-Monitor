# R165 exact native verification draft

This ignored preparation has no execution authority. The independent reviewer must bind the exact script, matrix, source, candidate fixture and effect budget. Root must restore the parked SPEC to its canonical path, provide an exact ACTIVE work order, activate committed BUILD continuity and release the specific attempt. The script checks the canonical packet, SPEC and seed bytes and starts no Go or Docker command when those prerequisites are absent.

From the project root, generate a source inventory only after the authorized worker edits are ready. This command reads workspace source paths. Use Python's stdout bytes directly to retain the manifest with the intended UTF-8 encoding.

```powershell
$f04 = '.cvf/runtime/r165-f04-prepare'
python -B -c "import subprocess, sys; from pathlib import Path; p=Path('.cvf/runtime/r165-f04-prepare'); Path(p/'source_pins.json').write_bytes(subprocess.check_output([sys.executable,'-B',str(p/'verify_f04.py'),'--inventory'], timeout=45))"
Get-FileHash "$f04/verify_f04.py", "$f04/cli_matrix.json", "$f04/source_pins.json"
```

The independently approved copy of the following execution action uses the actual reviewed lower-case hashes and authorized attempt. An existing attempt directory stops reuse. Candidate, consolidated repair and reviewer replay have separate numbered directories and carried-forward quotas.

```powershell
python -B .cvf/runtime/r165-f04-prepare/verify_f04.py --attempt <1|2|3> --dispatch-commit <release-head> --packet-sha256 <exact-ACTIVE-hash> --harness-sha256 <verify_f04.py-hash> --matrix-sha256 <cli_matrix.json-hash> --source-sha256 <source_pins.json-hash>
```

The one offline Go compile batch has two subprocesses under a shared 300s deadline. The first builds the real backend command entry. The second builds exactly `storage.test` and `cli.test`; this produces three artifacts total. Output is never executed without the exact admitted isolated runner. The verifier records up to 20 allowlisted compiler diagnostics per invocation with source-relative file, line, column and category. Full stream hashes and partial artifact names retain what happened after a failure without exposing raw output.

The fixture is one internal-only bridge, one fresh MySQL 8.0.46 process, and two serial, nonroot, read-only Linux runners in that database network namespace. Only the CLI runner receives a disposable `TEST_DB_DSN` plus `CCMAI_R165_CLI_BINARY=/tests/ccma-f04`. The reviewed Go tests own the single loopback S3 endpoint/runs and their local synthetic data. Both test runners mount the same hash-verified binaries read-only and have only a container tmpfs working area. No mounted host credential files, external endpoints, Docker pull, or published ports. A monotonic 900s native deadline includes a reserved 300s cleanup allowance. Owner/ID-verified cleanup and protected Docker inventory digest comparisons are required on every executed attempt.

Fixture stdout records use direct exact lines without logger prefixes. The verifier validates exact test and subcase starts/passes and rejects every skip, failure, malformed witness or unexpected effect record.

- `R165-CLI <subcase> <main-starts> <writer-starts> <remote-PUT-attempts> <remote-DELETE-attempts> <canonical-source-deletes>` once per passed subcase, using independently checked observed counts. A failed conditional attempt still counts as a PUT request. Temporary-path cleanup is outside the canonical-source delete counter. Require actual exits, operation-specific bounded CLI classifications, readback bytes and no mutation according to the reviewed source. Only the Go source reviewer can verify the instrumented counts and oracle placement.
- `R165-LISTENERS cli 1 1` and `R165-CHILDREN cli 2` once, with actual maximum concurrent resources tracked. The ordinary writer helper must be invoked by the reviewed CLI test and must not match the parent runner's anchored regex.
- Six `R165-WITNESS <label>` records from the matrix. This includes zero canonical writes or source removal without the attestation, actual conditional PUT/412 and GET, and same-byte replacement retention with changed inode. Use `-attest-conditional-create` only with `-tenant` and upward apply. Negative flag cases and preview remain controlled.
- The storage runner emits only `R165-LOCK up_down_and_ordinary_share_lock` among these effect records. Its shared storage-root witness uses the same full tenant key across both directions and ordinary Put/Delete. In `migration_lock`, an actual upward CLI holds that key while an actual downward `-down -apply` process proves bounded contention. The separate `ordinary_writer_lock` case exercises the normal writer against the same lock. Neither case relies on a delay or permits writer re-entry. Neither runner invokes the existing ambient external S3 integration test.

All Go test source stays with the later separately authorized implementation worker. Potential execution uncertainty remains for native prestart Docker metadata formatting, bind execute permissions under the chosen nonroot UID, and product fixture behavior until the released campaign actually runs. The controlled minio-go/loopback wire test can prove local conditional behavior and exact readback. It cannot prove external vendor capability, filesystem behaviors outside the tested substrate, or live CVF governance.
