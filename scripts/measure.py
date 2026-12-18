"""Linux. One synthetic run, from observer startup through snapshot write."""
import json
import os
import subprocess
import tempfile
import time
from pathlib import Path

with tempfile.TemporaryDirectory() as tmp:
    root = Path(tmp)
    inventory = root / "synthetic.json"
    inventory.write_text(json.dumps(dict(schema="aadn-inventory/1", coverage="partial",
        entries=[dict(product="Codex", version_declared=str(i)) for i in range(1000)])))
    (root / "snapshots").mkdir()
    start = time.perf_counter()
    child = subprocess.Popen(["bin/aadn", "observe", "--workspace", root, "--inventory", inventory,
                    "--save"], stdout=subprocess.DEVNULL)
    _, status, usage = os.wait4(child.pid, 0)
    child.returncode = os.waitstatus_to_exitcode(status)
    if child.returncode:
        raise SystemExit(child.returncode)
    print("seconds", time.perf_counter() - start)
    print("peak RSS KiB", usage.ru_maxrss)
    for name in ("aadn", "aadn-observatory"):
        print(name, "bytes", (Path("bin") / name).stat().st_size)
