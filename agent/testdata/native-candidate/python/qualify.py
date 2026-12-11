"""Materialize held-safe synthetic Python fixes and independently capture their effects."""

import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess
import time


ROOT = Path("/opt/fixture")
OUT = Path("/trial/evidence")
POOL = Path("/trial/wheelpool")
PARENT = "8" * 40
HAND = ["pip-audit", "-r", "requirements.txt", "--no-deps", "--disable-pip", "--strict"]
COMPILE = ["pip-compile", "--no-index", "--find-links", str(POOL), "--no-emit-find-links",
           "--no-strip-extras", "--generate-hashes", "--output-file", "requirements.txt"]


def sha(buf):
    return hashlib.sha256(buf).hexdigest()


def invoke(args, cwd, accepted=(0,)):
    result = subprocess.run(args, cwd=cwd, capture_output=True, timeout=40)
    if result.returncode not in accepted:
        raise RuntimeError(f"{args}: {result.returncode}: {result.stderr.decode(errors='replace')}")
    return result.stdout


def setup(directory):
    directory.mkdir()
    (directory / ".git").mkdir()
    (directory / ".git/HEAD").write_text(PARENT + "\n")


def observe(snapshot, name, declaration=None):
    bundle = OUT / name
    argv = ["audit", "run", "--offline", "--no-cache", "--no-input", "--usage-scan", "off",
            "--target", str(snapshot), "--out", str(bundle)]
    if declaration:
        argv += ["--comparison-context", str(declaration)]
    invoke(argv, snapshot)
    projects = json.loads((bundle / "raw/run.json").read_bytes())["projects"]
    assert len(projects) == 1 and projects[0]["outcome"] == "audited", projects
    passes = [entry["pass"] for entry in projects[0]["python"]]
    assert passes and all(not entry.get("reason") for entry in passes), passes
    return bundle, [sha((bundle / entry["input"]["path"]).read_bytes()) for entry in passes]


def capture_pair(name, before, after):
    corpus = ROOT / "corpus.json"
    corpus_hash = sha(corpus.read_bytes())
    log = OUT / "fixture.log"
    receipts = []
    for stage, path in (("before", before), ("after", after)):
        offset = log.stat().st_size
        _, digests = observe(path, f"{name}-{stage}-observe")
        events = [json.loads(line) for line in log.read_text()[offset:].splitlines()]
        assert events
        request_hash = sha("".join(sorted({event["request_sha256"] for event in events})).encode())
        receipts += [{"request_sha256": request_hash, "response_sha256": checksum,
                      "fixture_sha256": corpus_hash} for checksum in digests]
    declaration = OUT / f"{name}-context.json"
    declaration.write_text(json.dumps({
        "schema": "zazzles.audit.comparison-context/v1", "kind": "declaration",
        "lineage": name, "baseline_revision": PARENT, "project_roots": ["."],
        "resolver": {"executable": "pip-audit", "version": "2.10.1"},
        "runtime": [{"platform": "linux-arm64", "runtime": "python 3.12.12"}],
        "evidence_origin": {"class": "frozen_fixture", "feed_fixture": "native-python-fixture",
                            "feed_fixture_file": str(corpus), "feed_fixture_sha256": corpus_hash,
                            "receipts": receipts},
    }))
    left, left_passes = observe(before, f"{name}-before", declaration)
    right, right_passes = observe(after, f"{name}-after", declaration)
    assert left_passes + right_passes == [item["response_sha256"] for item in receipts]
    comparison = invoke(["audit", "compare", "--before", str(left), "--after", str(right),
                         "--format", "jsonl"], after)
    summary, *rows = map(json.loads, comparison.splitlines())
    assert summary["binding"]["status"] == "bound"
    rows = [row for row in rows if row["kind"] == "advisory"]
    primary = [row for row in rows if row["subject"] == "nc-fixture-py"]
    assert len(primary) == 1, primary
    row = primary[0]
    assert row["precision"] == "record" and row["outcome"] == "cleared", row
    assert row["match_basis"].endswith("+frozen_source"), row
    held = [row for row in rows if row["subject"] == "nc-fixture-py-hold"]
    assert len(held) == (1 if name == "python-hand" else 0)
    assert not held or held[0]["outcome"] == "remaining", held
    counts = summary["counts"]["advisory_transitions"]["whole"]
    assert counts["new"] == 0 and counts["inconclusive"] == 0, counts
    (OUT / f"{name}-comparison.jsonl").write_bytes(comparison)


def handwritten():
    before, after = OUT / "hand-input-before", OUT / "hand-input-after"
    setup(before)
    setup(after)
    pins = "nc-fixture-py==1.0.0\nnc-fixture-py-hold==1.0.0\n"
    for folder in (before, after):
        (folder / "requirements.txt").write_text(pins)
    target = after / "requirements.txt"
    invoke(HAND + ["--fix", "--dry-run", "-f", "json"], after, (0, 1))
    assert target.read_text() == pins
    invoke(HAND + ["--fix", "-f", "json"], after, (0, 1))
    assert target.read_text() == pins.replace("nc-fixture-py==1.0.0", "nc-fixture-py==1.0.1")
    capture_pair("python-hand", before, after)


def compiled():
    before, after = OUT / "compiled-input-before", OUT / "compiled-input-after"
    setup(before)
    setup(after)
    generator_input = "nc-fixture-py>=1.0.0,<2\n"
    for folder in (before, after):
        (folder / "pins.in").write_text(generator_input)
    POOL.mkdir()
    for version, cwd in (("1.0.0", before), ("1.0.1", after)):
        archive = ROOT / "wheels" / f"nc_fixture_py-{version}-py3-none-any.whl"
        shutil.copyfile(archive, POOL / archive.name)
        flags = []
        if cwd == after:
            shutil.copyfile(before / "requirements.txt", after / "requirements.txt")
            flags = ["--upgrade-package", "nc-fixture-py"]
        invoke(COMPILE + flags + ["pins.in"], cwd)
        data = (cwd / "requirements.txt").read_text()
        assert f"nc-fixture-py=={version}" in data and f"--hash=sha256:{sha(archive.read_bytes())}" in data
        assert (cwd / "pins.in").read_text() == generator_input
        invoke(["pip", "install", "--dry-run", "--ignore-installed", "--no-index",
                "--no-cache-dir", "--require-hashes", "--find-links", str(POOL), "-r", "requirements.txt"], cwd)
    capture_pair("python-compiled", before, after)


def main():
    OUT.mkdir()
    for key, path in (("HOME", "/trial/home"), ("TMPDIR", "/trial/tmp")):
        Path(path).mkdir()
        os.environ[key] = path
    os.environ["PIP_DISABLE_PIP_VERSION_CHECK"] = "1"
    with (OUT / "fixture.log").open("wb") as log:
        server = subprocess.Popen(["python", str(ROOT / "fixture-server.py"), str(ROOT), str(ROOT / "tls")],
                                  stdout=log)
        try:
            # The caller starts with fresh loopback and empty caches.
            deadline = time.monotonic() + 2
            while time.monotonic() < deadline:
                from socket import create_connection
                try:
                    with create_connection(("127.0.0.1", 443), timeout=0.1):
                        break
                except OSError:
                    assert server.poll() is None, "HTTPS fixture exited"
                    time.sleep(0.05)
            handwritten()
            compiled()
            bundle = invoke(["tar", "-cf", "-", "-C", "/trial", "evidence"], OUT)
            os.write(1, bundle)
        finally:
            if server.poll() is None:
                server.terminate()
            server.wait(timeout=5)


if __name__ == "__main__":
    main()
