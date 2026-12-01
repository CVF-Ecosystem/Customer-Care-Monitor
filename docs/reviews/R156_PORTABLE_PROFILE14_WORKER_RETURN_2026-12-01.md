# R156 portable profile 1.4 worker return

Status: CANDIDATE_PENDING_ROOT_REVIEW
Risk: R2
Worker: Terra 6.1 High IMPLEMENTATION_WORKER
Reviewer: Root independent R2 REVIEWER

The approved two-file compatibility patch was applied once. The project-owned portable gate now accepts explicit profile 1.4 with its pinned status grammar; unsupported profile 1.5 remains rejected. This is a scoped source/test return, not independent acceptance, WB-01 closure, hosted CI or live governance proof.

The worker rehydrated BUILD/R156 at release commit `72fff4c5953adbe93fa646082a8428af4c890173`, acknowledged the active packet raw SHA-256 `c9801957d4dab5242b9aa3296a3610d75b0574e53d79f8499a351e142ff3ade3`, verified the seed matched its `3a675d70547fcc338bf01e835de628042a0a1d8b` committed blob, confirmed restored profile 1.4 lock pins and observed the exact R156/WB-01 action binding in the receipt. Root reported the exact native pre-dispatch was admitted and passed.

The owner-approved patch raw SHA-256 `9d752a295368689f0241a7788f7bd8ae4958965fb648b6847cc057bead633006` passed `git apply --check` and was applied without repair. Only `scripts/cvf_downstream_gate.py` and `scripts/tests/test_cvf_downstream_gate_profile_compatibility.py` changed under worker source scope. The retained diff adds `cvf.downstreamGateProfile@1.4.0` to the explicit compatible set, tests 1.4 with its exact pinned grammar and changes the unknown-future negative to 1.5. Other R155 working changes are pre-existing restored material, held by Root.

`python -B -m unittest discover -s scripts/tests -p "test_cvf_downstream_gate_profile_compatibility.py"` exited 0: 46 tests passed, including positive 1.4 and negative 1.5, in 1.261 seconds. Output: `docs/reviews/probes/r156_portable_profile14_20261201/focused_tests.txt`. Root started the full portable suite on stable worker sources; its result is pending and not claimed here. Root owns portable preflight after catalog regeneration, independent review, final status, receipt, doctor and commit. R154/RC-01, R151, R139/M3, R150 cleanup UNKNOWN and channel parking remain held. No installer, provider, browser, network, doctor, Git stage/commit or retry by this worker.
