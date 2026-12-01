# R155 workspace baseline worker return

Status: CANDIDATE_PENDING_ROOT_REVIEW
Risk: R2
Worker: Terra 6.1 High IMPLEMENTATION_WORKER
Reviewer: Root independent R2 REVIEWER

## Result and scope

One native public Core 1.4 upgrade completed, with a candidate pre-receipt action assessment for Root. This is not an activation acceptance, doctor PASS, hosted CI, R154 range fix or product/governance claim. R154/RC-01, R151, R139/M3, R150 unknown cleanup and channel parking remain unchanged. Root owns review, final receipt, lifecycle rebind, final doctor and commit. Exact ACTIVE packet raw SHA-256 is `1e754855a4041e643ddb6a13c6f66dbced205dc8830c65781325aa0afd67a33c`; release HEAD `c7dd53537705b7171d62284f523a86a75a99f9a5`.

Changed project manifest pin only to `5e31218cb0942839d075a324f8696e84b004d7ee` and ignored binding `resolvedCoreCommit` accordingly. Policy selects CORE_ONLY / PINNED_CORE, preserving live-evidence and mock restrictions. Native installer replaced inherited gate files and lock; it regenerated the existing workflow with only three pin changes (jobs and arguments unchanged). The generated original bootstrap comment remains as emitted by installer. AGENTS was updated from the marker-checked draft, preserving historic 1.3 version mismatch and project holds; preimage hash `7c0c57a29f28c61057939d9fab7a8bdbb916c0d7ba693ea83e757d51a3a15077` matched before copying. The configured invocation and raw evidence live in `docs/reviews/probes/r155_workspace_baseline_20261201/`. Actual tracked change set is manifest, policy, lock, workflow, AGENTS, inherited files in `scripts/cvf_gates/`, this return and the named new evidence files. No seed, state, product, Core or action receipt was modified by worker.

## Observations and retained evidence

- Pre-change Core HEAD and cached origin/main were the approved full SHA, origin URL matched, clean checkout; the original installed 16-file bundle matched its 1.3 lock. Source mapping independently recomputed 17-file 1.4 pins before mutation. Raw file digests and observations: `worker_prechange_identity.json` and `worker_postchange_identity.json` in the evidence family.
- One `python -B ../.Controlled-Vibe-Framework-CVF/scripts/lib/downstream_governance/cvf_downstream_gate_runner.py install --project-root . --core-root ../.Controlled-Vibe-Framework-CVF --core-commit 5e31218cb0942839d075a324f8696e84b004d7ee --upgrade` returned exit 0 `UPGRADED`, workflow disposition CREATED; output `worker_install_output.txt`. Installed 17-file raw file map and LF bundle match the native lock; target profile `cef123ab02f3c4610e14c8b610ef9f2c00d8312d28ff8b72bd3968cb70d09998`, runner `6b608a8a138f54b5dfc0462f5845fcf6a5bc916270ada5b0bf6d6909a153b3bd`, bundle `234e1cccd3a5f69ce2809a515c802c67825cacefe92435290068b343f14901c3`.
- Native trusted `cvf_workspace_activation.py --project . --core-only` returned exit 2 with identity and `REVIEW_REQUIRED`, absent receipt `ACT_INVALID_INPUT`. Exact stdout/stderr and exit are `native_comparison_stdout.txt`, `native_comparison_stderr.txt`, `native_comparison_exit.json`.
- Configured invocation first stopped before starting the runner: Windows PowerShell `-NoProfile` lacked `Get-FileHash`, exit 3. Original `active_pre_receipt_*` files retained. Root confirmed cause and approved the one same-scope correction to .NET SHA256. Corrected `run_exact_pre_dispatch.ps1` ran exactly once: `active_pre_receipt_corrected_stdout.txt`, `_stderr.txt`, `_exit.json`. The runner exit was 2: INST, CONT, RANGE, APPL and COV PASS; ROUTE NOT_APPLICABLE_WITH_REASON; ACT FAIL for absent receipt. Packet raw SHA before and after was the same exact ACTIVE hash. No full pre-dispatch PASS is claimed.
- The two raw native outputs include the local project path as part of the missing-file error; Root must handle the packet's runtime-path restriction deliberately while preserving exact original evidence. No secrets were included deliberately.

## Remaining work

Root independently reviews exact artifacts and action-independence, records accepted invocation evidence and the CORE_ONLY HELD supplemental row, and writes the actual receipt only after review. Status transitions require a new exact packet binding and review. Root has started the required 1.4 unit suite; no second suite was run by worker. Final doctor/fetch, independent review, final gates and closure remain Root-owned. No provider calls, browser, database, product runtime, network, doctor, commit, push or installer retry by worker.
