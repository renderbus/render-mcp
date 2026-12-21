"""Offline by default. An optional trusted rft path enables version only."""
import json
import os
from pathlib import Path
import subprocess
import sys
import tempfile

job = "job_01ARZ3NDEKTSV4RRFFQ69G5FAV"
cases = dict(rft_version={}, rft_task_list={}, rft_task_get=dict(task_id="3"),
             rft_task_frames=dict(task_id="3"), rft_job_list={}, rft_job_get=dict(job_id=job))


def check(cli, name):
    requests = [
        ("initialize", dict(protocolVersion="2025-06-18", capabilities={},
                            clientInfo=dict(name="smoke", version="1"))),
        ("notifications/initialized", {}),
        ("tools/list", {}),
        ("tools/call", dict(name=name, arguments=cases[name])),
    ]
    lines = []
    for i, (method, params) in enumerate(requests):
        msg = dict(jsonrpc="2.0", method=method, params=params)
        if i != 1:
            msg["id"] = i
        lines.append(json.dumps(msg))
    p = subprocess.run([str(exe), "--rft", str(cli)], text=True, capture_output=True,
                       input="\n".join(lines)+"\n", timeout=15, check=True)
    assert not p.stderr and "PRIVATE" not in p.stdout
    init, listing, call = [json.loads(line) for line in p.stdout.splitlines()]
    assert init["result"]["protocolVersion"] == "2025-06-18"
    tools = listing["result"]["tools"]
    assert sorted(t["name"] for t in tools) == sorted(cases)
    assert all(t["annotations"]["readOnlyHint"] for t in tools)
    result = call["result"]
    assert call["id"] == 3 and result["isError"] == (not cli)
    data = result["structuredContent"]
    assert data == json.loads(result["content"][0]["text"])
    if not cli:
        assert data["error"] == "CLI_NOT_CONFIGURED"
    print(name, data)


with tempfile.TemporaryDirectory() as tmp:
    root = Path(tmp).resolve()
    for key in ("RFT_DATA_DIR", "RFT_TEMP_DIR", "RFT_SHARED_DIR"):
        os.environ[key] = str(root / key)
    exe = root / "bridge.exe"
    fake = root / "fake.exe"
    for target, package in [(exe, "./cmd/renderbus-mcp"), (fake, "./testdata/fakerft")]:
        subprocess.run(["go", "build", "-trimpath", "-o", str(target), package], check=True)
    check("", "rft_version")
    for tool in cases:
        check(fake, tool)
    if len(sys.argv) == 2:
        check(Path(sys.argv[1]).resolve(strict=True), "rft_version")
