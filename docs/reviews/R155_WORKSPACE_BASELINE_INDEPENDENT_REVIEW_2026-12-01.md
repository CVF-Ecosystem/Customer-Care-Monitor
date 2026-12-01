# R155 independent implementation review

Risk: R2
Worker: Terra 6.1 High
Reviewer: Root

Root independently compared all 17 installed normalized gate files with both native public Core sources and the lock. Project manifest differs only in the approved repin from c4c8767 to 5e31218c. Policy adds only CORE_ONLY / PINNED_CORE, preserving live-evidence restrictions. The workflow differs only in the three pins. The worker report records the single native installer exit 0 and the recovered PowerShell hashing issue. Root checked that no product files, prior authority seeds, or shared Core sources were changed.

Root reproduced the REVIEW_PENDING invocation on the exact packet SHA 8709bbaaf18bf5e07fbfef71b96a16a8f668a63fb81917e53416af9a5e6abbe0. INST, CONT, RANGE and COV passed. APPL did not check closeability at this nonactive status, although the exact ACTIVE run had checked it; ROUTE was not applicable because no dispatchKind was declared. The invocation reached ACT and returned the expected missing-receipt failure. The exact written review records bind actual per-control observations. CORE_ONLY uses no supplemental source. WB-01 neither depends on the R152 supplemental route nor exercises held R151 or any product control.

The original worker comparison and ACTIVE runner outputs are retained locally with raw SHA-256 997ee1062df95d54c9ee0df7cc339b078f02fb25bc7e0c8830b4bb11a6c45a9a and 44e924422a8b057dae7eb66d506a603c32f761dab9c8105f9e2d6f0195e6de2f, respectively. The review-stage before-receipt output raw SHA-256 is 40bc93c38b736082cf3a3f1a624c16a464c1e0548c45032fbc1637e77b06e8ee. Tracked projections replace only the machine checkout path in native missing-file messages and normalize line endings. Bound receipt references use the actual tracked projection digests.

With the reviewed receipt, native trusted bootstrap and the exact REVIEW_PENDING pre-dispatch both returned exit 0, including ACT. This is static R155 review; the official doctor, unit suite and terminal commit are separate acceptance checks.

## Observed doctor success and remaining commit gate

The canonical public doctor completed with exit 0 and PASS 29/29. Core origin/main, manifest, INST, CONT, COV and ACT passed. Raw stdout SHA-256 `b05aff7ef79d7fa6ca6680627050d9a9cfd308ce3748fef90fc40fdf85a9faf6` is retained locally. The checked packet is the REVIEW_PENDING binding. The required 1.4 downstream gate unit discovery completed 130/130 in independent process batches. Reviewer-fast and trusted pre-commit passed with reasons for inapplicable controls.

The distinct project portable preflight returned 6/7 and exit 1. Its legacy compatibility set stops at 1.3 and refuses the required opted-in R155 work-order grammar under lock 1.4. The existing suite considers 1.4 an unsupported future profile. R155 remains REVIEW_PENDING; no material commit or FREEZE. Updating both compatibility sources requires explicit authority outside the immutable R155 seed. Preserve native activation and all original holds.

R156 resolved the previously observed compatibility hold with separately approved scope and an independently accepted exact patch. The original R155 29/29 result and review-period receipt are archived; active local activation follows R156. Material commit dd4c0baf1fd8c13b97094f35bd491339cbdaf8bc contains both maintenance scopes. R155 and R156 close WB-01 only.
