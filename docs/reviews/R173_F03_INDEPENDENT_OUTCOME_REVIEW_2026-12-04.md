# R173 F03 exact saved identity independent outcome review

Risk: R2
Worker: Assigned F03 frontend REPAIR_WORKER
Reviewer: Sol 6.2 High independent R2 REVIEWER distinct from worker
Disposition: PASS for the scoped local saved-identity repair and material disposition. Root owns commit and separate terminal review.

The two material files are the byte-exact archived Settings candidate SHA-256 `b32165a4f855d290898d92b2148d222b40d8722fe6aebadce349824d2e18f5e8` and focused test candidate `75fc3a06788209f41b5dd35a35ccc0a5f0bd86d8c7c1a1c81dcd383706e6ab94`. The product delta is confined to exact server-authorized identity comparison before browser parsing and the corresponding save guard. Provider, tenant, revision, key and async response guards remain. The test changes add only two cases. R172's intervening commit `1afbd4679cc313287cae6ffef7b576fb4099d1b4` adds only its immutable seed. The product diff check is clean.

Reviewed the original output SHA-256 `9ed5de44b7795411ecae1f3ce0dd6cc90f872a7d333f2fcebafb1a2a592f58ef` and receipt `d6f8ce387878d0caf8cde10d26480ce392a6c83869bb9a1abff826f45b0e91d6`. The one offline invocation used the Windows `npm.cmd` entry with the reviewed argv. It passed the two selected cases in one file, exit 0 at 64.812 seconds. The 18 other same-file cases shown as skipped were excluded by the exact name filter. There were zero selected failures or skips, and all offline-readiness file pins still match. No retry, typecheck, broad test suite, backend, provider or browser effect was recorded.

- `exact_saved_unusual_authority_retains_key` shows the exact server-authorized saved example retains the key control. Its model-only mocked PUT carries the original r1 revision and an empty key value, and the reply advances the saved revision to r2 with the rendered test control still enabled.
- `changed_unusual_authority_requires_reentry` keeps the saved key unavailable for a changed unparseable target, and makes no PUT for that target or for a valid changed target until an explicit fresh key is entered. It then accepts the mocked new saved identity.

This verifies the remaining observed local saved-identity defect, `svc.123`, in the integrated frontend and supports scoped F03 disposition with the retained F03 backend, prior frontend and R171 fixture evidence. The six original repair histories and their failure findings remain retained. The newly executed evidence covers two local UI cases. No full current test suite, real provider behavior or live governance proof follows. F06 remains held and F07 separately open.

The exact `COMPLETE_PENDING_REVIEW` packet `3c8ea10d2419f5291021ecfee72ea33bbdf7047ea8fa9f57905e9eb0c1c3124b` reverses byte for byte to the released ACTIVE work order after changing only Status. Rebind the causal audit to this status for review and preserve the spent two-case authority. This review-state action grants no further execution. The reviewer ran no tests.
