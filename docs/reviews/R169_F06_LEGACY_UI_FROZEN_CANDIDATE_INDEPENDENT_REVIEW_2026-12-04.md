# R169 F06 frozen focused API and durable UI candidate review

Risk: R2
Worker: Assigned R169 legacy fixture REPAIR_WORKER
Reviewer: Sol 6.2 High independent R2 REVIEWER distinct from the fixture and launcher workers
Disposition: Accepted for separate Root release of the exact focused native and durable offline UI arms under their verified ownership conditions.

The frozen manifest `c8b04480066f86a5cc986d13ca6f392cac07a153d5d6dca962217c2cfcf4cfda` matches all 457 current backend/frontend inputs. Relative to recorded integrated baseline `016e4148283c6b228d5fbaad86b9f81f47626cff0eb65f42a108c74ae5ba8970`, only `backend/api/job_output_schedule_test.go` changes, SHA-256 `df1f16c925fe205e7e09daf669876f57146071ed877fae5af07b9e54512c54bd`. Scope is current ACTIVE `051471768f20646e9c75e71274080a1933e44e061a98a5f1f6dc6ee363023bff` and source release `0294d1f224ef3f7bf9dde241c3621a574e358e30`. Go formatting and backend whitespace checks passed.

The named fixture checks both modern timestamps exist, clears both with one tenant/job-scoped update that must change one row, and checks the loaded columns and effective timestamp are nil before enrollment and after an unrelated mounted edit. The same selected run must expose held, nil due, exact `invalid_output_schedule` and the existing absence of manifest key, output key and SMTP secret in the JSON. No product, sibling test or frontend path changed. API verifier `358c2adeaba32bebfa7c5fdb292b6af2bf75c1bc81cea37c83cbca939a5fc5cb` selects the one named leaf and its Go parent in the scoped local fixture.

All 153 frontend inputs are identical to those in the prior native release, and durable UI verifier `b39c1c12b098fc708c029b620c948379351bb47d0dc9dc87f07f5791136c867c` and retained native receipt `f20d48d5e99409b01cec865875b9db9a3ac638824972f6ec42e6a67548bccd0d` still match. During review, the exact prior UI owner reservation remained, no matching verifier or frontend process was observed, and both newly scoped slots were unreserved. Apply the exact Root watchdog and PID/start/descendant ownership checks at release and terminal review. No reviewer compile, UI, database, SMTP, browser or provider effect occurred.
