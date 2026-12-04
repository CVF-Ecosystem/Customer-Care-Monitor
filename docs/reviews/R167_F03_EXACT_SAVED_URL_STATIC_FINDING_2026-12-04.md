# R167 F03 exact saved URL static finding

Date: 2026-12-04
Risk: R2
Worker: Terra frontend REPAIR_WORKER
Reviewer: Sol 6.2 High independent R2 REVIEWER
Disposition: EXACT_SAVED_DESTINATION_CONTRACT_GAP

The R167 work order requires the form to preserve an exact unusual custom endpoint already authorized by the server. `https://svc.123/v1` illustrates the parser mismatch. Go's URL parser accepts the ASCII host as URL syntax. The pinned destination parser sees no userinfo, bracketed address or port and permits the `/v1` path. WHATWG's host parser treats the numeric final label as an IPv4 candidate and fails while parsing the nonnumeric first label. `normalizedBase` returns null in that case. This concerns parser acceptance only. The batch did not exercise that address, and no provider request, DNS result or working endpoint was observed. The recorded custom-toggle failure remains a separate mock-response defect. [R167 contract](../work_orders/CCMAI_RUNTIME_167_F03_RAW_IDENTITY_REPAIR.md:27) · [Go destination parser](../../backend/ai/destination.go:82) · [Recorded failure](R167_F03_RAW_IDENTITY_INDEPENDENT_OUTCOME_REVIEW_2026-12-04.md)

Evaluate exact raw equality with the current server-authorized effective base before browser validation. Keep it within the existing provider, tenant, revision and readiness guards. Validate nonexact variants before comparing them. Apply the same distinction at `saveAI`'s initial URL check so an exact authorized address can retain its key on model-only save. Changed and unsaved destinations still require normal URL validation and an explicitly entered key. A bounded component check would cover the server-projected exact saved address and a visibly changed address, with the ordinary backend response shape. No test or application execution occurred in this addendum. [Affected identity and save code](../../frontend/src/views/Settings.vue:370)
