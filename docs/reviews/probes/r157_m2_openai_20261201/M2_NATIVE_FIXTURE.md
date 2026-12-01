# M2-09 native fixture

Start from the CCM project root. The Python driver uses native account setup, tenant invite, login, synthetic fixture CLI and manual intervention route. A narrow Go observer records entry, exact synthetic request and response bytes and OpenAI request ID. It enforces a single outbound request approved against the negative evidence. The application and DB are isolated from existing resources.

## Runner

PowerShell commands for the Root executor, after the governing packet authorizes the corresponding phase.

```powershell
$M2Private = Join-Path $env:TEMP "ccm-m2-r157-private"
$M2Runner = ".cvf/runtime/m2_openai_20261201/m2_boot.py"
python -B $M2Runner negative --private $M2Private
```

The negative phase uses a fresh owned MySQL 8.0 fixture without a host DB port, an internal Docker network, the native app on its own loopback (via published host loopback if Docker permits it, otherwise via its existing container namespace), and an inert local dummy credential. The read-only member has jobs:r and calls the same valid complaint as the subsequent allowed phase. The owner invokes the separate empty synthetic conversation. The runner records both HTTP branches, the persisted WAIT_DATA case and receipt, no provider transport entries, no attempt rows, and cap 1 with consumption 0.

Before live release, review the negative record, source, model, current billing readiness and original expiry. Then write `live-release.json` exclusively in this directory.

```json
{"authority":"exact Root authority reference","model":"gpt-5.4-mini-2026-03-17","conversation_id":"complaint_conversation_id from negative.json","output_tokens":768,"negative_sha256":"lower-case SHA256 of exact negative.json bytes","deadline_utc":"RFC3339 UTC timestamp within originally approved campaign"}
```

An authorized OpenAI credential file is supplied by its path only. The file belongs outside the repository. The runner copies it to an ephemeral directory and mounts it read-only. The positive app connects to the retained internal MySQL network and an owned egress bridge. The Go observer allows one exact HTTPS Chat Completions request to api.openai.com, disables proxy inheritance, and persists a claim before forwarding. The runner turns off HTTP/2 in the process and the native client forbids redirects. No uncertain provider outcome can be retried. The runner removes the live app and ephemeral key mount on return.

```powershell
python -B $M2Runner complaint --private $M2Private --provider-key-file $ApprovedLocalOpenAIPath
python -B $M2Runner cleanup --private $M2Private
```

Cleanup verifies labels owned by this private run, removes its resources and clears its private temp directory. It retains the evidence folder and the originally supplied credential file. Review complete evidence before claiming the outcome. This host declined to publish the app port on the internal bridge. The owned original database and app were retained, and native HTTP was observed through the existing application namespace using the one-shot resume-app-loopback phase. Initial MySQL TCP readiness exceeded the first wait; resume-negative retained the same DB container and volume before starting the first app.

## Prepared verification

The initial host check found Docker Desktop 29.9.3, no MySQL or CCM image, no Go executable, and a PostgreSQL 16 service that is incompatible with the native MySQL driver. Root subsequently staged MySQL 8.0 and built `ccm-m2-r157:e389026e` from exact source plus the observer. The copied observer match was SHA-256 `772b29af4787a6eb1c480de67526a83d48676fade5af1ee86e1621051a8cd9ed`. Both Python entry points parsed. No provider or DB connection or fixture effect was performed by the worker.
