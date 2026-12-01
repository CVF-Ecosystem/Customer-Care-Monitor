# R156 portable profile 1.4 compatibility

Status: COMPLETE_PENDING_REVIEW
workOrderStatusGrammar: cvf.workOrderStatusGrammar@1.0.0
Tranche: CCMAI-RUNTIME-156
Authority: `CVF_SESSION/authority/CCMAI-RUNTIME-156.json`
Risk: R2
Worker: Terra 6.1 IMPLEMENTATION_WORKER
Reviewer: Root independent R2 REVIEWER, separate from Terra's implementation
Commit steward: Root

## Outcome and authority

Complete the portable compatibility check needed for the existing WB-01 workspace baseline. R155 recorded official public doctor exit 0 at 29/29 and 130/130 gate units. Its portable preflight returned 6/7 because the project-owned checker retains an allowlist ending at profile 1.3. That is the only repair target. The Owner approved the exact two-file patch in `.cvf/runtime/r155-portable-profile14-fix/compatibility.patch`, raw SHA-256 `9d752a295368689f0241a7788f7bd8ae4958965fb648b6847cc057bead633006`. Preserve R155's result, original failure, raw evidence and separate review before judging R156.

Root owns admission, exact R155 payload custody, continuity, review and commits. Terra may modify only `scripts/cvf_downstream_gate.py` and `scripts/tests/test_cvf_downstream_gate_profile_compatibility.py`. Root records any review or return artifacts accepting actual Terra observations. Any active tranche path authority needed to carry the restored R155 payload must be granted separately to Root, limited to the exact previously authorized R155 paths and reviewed raw bytes. That custody grant does not enter the worker's scope. Implementation needs committed BUILD release and exact native activation.

## Dispatch baseline and payload custody

1. Before changing the worktree, Root verifies and retains a raw, complete backup of the pending R155 payload, including tracked/untracked files and ignored machine binding needed for exact reconstruction. Record its provenance, complete file and SHA-256 inventory, before-state status, any omissions, and verified restoration instructions. Use the specifically approved custody route to admit R156 from the clean commit `c7dd53537705b7171d62284f523a86a75a99f9a5` with the original installed 1.3 state. Stop on backup, HEAD, scope, mode or hash drift. Do not treat post-restore R155 continuity files as authoritative over the committed R156 transition.
2. Commit the immutable R156 seed first and keep it as the tranche-authority ancestor. Reuse the approved WB criterion and authority registry. Before material work, obtain exact R2 review of the proposed DISPATCH_READY bytes and positive original-profile pre-dispatch checks using profile `41a99910a57a5d2131f16f83d72e38e07991bf0c4f833601e668fea548a7d2e6`, runner `0447c57657ff0616f2b9c16b901fb96cb4381022acdfc7f198e1512e6c182a49`, and bundle `b047fac687337aa83e8d17608c4a0712ea728eca24c02a66a8805690b3516ee3`. Synchronize the status and record and commit the admitted dispatch and BUILD continuity. Terra rehydrates and acknowledges the exact ACTIVE material SHA before worker edits.
3. Root restores the verified pending R155 1.4 payload using the retained bytes and records each match and any deliberately superseded continuity file. Core remains `5e31218cb0942839d075a324f8696e84b004d7ee`; the restored 17-file bundle pins are profile `cef123ab02f3c4610e14c8b610ef9f2c00d8312d28ff8b72bd3968cb70d09998`, runner `6b608a8a138f54b5dfc0462f5845fcf6a5bc916270ada5b0bf6d6909a153b3bd`, and bundle `234e1cccd3a5f69ce2809a515c802c67825cacefe92435290068b343f14901c3`. Preserve the R155 receipt and accepted evidence. If 1.4 requires activation admission for the new action, Root records and reviews actual exact R156 action evidence and verifies the resulting receipt before releasing worker effects. The R155 action binding never authorizes R156. Do not ignore an ACT failure or assume that the existing R155 binding proves R156. Changes in packet bytes require renewed action evidence and review wherever that action remains in the receipt.

## Exact repair and acceptance

Terra receives at most 45 active minutes for one exact two-file application and local verification, with no retry after a source, scope or patch drift. Apply the reviewed patch only when its input and scope are exact. The production change admits only profile 1.4 alongside the already supported ids. The regression test proves profile 1.4 executes the exact pinned status grammar, and the future-profile control still refuses unsupported 1.5. Preserve fail-closed behavior for unknown profiles, malformed locks, unsupported status or mismatched grammar. Keep the failed R155 portable result and the original installation and verification effects in the evidence ledger.

Run the focused compatibility test file and required full portable gate unittest discovery with `python -B`. Check the exact diff and real portable preflight on the resulting restored 1.4 candidate. Use the pinned 1.4 runner for the applicable exact-packet worker-return, reviewer-fast and pre-commit checkpoints. Report actual commands, counts, exits and limitations to Root. Root retains return material in `docs/reviews/R156_PORTABLE_PROFILE14_WORKER_RETURN_2026-12-01.md` and `docs/reviews/probes/r156_portable_profile14_20261201/`, independently checks the exact approved changes, and reruns the necessary checks on final bytes. Acceptance requires no new portable suite failures, positive and negative compatibility coverage, portable preflight 7/7 on the final scoped candidate, valid continuity and retained known holds. This packet grants no reinstall, doctor or network use by Terra, new Core or supplemental changes, product process, providers, browser, database, credentials, publication, merge or deployment. Any additional public freshness run needs separate scoped authority and is never inferred by this packet.

WB-01 remains pending until Root independently accepts both the R155 baseline and this specific repaired portable check with enough evidence to close their defined scope. R154/RC-01 remains blocked on the raw PR range, R151 and R139/M3 remain held, R150 effects/cleanup UNKNOWN stay recorded, R152 remains historical DRAFT and Facebook/Zalo OA remain parked. The repair adds no authority to any of those artifacts or to product, hosted CI, deployment, release or runtime AI-governance claims.

## Gate-To-Role Closeability Contract

closeabilityContractVersion: cvf.gate-role-closeability@1.0.0
closeabilityDisposition: CLOSEABLE
returnTimeRecheck: REQUIRED_BEFORE_REPAIR
implementationTopologyPolicy: EXACT_PATHS_WITH_NO_FORESEEABLE_SPLIT
foreseeableFileSplitDisposition: NOT_REQUIRED_UNDER_SIZE_BUDGET

| gateId | mustPassBy | repairOwner | repairPhase | mutationSurface | topology | commitOwner | commitPhase | dependsOn |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| authorization_review | PRE_DISPATCH | orchestrator | PRE_DISPATCH | committed R156 seed, exact WB-01 authority, approved patch and raw R155 custody inventory | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | NONE |
| pre_dispatch_gate | PRE_DISPATCH | orchestrator | PRE_DISPATCH | exact R156 packet and coverage on clean installed 1.3 baseline | EXACT_PATHS | commit-steward | DISPATCH_COMMIT | authorization_review |
| dispatch_continuity | IMPLEMENTATION | session-sync-steward | IMPLEMENTATION | CVF_SESSION/handoffs/AGENT_HANDOFF_R156_PORTABLE_PROFILE14_COMPATIBILITY_2026-12-01.md material-SHA marker | EXACT_PATHS | session-sync-steward | DISPATCH_CONTINUITY_COMMIT | pre_dispatch_gate |
| focused_checker_tests | WORKER_RETURN | implementation-worker | WORKER_RETURN | scripts/cvf_downstream_gate.py and scripts/tests/test_cvf_downstream_gate_profile_compatibility.py | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| adif_integrity | WORKER_RETURN | implementation-worker | WORKER_RETURN | actual defect evidence, exact approved candidate diff and unchanged grammar behavior | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests |
| pre_implementation_autorun | IMPLEMENTATION | implementation-worker | IMPLEMENTATION | role continuity and read-only verification of Root-restored 1.4 payload and exact activation admission | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | dispatch_continuity |
| worker_return_fast | WORKER_RETURN | implementation-worker | WORKER_RETURN | exact two-file change, local compatibility tests and observed portable gate output | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | focused_checker_tests,adif_integrity,pre_implementation_autorun |
| reviewer_fast | REVIEW | reviewer | REVIEW | independent review of exact patch, precise restored R155 set, native admission and actual results | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | worker_return_fast |
| pre_commit | PRE_MATERIAL_COMMIT | reviewer | PRE_MATERIAL_COMMIT | final exact WB scope, portable preflight and published artifact boundary | EXACT_PATHS | commit-steward | MATERIAL_COMMIT | reviewer_fast |
| terminal_completion_review | POST_MATERIAL | reviewer | POST_MATERIAL | local WB-01 compatibility decision and independently verified R155 inheritance | EXACT_PATHS | commit-steward | CONTINUITY_COMMIT | pre_commit |
| continuity | CONTINUITY_COMMIT | session-sync-steward | CONTINUITY_COMMIT | status, handoff, memory, index and continuity synchronization | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | terminal_completion_review |
| committed_range_closure | POST_MATERIAL_CLOSURE | reviewer | POST_MATERIAL_CLOSURE | exact R156 local material range and separately accounted R155 payload and obligations | EXACT_PATHS | session-sync-steward | CONTINUITY_COMMIT | continuity |

## Complete workspace baseline coverage

```cvf-milestone-coverage-json
{
  "schemaVersion": "cvf.milestoneCoverage@1.0.0",
  "authority": {
    "path": "docs/reviews/planning/CCMA_WORKSPACE_BASELINE_2026-12-01.md",
    "heading": "## Workspace baseline criterion",
    "sha256": "57beed47bf8902599f14e0d79fa122d53ad2b1d03ec8e2a4598b868371107fd5"
  },
  "milestone": {
    "id": "WB",
    "consumer": "Customer-Care-Monitor Owner and next workspace maintainer",
    "outcome": "Reproduce the local public CVF workspace doctor's full result against the exact authorized pinned baseline",
    "checkpoint": {
      "trigger": "Retained R155 exact doctor result, verified payload restoration, final portable preflight and independent R2 review of the two-file R156 patch",
      "owner": "Root ORCHESTRATOR and independent R2 REVIEWER",
      "decision": "Accept the portable compatibility contribution to the existing local WB-01 criterion when exact evidence and scoped gates pass, or retain an explicit blocked disposition"
    }
  },
  "phase": "DISPATCH",
  "action": {
    "kind": "IMPLEMENT",
    "selected": ["WB-01"],
    "owner": "Terra 6.1 IMPLEMENTATION_WORKER",
    "output": "docs/reviews/R156_PORTABLE_PROFILE14_WORKER_RETURN_2026-12-01.md",
    "budgetMinutes": 45,
    "stop": "Stop on failed backup or exact pin check, widened effects, mismatched patch, unresolved 1.4 action admission, unexpected compatibility failure or the elapsed cap",
    "next": "Return the exact two-file compatibility change and actual scoped outcomes to Root for independent review and WB-01 disposition"
  },
  "rows": [
    {
      "id": "WB-01",
      "state": "BLOCKED",
      "gap": "The retained public doctor passed 29 of 29 and gate units passed 130 of 130, but portable preflight is 6 of 7 because the project's explicit compatibility allowlist lacks installed profile 1.4",
      "owner": "Root ORCHESTRATOR with Terra 6.1 implementation worker",
      "destination": "Exact reviewed two-file patch, verified restored R155 evidence and compatible portable preflight on the pinned 1.4 baseline",
      "evidence": []
    }
  ],
  "supportingWork": [],
  "conclusions": {
    "tranche": "PENDING",
    "trancheSummary": "R156 portable compatibility awaits exact admission, implementation and independent review of the local result",
    "trancheEvidence": [],
    "product": "PENDING",
    "productSummary": "Product milestones, live CVF governance and hosted release evidence remain outside the WB-01 checkpoint",
    "acceptance": [],
    "owner": "Root decides the R156 compatibility contribution and the Owner retains product and release decisions"
  }
}
```
