"""Run the npm batch fixture and independently replay the reviewed checkpoint."""

import argparse
import base64
import hashlib
import json
import os
from pathlib import Path
import shutil
import subprocess


FIXTURE = Path(__file__).resolve().parent
REPO = FIXTURE.parents[3]
ALPHA = "nc-fixture-alpha"
HOLD = "nc-fixture-hold"
DRIVER = "/opt/zazzles/batch-driver"
BASE = "zazzles-framework11-node:frozen-fixture"
REVISION = "8" * 40


def digest(data):
    return hashlib.sha256(data).hexdigest()


def sha(path):
    return digest(path.read_bytes())


def object_sha(value):
    return digest(json.dumps(value, separators=(",", ":")).encode())


def load(path):
    return json.loads(path.read_bytes())


def save(path, value):
    path.write_text(json.dumps(value, indent=2) + "\n")
    return path


def run(*args, env=None, codes=(0,)):
    result = subprocess.run(args, env=env, capture_output=True, timeout=240)
    if result.returncode not in codes:
        raise SystemExit(
            f"{' '.join(map(str, args))} exited {result.returncode}\n"
            f"{result.stdout.decode(errors='replace')}{result.stderr.decode(errors='replace')}"
        )
    return result.stdout


def build_and_seed(root):
    platform = run("docker", "image", "inspect", "--format", "{{.Os}}/{{.Architecture}}", BASE)
    assert platform.strip() == b"linux/arm64"
    iid = root / "image-id"
    run("docker", "build", "--platform", "linux/arm64", "--pull=false", "--network=none",
        "--provenance=false", "--iidfile", iid, FIXTURE)
    image = iid.read_text().strip()
    seed = run(
        "docker", "run", "--rm", "--pull=never", "--network=none", "--read-only",
        "--user", "65534:65534", "--cap-drop=ALL", "--security-opt=no-new-privileges",
        "--tmpfs", "/trial:rw,nosuid,nodev,noexec,size=64m,mode=1777",
        "-e", "HOME=/trial/.home", "-e", "TMPDIR=/trial/.tmp",
        "--entrypoint", DRIVER, image, "--seed",
    )
    return image, json.loads(seed)


def catalog(seed):
    versions = {ALPHA: ["1.0.0", "1.0.1"], HOLD: ["1.0.0"]}
    packages = {}
    for name, available in versions.items():
        report = seed["registry"][name]
        packages[name] = {
            "coverage": "listed_versions", "versions": available, "advisories": [{
                "source": report["id"], "name": name, "title": report["title"],
                "url": report["url"], "severity": report["severity"],
                "range": report["vulnerable_versions"],
            }],
        }
    return {
        "schema_version": 1, "authority": "https://registry.npmjs.org",
        "captured_at": "2026-11-29T00:00:00Z", "predicate": "npm-semver-v1",
        "packages": packages,
    }


def start_capture(audit, root, plan, tree, seed):
    reports = root / "native-reports"
    reports.mkdir()
    for scope in ("all", "prod"):
        (reports / f"{scope}.json").write_bytes(base64.b64decode(seed[scope]))
    tools = root / "tools"
    tools.mkdir()
    shim = tools / "npm"
    shutil.copyfile(REPO / "audit/testdata/fake-tools/tool.sh", shim)
    shim.chmod(0o700)
    (tools / "bin").mkdir()
    (tools / "bin/npm-cli.js").touch()
    home = root / "home"
    home.mkdir()
    log = root / "npm-capture.log"
    # The host Audit executable captures the two actual Docker npm responses
    # while the saved-output adapter keeps the host independent of Node/npm.
    env = {"PATH": str(tools), "HOME": str(home), "FAKE_REPORT_DIR": str(reports), "FAKE_LOG": str(log)}
    declaration = {
        "schema": "zazzles.audit.comparison-context/v1", "kind": "declaration",
        "lineage": "offline-npm-batch", "baseline_revision": REVISION, "project_roots": ["."],
        "resolver": {"executable": "npm", "version": "12.2.0"},
        "runtime": [{"platform": "linux-arm64", "runtime": "node 24.21.0"}],
        "evidence_origin": {"class": "saved_outputs"},
    }
    start = plan / "start"
    export = plan / "export"
    feed = save(root / "catalog.json", catalog(seed))
    run(audit, "run", "--offline", "--no-cache", "--no-input", "--usage-scan", "off",
        "--target", tree, "--out", start, "--comparison-context", save(root / "start.json", declaration),
        "--export-frozen-input", export, "--frozen-catalog", feed, "--frozen-catalog-sha256", sha(feed), env=env)
    for scope in ("include", "omit"):
        assert log.read_text().count(f"\taudit --json --{scope}=dev\t") == 1
    snapshot = export / "snapshot.json"
    declaration["evidence_origin"] = {
        "class": "frozen_fixture", "feed_fixture": "offline-npm-batch",
        "feed_fixture_file": snapshot.name, "feed_fixture_sha256": sha(snapshot),
    }
    return start, snapshot, save(export / "context.json", declaration)


def local_replay(audit, tree, context, out):
    env = {"HOME": str(out.parent / "home"), "PATH": "/nonexistent"}
    run(audit, "run", "--frozen-input", "--comparison-context", context, "--target", tree, "--out", out, env=env)
    return out


def gate(audit, before, after, output, codes=(0,)):
    data = run(audit, "compare", "--before", before, "--after", after, "--gate", "--format", "jsonl",
               env={}, codes=codes)
    output.write_bytes(data)
    header, details = data.split(b"\n", 1)
    summary = json.loads(header)
    rows = [json.loads(line) for line in details.splitlines()]
    assert summary["status"] == "complete" and summary["detail_sha256"] == digest(details)
    return summary, {row["subject"]: row for row in rows if row["kind"] == "advisory"}


def identity(row, side):
    project = row["project"]
    [unit] = row[side]["units"]
    return {
        "dir": project["dir"], "ecosystem": project["ecosystem"], "unit_id": unit["id"],
        "advisory": row["advisory"]["key"],
    }


def key(row, side):
    return "|".join(identity(row, side).values())


def check_behavior(check, steps):
    assert check["command"] == DRIVER
    assert len(check["steps"]) == check["executed"] == steps
    assert check["exit"] == 0 and check["step_exits"] == [0] * steps


def run_batch(audit, candidate, root):
    image, seed = build_and_seed(root)
    plan = root / "approved"
    tree = plan / "tree"
    tree.mkdir(parents=True)
    originals = {name: base64.b64decode(data) for name, data in seed["inputs"].items()}
    for name, data in originals.items():
        (tree / name).write_bytes(data)

    start, snapshot, context = start_capture(audit, root, plan, tree, seed)
    full, full_rows = gate(audit, start, start, root / "full-start.jsonl", (0, 4))
    assert full["before_id"] == full["after_id"] == load(snapshot)["start_bundle_id"]
    local = local_replay(audit, tree, context, root / "baseline")
    baseline, rows = gate(audit, local, local, root / "baseline.jsonl")
    assert set(full_rows) == set(rows) == {ALPHA, HOLD}
    for name, row in rows.items():
        assert row["precision"] == "copy" and row["outcome"] == "remaining"
        assert key(row, "before") == key(full_rows[name], "before")

    def receipt(path):
        return {"path": path.relative_to(plan).as_posix(), "sha256": sha(path)}

    inputs = [
        {"path": name, "kind": kind, "sha256": digest(originals[name])}
        for name, kind in (("package.json", "manifest"), ("package-lock.json", "lock"), (".npmrc", "config"))
    ]
    group = "refresh-alpha"
    release = seed["release"].replace(".000Z", "Z")
    approved = {
        "schema": "zazzles.native.batch-plan/v1",
        "tree": tree.name, "start_bundle": start.name, "baseline_id": baseline["before_id"],
        "baseline_revision": REVISION, "audit_sha256": sha(audit), "snapshot": receipt(snapshot),
        "context": receipt(context), "image": image, "driver_sha256": sha(FIXTURE / "batch-driver"),
        "inputs": inputs, "allowed_paths": ["package-lock.json"],
        "releases": [{"group": group, "package": ALPHA, "version": "1.0.1", "published_at": release}],
        "minimum_release_age_hours": 24,
        "groups": [{"id": group, "route": "refresh", "priority": 1, "selectors": [ALPHA],
                    "targets": [identity(rows[ALPHA], "before")]}],
        "budget": {"attempts": 4, "total_seconds": 90, "full_seconds": 25, "batch_size": 2},
    }
    document = save(plan / "plan.json", approved)

    def input_sha(inventory, side):
        return object_sha({
            "Inputs": sorted(inventory, key=lambda item: item["path"]),
            "Side": side, "Audit": sha(audit), "Context": sha(context),
        })

    output = root / "batch"
    env = {"PATH": os.environ["PATH"], "ZAZZLES_AUDIT_BIN": str(audit), "ZAZZLES_BATCH_IMAGE_ID": image}
    if "HOME" in os.environ:
        env["HOME"] = os.environ["HOME"]
    run(candidate, "batch", "--plan", document, "--plan-sha256", sha(document), "--out", output, env=env)
    result = load(output / "result.json")
    assert result["stop"] == "verified" and result["attempts"] == 1, result
    assert result["cleared"] == [key(rows[ALPHA], "before")]
    assert result["remaining"] == [{"id": key(rows[HOLD], "before"), "reason": "remaining"}]
    authorization = load(output / "authorization.json")
    assert authorization == {
        "audit_sha256": sha(audit), "baseline_revision": REVISION, "driver_sha256": approved["driver_sha256"],
        "image": image, "plan_sha256": sha(document), "snapshot_sha256": sha(snapshot),
    }
    baseline_sha = input_sha(inputs, baseline["before_id"])
    start_checks = load(output / "baseline-checks.json")
    assert [item["tier"] for item in start_checks] == ["fast", "full"]
    for count, item in enumerate(start_checks, 1):
        assert item["state"] == baseline["before_id"] and item["check"]["input_sha256"] == baseline_sha
        check_behavior(item["check"], count)
    assert list(map(json.loads, (output / "ledger.jsonl").read_bytes().splitlines())) == result["ledger"]
    [accepted] = result["ledger"]
    assert accepted["outcome"] == "accepted" and accepted["group_ids"] == [group] and accepted["cleared"] == 1
    assert accepted["resolver"] == image + "/" + approved["driver_sha256"]
    assert accepted["input"] == baseline_sha
    assert accepted["policy"] == object_sha({
        "profile": "npm-offline-refresh/v1", "snapshot": sha(snapshot), "age_floor": 24,
        "groups": approved["groups"], "releases": approved["releases"], "allowed_paths": approved["allowed_paths"],
    })

    [selected] = result["checkpoints"]
    assert selected == result["selected"]
    checkpoint = output / selected
    checkpoint_lock = checkpoint / "package-lock.json"
    lock = checkpoint_lock.read_bytes()
    assert lock == base64.b64decode(seed["expected_lock"]) and lock != originals["package-lock.json"]
    reviewed = load(checkpoint / "checkpoint.json")
    assert reviewed["sequence"] == 1
    assert reviewed["postimages"] == [{"path": checkpoint_lock.name, "sha256": digest(lock)}]
    assert reviewed["inputs"] == [
        {**item, "sha256": digest(lock) if item["path"] == checkpoint_lock.name else item["sha256"]}
        for item in inputs
    ]
    reviewed_sha = input_sha(reviewed["inputs"], reviewed["side_id"])
    checks = result["verification"]
    assert [item["tier"] for item in checks] == ["fast", "full"]
    for count, item in enumerate(checks, 1):
        assert item["state"] == reviewed["side_id"] and item["check"]["input_sha256"] == reviewed_sha
        check_behavior(item["check"], count)
    assert checks[-1]["check"] == result["full"]
    assert {p.name: p.read_bytes() for p in tree.iterdir()} == originals

    independent = root / "independent" / tree.name
    shutil.copytree(tree, independent)
    (independent / checkpoint_lock.name).write_bytes(lock)
    fixed = local_replay(audit, independent, context, root / "independent-bundle")
    summary, outcomes = gate(audit, local, fixed, root / "independent-gate.jsonl")
    assert summary["before_id"] == baseline["before_id"] and summary["after_id"] == reviewed["side_id"]
    stored = output / reviewed["audit_directory"] / "original.jsonl"
    retained_gate = json.loads(stored.read_bytes().split(b"\n", 1)[0])
    for field in ("before_id", "after_id", "comparison_id", "detail_sha256"):
        assert summary[field] == retained_gate[field]
    counts = summary["counts"]["advisory_transitions"]["whole"]
    assert {k: counts[k] for k in ("cleared", "remaining", "new", "inconclusive")} == {
        "cleared": 1, "remaining": 1, "new": 0, "inconclusive": 0,
    }
    assert set(outcomes) == {ALPHA, HOLD}
    assert outcomes[ALPHA]["precision"] == outcomes[HOLD]["precision"] == "copy"
    assert outcomes[ALPHA]["outcome"] == "cleared" and outcomes[HOLD]["outcome"] == "remaining"
    assert key(outcomes[ALPHA], "before") == result["cleared"][0]
    assert key(outcomes[HOLD], "after") == result["remaining"][0]["id"]
    missing_image = root / "missing-image"
    env.pop("ZAZZLES_BATCH_IMAGE_ID")
    stdout = run(candidate, "batch", "--plan", document, "--plan-sha256", sha(document),
                 "--out", missing_image, env=env, codes=(4,))
    assert json.loads(stdout) == {"stop": "runtime_unavailable", "offered": False}
    held = load(missing_image / "result.json")
    assert held["stop"] == "runtime_unavailable" and held["attempts"] == 0 and "selected" not in held
    assert held["remaining"] == [
        {"id": row_id, "reason": "runtime_unavailable"}
        for row_id in sorted(key(row, "before") for row in rows.values())
    ]
    assert (missing_image / "ledger.jsonl").read_bytes() == b""
    print(f"Verified offline npm checkpoint {digest(lock)} via {summary['comparison_id']}")
    print("Verified missing OCI approval holds both baseline advisories")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("audit", type=Path)
    parser.add_argument("native_candidate", type=Path)
    parser.add_argument("new_output_directory", type=Path)
    args = parser.parse_args()
    args.new_output_directory.mkdir(mode=0o700)
    run_batch(args.audit.resolve(strict=True), args.native_candidate.resolve(strict=True),
              args.new_output_directory.resolve(strict=True))


if __name__ == "__main__":
    main()
