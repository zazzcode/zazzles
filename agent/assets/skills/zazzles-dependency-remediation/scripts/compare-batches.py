"""Verify an approved bounded objective using Audit’s public saved-pair API."""
import argparse
import hashlib
import json
import os
import re
import subprocess
import sys
from pathlib import Path

LIMIT = 1 << 20
SUMMARY_LIMIT = 1 << 14
CAP_ERROR = re.compile(r"the reconciled summary is ([0-9]+) bytes, over its 16384-byte cap")


class Hold(ValueError):
    """A comparison cannot support the approved claim."""


def require(ok, message):
    if not ok:
        raise Hold(message)


def digest(data):
    return hashlib.sha256(data).hexdigest()


def file_digest(path):
    result = hashlib.sha256()
    with path.open("rb") as f:
        for block in iter(lambda: f.read(1 << 20), b""):
            result.update(block)
    return result.hexdigest()


def document(data):
    def unique(pairs):
        obj = dict(pairs)
        require(len(obj) == len(pairs), "duplicate JSON field")
        return obj
    return json.loads(data.decode("utf-8"), object_pairs_hook=unique)


def encoded(obj):
    return (json.dumps(obj, sort_keys=True, separators=(",", ":"), ensure_ascii=False) + "\n").encode()


def identity(value, prefix):
    return isinstance(value, str) and re.fullmatch(prefix + "[0-9a-f]{64}", value)


def target_key(t):
    return "|".join((t["unit"], t["ecosystem"] + ":" + t["dir"], t["id"], t["advisory"]))


def compare(args, name, before, after, objective=None):
    command = [str(args.audit), "compare", "--before", str(before), "--after", str(after), "--format", "summary"]
    if name != "parent":
        command.append("--gate")
    if objective is not None:
        path = args.out / (name + "-objective.json")
        path.write_bytes(encoded(objective))
        command.extend(["--objective", str(path)])
    run = subprocess.run(command, env={}, capture_output=True, timeout=180, check=False)
    if run.returncode:
        (args.out / (name + "-error.json")).write_bytes(run.stderr)
        err = document(run.stderr)
        if run.returncode == 4 and err.get("error") == "promotion_held":
            (args.out / (name + "-summary.json")).write_bytes(run.stdout)
            raise Hold(f"{name}: {', '.join(err['reasons'])}")
        limit = CAP_ERROR.fullmatch(err.get("message", ""))
        if (objective is not None and run.returncode == 3 and err.get("error") == "comparison_limit"
                and limit and int(limit[1]) > SUMMARY_LIMIT):
            return None
        raise Hold(f"{name}: Audit exit {run.returncode} ({err.get('error', 'unknown')})")
    require(len(run.stdout.rstrip(b"\n")) <= SUMMARY_LIMIT, "oversized Audit summary")
    (args.out / (name + "-summary.json")).write_bytes(run.stdout)
    summary = document(run.stdout)
    require(summary["schema"] == "zazzles.audit.comparison/v1" and summary["kind"] == "summary"
            and summary["algorithm"] == "audit-compare-1", "unsupported Audit output")
    require(all(identity(summary[k], p) for k, p in
                (("before_id", "s-"), ("after_id", "s-"), ("comparison_id", "x-"), ("detail_sha256", ""))),
            "invalid comparison identity")
    require(summary["binding"]["status"] == "bound" and summary["status"] in ("complete", "partial"),
            f"{name}: unbound or incomparable")
    require(summary["before_id"] == args.before_id, f"{name}: wrong parent side")
    if objective is None:
        require(summary["objective_id"] is None and summary["objective_result"] is None, "expected descriptive result")
    return summary


def whole_counts(summary):
    return {kind: summary["counts"][kind]["whole"] for kind in ("copy", "record", "advisory_transitions")}


def zero(value):
    return type(value) is int and value == 0


def verify(args):
    require(args.audit.is_absolute(), "select the trusted Audit executable by absolute path")
    require(identity(args.before_id, "s-"), "invalid reviewed parent side")
    with args.objective.open("rb") as handle:
        raw = handle.read(LIMIT + 1)
    require(len(raw) <= LIMIT and digest(raw) == args.objective_sha256, "reviewed objective size or hash mismatch")
    approved = document(raw)
    require(approved["schema"] == "zazzles.audit.comparison-objective/v1" and approved["kind"] == "bounded"
            and identity(approved["before_id"], "s-"), "expected a reviewed bounded objective")
    targets = approved["targets"]
    keys = {target_key(t) for t in targets}
    require(targets and len(keys) == len(targets), "empty or duplicate target set")

    dest = args.out.resolve()
    for path in (args.before, args.after, args.objective, args.audit):
        source = path.resolve()
        require(dest != source and source not in dest.parents and dest not in source.parents,
                "output overlaps comparison input")
    audit_hash = file_digest(args.audit)
    args.out.mkdir(mode=0o700)
    (args.out / "reviewed.json").write_bytes(raw)
    parent = compare(args, "parent", args.before, args.before)
    require(parent["after_id"] == args.before_id, "parent self-comparison disagrees")
    whole = compare(args, "whole", args.before, args.after)
    counts = whole_counts(whole)
    transitions = counts["advisory_transitions"]
    require(zero(transitions["new"]) and zero(transitions["inconclusive"]), "whole new or inconclusive transitions")
    returned = set()
    parts = []

    def evaluate(name, subset):
        objective = dict(approved, before_id=args.before_id, targets=subset)
        summary = compare(args, name, args.before, args.after, objective)
        if summary is None:
            require(len(subset) > 1, "singleton Audit summary exceeds its cap")
            subset = sorted(subset, key=target_key)
            mid = len(subset) // 2
            evaluate(name + "-0", subset[:mid])
            evaluate(name + "-1", subset[mid:])
            return
        require(summary["after_id"] == whole["after_id"] and whole_counts(summary) == counts,
                f"{name}: inconsistent pair or whole counts")
        verdict = summary["objective_result"]
        require(identity(summary["objective_id"], "o-") and verdict["kind"] == "bounded"
                and verdict["result"] == "met_in_compared_state" and zero(verdict["regressions"]),
                f"{name}: objective open, inconclusive or regressed")
        results = verdict["targets"]
        expected = {target_key(t) for t in subset}
        require(len(results) == len(subset) and {r["key"] for r in results} == expected
                and expected.isdisjoint(returned), f"{name}: missing, unexpected or repeated target")
        require(all(r["outcome"] == "cleared" and identity(r["row_id"], "r-") for r in results),
                f"{name}: target without a deciding cleared row")
        returned.update(expected)
        parts.append(dict(name=name, targets=len(results), comparison_id=summary["comparison_id"],
                          objective_id=summary["objective_id"], detail_sha256=summary["detail_sha256"],
                          objective_sha256=digest(encoded(objective)),
                          summary_sha256=digest((args.out / (name + "-summary.json")).read_bytes())))

    evaluate("bounded", targets)
    require(returned == keys, "incomplete union")
    require(file_digest(args.audit) == audit_hash, "Audit executable changed during verification")
    receipt = dict(audit_sha256=audit_hash, schema="zazzles.agent.bounded-batches/v1", before_id=args.before_id, after_id=whole["after_id"],
                   reviewed_sha256=digest(raw), whole_comparison_id=whole["comparison_id"], whole_counts=counts,
                   whole_summary_sha256=digest((args.out / "whole-summary.json").read_bytes()),
                   target_count=len(keys), parts=parts)
    pending = args.out / "receipt.tmp"
    pending.write_bytes(encoded(receipt))
    pending.rename(args.out / "receipt.json")


if __name__ == "__main__":
    p = argparse.ArgumentParser(description=__doc__)
    for option in ("audit", "before", "after", "objective", "out"):
        p.add_argument("--" + option, required=True, type=Path)
    p.add_argument("--objective-sha256", required=True)
    p.add_argument("--before-id", required=True)
    os.umask(0o077)
    try:
        verify(p.parse_args())
    except (ValueError, KeyError, TypeError, OSError, subprocess.TimeoutExpired) as err:
        sys.exit(f"Not verified: {err}")
