# R161 F01 independent committed closure readback

Status: COMMITTED_SCOPE_VERIFIED

Risk: R2

Worker: Root CLOSER / COMMIT_STEWARD

Reviewer: Sol 6.2 High independent REVIEWER

The scoped R161 closure commit is `b2d8b28730021c4a25aa987a667c8f1a071568a8`. Its parent is the independently accepted material commit `59ab03fad8e72a0db65a93861bcbb1a996e73dff`. There are no backend or frontend changes in this split. The CLOSED packet, pinned activation, FROZEN tranche and scoped `MET/FULL_FLOW_VERIFIED` CR7/F01 evidence are present in the closure commit. The prior `UNMET/UNPROVED` repair remains in history.

| Checked local committed range | Pinned profile `pr-ci` | Legacy preflight |
| --- | --- | --- |
| R161 authority seed `08158eab75bab0c41a883885ce6e727f45fb2519` → closure `b2d8b287` | PASS, 133 changed candidates. Log SHA-256 `089abbb31c35b5a1b5af8018960ec61c7571f3084d15062c6941b1993fff0388`. | PASS 7/7. |
| Material `59ab03fa` → closure `b2d8b287` | PASS, 34 changed candidates. Log SHA-256 `799d7c0af858b422fc7aa2193d920463ee6f3b296ccf6d70798fab9b34dc5156`. | PASS 7/7. |
| Broader `origin/main` `f7405c470207dc0d3be64e6eca79b7050d3f79d8` → closure `b2d8b287` | COV failed at `docs/work_orders/CCMAI_RUNTIME_150_A1_A2_WINDOWS_VERIFY.md` with `COV_REPAIR_ACTION_MISMATCH`, outside this R161 range. Log SHA-256 `6af13c1e57164ca08092f881ea9b39c6bad7c6b5284cb7fc8c94226e1b987fe0`. | PASS 7/7. |

Each legacy preflight emitted the same output, SHA-256 `2a371fc4403f6ede1f5374aa47e39d14cc3a3a092113367f8d1637976c630ab1`. The passing profile runs evaluated INST, CONT, RANGE, ROLE, CLAIM and COV. APPL and ROUTE were explicitly inapplicable. The exact CLOSED activation replay separately evaluated ACT and the final local doctor reported 29/29. [CLOSED replay](probes/r161_f01_20261203/f01_closed_coverage_post_activation_receipt.txt) · [Terminal material review](R161_F01_TERMINAL_MATERIAL_REVIEW_2026-12-03.md)

Readback found two residual statements in the committed memory prose about the earlier F01 pending state and R160 current decision. The staged steward correction should supply the accepted F01 disposition and open F02–F07 in the read model. This is a continuity prose correction without material or packet changes. The frontend maintainer still owns the low-severity edit helper copy follow-up. F02–F07 remain open. These local checks supply no hosted CI, deployment, live governance or whole-branch approval.
