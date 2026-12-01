"""Run separately authorized M2-09 phases through the native CCM router/CLI."""
import argparse
import hashlib
import http.client
import io
import json
import os
from pathlib import Path
import re
import subprocess
from datetime import datetime, timezone
from uuid import UUID

EMAIL = "m2-09-owner@example.invalid"
WORKSPACE_ID = "single-workspace"
DIR = Path(__file__).resolve().parent
MYSQL = r'MYSQL_PWD="$MYSQL_PASSWORD" exec mysql -u "$MYSQL_USER" --database="$MYSQL_DATABASE" --batch --raw --skip-column-names --default-character-set=utf8mb4'
COMPLAINT = "Tôi khiếu nại vì đơn hàng bị chậm và đang chờ phản hồi."


def require(ok, reason):
    if not ok:
        raise RuntimeError(reason)


def execute(cmd, purpose, data=None):
    result = subprocess.run(cmd, input=data, capture_output=True, timeout=75, check=False)
    require(result.returncode == 0, f"{purpose} failed (exit {result.returncode})")
    return result.stdout.decode("utf-8")


def persist(name, obj):
    with (DIR / name).open("xb") as stream:
        stream.write((json.dumps(obj, ensure_ascii=False, indent=2) + "\n").encode())
        stream.flush()
        os.fsync(stream.fileno())


def utc():
    return datetime.now(timezone.utc).isoformat()


def read(name):
    return json.loads((DIR / name).read_bytes())


def fixture_id(value):
    require(isinstance(value, str) and str(UUID(value)) == value, "fixture ID is not canonical")
    return value


def workspace_id(value):
    require(value == WORKSPACE_ID, "native workspace ID is not the authoritative single-workspace key")
    return value


class ResponseSocket:
    def __init__(self, data):
        self.data = data

    def makefile(self, *args, **kwargs):
        return io.BytesIO(self.data)


def app_loopback(app, method, path, payload=None, headers=None, timeout=100):
    raw = payload or b""
    fields = {"Host": "127.0.0.1:8080", "Connection": "close", "Content-Length": str(len(raw))}
    fields.update(headers or {})
    start = [f"{method} {path} HTTP/1.1", *(f"{name}: {value}" for name, value in fields.items()), "", ""]
    request_bytes = "\r\n".join(start).encode("ascii") + raw
    completed = subprocess.run(
        ["docker", "exec", "-i", app, "/bin/busybox", "nc", "-w", str(timeout), "127.0.0.1", "8080"],
        input=request_bytes, capture_output=True, check=False, timeout=timeout + 5,
    )
    require(len(completed.stdout) <= 2 * 1024 * 1024 + 8192, "app loopback response exceeded cap")
    require(completed.stdout.startswith(b"HTTP/1."), f"app namespace loopback did not answer (nc exit {completed.returncode})")
    response = http.client.HTTPResponse(ResponseSocket(completed.stdout), method=method)
    response.begin()
    try:
        body = response.read(2 * 1024 * 1024 + 1)
        require(len(body) <= 2 * 1024 * 1024 and response.isclosed(), "app loopback response was incomplete or oversized")
        return response.status, json.loads(body)
    finally:
        response.close()


def run(args):
    pwd = os.environ.get("CCM_M2_FIXTURE_PASSWORD")
    require(pwd and len(pwd) >= 16, "fixture password is missing or too short")
    for name in (args.app, args.db):
        require(re.fullmatch(r"ccm-m2-[a-z0-9-]+", name), "expected owned ccm-m2-* container")
    require(args.app != args.db and (args.port == 0 or 1024 <= args.port <= 65535), "invalid app/database selectors")

    def request(method, path, data=None, token=None):
        payload = json.dumps(data).encode() if data is not None else None
        headers = {"Content-Type": "application/json"}
        if token:
            headers["Authorization"] = "Bearer " + token
        if args.port == 0:
            return app_loopback(args.app, method, "/api/v1" + path, payload, headers)
        conn = http.client.HTTPConnection("127.0.0.1", args.port, timeout=100)
        try:
            conn.request(method, "/api/v1" + path, payload, headers)
            result = conn.getresponse()
            body = result.read(2 * 1024 * 1024 + 1)
            require(len(body) <= 2 * 1024 * 1024, "native route response exceeded cap")
            return result.status, json.loads(body)
        finally:
            conn.close()

    def sql(statement):
        return execute(
            ["docker", "exec", "-i", args.db, "sh", "-c", MYSQL],
            "owned MySQL fixture SQL",
            (statement.rstrip(";") + ";\n").encode(),
        ).splitlines()

    def query(statement):
        return [json.loads(row) for row in sql(statement)]

    def one(statement, purpose):
        rows = query(statement)
        require(len(rows) == 1, f"{purpose} count was not exactly one")
        return rows[0]

    def scalar(statement):
        values = sql(statement)
        require(len(values) == 1, "scalar expected one row")
        return int(values[0])

    def cli(name, tenant, actor, *params):
        stdout = execute(
            ["docker", "exec", "--env", "APP_ENV=production", args.app, args.app_binary,
             name, "-tenant", tenant, "-issuer", actor, *params],
            name,
        )
        expected = {"intervention-prepare-demo": {"tenant_id", "job_id", "channel_id",
                                                  "complaint_conversation_id", "wait_conversation_id"},
                    "intervention-set-budget": {"TenantID", "JobID", "Cap", "Consumed"}}[name]
        objects = []
        for line in stdout.splitlines():
            if not line.lstrip().startswith("{"):
                continue
            try:
                candidate = json.loads(line)
            except json.JSONDecodeError:
                continue
            if isinstance(candidate, dict) and expected <= candidate.keys():
                objects.append(candidate)
        require(len(objects) == 1, f"{name} did not emit exactly one native result object")
        return objects[0]

    def no_wire():
        return all(not (DIR / name).exists() for name in
                   ("wire-blocked.json", "wire-claim.json", "wire-response.json"))

    def invoke(tenant, job, conversation, token):
        return request("POST", f"/tenants/{tenant}/jobs/{job}/intervention-run",
                       {"conversation_id": conversation}, token)

    def counts(tenant, job):
        budget = one(
            "SELECT JSON_OBJECT('cap',cap,'consumed',consumed) FROM intervention_budgets "
            f"WHERE tenant_id='{tenant}' AND job_id='{job}'", "fixture budget")
        budget["attempts"] = scalar(f"SELECT COUNT(*) FROM intervention_attempts WHERE tenant_id='{tenant}' AND job_id='{job}'")
        return budget

    zero = {"cap": 1, "consumed": 0, "attempts": 0}
    if args.phase == "negative":
        require(no_wire() and not (DIR / "live-release.json").exists(), "negative fixture has prior wire or release state")
        internal = execute(["docker", "network", "inspect", "--format", "{{.Internal}}", args.internal_network],
                           "isolated network inspection").strip()
        require(internal == "true", "negative fixture requires an internal Docker bridge")
        for name in (args.app, args.db):
            record = execute(["docker", "inspect", "--format", "{{json .NetworkSettings.Networks}}", name],
                             "owned fixture network inspection")
            require(set(json.loads(record)) == {args.internal_network}, "negative resource did not have exactly the isolated bridge")
        status, setup = request("GET", "/setup/status")
        require(status == 200 and setup.get("needs_setup") is True, "fixture is not a fresh native workspace")
        persist("negative.started.json", {"utc": utc(), "app": args.app, "db": args.db})
        status, setup = request("POST", "/setup", {"email": EMAIL, "password": pwd,
                                "name": "M2-09 synthetic owner", "workspace_name": "M2-09 synthetic workspace"})
        require(status == 201 and setup.get("access_token"), "native setup did not return a fixture owner")
        token = setup["access_token"]
        owner = one("SELECT JSON_OBJECT('tenant',ut.tenant_id,'actor',u.id) FROM users u JOIN user_tenants ut "
                    f"ON ut.user_id=u.id WHERE u.email='{EMAIL}' AND ut.role='owner'", "fixture owner row")
        tenant, actor = workspace_id(owner["tenant"]), fixture_id(owner["actor"])
        data = cli("intervention-prepare-demo", tenant, actor)
        require(data["tenant_id"] == tenant, "native CLI returned a different tenant")
        channel = fixture_id(data["channel_id"])
        job = fixture_id(data["job_id"])
        complaint = fixture_id(data["complaint_conversation_id"])
        wait = fixture_id(data["wait_conversation_id"])
        require(complaint != wait, "fixture conversations must be distinct")
        cli("intervention-set-budget", tenant, actor, "-job", job, "-cap", "1")
        require(counts(tenant, job) == zero, "native budget initial state incorrect")
        member_email = "m2-09-readonly@example.invalid"
        permission = {"jobs": "r"}
        invite_status, invited = request("POST", f"/tenants/{tenant}/users/invite", {
            "email": member_email, "password": pwd, "name": "M2-09 synthetic reader",
            "role": "member", "permissions": json.dumps(permission),
        }, token=token)
        require(invite_status == 200 and invited.get("role") == "member", "native member invitation failed")
        member_id = fixture_id(invited["user_id"])
        membership = one("SELECT JSON_OBJECT('role',role,'permissions',permissions) FROM user_tenants "
                         f"WHERE tenant_id='{tenant}' AND user_id='{member_id}'", "read-only membership")
        persisted_permissions = membership["permissions"]
        if isinstance(persisted_permissions, str):
            persisted_permissions = json.loads(persisted_permissions)
        require(membership["role"] == "member" and persisted_permissions == permission,
                "read-only jobs permissions did not persist")
        member_status, member_login = request("POST", "/auth/login", {"email": member_email, "password": pwd})
        require(member_status == 200 and member_login.get("access_token"), "native read-only member login failed")
        denied_status, denied = invoke(tenant, job, complaint, member_login["access_token"])
        require(denied_status == 403 and denied == {"error": "permission_denied"},
                "member without jobs:w was not denied on the same valid complaint")
        require(counts(tenant, job) == zero and no_wire(), "DENY touched provider or consumed budget")
        require(scalar(f"SELECT COUNT(*) FROM intervention_cases WHERE tenant_id='{tenant}' AND job_id='{job}'") == 0,
                "DENY persisted an unexpected case")
        wait_status, waiting = invoke(tenant, job, wait, token)
        require(wait_status == 200 and waiting.get("eligibility") == "WAIT_DATA" and
                waiting.get("execution") == "NOT_RUN" and waiting.get("reason_code") == "WAIT_DATA",
                "empty synthetic conversation did not reach WAIT_DATA")
        wait_case, wait_run = fixture_id(waiting["id"]), fixture_id(waiting["run_id"])
        wait_db = one("SELECT JSON_OBJECT('eligibility',eligibility,'execution',execution,'reason_code',reason_code) "
                      f"FROM intervention_cases WHERE tenant_id='{tenant}' AND id='{wait_case}' AND run_id='{wait_run}'",
                      "WAIT_DATA persisted case")
        require(wait_db == {"eligibility": "WAIT_DATA", "execution": "NOT_RUN", "reason_code": "WAIT_DATA"},
                "WAIT_DATA route and persisted case did not match")
        wait_receipt = one(f"SELECT JSON_OBJECT('code',code,'usage',usage_state) FROM intervention_receipts "
                           f"WHERE tenant_id='{tenant}' AND case_id='{wait_case}' AND run_id='{wait_run}'",
                           "WAIT_DATA receipt")
        require(wait_receipt == {"code": "WAIT_DATA", "usage": "UNKNOWN"} and counts(tenant, job) == zero and no_wire(),
                "WAIT_DATA receipt, attempt, or egress mismatch")
        persist("negative.json", {"utc": utc(), **data, "issuer": actor, "app": args.app, "db": args.db,
                                  "deny_status": denied_status, "deny": denied, "denied_actor": member_id, "denied_permissions": permission,
                                  "wait_status": wait_status,
                                  "wait": waiting, "wait_receipt": wait_receipt, "budget": zero,
                                  "provider_transport_entries": 0, "network": args.internal_network})
        return

    negative = read("negative.json")
    release = read("live-release.json")
    actual_digest = hashlib.sha256((DIR / "negative.json").read_bytes()).hexdigest()
    require(release.get("authority") and release.get("negative_sha256") == actual_digest and
            datetime.now(timezone.utc) < datetime.fromisoformat(release["deadline_utc"].replace("Z", "+00:00")),
            "live release is absent, stale or bound to different negative evidence")
    require(negative.get("db") == args.db and negative.get("app") == args.app and no_wire(),
            "changed fixture identity or occupied provider slot")
    status, login = request("POST", "/auth/login", {"email": EMAIL, "password": pwd})
    require(status == 200 and login.get("access_token"), "fixture owner login failed")
    token = login["access_token"]
    tenant = workspace_id(negative["tenant_id"])
    job = fixture_id(negative["job_id"])
    complaint = fixture_id(negative["complaint_conversation_id"])
    require(release.get("conversation_id") == complaint and counts(tenant, job) == zero,
            "live release complaint or budget precondition changed")
    msg = one(f"SELECT JSON_OBJECT('id',id,'content',content,'sender',sender_type) FROM messages "
              f"WHERE tenant_id='{tenant}' AND conversation_id='{complaint}'", "synthetic customer message")
    message_id = fixture_id(msg["id"])
    require(msg["content"] == COMPLAINT and msg["sender"] == "customer", "complaint evidence changed")
    require(scalar(f"SELECT COUNT(*) FROM intervention_cases WHERE tenant_id='{tenant}' "
                   f"AND job_id='{job}' AND conversation_id='{complaint}'") == 0, "complaint already has a case")
    persist("complaint.started.json", {"utc": utc(), "authority": release["authority"], "conversation_id": complaint})
    status, case = invoke(tenant, job, complaint, token)
    persist("complaint.route.json", {"status": status, "body": case})
    require(status == 200 and case.get("run_id"), "native intervention route did not return a run")
    run_id, case_id = fixture_id(case["run_id"]), fixture_id(case["id"])
    detail_status, detail = request("GET", f"/tenants/{tenant}/intervention-cases/{case_id}", token=token)
    state = one(f"SELECT JSON_OBJECT('state',state,'usage_state',usage_state,'input_usage_presence',input_usage_presence,"
                f"'output_usage_presence',output_usage_presence,'input_tokens',input_tokens,'output_tokens',output_tokens,"
                f"'response_model',response_model,'execution_id',execution_id) FROM intervention_attempts "
                f"WHERE tenant_id='{tenant}' AND job_id='{job}' AND run_id='{run_id}'", "provider attempt")
    snapshot = one("SELECT JSON_OBJECT('id',id,'digest',digest,'manifest',manifest,'message_count',message_count) "
                   f"FROM analysis_snapshots WHERE tenant_id='{tenant}' AND job_run_id='{run_id}' "
                   f"AND conversation_id='{complaint}'", "analysis snapshot")
    terminal = one("SELECT JSON_OBJECT('status',status,'finished_at',finished_at) FROM job_runs "
                   f"WHERE tenant_id='{tenant}' AND id='{run_id}'", "job run terminal state")
    proposals = query("SELECT JSON_OBJECT('kind',kind,'revision',revision,'schema',schema_version,'provider',provider,"
                      "'model',model,'usage_state',usage_state,'snapshot_id',snapshot_id,'snapshot_digest',snapshot_digest,"
                      "'evidence',evidence,'explanation',explanation,'next_action',next_action) FROM intervention_proposals "
                      f"WHERE tenant_id='{tenant}' AND case_id='{case_id}' AND run_id='{run_id}'")
    receipt = one(f"SELECT JSON_OBJECT('code',code,'usage_state',usage_state) FROM intervention_receipts "
                  f"WHERE tenant_id='{tenant}' AND case_id='{case_id}' AND run_id='{run_id}'", "application receipt")
    current = counts(tenant, job)
    persist("complaint.db.json", {"budget": current, "detail_status": detail_status, "detail": detail,
                                  "state": state, "snapshot": snapshot, "terminal": terminal, "proposals": proposals,
                                  "receipt": receipt, "message": msg})
    wire = read("wire-response.json")
    claim = read("wire-claim.json")
    body = json.loads(wire.get("response_body", "null"))
    request_body = json.loads(claim["request_body"])
    require(not (DIR / "wire-blocked.json").exists() and current == {"cap": 1, "consumed": 1, "attempts": 1},
            "one-call accounting did not reconcile")
    require(body and wire.get("status") == 200 and wire.get("request_id") and request_body["model"] == release["model"] and
            body.get("model") == release["model"] and state["response_model"] == release["model"] and
            state["state"] == "RESPONSE_RECEIVED" and state["usage_state"] == "KNOWN" and
            state["input_usage_presence"] == state["output_usage_presence"] == "known" and
            state["input_tokens"] == body["usage"]["prompt_tokens"] and
            state["output_tokens"] == body["usage"]["completion_tokens"] and state["execution_id"] is None,
            "real provider model, attempt or usage did not reconcile")
    require(snapshot["message_count"] == 1 and case["snapshot_id"] == snapshot["id"] and
            case["snapshot_digest"] == snapshot["digest"] and
            hashlib.sha256(snapshot["manifest"].encode()).hexdigest() == snapshot["digest"] and
            snapshot["digest"] in request_body["messages"][0]["content"] and
            message_id in request_body["messages"][1]["content"], "request and persisted snapshot did not bind")
    require(case["eligibility"] == "ELIGIBLE" and case["execution"] == "LLM_SUCCEEDED" and
            case["disposition"] == "PENDING_REVIEW" and terminal["status"] == "success" and terminal["finished_at"] and
            detail_status == 200 and receipt == {"code": "PROPOSAL_VALID", "usage_state": "KNOWN"} and len(proposals) == 1,
            "native complaint did not produce a valid pending proposal")
    proposal = proposals[0]
    native_output = json.loads(body["choices"][0]["message"]["content"])
    require(detail.get("case", {}).get("id") == case_id and detail["case"]["run_id"] == run_id,
            "native detail did not reconcile with the POST case")
    evidence = proposal["evidence"]
    if isinstance(evidence, str):
        evidence = json.loads(evidence)
    require(proposal["kind"] == "complaint" and proposal["schema"] == "ccma.intervention.v1" and
            proposal["provider"] == "openai" and proposal["model"] == release["model"] and
            proposal["usage_state"] == "KNOWN" and proposal["snapshot_id"] == snapshot["id"] and
            proposal["snapshot_digest"] == snapshot["digest"] and
            native_output["conversation_id"] == complaint and native_output["snapshot_digest"] == snapshot["digest"] and
            native_output["kind"] == proposal["kind"] and native_output["schema"] == proposal["schema"] and
            native_output["explanation"] == proposal["explanation"] and native_output["next_action"] == proposal["next_action"] and
            native_output["evidence_refs"] == evidence and
            all(item["message_id"] == message_id and item["quote"] in COMPLAINT for item in evidence) and
            any("khiếu nại" in item["quote"].lower() for item in evidence),
            "proposal type, source identity or exact evidence quote did not reconcile")
    persist("complaint.reconciled.json", {"utc": utc(), "run_id": run_id, "case_id": case_id,
                                        "provider_request_id": wire["request_id"], "model": release["model"],
                                        "input_tokens": state["input_tokens"], "output_tokens": state["output_tokens"]})


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("phase", choices=("negative", "complaint"))
    parser.add_argument("--app", required=True)
    parser.add_argument("--app-binary", default="/fixture/ccm-m2")
    parser.add_argument("--db", required=True)
    parser.add_argument("--port", required=True, type=int)
    parser.add_argument("--internal-network", default="ccm-m2-isolated")
    try:
        run(parser.parse_args())
    except (RuntimeError, OSError, subprocess.SubprocessError, ValueError, KeyError) as error:
        raise SystemExit(str(error))
