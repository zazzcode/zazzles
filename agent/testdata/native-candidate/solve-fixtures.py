"""Replay the solve command against saved npm, Python, and Composer Audit fixtures."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import shlex
import shutil
import subprocess
import tempfile


REPO = Path(__file__).resolve().parents[3]
FIXTURES = REPO / "audit/testdata/compare"
TOOLS = {"npm": "npm", "python": "pip-audit", "php": "composer"}
OBJECTIVE_SCHEMA = "zazzles.audit.comparison-objective/v1"
CONTEXTS = {"npm": "npm", "python": "python", "php": "composer"}
BEHAVIOR_DEFINITION = b"check that sealed fixture dependency inputs remain readable and parseable"


def sha(data):
    return hashlib.sha256(data).hexdigest()


def canonical(value):
    return json.dumps(value, sort_keys=True, separators=(",", ":")).encode()


def load(path):
    return json.loads(path.read_bytes())


def put(path, value):
    path.write_bytes(canonical(value) + b"\n")
    return path


def compare(audit, before, after):
    run = subprocess.run(
        [audit, "compare", "--before", before, "--after", after, "--format", "jsonl"],
        capture_output=True, check=True,
    )
    rows = [json.loads(line) for line in run.stdout.splitlines()]
    return rows[0], rows[1:]


def install_tool(path, ecosystem, tree):
    tool = path / TOOLS[ecosystem]
    tree = shlex.quote(str(tree))
    if ecosystem == "npm":
        # The npm fixture runner reads its response in the captured project's root.
        tool.write_bytes((REPO / "audit/testdata/fake-tools/tool.sh").read_bytes())
        (path / "bin").mkdir(exist_ok=True)
        (path / "bin/npm-cli.js").touch()
    elif ecosystem == "python":
        tool.write_text("""#!/bin/sh
case "$1" in
  --version) echo 'pip-audit 2.10.1' ;;
  --help) echo '--requirement --no-deps --disable-pip --format --progress-spinner' ;;
  --requirement)
    /bin/cat TREE/all.json
    if /usr/bin/grep -Eq '"vulns":[[:space:]]*\[[[:space:]]*\{' TREE/all.json; then exit 1; fi ;;
  *) exit 98 ;;
esac
""".replace("TREE", tree))
    else:
        tool.write_text("""#!/bin/sh
case "$1" in
  --version) echo 'Composer version 2.11.3 2026-11-24 10:14:18'; exit 0 ;;
esac
case "$2" in
  --help) echo '--locked --format=FORMAT --no-dev --no-interaction --no-plugins --no-scripts'; exit 0 ;;
esac
pass=all
for arg in "$@"; do
  if [ "$arg" = --no-dev ]; then pass=prod; fi
done
/usr/bin/cmp composer.json TREE/composer.json || exit 97
/usr/bin/cmp composer.lock TREE/composer.lock || exit 97
/bin/cat TREE/$pass.json
if /usr/bin/grep -Eq '"advisories"[[:space:]]*:[[:space:]]*\{' TREE/$pass.json; then exit 1; fi
""".replace("TREE", tree))
    tool.chmod(0o700)


def audit_capture(audit, root, plan, ecosystem, name, tree):
    tools = root / "tools"
    tools.mkdir(exist_ok=True)
    install_tool(tools, ecosystem, tree)
    reports = ("all",) if ecosystem == "python" else ("all", "prod")
    feed = sha((root / "feed").read_bytes())
    context = load(FIXTURES / "contexts" / f"{CONTEXTS[ecosystem]}.json")
    context["evidence_origin"] = {
        "class": "frozen_fixture", "feed_fixture": "synthetic-solve-inputs",
        "feed_fixture_file": "feed", "feed_fixture_sha256": feed,
        "receipts": [
            {"fixture_sha256": feed, "request_sha256": sha(scope.encode()),
             "response_sha256": sha((tree / f"{scope}.json").read_bytes())}
            for scope in reports
        ],
    }
    dest = plan / (name + "-bundle")
    home = root / "home"
    home.mkdir(exist_ok=True)
    env = {"PATH": str(tools), "HOME": str(home),
           "FAKE_LOG": str(root / "manager.log"), "FAKE_AUDIT_CODE": "1"}
    run = subprocess.run(
        [audit, "run", "--target", tree, "--out", dest, "--offline", "--no-cache", "--no-input",
         "--comparison-context", put(root / f"{name}-context.json", context)],
        env=env, capture_output=True,
    )
    if run.returncode:
        raise AssertionError(run.stderr.decode())
    return dest


def capture_inputs(bundle):
    capture = load(bundle / "raw/comparison-context.json")
    return {
        file["path"]: file["sha256"]
        for project in capture["observed"]["projects"]
        for file in project["inputs"] if file["state"] == "present"
    }


def prepared_state(plan, name, source, bundle, side_id):
    inputs = capture_inputs(bundle)
    tree = plan / (name + "-inputs")
    for filename, digest in inputs.items():
        data = (source / filename).read_bytes()
        if sha(data) != digest:
            raise AssertionError(f"captured input differs for {name}/{filename}")
        sealed = tree / filename
        sealed.parent.mkdir(parents=True, exist_ok=True)
        sealed.write_bytes(data)
    return {"id": side_id, "bundle": bundle.name, "tree": tree.name, "inputs": inputs}


def check_fixture_inputs(plan, state):
    executed = 0
    for filename in state["inputs"]:
        path = plan / state["tree"] / filename
        if path.suffix == ".json" or path.name == "composer.lock":
            assert isinstance(load(path), dict), path
        elif path.name == "requirements.txt":
            pins = [line for line in path.read_text().splitlines() if line.strip() and not line.startswith("#")]
            assert pins and all("==" in line for line in pins), path
        else:
            continue
        executed += 1
    assert executed > 0
    return {"inputs_sha256": sha(canonical(state["inputs"])), "exit": 0,
            "step_exits": [0], "executed": executed}


def objective_receipt(audit, before, plan, name, objective):
    path = put(plan / name, objective)
    run = subprocess.run(
        [audit, "compare", "--before", before, "--after", before, "--objective", path,
         "--format", "summary"],
        capture_output=True, check=True,
    )
    return {"path": path.name, "sha256": sha(path.read_bytes()),
            "objective_id": json.loads(run.stdout)["objective_id"]}


def safe_npm_state(root):
    base = FIXTURES / "npm/base"
    fix = FIXTURES / "npm/fix-one"
    safe = root / "npm-safe"
    shutil.copytree(base, safe)
    lock = load(base / "package-lock.json")
    updated_lock = load(fix / "package-lock.json")
    for package in ("node_modules/a", "node_modules/a/node_modules/vuln"):
        lock["packages"][package] = updated_lock["packages"][package]
    put(safe / "package-lock.json", lock)
    for scope in ("all", "prod"):
        report = load(fix / f"{scope}.json")
        del report["vulnerabilities"]["clean"]
        report["metadata"]["vulnerabilities"].pop("moderate", None)
        put(safe / f"{scope}.json", report)
    return safe


def fixture_case(audit, helper, root, ecosystem):
    root.mkdir()
    plan = root / "plan"
    plan.mkdir()
    (root / "feed").write_bytes(b"frozen synthetic comparison fixtures")
    base = {"npm": FIXTURES / "npm/base", "python": FIXTURES / "python/before",
            "php": FIXTURES / "composer/record/before"}[ecosystem]
    safe = {"python": FIXTURES / "python/after",
            "php": FIXTURES / "composer/record/after"}.get(ecosystem)
    if ecosystem == "npm":
        safe = safe_npm_state(root)
    candidates = [("safe", safe)]
    if ecosystem == "npm":
        candidates.insert(0, ("unsafe", FIXTURES / "npm/fix-one"))
    before = audit_capture(audit, root, plan, ecosystem, "baseline", base)
    after = audit_capture(audit, root, plan, ecosystem, "safe", safe)
    summary, rows = compare(audit, before, after)
    target = next(row for row in rows if row["kind"] == "advisory" and row["outcome"] == "cleared")
    precision = {"npm": "copy", "python": "record", "php": "record"}[ecosystem]
    assert target["precision"] == precision, target["precision"]
    baseline = prepared_state(plan, "baseline", base, before, summary["before_id"])
    project = {"dir": ".", "ecosystem": ecosystem, "members": ["."]}
    shared_objective = {"schema": OBJECTIVE_SCHEMA, "before_id": baseline["id"], "projects": [project]}
    repair = dict(shared_objective, kind="bounded", scope="all", targets=[
        dict(dir=".", ecosystem=ecosystem, unit=precision, id=target["before"]["units"][0]["id"],
             advisory=target["advisory"]["key"]),
    ])
    threshold = dict(shared_objective, kind="threshold", scope="prod", severity_floor="high")
    definition = sha(BEHAVIOR_DEFINITION)
    baseline_check = check_fixture_inputs(plan, baseline)
    slots = []
    allowed = set()
    for name, tree in candidates:
        bundle = after if name == "safe" else audit_capture(audit, root, plan, ecosystem, name, tree)
        comparison, _ = compare(audit, before, bundle)
        state = prepared_state(plan, name, tree, bundle, comparison["after_id"])
        allowed.update(path for path, digest in state["inputs"].items() if baseline["inputs"].get(path) != digest)
        slots.append(dict(
            id=name, approval="approved", before_id=baseline["id"], candidate=state,
            behavior=[dict(id="fixture-check", definition_sha256=definition,
                           baseline=baseline_check, candidate=check_fixture_inputs(plan, state))],
        ))
    plan_path = put(plan / "plan.json", dict(
        schema="zazzles.native.solve-plan/v1", audit_sha256=sha(audit.read_bytes()),
        feed_sha256=sha((root / "feed").read_bytes()), baseline=baseline,
        repair_objective=objective_receipt(audit, before, plan, "repair.json", repair),
        production_objective=objective_receipt(audit, before, plan, "production.json", threshold),
        allowed_paths=sorted(allowed), required_checks=[
            dict(id="fixture-check", definition_sha256=definition, selects_tests=True)],
        max_attempts=len(slots), total_seconds=30, slots=slots,
    ))
    out = root / "result"
    run = subprocess.run(
        [helper, "solve", "--plan", plan_path, "--plan-sha256", sha(plan_path.read_bytes()), "--out", out],
        env={"ZAZZLES_AUDIT_BIN": str(audit)}, capture_output=True,
    )
    expected = 4 if ecosystem == "npm" else 0
    if run.returncode != expected:
        raise AssertionError((ecosystem, run.returncode, run.stdout, run.stderr))
    result = load(out / "result.json")
    assert result["repair_verified_slot"] == "safe", result
    if ecosystem == "npm":
        assert "selected_slot" not in result, result
        unsafe, safe = result["attempts"]
        assert unsafe["id"] == "unsafe" and unsafe["disposition"] == "retry", unsafe
        assert "new_advisories" in unsafe["repair"]["reasons"], unsafe
        assert unsafe["before_inputs_sha256"] == safe["before_inputs_sha256"], result
        assert safe["id"] == "safe" and result["reason"] == "production_threshold_open", result
    else:
        assert result["selected_slot"] == "safe" and len(result["attempts"]) == 1, result
    if ecosystem == "php":
        residual = result["residuals"]
        stream = (out / residual["path"]).read_bytes()
        assert sha(stream) == residual["sha256"], residual
        rows = (json.loads(line) for line in stream.splitlines()[1:])
        assert any(row["kind"] == "advisory" and row["outcome"] == "remaining" for row in rows)
    print(f"{ecosystem}: {precision} precision, solve exit {expected}")
    return out


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--audit", type=Path, required=True)
    parser.add_argument("--helper", type=Path, required=True)
    parser.add_argument("--scratch", type=Path)
    args = parser.parse_args()
    with tempfile.TemporaryDirectory(prefix="solve-fixtures-", dir=args.scratch) as tmp:
        for ecosystem in TOOLS:
            fixture_case(args.audit.resolve(), args.helper.resolve(), Path(tmp) / ecosystem, ecosystem)


if __name__ == "__main__":
    main()
