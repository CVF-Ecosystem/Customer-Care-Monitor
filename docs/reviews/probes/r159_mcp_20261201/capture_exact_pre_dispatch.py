"""Read-only capture of one real trusted Core pre-dispatch run from project root."""

import argparse
import hashlib
import subprocess
import sys
from pathlib import Path


parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument("packet", help="project-relative docs/work_orders Markdown path")
args = parser.parse_args()
root = Path.cwd().resolve()
packet = (root / args.packet).resolve()
if not packet.is_relative_to(root / "docs/work_orders") or packet.suffix != ".md":
    parser.error("packet must be a Markdown work order inside the project")

packet_arg = packet.relative_to(root).as_posix()
core = root.parent / ".Controlled-Vibe-Framework-CVF"
runner = core / "scripts/lib/downstream_governance/cvf_downstream_gate_runner.py"
before = hashlib.sha256(packet.read_bytes()).hexdigest()
result = subprocess.run([
    sys.executable, "-B", str(runner), "run", "--trusted", "--phase", "pre-dispatch",
    "--project-root", ".", "--packet", packet_arg, "--json", "--no-receipt",
], capture_output=True, text=True, encoding="utf-8", errors="strict", timeout=90)
after = hashlib.sha256(packet.read_bytes()).hexdigest()

print(f"PACKET: {packet_arg}")
print(f"PACKET_SHA256_BEFORE: {before}")
print("RUNNER_STDOUT_BEGIN")
print(result.stdout, end="" if result.stdout.endswith("\n") else "\n")
print("RUNNER_STDOUT_END")
print("RUNNER_STDERR_BEGIN")
print(result.stderr, end="" if result.stderr.endswith("\n") else "\n")
print("RUNNER_STDERR_END")
print(f"RUNNER_EXIT_CODE: {result.returncode}")
print(f"PACKET_SHA256_AFTER: {after}")
if before != after:
    print("Packet drift during invocation; disregard this result.", file=sys.stderr)
    raise SystemExit(3)
raise SystemExit(result.returncode)
