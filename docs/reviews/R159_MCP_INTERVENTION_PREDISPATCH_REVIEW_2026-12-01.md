# R159 MCP intervention rejection pre-dispatch review

Risk: R2
Worker: Terra 6.1 High IMPLEMENTATION_WORKER
Reviewer: Root

Root reviewed the bounded source and test candidate, the immutable dispatcher seed and the active M2 remainder. The guard goes after existing access, tenant-scoped job lookup and input validation. The exact intervention type returns an MCP tool error before dispatch, configuration loading, reservation or worker start. Default analysis dispatch and normal job compatibility remain within the existing contract. The authorised native fixture exercises the mounted route with an isolated MySQL server and a local dispatcher observation hook. This is an application-layer test. No provider or customer data is needed. The second-line Analyzer guard remains useful to other callers. The review does not disposition any other M2 path.
