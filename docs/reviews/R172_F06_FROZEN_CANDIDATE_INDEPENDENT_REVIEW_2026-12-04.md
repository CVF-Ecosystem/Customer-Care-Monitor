# R172 F06 frozen candidate independent review

Risk: R2
Worker: Assigned F06 UTC persistence IMPLEMENTATION_WORKER
Reviewer: Sol 6.2 High independent R2 REVIEWER distinct from the repair worker
Disposition: Accepted for one separately released offline API compile and MySQL verification campaign. Source inspection alone does not establish the native outcome.

Exact ACTIVE packet `5f9f4be901d74d123731b434b76d524077affdbc67be67e2126e630f53bc3e98` and source-only release `a2f08aaa57b520081bc9dca8dd74d6ddbf16fc34`. Frozen 303-input manifest `c223d993098e4e2860120b85605039beb729b27453aff35933ce9b15b1aa7776` matches the current backend byte for byte and differs from the baseline only at the five seed-authorized paths. Verified the fixture `05664e118c8b995511e0d31c17018f3686017599401644cb1f33e94ea70e9396` and handler `2c8c1209787a4c00acf783155080933b56712a8a01e3e8c06252e260a5c47413`. All five Go sources passed the formatting check.

Initial candidate `47a9c918ed40bf4a182730c019572f476f896a3806fa72a9d4fc614c93ff9a8d` retained stale physical targets after an accepted explicit same-mode nonscheduled edit. Final candidate writes both fields for any accepted explicit nonscheduled mode or explicit target. The unchanged two-case matrix now verifies that an attempted scheduled transition without an explicit target rejects even with a stale existing value and preserves both columns, and that accepted same-mode instant submission clears both. No compile or fixture slot was spent on the initial candidate.

API create and scoped locked edits maintain both columns whenever the absolute target changes and preserve omitted scheduled values, including null legacy epoch. A validated null clear or nonscheduled mode clears both. Existing F01 redacted projection still uses a copy and retains output secrecy and versions. Public `output_at` uses the same effective instant as future locked enrollment. Existing due records remain frozen and the legacy decoder remains the fallback. No new scheduler, transport, schema registration or request field authority is introduced.

The fixture opens the pinned synthetic MySQL schema in UTC and America/New_York, mounts ordinary API handlers without opening an HTTP listener, and uses serialized connection swaps with owned cleanup. Its two named cases and six witnesses check .321 DST-overlap inputs one hour apart, persisted epochs, mounted and shared F01-safe projections, old versus new durable due, omitted or malformed edits and null clear, legacy driver fallback and explicit promotion. The independent review ran no compile, DB, SMTP, application or provider effect. R169 and broader F06 remain held.
