"""R161 VERIFY-only runner. Run only under its reviewed, activated work order."""

from __future__ import annotations

import argparse
import hashlib
import json
import os
import re
import subprocess
import time
import uuid
from datetime import datetime, timezone
from pathlib import Path


ROOT = Path(__file__).resolve().parents[4]
RUNTIME = ROOT / ".cvf" / "runtime"
COMPILE_RECEIPT = Path(__file__).with_name("backend_repair_receipt.json")
COMPILE_RECEIPT_SHA = "9498c80620b3a12d79eb20251d23f0dadd10cb903b2c760d7e1a6f6567810dba"
MYSQL = "mysql@sha256:7dcddc01f13bab2f15cde676d44d01f61fc9f99fe7785e86196dfc07d358ae2b"
RUNNER = "sha256:157302a8dde318c1053041ea962ce46edb97952b3493f98c5181b0c85957441a"
OWNERSHIP = "cvf.r161.verify-owner"
TOTAL_SECONDS = 600
CLEANUP_RESERVE_SECONDS = 120
EXPECTED = {
    "notifications": {
        "TestR161OutputProjectionAndMerge",
        "TestR161LegacyEmptyOutputs",
        "TestR161ExactSecretsAndTypeSwitch",
        "TestR161OutputDeliverySMTP",
    },
    "handlers": {"TestR161JobOutputHTTP"},
    "mcp": {"TestR161MCPJobOutputs"},
}


class VerifyError(Exception):
    pass


docker_deadline = float("inf")


def stamp() -> str:
    return datetime.now(timezone.utc).isoformat()


def sha(path: Path) -> str:
    with path.open("rb") as contents:
        return hashlib.file_digest(contents, "sha256").hexdigest()


def check(condition: bool, description: str) -> None:
    if not condition:
        raise VerifyError(description)


def docker(*args: str, env: dict[str, str] | None = None, timeout: float = 12) -> subprocess.CompletedProcess[str]:
    # Keep inspect metadata in memory. A raw container inspect includes Env.
    remaining = docker_deadline - time.monotonic()
    check(remaining > 0, "Docker phase exceeded its monotonic deadline")
    return subprocess.run(
        ["docker", *args], cwd=ROOT, env=env, timeout=min(remaining, timeout), capture_output=True,
        encoding="utf-8", errors="replace", check=False,
    )


def checked_docker(*args: str, env: dict[str, str] | None = None, timeout: float = 12) -> str:
    result = docker(*args, env=env, timeout=timeout)
    check(result.returncode == 0, f"Docker {args[0]} {args[1]} exited {result.returncode}")
    return result.stdout.strip()


def inspect(kind: str, name: str) -> dict:
    entries = json.loads(checked_docker(kind, "inspect", name))
    check(isinstance(entries, list) and len(entries) == 1, f"Unexpected {kind} inspect response")
    return entries[0]


def verify_local_docker() -> dict:
    context = checked_docker("context", "show")
    details = inspect("context", context)
    host = os.environ.get("DOCKER_HOST") or details["Endpoints"]["docker"]["Host"]
    check(host.startswith(("npipe:////./pipe/", "unix:///")), "Docker daemon must be local")
    return {"context": context, "endpoint": host}


def verify_bytes(binaries: Path) -> dict:
    check(sha(COMPILE_RECEIPT) == COMPILE_RECEIPT_SHA, "Compile receipt pin drift")
    compiled = json.loads(COMPILE_RECEIPT.read_text(encoding="utf-8-sig"))
    check(compiled["compile"]["exitCode"] == 0, "Retained compile did not pass")
    for source in compiled["source"]:
        file = ROOT / source["path"]
        check(source["match"] and sha(file) == source["beforeCompileSha256"], f"Source drift: {source['path']}")
    expected_hashes = {item["package"]: item["sha256"] for item in compiled["compile"]["binaries"]}
    check(set(expected_hashes) == set(EXPECTED), "Unexpected binary manifest")
    for package, expected in expected_hashes.items():
        check(sha(binaries / f"{package}.test") == expected, f"Binary drift: {package}")
    return expected_hashes


def require_owned(metadata: dict, kind: str, name: str, owner: str) -> None:
    if kind == "container":
        labels = metadata["Config"]["Labels"]
        actual_name = metadata["Name"].removeprefix("/")
    else:
        labels = metadata["Labels"]
        actual_name = metadata["Name"]
    check(actual_name == name and labels.get(OWNERSHIP) == owner, f"{kind} name or ownership drift: {name}")
    check(bool(re.fullmatch(r"[a-f0-9]{64}", metadata["Id"])), f"Unexpected {kind} ID")


def fixture_identity(network: str, database: str, owner: str, ids: tuple[str, str], mysql_id: str) -> dict:
    net = inspect("network", network)
    db = inspect("container", database)
    require_owned(net, "network", network, owner)
    require_owned(db, "container", database, owner)
    check((net["Id"], db["Id"]) == ids, "Fixture IDs do not match creation receipts")
    host = db["HostConfig"]
    attached = db["NetworkSettings"]["Networks"]
    check(net["Internal"] is True and net["Driver"] == "bridge", "Fixture network is not an internal bridge")
    check(set(attached) == {network} and attached[network]["NetworkID"] == net["Id"], "Database network identity drift")
    check(set(net.get("Containers") or {}) == {db["Id"]}, "Unexpected container on the fixture network")
    check(not host.get("PortBindings") and not host.get("PublishAllPorts"), "Database has a published port")
    check(set(host.get("Tmpfs") or {}) == {"/var/lib/mysql"}, "Unexpected MySQL tmpfs")
    check(not any(mount["Type"] != "tmpfs" for mount in db["Mounts"]), "Database has persistent storage mounts")
    check(db["Config"]["Image"] == MYSQL and db["Image"] == mysql_id and db["State"]["Running"], "Database identity or state drift")
    return {"networkId": net["Id"], "databaseId": db["Id"], "imageId": mysql_id,
            "internal": True, "publishedPorts": 0, "tmpfs": "/var/lib/mysql"}


def wait_ready(database: str) -> int:
    # Fixed container-side command. The disposable password stays inside the
    # container environment and never enters the host command arguments.
    query = ('exec env MYSQL_PWD="$MYSQL_PASSWORD" mysql --protocol=tcp -h 127.0.0.1 '
             '--user=r161worker --database=r161 --batch --skip-column-names --execute="SELECT 1"')
    deadline = time.monotonic() + 60
    attempts = 0
    while time.monotonic() < deadline:
        attempts += 1
        result = docker("exec", database, "sh", "-c", query, timeout=5)
        if result.returncode == 0 and result.stdout.strip() == "1":
            return attempts
        if result.returncode not in {0, 1}:
            raise VerifyError("Database readiness probe failed to execute")
        time.sleep(1)
    raise VerifyError("Fresh isolated database did not answer SELECT 1 within 60 seconds")


def redact(text: str, values: tuple[str, ...]) -> str:
    for value in values:
        text = text.replace(value, "[redacted]")
    return re.sub(r"invented-(?:r161|http|mcp|exact)[A-Za-z0-9-]*", "[redacted-fixture]", text)


def run_package(package: str, network: str, name: str, owner: str, binaries: Path, output: Path,
                dsn: str, credentials: tuple[str, ...], evidence: list[dict]) -> None:
    command = [
        "run", "--name", name, "--label", f"{OWNERSHIP}={owner}", "--network", network,
        "--rm", "--pull", "never", "--env", "TEST_DB_DSN",
        "--mount", f"type=bind,source={binaries},target=/tests,readonly",
        "--entrypoint", f"/tests/{package}.test", RUNNER,
        "-test.run=^TestR161", "-test.v", "-test.timeout=80s",
    ]
    env = dict(os.environ, TEST_DB_DSN=dsn)
    start = time.monotonic()
    record = {"package": package, "argv": ["docker", *command], "startedUtc": stamp(),
              "exit": None, "timedOut": False}
    evidence.append(record)
    try:
        result = docker(*command, env=env, timeout=95)
        record["exit"] = result.returncode
        text = result.stdout + result.stderr
    except subprocess.TimeoutExpired as timed_out:
        record["timedOut"] = True
        streams = (timed_out.stdout, timed_out.stderr)
        text = "".join(s.decode("utf-8", errors="replace") if isinstance(s, bytes) else s or "" for s in streams)
    safe = redact(text, (*credentials, dsn))
    log = output / f"{package}.log"
    log.write_text(safe, encoding="utf-8")
    started = re.findall(r"^=== RUN\s+(TestR161\w+)\s*$", safe, re.MULTILINE)
    passed = re.findall(r"^--- PASS: (TestR161\w+)\b", safe, re.MULTILINE)
    skips = re.findall(r"^\s*--- SKIP:", safe, re.MULTILINE)
    failures = re.findall(r"^\s*--- FAIL:", safe, re.MULTILINE)
    done = (record["exit"] == 0 and not record["timedOut"] and
            set(started) == set(passed) == EXPECTED[package] and "PASS" in safe.splitlines() and
            len(started) == len(passed) == len(EXPECTED[package]) and not skips and not failures)
    record.update({"seconds": round(time.monotonic() - start, 3), "observedPass": passed,
                   "expectedPass": sorted(EXPECTED[package]), "skips": len(skips),
                   "failures": len(failures), "logSha256": sha(log), "pass": done})
    check(done, f"{package} failed the exact native acceptance matrix")


def names(kind: str) -> set[str]:
    args = ["container", "ls", "--all"] if kind == "container" else ["network", "ls"]
    return set(checked_docker(*args, "--format", "{{.Names}}" if kind == "container" else "{{.Name}}").splitlines())


def cleanup(kind: str, name: str, owner: str, created_id: str | None) -> dict:
    entry = {"kind": kind, "name": name, "removed": False, "absent": False}
    try:
        if name in names(kind):
            metadata = inspect(kind, name)
            require_owned(metadata, kind, name, owner)
            check(created_id is None or metadata["Id"] == created_id, f"{kind} cleanup identity mismatch: {name}")
            options = ("--force",) if kind == "container" else ()
            checked_docker(kind, "rm", *options, metadata["Id"])
            entry["removed"] = True
        entry["absent"] = name not in names(kind)
    except (VerifyError, OSError, ValueError, KeyError, subprocess.TimeoutExpired) as error:
        entry["errorType"] = type(error).__name__
    return entry


def main() -> int:
    global docker_deadline
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--binaries", default=RUNTIME / "r161-repair-backend", type=Path)
    args = parser.parse_args()
    binaries = args.binaries.resolve()
    check(Path.cwd().resolve() == ROOT, "Run from the R161 project root")
    check(binaries.is_relative_to(RUNTIME.resolve()) and "," not in str(binaries), "Binary directory must be in project runtime")

    owner = uuid.uuid4().hex
    prefix = "ccma-r161-verify-" + owner[:12]
    network, database = prefix + "-internal", prefix + "-db"
    test_names = {package: prefix + "-" + package for package in EXPECTED}
    output = RUNTIME / prefix
    output.mkdir()
    evidence = {"startedUtc": stamp(), "owner": owner, "compileReceiptSha256": COMPILE_RECEIPT_SHA,
                "network": network, "database": database, "runs": [], "cleanup": [],
                "totalSeconds": TOTAL_SECONDS, "cleanupReserveSeconds": CLEANUP_RESERVE_SECONDS}
    launched_fixture = False
    start = time.monotonic()
    end = start + TOTAL_SECONDS
    docker_deadline = end - CLEANUP_RESERVE_SECONDS
    try:
        evidence["binarySha256"] = verify_bytes(binaries)
        evidence["localDocker"] = verify_local_docker()
        mysql_id = inspect("image", MYSQL)["Id"]
        check(inspect("image", RUNNER)["Id"] == RUNNER, "Pinned runner image unavailable")
        check(network not in names("network"), "Network name collision")
        check(not ({database, *test_names.values()} & names("container")), "Container name collision")
        launched_fixture = True
        evidence["createdNetworkId"] = checked_docker(
            "network", "create", "--driver", "bridge", "--internal", "--label", f"{OWNERSHIP}={owner}", network,
        )
        net = inspect("network", network)
        require_owned(net, "network", network, owner)
        check(net["Id"] == evidence["createdNetworkId"], "Network ID does not match creation receipt")
        check(net["Internal"] is True and net["Driver"] == "bridge" and not net.get("Containers"),
              "Fresh internal network check failed")

        root_password, test_password = uuid.uuid4().hex, uuid.uuid4().hex
        db_env = dict(os.environ, MYSQL_ROOT_PASSWORD=root_password, MYSQL_PASSWORD=test_password,
                      MYSQL_USER="r161worker", MYSQL_DATABASE="r161")
        evidence["createdDatabaseId"] = checked_docker(
            "run", "--detach", "--name", database, "--label", f"{OWNERSHIP}={owner}",
            "--network", network, "--pull", "never", "--tmpfs", "/var/lib/mysql",
            "-e", "MYSQL_ROOT_PASSWORD", "-e", "MYSQL_PASSWORD", "-e", "MYSQL_USER",
            "-e", "MYSQL_DATABASE", MYSQL, env=db_env,
        )
        ids = (evidence["createdNetworkId"], evidence["createdDatabaseId"])
        evidence["fixture"] = fixture_identity(network, database, owner, ids, mysql_id)
        evidence["readinessAttempts"] = wait_ready(database)
        dsn = f"r161worker:{test_password}@tcp({database}:3306)/r161?charset=utf8mb4&parseTime=true&loc=UTC"
        for package, container in test_names.items():
            fixture_identity(network, database, owner, ids, mysql_id)
            run_package(package, network, container, owner, binaries, output, dsn,
                        (root_password, test_password), evidence["runs"])
    except VerifyError as error:
        evidence["error"] = str(error)
    except (OSError, ValueError, KeyError, subprocess.TimeoutExpired, KeyboardInterrupt) as error:
        # Avoid printing an exception with raw subprocess streams or inspect data.
        evidence["error"] = type(error).__name__
    finally:
        docker_deadline = end
        if launched_fixture:
            targets = [*(("container", name, None) for name in test_names.values()),
                       ("container", database, evidence.get("createdDatabaseId")),
                       ("network", network, evidence.get("createdNetworkId"))]
            for kind, name, created_id in targets:
                evidence["cleanup"].append(cleanup(kind, name, owner, created_id))
        evidence["postSourceBinaryCheck"] = "NOT_RUN"
        if "binarySha256" in evidence:
            try:
                check(verify_bytes(binaries) == evidence["binarySha256"], "Post-run source or binary drift")
                evidence["postSourceBinaryCheck"] = "PASS"
            except (VerifyError, OSError, ValueError, KeyError):
                evidence["postSourceBinaryCheck"] = "FAIL"
        within_budget = time.monotonic() <= end
        clean = bool(evidence["cleanup"]) and all(item["absent"] for item in evidence["cleanup"])
        accepted = ("error" not in evidence and len(evidence["runs"]) == len(EXPECTED) and clean
                    and within_budget and evidence["postSourceBinaryCheck"] == "PASS")
        evidence.update({"finishedUtc": stamp(), "seconds": round(time.monotonic() - start, 3),
                         "pass": accepted, "providerCalls": 0, "verifiedCleanup": clean,
                         "withinBudget": within_budget})
        path = output / "receipt.json"
        path.write_text(json.dumps(evidence, indent=2) + "\n", encoding="utf-8")
        print(f"R161 VERIFY {'PASS' if accepted else 'BLOCKED'}: {path.relative_to(ROOT)}")
    return 0 if accepted else 1


if __name__ == "__main__":
    raise SystemExit(main())
