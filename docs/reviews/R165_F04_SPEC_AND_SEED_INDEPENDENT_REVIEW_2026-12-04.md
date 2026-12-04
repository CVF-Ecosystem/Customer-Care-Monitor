# R165 F04 independent specification and seed review

Date: 2026-12-04
Risk: R2
Worker: Assigned storage and native fixture IMPLEMENTATION_WORKER
Reviewer: Sol 6.2 High independent R2 REVIEWER
Disposition: ACCEPTED_FOR_SEED_COMMIT_ONLY

Reviewed the [F04 specification](../specs/CR7_F04_VERIFIED_STORAGE_MIGRATION_2026-12-04.md) at SHA-256 `59722ba160a11d9cb40bae8aabc762047dd6167c5d4b66f0135efb0a5543d809` and the [dispatcher seed](../../CVF_SESSION/authority/CCMAI-RUNTIME-165.json) at SHA-256 `a444e92043e80d02af6fe3dd425860c503bc6dd17cff4d17425b4136df0ade8a`. The review used the committed blocked R166 baseline `677d50275a4c1ce565c6992e51a5629afc44511f`. Storage, CLI, main and module inputs matched `4e3645fdfb9286616200fb0c13652fd1890740f8`.

- F04 requires actual destination bytes and a final source identity and byte check before local deletion. The preview is read-only. Conflicting bytes, ambiguous reads, interrupted verification and source replacement retain local data. Exact CLI exit codes and delete counts are acceptance measurements.
- `-attest-conditional-create` requires an explicit tenant and upward apply. It gates the initial write of a missing canonical key. Existing-object readback and preview work without the flag. The product must send the create-only condition, verify a competing 412 through fresh readback, preserve local on unsupported or ambiguous results and require separate exclusive writer maintenance for deletion. The documented operating condition covers old processes, direct filesystem writers and remote writers.
- The absolute storage root and full tenant key define one lock for upward migration, reverse local writes and ordinary local Put/Delete. The production CLI has a tenant-subdirectory interface, so the implementation must pass the canonical root and key explicitly. The common lock must cover the final confined reread, decision and local mutation. Validate ordinary and reverse writer serialization, bounded cancellation, unsupported operation and source replacement under the exact work order.
- The controlled local endpoint exercises the real CLI and pinned MinIO SDK wire path. The action still needs pinned helper and harness bytes, local image IDs, `--pull never`, owned internal resources, the exact case and effect ledger, and cleanup receipts. Vendor conformance remains UNKNOWN. The roadmap outcome and product milestone remain open for proof and review.
- The seed grants 13 named worker paths for storage, CLI, scoped tests and the guide. Main and module files are read-only build inputs. The paths and effects are independent of held F03. The R164 and R166 F03 repair attempts remain unmet in the coverage registry. F04 draws no authority from their fixtures or budgets.

Root owns the seed commit. Exact work-order review, activation and a separate release are prerequisites for implementation and fixture effects. Review was static and produced this record.
