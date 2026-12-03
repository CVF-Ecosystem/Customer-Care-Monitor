# R161 F01 independent post-repair review

Status: BLOCKED_WITH_REASON

Risk: R2

Worker: Sol 6.2 Medium backend and Terra 6.1 High frontend REPAIR_WORKER

Reviewer: Sol 6.2 High independent REVIEWER

Release baseline `0d3f22b2ff1df69bad57551e577c90819831119a` and ACTIVE packet SHA-256 `7d5f59d3817cf28a9559844a11c05c892d4ff4dc15c69b09cb87106b9b0af6ad` bind the single consolidated repair. The [worker return](R161_F01_REPAIR_WORKER_RETURN_2026-12-03.md) records the exact candidate and stop. **F01 is implemented with partial verification and remains blocked for acceptance.** The required repaired backend package campaign did not execute.

## Review against the findings

| Finding | Reviewed result |
| --- | --- |
| R1 — Legacy no-output configurations | The shared projection accepts direct and JSON-wrapped `null` as empty, retains direct and wrapped empty arrays, rejects malformed stored objects, and still rejects non-array updates. Regressions compiled. |
| R2 — Unicode spaces and masks | Replacement validation applies `unicode.IsSpace` with the allowed mask-character predicate for both token and password fields. Valid secret bytes are retained unchanged. Regression coverage for both transports compiled. |
| R3 — Type switches | The stored marshaler includes the shared fields and only the selected transport keys. The existing delivery parser still reads both forms. Both switch-direction regression cases compiled. The two scanner exceptions are inline on the two verified invented MCP fixture literals. |
| R4 — Saved versus tested | Mounted regressions confirm a saved Telegram or SMTP configuration displays the saved status without a false Tested badge, and rendered reorder controls preserve IDs and keep actions. Editing can save without a Telegram test. |
| R5 — Stale conflict notice | A mounted 409/reload interaction clears the notice after successful reload and the subsequent edited request uses the refreshed version. The test exercises frontend behavior with a controlled API response. |

Opening a valid saved Telegram output now reveals the inherited create-only helper that says testing is required, even though the keep action disables the Test button and edit save does not require a test. The email edit panel retains a similar create-only instruction to remove email to continue. This is a low-severity frontend copy follow-up, owned by the frontend maintainer. It does not alter the permission to edit, credential handling, or the saved-versus-tested indicators. Any change belongs to separately bounded work.

## Evidence and cumulative use

- [Backend repair receipt](probes/r161_f01_20261203/backend_repair_receipt.json), SHA-256 `9498c80620b3a12d79eb20251d23f0dadd10cb903b2c760d7e1a6f6567810dba`. Independently matched all seven backend source hashes and three Linux binary hashes. The single offline compile exited 0. The owned fixture attempt stopped before readiness and before any test package started. The cleanup-only action removed the recorded database and network IDs. Independent read-only Docker inventory found no matching containers or networks after cleanup. Initial HTTP/MCP/SMTP results apply to the prior source.
- [Frontend repair execution](probes/r161_f01_20261203/frontend_repair_execution.json), SHA-256 `bcab4878d4d3dd64ad3b01a657d8a0ccc382e7d002d67011449960ef3b357bde`. Independently matched four listed source/test hashes and both log hashes. Vitest JSON reports 14/14, zero failed or skipped and exit 0. The single retained typecheck exited 0. The remaining frontend transport, i18n and store files match the previously reviewed candidate bytes.
- Cumulative use is three backend compiles, two integration attempts with one actually executing, five identifiable focused test batches that executed, four frontend typecheck starts with the prior unknown exit retained, and two repair rounds. The two repair workers report wall upper bounds totaling 435.41 seconds within the 45-minute increment. Exact active minutes, earlier assessment time and cumulative billing remain unknown. The repair attempt was consumed at the fixture stop. It supplies no permission to retry.

## Causal assessment and continuation

The backend worker observed Docker rejecting a literal backslash in its Go-template operands for ownership labels. The identity guard stopped before readiness or test processes. Cleanup removed the owned fixture using corrected quoting. I independently reproduced the template parser rejection using a read-only metadata query on the existing local bridge. The same read without a format template returned JSON and exposed `Id`, `Internal`, `Driver`, and `Labels`; a cached image inspection also found the pinned repository digest. The first JSON schema probe looked for `ID`; the corrected probe confirmed `Id`. No fixture or application test ran during this independent check. [Read-only discriminator receipt](probes/r161_f01_20261203/repair_fixture_identity_discriminator.json)

The parser problem is proven. The result of the repaired product on an admitted fixture remains unobserved. Plain JSON metadata verification bypasses the failure mechanism and is suitable for a governed `VERIFY`-only action on the unchanged compiled material. This does not release the action. Root must enroll the failed repair under CR7/F01, pin evidence, and obtain independent review of the exact bounded VERIFY packet and admission.

The finite discriminator is whether valid isolated fixture identity can be verified and all three retained binaries then pass the required regression tests on the same pinned source. Use one newly authorized campaign with one owned internal bridge and one MySQL fixture and a measured ceiling. Preflight JSON key shape without creating resources. Capture newly created IDs, compare Docker names and ownership labels, pinned MySQL configuration reference and image ID, internal bridge and sole network attachment, tmpfs, and absence of host-published ports. Gate a single bounded readiness check before running each retained binary once, sequentially. Verify pre/post source and binary hashes. Use local-only fixture access and loopback SMTP, record zero external effects and clean only matching owned IDs. Stop on the first unexpected identity, failure, timeout or changed hash. No rebuild, source edits or substitute run under VERIFY. Reopen product acceptance only with the required package results and cleanup evidence.

CR7 remains open. F02 demo-data provenance and safe cleanup, F03 provider/destination credential binding, F04 verified storage-copy cleanup, F05 batch result identity, F06 delivery scheduling, and F07 invitation atomicity remain separately governed. F01 product acceptance, runtime CVF governance, hosted CI and deployment are outside the completed evidence.
