#!/usr/bin/env python3
# Copyright 2026 Zyvor AI Labs · https://zyvor.dev
# SPDX-License-Identifier: LicenseRef-Zyvor-Production-2.0
"""Run the bash blocks of the README's Quickstart section, as written.

The commands come from README.md, so they cannot drift from what users copy.
Only the edits listed in EDITS are made, and each must match exactly once:
rewording one of those lines fails this check until EDITS is updated.

The vCenter is govmomi's simulator (scripts/quickstart/vcsim). It cannot export
disks, so the CLI is checked as far as discovery, VM selection, validation and
the first export call to vCenter.
"""

import os
import pty
import re
import select
import shutil
import signal
import subprocess
import sys
import tempfile
import time

ROOT = os.path.dirname(os.path.dirname(os.path.dirname(os.path.abspath(__file__))))
# Where the simulator stops an export: it has no OvfManager.CreateDescriptor.
SIMULATOR_LIMIT = "does not implement: CreateDescriptor"


def pick_vm(command):
    """Drive the interactive CLI on a terminal, accepting every default."""
    pid, fd = pty.fork()
    if pid == 0:
        os.execv(command[0], command)
    out, start, last, enters = b"", time.time(), time.time(), 0
    while time.time() - start < 180:
        if select.select([fd], [], [], 1)[0]:
            try:
                data = os.read(fd, 4096)
            except OSError:
                break
            if not data:
                break
            out, last = out + data, time.time()
            if b"\x1b]11;?" in data:  # terminal background colour query
                os.write(fd, b"\x1b]11;rgb:0000/0000/0000\x1b\\")
            if b"\x1b[6n" in data:  # cursor position query
                os.write(fd, b"\x1b[1;1R")
        elif time.time() - last > 3 and enters < 10:
            os.write(fd, b"\r")
            enters, last = enters + 1, time.time()
    else:
        os.kill(pid, signal.SIGKILL)
    os.waitpid(pid, 0)
    text = re.sub(r"\x1b\[[0-9;?]*[a-zA-Z]", "", out.decode("utf-8", "replace"))
    print(text, flush=True)
    for want in ("virtual machine(s)", "SELECTED  DC0_", SIMULATOR_LIMIT):
        if want not in text:
            sys.exit(f"transivaexport: expected {want!r} in its output")


def blocks():
    with open(os.path.join(ROOT, "README.md"), encoding="utf-8") as f:
        readme = f.read()
    section = re.search(r"^## Quickstart\n(.*?)(?=^## )", readme, re.M | re.S)
    if not section:
        sys.exit("README.md has no '## Quickstart' section")
    found = re.findall(r"^```bash\n(.*?)^```", section.group(1), re.M | re.S)
    if not found:
        sys.exit("the Quickstart section has no bash blocks")
    return "\n".join(found)


def main():
    script = blocks()
    wait = (
        "for _ in $(seq 1 60); do curl -sf -o /dev/null -H \"X-API-Key: $TRANSIVA_API_KEY\" "
        "http://localhost:8080/status && break; sleep 1; done"
    )
    edits = [
        # the commit under test instead of the published main branch
        ("git clone https://github.com/zyvorai/zyvor-transiva.git", f"git clone -q '{ROOT}' zyvor-transiva"),
        ("https://vcenter.example.com/sdk", "https://127.0.0.1:8989/sdk"),
        ("./build/transivaexport   # pick a VM", f"python3 '{os.path.abspath(__file__)}' pick ./build/transivaexport"),
        # "in another shell": keep the daemon in the background
        ("./build/transivad\n", f"./build/transivad >transivad.log 2>&1 &\ndaemon=$!; trap 'kill $daemon' EXIT\n{wait}\n"),
        (
            'curl -H "X-API-Key: $TRANSIVA_API_KEY" http://localhost:8080/status',
            'curl -H "X-API-Key: $TRANSIVA_API_KEY" http://localhost:8080/status | tee status.json\n'
            "grep -q '\"total_jobs\"' status.json\n"
            "curl -sSf -o /dev/null http://localhost:8080/web/dashboard/",
        ),
    ]
    for old, new in edits:
        if script.count(old) != 1:
            sys.exit(f"README quickstart changed: expected exactly one {old!r}, update {__file__}")
        script = script.replace(old, new)

    work = tempfile.mkdtemp(prefix="quickstart-")
    simulator = os.path.join(work, "vcsim")
    subprocess.run(["go", "build", "-o", simulator, "./scripts/quickstart/vcsim"], cwd=ROOT, check=True)
    server = subprocess.Popen([simulator])
    try:
        time.sleep(3)
        if server.poll() is not None:
            sys.exit("the vCenter simulator did not start (is port 8989 free?)")
        result = subprocess.run(["bash", "-euxo", "pipefail", "-c", script], cwd=work)
    finally:
        server.terminate()
        server.wait()
        shutil.rmtree(work, ignore_errors=True)
    if result.returncode:
        sys.exit(f"README quickstart failed with status {result.returncode}")
    print("README quickstart passed")


if __name__ == "__main__":
    if sys.argv[1:2] == ["pick"]:
        pick_vm(sys.argv[2:])
    else:
        main()
