# SPDX-License-Identifier: MPL-2.0
"""Run the Go CLI against five existing roots or isolated empty-file fixtures."""
import argparse
import csv
import hashlib
import json
import os
import re
import subprocess
import tempfile
import time
from pathlib import Path

HERE = Path(__file__).resolve().parent
IDS = ("p1", "p2", "p3", "p4", "p5")


def read_table(name):
    with (HERE / name).open(encoding="utf-8", newline="") as stream:
        return list(csv.DictReader(stream, delimiter="\t"))


def verify_inputs():
    for line in (HERE / "protocol.sha256").read_text().splitlines():
        expected, name = line.split()
        raw = (HERE / name).read_bytes().replace(b"\r\n", b"\n")
        if hashlib.sha256(raw).hexdigest() != expected:
            raise ValueError(f"Changed input: {name}")


def fixtures(base, decisions):
    roots = {pid: base / pid for pid in IDS}
    for d in decisions:
        root = roots[d["project"]]
        file = (root / d["ref"]).resolve()
        if not file.is_relative_to(root):
            raise ValueError("Fixture escapes temporary directory")
        file.parent.mkdir(parents=True, exist_ok=True)
        file.touch(exist_ok=False)
    return roots


def register(cli, roots, decisions):
    discovery = {}
    for pid, root in roots.items():
        status = cli("init", pid, str(root))
        discovery[pid] = status.splitlines()[-1]
        for d in decisions:
            if d["project"] == pid:
                cli("decide", pid, d["decision"], "--why", d["why"],
                    "--tags", d["tag"], "--ref", d["ref"])
    for pid, root in roots.items():
        report = json.loads(cli("check", "--format", "json", cwd=root))
        if report["id"] != pid or report["activeCount"] != 5 or report["findings"]:
            raise ValueError(f"Discovery or reference failure: {pid}")
    return discovery


def sample(cli, root, task, rules):
    packets, times = [], []
    for _ in range(3):
        start = time.perf_counter_ns()
        text = cli("handoff", task["task"], "--max-chars", "1500", "--lang", "pt-BR", cwd=root)
        times.append(round((time.perf_counter_ns() - start) / 1e6, 3))
        packets.append(text)
    if len(set(packets)) != 1 or len(text) > 1500:
        raise ValueError("Unstable or oversized handoff")
    if text.splitlines()[0] != "FireSymbio handoff v1 | " + task["project"]:
        raise ValueError("Wrong project")
    ids = [int(n) for n in re.findall(r"^    - DEC-(\d+):", text, re.M)]
    for n in ids:
        rule = rules[n-1]
        if not all(rule[key] in text for key in ("decision", "why", "ref")):
            raise ValueError("Incomplete or unrelated decision")
    return {"selected": ids, "handoff": text, "ms": times}


def collect(binary, roots, store, rules):
    def cli(*args, cwd=None):
        env = dict(os.environ, FIRESYMBIO_HOME=str(store), FIRESYMBIO_LANG="en")
        return subprocess.check_output([binary, *args], cwd=cwd, env=env,
                                       encoding="utf-8", timeout=15).removesuffix("\n")

    discovery = register(cli, roots, rules)
    manual = (HERE / "manual.md").read_text(encoding="utf-8").strip().split("\n\n")
    result = {"discovery": discovery, "tasks": []}
    for task in read_table("tasks.tsv"):
        pid = task["project"]
        note = manual[IDS.index(pid)]
        if not note.startswith("# " + pid + "\n"):
            raise ValueError("Misaligned manual section")
        local = [d for d in rules if d["project"] == pid]
        data = sample(cli, roots[pid], task, local)
        result["tasks"].append(dict(task, manual=note, **data))
    return result


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("binary", type=Path, help="Trusted FireSymbio binary")
    parser.add_argument("roots", nargs="*", type=Path, help="Five read-only roots, in p1..p5 order")
    args = parser.parse_args()
    verify_inputs()
    rules = read_table("decisions.tsv")
    paths = [path.resolve(strict=True) for path in args.roots]
    if paths and (len(paths) != 5 or len(set(paths)) != 5 or not all(p.is_dir() for p in paths)):
        parser.error("Provide five distinct directories or none")
    tmp = Path(tempfile.gettempdir()).resolve()
    if any(tmp.is_relative_to(root) for root in paths):
        parser.error("Choose a temporary directory outside the projects")
    with tempfile.TemporaryDirectory(dir=tmp) as folder:
        base = Path(folder)
        roots = dict(zip(IDS, paths)) if paths else fixtures(base, rules)
        report = collect(args.binary.resolve(strict=True), roots, base / "store", rules)
        print(json.dumps(report, ensure_ascii=False, indent=2))


if __name__ == "__main__":
    main()
