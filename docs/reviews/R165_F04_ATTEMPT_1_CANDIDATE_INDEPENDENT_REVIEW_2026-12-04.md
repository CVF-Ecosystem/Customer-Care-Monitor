# R165 F04 attempt 1 independent candidate review

Date: 2026-12-04
Risk: R2
Worker: Assigned storage and native fixture IMPLEMENTATION_WORKER
Reviewer: Sol 6.2 High independent R2 REVIEWER
Disposition: CANDIDATE_STATIC_REVIEW_PASS_FOR_ROOT_ATTEMPT_1_DECISION

The review binds source-only release `ac868aca901a1f5d59c050998c27186bedb11936` and ACTIVE packet `38256f2faa15a39a86882e103edf8bbedb8cb30c7f1aadc87ae858f3f25d6270`. I verified all 297 hashes in the current candidate manifest `93c07f3edc33235cfe913e8cd690eda484fef0b43ca0520011f09d89f06e632d`. The 12 changed material paths are inside the immutable seed's 13 paths. Exact CLI fixture SHA-256 is `0f286c2555ce94bc8983c89931dfbc573c2619d4b26bff7ab3701bf87a67d065`, storage fixture SHA-256 is `c90b21e7af37ce6c1db3fbbcb2d279f3f2cd63f41836728160ae0c1f8aebf1b2`. Verifier and matrix hashes remain `591d865b198976092d900f4f544ac618751c2e5cb4656646b37a2052eef1bf4c` and `57eecb71770bc060a46f8a42b4e32b2f42dfcbcee69a396a4127fc769bf16de0`. [Active review](R165_F04_ACTIVE_ACTION_INDEPENDENT_REVIEW_2026-12-04.md) · [Exact matrix](probes/r165_f04_20261204/cli_matrix.json)

The initial candidate manifest `3aa62dba1b44470dd4ea7edfe25a01254036e708b223d2dbaa38b3a35a702d79` carried a large per-entry Linux environment value for the writer subprocess. That value could exceed the kernel argument-string limit before execution. The current fixture uses a short, distinct replacement marker, preserving writer contention and post-release byte assertions. The correction was static and consumed no attempt or fixture. Material `git diff --check` passed.

The native fixture validates the loopback-only S3 listener and disposable DB identity before use, runs the real CLI with an explicit child environment, and keeps one active case at a time. It checks condition headers and uploaded bytes, fresh byte readback after 412, payload and mutation counts, separate tenant scope and interrupted R165 child restart. Process barriers exercise the same-byte replacement and actual downward and ordinary-writer contention. The storage test also covers both ordinary Put and Delete under the shared lock, unsafe or unsupported lock inputs, cancellation, the outside-path sentinel, and unreadable sparse over-cap metadata with zero payload reads, writes or local deletions. The pinned SDK receives a nonseekable migration-only upload reader and single PUT options. [CLI fixture](../../backend/cli/migrate_files_s3_native_test.go) · [Storage fixture](../../backend/storage/migrate_s3_contract_test.go) · [Conditional storage operation](../../backend/storage/s3.go:108)

Root may decide on the explicit unused attempt 1 release after confirming these exact candidate and fixture pins. Compile, actual runtime oracles and cleanup remain pending. Linux is the admitted runtime substrate. Vendor capability, non-Linux locking and held F03 remain outside this result. No compiler, Docker, provider or fixture command ran during this review.
