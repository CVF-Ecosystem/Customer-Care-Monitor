# R168 F05 independent specification and seed review

Date: 2026-12-04
Risk: R2
Worker: Assigned F05 parser and native fixture IMPLEMENTATION_WORKER
Reviewer: Sol 6.2 High independent R2 REVIEWER
Disposition: ACCEPTED_FOR_SEED_COMMIT_AND_EXACT_ACTION_PREPARATION_ONLY

I reviewed the R168 SPEC SHA-256 `558cb4b3a9ddfdf5626315a7c463ba35355e2c85050f82c3a4bd8750e716c4ae` and dispatcher seed SHA-256 `8001ef38ca4ed044556078da70c127d5307043a47954e9f64de3aad91ba323d2` against integrated baseline `85483b4d5d403c4db5643e910ea693107b5ff2a2`. I matched all 296 backend compiler-input hashes in baseline inventory SHA-256 `7369c92794bca3b6fe78606411583c2566359e7fd15a2dc82f84247a2ff83c18`. Compared with the retained R164 inventory, five existing files differ and six Go files were added, all in F04 storage and CLI scope. R171 only changed a frontend test. [F05 SPEC](../specs/CR7_F05_RESULT_IDENTITY_2026-12-04.md) · [Authority seed](../../CVF_SESSION/authority/CCMAI-RUNTIME-168.json) · [Roadmap](../roadmaps/CCMA_CODE_REVIEW_REMEDIATION_2026-12-03.md)

The SPEC covers the ordered identity and cardinality requirement before publication, including a later malformed member, duplicate JSON identity declarations, and explicit mismatches. The expected order comes from the actual prepared inputs and their stored snapshot identity. A bad response retains accounting and retry eligibility while leaving results and snapshots untouched. A valid-identity response keeps its existing per-member evidence and transaction semantics. A singleton can still omit the identity where it is unambiguous. Require exact typed result and snapshot correspondence, with a positive create observer control, before accepting a native result. [Current Analyzer](../../backend/engine/analyzer.go:698) · [Current parser](../../backend/engine/result_validation.go:83)

I re-inventoried `AnalyzeChatBatch` implementations and test override hooks. The existing successful multi-member builders requiring ID stamps are `incProvider`, `refProvider` and `barrierProvider`, all inside the nine seeded worker paths. Other successful wrappers delegate through those builders. Deliberate negative fixtures remain negative, API and MCP batch stubs return errors, and the two R091 bookkeeping providers exercise batches of size one. No extra source path is needed at the observed baseline. The shared `analyzer.go` scope is admitted subject to the recorded F01 and F03 boundaries. [F01 and F03 independence](R168_F05_REPAIR_CRITERIA_INDEPENDENCE_2026-12-04.md)

Root owns the seed commit. Exact action, verifier, matrix, candidate source, fixture effects and release still require their own review before any implementation or native effects. No execution occurred during this review.
