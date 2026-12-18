"""End-to-end tests with synthetic data only."""
import json
import re
import subprocess
import tempfile
from pathlib import Path


def run(*args, expected=0, reply="", obs=False):
    exe = "bin/aadn-observatory" if obs else "bin/aadn"
    p = subprocess.run([exe, *args], input=reply, capture_output=True, text=True, timeout=10)
    if p.returncode != expected or str(root) in p.stderr:
        raise RuntimeError((args[0], p.returncode, p.stderr))
    return p.stdout


def snapshot(text):
    return re.search(r"^snapshot_id=([0-9a-f]{32})$", text, re.M)[1]


with tempfile.TemporaryDirectory() as tmp:
    root = Path(tmp)
    ws = ["--workspace", root]
    run("init", *ws)
    observe = ["observe", *ws, "--save", "--inventory"]
    run(*observe, "testdata/synthetic/invalid.json", expected=2)
    run(*observe, root / "missing", expected=3)
    assert not list((root / "snapshots").iterdir())
    first = snapshot(run(*observe, "testdata/synthetic/inventory.json"))
    path = root / "snapshots" / (first + ".json")
    data = json.loads(run("report", "--snapshot", path))
    assert {e["classification_state"] for e in data["entries"]} == {"recognized", "unclassified"}
    assert data["entries"][0]["capabilities_declared"]["read"] == "unknown"
    second = snapshot(run("correct", *ws, "--snapshot", first, "--product", "Codex", "--category", "related_tool"))
    third = snapshot(run("correct", *ws, "--snapshot", second, "--product", "Codex", "--exclude"))
    assert third in run("history", *ws)
    assert "user_corrected" in run("compare", *ws, "--a", first, "--b", second)
    assert "codex" in run("compare", *ws, "--a", second, "--b", third)
    out = root / "private-name.json"
    export = ["contribute", "--snapshot", path, "--exclude", "unknown", "--out", out]
    run(*export, reply="no\n", expected=5)
    run(*export, "--yes", expected=2)
    assert not out.exists()
    preview = run(*export, reply="EXPORTAR\n")
    body = out.read_text()
    assert body == preview[preview.index("{"):preview.rindex("}")+1]
    c = json.loads(body)
    assert set(c) == set("schema contribution_id period taxonomy_version coverage environment categories".split())
    assert c["categories"] == [{"category": "coding_agent", "count": 1}]
    assert c["period"] == data["captured_at"][:7]
    imp = ["import", *ws, out]
    assert json.loads(run(*imp, obs=True))["accepted"] == [c["contribution_id"]]
    assert json.loads(run(*imp, obs=True))["duplicate"] == [c["contribution_id"]]
    c["environment"] = "server"
    out.write_text(json.dumps(c))
    assert json.loads(run(*imp, obs=True, expected=2))["rejected"] == ["conflict"]
    out.write_text(body + "{}")
    run(*imp, obs=True, expected=2)
    out.write_text(body.replace("aadn-contribution/1", "aadn-contribution/2"))
    run(*imp, obs=True, expected=4)
    out.write_bytes(b" " * 65537)
    run(*imp, obs=True, expected=2)
    assert "private-name" not in (root / "contributions/state.json").read_text()
    for fmt in ["html", "json"]:
        dest = root / ("report." + fmt)
        run("report", *ws, "--format", fmt, "--out", dest, obs=True)
        report = dest.read_text()
        assert "coding_agent" not in report and c["contribution_id"] not in report
    r = json.loads(report)
    assert (r["imports_total"], r["contributions_active"], r["imports_conflict"], r["contributions_rejected"]) == (6, 1, 1, 4)
    run("exclude", *ws, "--id", c["contribution_id"], obs=True)
    run("delete", *ws, "--snapshot", first, expected=5)
    assert path.exists()
    run("delete", *ws, "--snapshot", first, "--yes")
    assert not path.exists() and second in run("history", *ws)
    print("Synthetic E2E passed")
