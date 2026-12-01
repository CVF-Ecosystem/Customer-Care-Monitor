# Customer-Care-Monitor workspace baseline

The Owner approved a local public CVF baseline for Customer-Care-Monitor on 2026-12-01. Maintainers need to be able to run the canonical workspace doctor and reproduce the identity of the workspace they checked. The observed doctor result is 27/29, with the sibling checkout at the current public tip, a stale project Core pin, installed profile 1.3 and a missing activation receipt. R155 owns the local development baseline. The status of M1–M5 and repository continuity criterion RC-01 is governed by their existing authorities.

## Workspace baseline criterion

| ID | Acceptance | Evidence and stop condition |
| --- | --- | --- |
| WB-01 | A maintainer can reproduce the canonical local workspace doctor at 29/29 against the clean public origin at `5e31218cb0942839d075a324f8696e84b004d7ee`, the matching project manifest and local binding, and the native Core-sourced profile 1.4 with project CI pins and the reviewed `CORE_ONLY` / `PINNED_CORE` activation assessment for this exact work order. | Retain the full doctor output and exit code, source/module/lock and workflow pins, actual pre-dispatch comparison/invocation evidence, and an independent R2 review of the receipt and action independence. Stop and report the blocker on public tip drift, widened scope, an unresolved gate failure or reliance on held supplemental or product evidence. |

Root owns the checkpoint decision after independently reviewing Terra's implementation and verifying final receipts. The checkpoint answers whether WB-01 passes in this workspace or remains blocked. R151, R139/M3, R150's recorded effects and unknowns, R154/RC-01, Facebook and Zalo OA retain their existing dispositions. The observed doctor result covers local static workspace checks. Hosted CI, runtime AI governance, product acceptance, deployment and publication require their own evidence and authority.
