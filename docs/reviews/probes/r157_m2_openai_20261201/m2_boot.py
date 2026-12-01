"""Root-only boot, separate live release, and cleanup for the native M2 fixture."""
import argparse
from datetime import datetime, timezone
import hashlib
import http.client
import json
import os
from pathlib import Path
import secrets
import shutil
import subprocess
import sys
import tempfile
import time

from m2_fixture import DIR, MYSQL, app_loopback, execute, persist, read, require, run, utc

APP = "ccm-m2-app"
DB = "ccm-m2-db"
ISOLATED = "ccm-m2-isolated"
EGRESS = "ccm-m2-egress"
VOLUME = "ccm-m2-disposable-db"
OWNER_LABEL = "ccm.m2.owner"
PROJECT = DIR.parents[2]
MODEL = "gpt-5.4-mini-2026-03-17"


def docker(*args, data=None):
    return execute(["docker", *args], f"docker {args[0]}", data).strip()


def inspect(kind, selector, query):
    subcommand = {"network": "network", "volume": "volume", "container": "container",
                  "image": "image"}[kind]
    return docker(subcommand, "inspect", "--format", query, selector)


def network_result(name):
    return json.loads(inspect("container", name, "{{json .NetworkSettings.Networks}}"))


def secret_file(path, data):
    descriptor = os.open(path, os.O_CREAT | os.O_EXCL | os.O_WRONLY, 0o600)
    with os.fdopen(descriptor, "wb") as stream:
        stream.write(data)
        stream.flush()
        os.fsync(stream.fileno())


def private_state(private):
    require(private.is_absolute() and private.is_relative_to(Path(tempfile.gettempdir()).resolve())
            and not private.is_relative_to(PROJECT) and private.name.startswith("ccm-m2-"),
            "private path must be a new ccm-m2-* user-temp folder outside the project")
    return private / "fixture.json"


def new_state(path, app_image, db_image):
    path.parent.mkdir(mode=0o700, parents=False, exist_ok=False)
    state = {
        "owner": secrets.token_hex(24),
        "db_password": secrets.token_hex(24),
        "db_root_password": secrets.token_hex(24),
        "jwt": secrets.token_hex(32),
        "encryption": secrets.token_hex(16),
        "login": "Aa1!" + secrets.token_hex(24),
        "app_image": inspect("image", app_image, "{{.Id}}"),
        "db_image": inspect("image", db_image, "{{.Id}}"),
    }
    secret_file(path, json.dumps(state).encode())
    return state


def owner_arg(state):
    return OWNER_LABEL + "=" + state["owner"]


def owned(kind, name, state, expected=None):
    try:
        label_path = ".Config.Labels" if kind == "container" else ".Labels"
        template = '{{json (index ' + label_path + ' "' + OWNER_LABEL + '")}}'
        label = json.loads(inspect(kind, name, template))
    except RuntimeError:
        return False
    require(label == state["owner"], f"ownership mismatch for {name}")
    if expected:
        actual = inspect(kind, name, "{{.Id}}")
        require(actual == expected, f"identity mismatch for {name}")
    return True


def remove_owned(kind, name, state):
    if not owned(kind, name, state):
        return False
    if kind == "container":
        docker("container", "rm", "-f", name)
    else:
        docker(kind, "rm", name)
    return True


def wait_db():
    until = time.monotonic() + 55
    while time.monotonic() < until:
        try:
            value = docker("exec", "-i", DB, "sh", "-c", MYSQL + " --protocol TCP -h 127.0.0.1", data=b"SELECT 1;")
            if value == "1":
                return
        except RuntimeError:
            pass
        time.sleep(1)
    raise RuntimeError("owned MySQL did not become query-ready in 55 seconds")


def wait_app(port):
    if port == 0:
        status, body = app_loopback(APP, "GET", "/health", timeout=4)
        require(status == 200 and body.get("status") == "ok", "owned app namespace health check failed")
        return
    until = time.monotonic() + 35
    while time.monotonic() < until:
        conn = http.client.HTTPConnection("127.0.0.1", port, timeout=2)
        try:
            conn.request("GET", "/health")
            response = conn.getresponse()
            if response.status == 200 and json.loads(response.read())["status"] == "ok":
                return
        except (OSError, http.client.HTTPException, ValueError, KeyError):
            pass
        finally:
            conn.close()
        time.sleep(1)
    raise RuntimeError("owned native app health endpoint unavailable in 35 seconds")


def launch_app(state, keys, output_tokens, positive):
    egress = "single-complaint" if positive else "closed"
    env = {
        "CCM_M2_EVIDENCE_DIR": "/evidence", "CCM_M2_EGRESS": egress, "GODEBUG": "http2client=0",
        "SERVER_HOST": "0.0.0.0", "SERVER_PORT": "8080", "PRICING_SYNC_ENABLED": "false",
        "DB_HOST": DB, "DB_PORT": "3306", "DB_USER": "ccmm2", "DB_NAME": "ccmm2",
        "DB_PASSWORD": state["db_password"], "JWT_SECRET": state["jwt"], "ENCRYPTION_KEY": state["encryption"],
        "INTERVENTION_MODE": "synthetic", "INTERVENTION_PROVIDER": "openai", "INTERVENTION_MODEL": MODEL,
        "INTERVENTION_ENDPOINT": "https://api.openai.com/v1", "INTERVENTION_API_KEY_FILE": "/fixture-key/provider-key",
        "INTERVENTION_CONFIG_REF": "m2-09-dec01", "INTERVENTION_REQUEST_BYTES": "6000",
        "INTERVENTION_OUTPUT_TOKENS": str(output_tokens), "INTERVENTION_TIMEOUT_SECONDS": "60",
    }
    argv = ["run", "-d", "--pull", "never", "--name", APP, "--label", owner_arg(state),
            "--network", ISOLATED, "--publish", "127.0.0.1::8080",
            "--mount", f"type=bind,source={DIR},target=/evidence",
            "--mount", f"type=bind,source={keys},target=/fixture-key,readonly"]
    for key in env:
        argv.extend(("--env", key))
    child = os.environ | env
    result = subprocess.run(["docker", *argv, state["app_image"]], env=child, capture_output=True,
                            timeout=60, check=False)
    require(result.returncode == 0, f"owned app creation failed (exit {result.returncode})")
    app_id = result.stdout.decode().strip()
    require(len(app_id) == 64 and owned("container", APP, state, app_id), "created app identity mismatch")
    if positive:
        docker("network", "connect", "--gw-priority", "1", EGRESS, APP)
    expected = {ISOLATED, EGRESS} if positive else {ISOLATED}
    require(set(network_result(APP)) == expected, "owned app network attachment mismatch")
    port = 0
    port_record = inspect("container", APP, "{{json .NetworkSettings.Ports}}")
    published = (json.loads(port_record) or {}).get("8080/tcp")
    if published:
        require(len(published) == 1 and published[0]["HostIp"] == "127.0.0.1" and
                published[0]["HostPort"].isdecimal(), "app binding is not loopback-only")
        port = int(published[0]["HostPort"])
    wait_app(port)
    return app_id, port


def driver(phase, port, state):
    os.environ["CCM_M2_FIXTURE_PASSWORD"] = state["login"]
    try:
        run(argparse.Namespace(phase=phase, app=APP, app_binary="/fixture/ccm-m2", db=DB,
                               port=port, internal_network=ISOLATED))
    finally:
        del os.environ["CCM_M2_FIXTURE_PASSWORD"]


def main(args):
    private = args.private.resolve()
    private_json = private_state(private)
    if args.phase == "negative":
        require(1 <= args.output_tokens <= 768, "output token cap must be 1..768")
        require(not (DIR / "runtime-negative.started.json").exists() and not (DIR / "negative.started.json").exists()
                and not (DIR / "live-release.json").exists(),
                "fixture phase already spent or live release prematurely present")
        state = new_state(private_json, args.app_image, args.db_image)
        persist("runtime-negative.started.json", {"utc": utc(), "model": MODEL,
                                                  "app_image": state["app_image"], "db_image": state["db_image"]})
        network_id = docker("network", "create", "--internal", "--label", owner_arg(state), ISOLATED)
        require(owned("network", ISOLATED, state, network_id), "creation lost network identity")
        docker("volume", "create", "--label", owner_arg(state), VOLUME)
        require(owned("volume", VOLUME, state), "volume ownership was not established")
        db_env = os.environ | {"MYSQL_PASSWORD": state["db_password"], "MYSQL_ROOT_PASSWORD": state["db_root_password"]}
        db_argv = ["docker", "run", "-d", "--pull", "never", "--name", DB, "--label", owner_arg(state),
                   "--network", ISOLATED, "--mount", f"type=volume,source={VOLUME},target=/var/lib/mysql",
                   "--env", "MYSQL_DATABASE=ccmm2", "--env", "MYSQL_USER=ccmm2", "--env", "MYSQL_PASSWORD",
                   "--env", "MYSQL_ROOT_PASSWORD", state["db_image"], "--character-set-server=utf8mb4",
                   "--collation-server=utf8mb4_unicode_ci"]
        result = subprocess.run(db_argv, env=db_env, capture_output=True, timeout=60, check=False)
        require(result.returncode == 0, f"owned DB creation failed (exit {result.returncode})")
        db_id = result.stdout.decode().strip()
        require(len(db_id) == 64 and owned("container", DB, state, db_id), "created database identity mismatch")
        require(inspect("container", DB, "{{json .HostConfig.PortBindings}}") in ("null", "{}"),
                "fixture database has a published port")
        wait_db()
        keys = private / "closed"
        keys.mkdir(mode=0o700)
        secret_file(keys / "provider-key", b"synthetic-offline-placeholder")
        app_id, port = launch_app(state, keys, args.output_tokens, False)
        persist("fixture-runtime.json", {"utc": utc(), "app": app_id, "db": db_id, "network": network_id,
                                         "app_image": state["app_image"], "db_image": state["db_image"],
                                         "output_tokens": args.output_tokens, "model": MODEL, "port": port})
        driver("negative", port, state)
        return

    state = json.loads(private_json.read_bytes())
    if args.phase == "resume-negative":
        started = read("runtime-negative.started.json")
        require(started["model"] == MODEL and started["app_image"] == state["app_image"] and
                started["db_image"] == state["db_image"],
                "original image or model drifted")
        require(not any((DIR / name).exists() for name in (
            "negative.started.json", "negative.json", "live-release.json", "fixture-runtime.json",
            "wire-claim.json", "wire-blocked.json", "wire-response.json")),
            "refusing to repeat any recorded negative phase or observe a prior provider effect")
        require(owned("container", DB, state) and owned("volume", VOLUME, state) and
                owned("network", ISOLATED, state), "original owned fixture resources are absent")
        db_id = inspect("container", DB, "{{.Id}}")
        network_id = inspect("network", ISOLATED, "{{.Id}}")
        require(inspect("network", ISOLATED, "{{.Internal}}") == "true" and
                inspect("container", DB, "{{.Image}}") == state["db_image"] and
                inspect("container", DB, "{{json .HostConfig.PortBindings}}") in ("null", "{}") and
                set(network_result(DB)) == {ISOLATED}, "original database identity or isolation drifted")
        mounts = json.loads(inspect("container", DB, "{{json .Mounts}}"))
        require(len(mounts) == 1 and mounts[0].get("Name") == VOLUME and
                mounts[0].get("Destination") == "/var/lib/mysql", "original database volume drifted")
        require(not owned("container", APP, state), "original app was created; do not replay")
        require(not owned("network", EGRESS, state), "egress must remain disabled")
        require(1 <= args.output_tokens <= 768, "output token cap must be 1..768")
        persist("runtime-negative.resume.started.json", {"utc": utc(), "model": MODEL, "db": db_id,
                                                         "network": network_id, "reason": "initial MySQL TCP readiness delay"})
        wait_db()
        keys = private / "closed"
        keys.mkdir(mode=0o700, exist_ok=True)
        key = keys / "provider-key"
        if not key.exists():
            secret_file(key, b"synthetic-offline-placeholder")
        require(key.read_bytes() == b"synthetic-offline-placeholder", "closed credential placeholder changed")
        app_id, port = launch_app(state, keys, args.output_tokens, False)
        persist("fixture-runtime.json", {"utc": utc(), "app": app_id, "db": db_id, "network": network_id,
                                         "app_image": state["app_image"], "db_image": state["db_image"],
                                         "output_tokens": args.output_tokens, "model": MODEL, "port": port})
        driver("negative", port, state)
        return

    if args.phase == "resume-app-loopback":
        resume = read("runtime-negative.resume.started.json")
        started = read("runtime-negative.started.json")
        require(started["model"] == MODEL and started["app_image"] == state["app_image"] and
                started["db_image"] == state["db_image"], "original model or image changed")
        require(not any((DIR / name).exists() for name in (
            "negative.started.json", "negative.json", "live-release.json", "fixture-runtime.json",
            "wire-claim.json", "wire-blocked.json", "wire-response.json")),
            "refusing to repeat recorded negative/provider activity")
        require(owned("container", APP, state) and owned("container", DB, state, resume["db"]) and
                owned("network", ISOLATED, state, resume["network"]) and owned("volume", VOLUME, state) and
                not owned("network", EGRESS, state), "internal fixture ownership changed")
        require(inspect("container", APP, "{{.Image}}") == state["app_image"] and
                inspect("container", DB, "{{.Image}}") == state["db_image"] and
                inspect("container", DB, "{{json .HostConfig.PortBindings}}") in ("null", "{}") and
                inspect("network", ISOLATED, "{{.Internal}}") == "true" and
                set(network_result(APP)) == set(network_result(DB)) == {ISOLATED} and
                docker("exec", APP, "printenv", "CCM_M2_EGRESS") == "closed",
                "original app or database no longer matches closed internal configuration")
        ports = json.loads(inspect("container", APP, "{{json .NetworkSettings.Ports}}")) or {}
        require(all(not value for value in ports.values()), "app unexpectedly has active host port publication")
        require(1 <= args.output_tokens <= 768 and
                docker("exec", APP, "printenv", "INTERVENTION_OUTPUT_TOKENS") == str(args.output_tokens),
                "original output token limit changed")
        app_id = inspect("container", APP, "{{.Id}}")
        wait_app(0)
        persist("runtime-negative.loopback.json", {"utc": utc(), "app": app_id, "db": resume["db"],
                                                   "network": resume["network"], "host_port_published": False})
        persist("fixture-runtime.json", {"utc": utc(), "app": app_id, "db": resume["db"],
                                         "network": resume["network"], "app_image": state["app_image"],
                                         "db_image": state["db_image"], "output_tokens": args.output_tokens,
                                         "model": MODEL, "port": 0})
        driver("negative", 0, state)
        return

    if args.phase == "cleanup":
        for kind, name in (("container", APP), ("container", DB), ("network", EGRESS),
                           ("network", ISOLATED), ("volume", VOLUME)):
            remove_owned(kind, name, state)
        require(not any(owned(kind, name, state) for kind, name in
                        (("container", APP), ("container", DB), ("network", EGRESS),
                         ("network", ISOLATED), ("volume", VOLUME))), "owned resources still present")
        shutil.rmtree(private)
        persist("runtime-cleaned.json", {"utc": utc(), "owned_resources_absent": True})
        return

    release = read("live-release.json")
    negative = read("negative.json")
    runtime = read("fixture-runtime.json")
    require(release.get("model") == MODEL and release.get("output_tokens") == runtime["output_tokens"] and
            release.get("authority") and release.get("conversation_id") == negative["complaint_conversation_id"] and
            release.get("negative_sha256") == hashlib.sha256((DIR / "negative.json").read_bytes()).hexdigest() and
            datetime.now(timezone.utc) < datetime.fromisoformat(release["deadline_utc"].replace("Z", "+00:00")),
            "release is stale, incomplete or bound to different native fixture evidence")
    require(owned("container", APP, state, runtime["app"]) and owned("container", DB, state, runtime["db"]) and
            owned("network", ISOLATED, state, runtime["network"]) and
            set(network_result(DB)) == {ISOLATED} and set(network_result(APP)) == {ISOLATED},
            "reviewed negative app or DB has changed")
    require(not (DIR / "complaint.started.json").exists() and not (DIR / "wire-claim.json").exists() and
            not (DIR / "wire-blocked.json").exists() and not (DIR / "wire-response.json").exists(),
            "complaint or provider slot already used")
    require(args.provider_key_file is not None and not args.provider_key_file.resolve().is_relative_to(PROJECT),
            "authorized provider input must be a local file outside the repo")
    persist("runtime-live.started.json", {"utc": utc(), "authority": release["authority"], "model": MODEL})
    remove_owned("container", APP, state)
    network_id = docker("network", "create", "--label", owner_arg(state), EGRESS)
    require(owned("network", EGRESS, state, network_id), "egress bridge ownership mismatch")
    with tempfile.TemporaryDirectory(prefix="single-key-", dir=private) as key_dir:
        keys = Path(key_dir)
        key = args.provider_key_file.read_bytes()
        require(16 <= len(key.strip()) <= 8192 and b"\n" not in key.strip() and b"\r" not in key.strip(),
                "provider credential format failed")
        secret_file(keys / "provider-key", key)
        del key
        try:
            app_id, port = launch_app(state, keys, runtime["output_tokens"], True)
            persist("runtime-live.app.json", {"utc": utc(), "app": app_id, "db": runtime["db"],
                                             "egress_network": network_id, "app_image": state["app_image"]})
            driver("complaint", port, state)
        finally:
            remove_owned("container", APP, state)


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("phase", choices=("negative", "resume-negative", "resume-app-loopback", "complaint", "cleanup"))
    parser.add_argument("--private", required=True, type=Path)
    parser.add_argument("--app-image", default="ccm-m2-r157:e389026e")
    parser.add_argument("--db-image", default="mysql:8.0")
    parser.add_argument("--output-tokens", type=int, default=768)
    parser.add_argument("--provider-key-file", type=Path)
    try:
        main(parser.parse_args())
    except (RuntimeError, OSError, subprocess.SubprocessError, http.client.HTTPException, ValueError, KeyError) as error:
        sys.exit(str(error))
