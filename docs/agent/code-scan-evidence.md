# Import Code Scan evidence

Use `remediate scan-inspect REQUEST.json` to inspect a saved Code Scan
baseline or bind it to an independently retained run record. The command
reads local evidence and returns JSON. It leaves the repository, the
saved report and the signed dependency workflow intact. Source repair,
tests and later rescan qualification require their own evidence and
authorization. The optional output is a private work list and carries
no controller approval or runtime verification.

## Inspect a saved baseline

Put the request and output in a private location. Name the directory
containing the saved `findings.json` and, when available, its fixed
`scan-run.json` sibling.

```json
{
  "schema": "zazzles.agent.scan-intake/v1",
  "mode": "inspect",
  "bundle_dir": "private/run"
}
```

```sh
remediate scan-inspect private/request.json > private/intake.json
```

Use macOS or Linux for the secure paired-file reader. The reader checks
the saved native v4 JSON and presentation 7. A missing
manifest permits an unbound inspection and records `manifest_missing`.
Use [offline Scan export](../scan/running-scans.md#offline-development-and-troubleshooting)
for older formats. A malformed pair fails before stdout. The command
reads fixed files through bounded opens. It does not open report-supplied
paths or execute report content.

Each saved Finding ID gets a work item, including members displayed
under another caller's group. Items retain the contextual Use ID and
join to typed entry, invocation and operation evidence. Practice
observations remain a separate count. Keep confirmed vulnerabilities and
established poor practice in the repair list, review and evidence gaps
in investigation, protected claims as regression controls, and
inapplicable claims as context. Inspect the recorded holds along with the
saved status. A valid inspection of historical native evidence remains
unbound. The original OopsSec Store report in the measured nine-report
corpus fails strict validation because two outbound folds lack supporting
proof. The separately named corrected test derivative removes those folds
and preserves all 772 contextual records across the corpus.

## Bind a retained run

Use the [intake schema](schema/zazzles.agent.scan-intake.v1.schema.json)
for the binding request and response. Provide these fields alongside the
inspection fields, with `mode` set to `bind`.

| Fields | Independent job record |
| --- | --- |
| `repository`, `repository_id`, `run_id` | Local repository location, opaque identity and run identifier |
| `revision`, `tree` | Immutable Git commit and tree object IDs |
| `findings_sha256`, `manifest_sha256`, `scanner_sha256` | Exact artifact and executable digests |
| `scope_sha256`, `inputs_sha256` | Canonical requested scope, including the checks digest, and canonical observed input inventory |
| `expected_scope` | Approved applied selection, including eligible and selected entries, runner coverage and exclusions |
| `objective_sha256` | Digest of the separately retained full objective |

A locally recomputed hash only shows that the local copies agree. The
trusted caller is responsible for the job record and its provenance. Hash the complete saved findings and
manifest bytes. The requested scope digest hashes compact UTF-8 JSON
with bytewise sorted object keys, HTML characters left literal and no
trailing LF. Use the recorded [input observation framing](../scan/findings-schema.md#inputs-and-applied-scope)
for the input inventory pin.

Pin the full objective separately from the intended selection of this
run. The objective covers the intended logical callers, checks and
component policy, including contexts with zero uses. Intake carries the
operator's objective digest as an opaque pin from the approved job record.
Retain the canonical objective bytes separately. Use a stable order for
the complete caller and check sets, encode the component policy with
them as canonical compact JSON, and hash the exact retained bytes with
SHA-256. Reuse that pin when targeting a subset. A targeted run
can bind its exact selection while leaving full-objective coverage gaps.
Review exclusions and zero-use contexts in the saved scope and coverage
metadata as well as the work items. Preserve a hold when an ingress or
Finding ID disappears under a narrower run. Closure needs independent
evidence and a full-scope retest on the final revision.

Binding compares the full coverage profile with the retained pins,
local immutable Git objects, clean stable input observations, and
expected scope. The check uses read-only local Git access and disables
hooks, content filters, replacement objects and network retrieval.
Binding uses `/usr/bin/git` and requires a self-contained repository
with an ordinary `.git` directory and regular tracked files. Linked
worktrees, shallow repositories, object alternates, submodules and
tracked symlinks cannot establish this binding. You can still inspect
a valid saved pair without accessing the source repository.

Scanner version and build revision may be null when
the independently retained executable SHA-256 matches. Keep the exact
baseline pair, independent job record, controlled ticket references and
dispositions privately. Append later observations to your history and
retain the original baseline. This command does not modify that history.

An earlier item can be carried forward using its independently retained
origin and typed finding, claim and caller references. In an inspection
with `carry_forward`, supply the matching `repository_id` too. An entry
without an available origin stays `pending`. The `retained` state means
the item resolved to its original report. Independent acceptance still
requires separate evidence. Use its complete origin namespace when joining work. Equal report bytes can yield the
same work ID under different run pins and still represent separate work.
The work ID is `sc-` plus the SHA-256 of `scan-work/v1`, the lowercase
findings digest text and the original Finding ID, in that order. Each
UTF-8 field is prefixed with its unsigned 64-bit big-endian byte length.

## Navigate and query privately

Start with the uppercase HTTP method and exact route pattern, GraphQL
operation and `Type.field`, qualified gRPC service and method, or browser
category, event and target. A label or fingerprint selects candidates.
Confirm the typed caller, check, operation and claim in the original report, then use
Finding ID and contextual Use ID to open the exact record. A folded
caller still needs its own review.

Open the [paired HTML view](../scan/running-scans.md#open-a-saved-run-in-html)
to inspect the evidence and copy the Finding ID. For a compact local
query, use the exact saved ID and retain the full intake JSON and its holds.

```sh
jq -c --arg id "$finding_id" '.items[] | select(.finding_id == $id)' private/intake.json
```

For ingress lookup, join the validated report's entry ID to a single
index of intake items. This example only prints IDs, statuses and counts.
Run it on the same coverage-profile pair used for intake.

```sh
python3 - private/run private/intake.json GET /one <<'PYLOOKUP'
from collections import defaultdict
from hashlib import sha256
import json
from pathlib import Path
import sys

def read(path, limit):
    with path.open("rb") as file:
        raw = file.read(limit + 1)
    if len(raw) > limit:
        raise SystemExit("File exceeds the intake limit")
    return raw

bundle, intake_file, method, route = sys.argv[1:]
intake = json.loads(read(Path(intake_file), 64 << 20))
folder = Path(bundle)
findings = read(folder / "findings.json", 512 << 20)
manifest = read(folder / "scan-run.json", 16 << 20)
pins = intake["pins"]
if (sha256(findings).hexdigest() != pins["findings_sha256"]
        or sha256(manifest).hexdigest() != pins["manifest_sha256"]):
    raise SystemExit("Pair differs from the intake")
report, run = json.loads(findings), json.loads(manifest)
if run["profile"] != "coverage":
    raise SystemExit("Ingress scope lookup needs the coverage profile")
by_entry = defaultdict(list)
for item in intake["items"]:
    by_entry[item["entry_id"]].append({
        key: item[key] for key in ("finding_id", "use_id", "status")
    })
applied = run["scope"]["applied"]
selected = set(applied["selected_entries"])
excluded = {cut["entry_id"] for cut in applied["exclusions"]
            if cut["stage"] == "entry_selection" and cut["entry_id"]}
matches = [e["id"] for e in report["entries"] if e["kind"] == "http"
           and e["http"].get("method", "").upper() == method.upper()
           and e["http"].get("path") == route]
for entry in matches:
    print(json.dumps({"entry_id": entry, "selected": entry in selected,
                      "excluded": entry in excluded, "items": by_entry[entry]}))
if not matches:
    print(json.dumps({"match": "absent_from_catalog", "excluded_entries": len(excluded)}))
PYLOOKUP
```

A selected entry with an empty item list is a recorded no-use entry.
Check its coverage rows for affirmative completion before calling it a
checked zero. An exclusion uses a typed entry ID in the scope ledger and
may omit that caller from the report catalog. A missing label alone does
not identify which entry was excluded. Use the independently retained
selection to reconcile excluded callers without guessing across revisions.

For repeated queries, build a private JSONL cache with one origin and intake
digest. Keep every work ID, including folded members, and store byte offsets
separately for direct lookup.

```sh
umask 077
python3 - <<'PYINDEX'
import hashlib, json
from pathlib import Path

private = Path("private")
with (private / "intake.json").open("rb") as source:
    raw = source.read((64 << 20) + 1)
if len(raw) > 64 << 20:
    raise SystemExit("Intake exceeds 64 MiB")
intake = json.loads(raw)
offsets = {}
with (private / "intake-index.jsonl").open("wb") as rows:
    def write(value):
        return rows.write(json.dumps(value, separators=(",", ":")).encode() + b"\n")
    write({"origin": intake["pins"], "intake_sha256": hashlib.sha256(raw).hexdigest()})
    for item in intake["items"]:
        row = {k: item[k] for k in ("work_id", "finding_id", "use_id", "entry_id", "status")}
        offset = rows.tell()
        offsets[row["work_id"]] = [offset, write(row)]
(private / "intake-offsets.json").write_text(json.dumps(offsets, separators=(",", ":")))
PYINDEX
```

```sh
python3 - "$work_id" <<'PYSEEK'
import json, sys
from pathlib import Path

private = Path("private")
key = sys.argv[1]
offset, length = json.loads((private / "intake-offsets.json").read_text())[key]
with (private / "intake-index.jsonl").open("rb") as rows:
    rows.seek(offset)
    row = json.loads(rows.read(length))
    if row["work_id"] != key:
        raise SystemExit("Index entry does not match")
    print(json.dumps(row))
PYSEEK
```

Use the ingress lookup above to find candidate Finding IDs, then get their
work IDs from the intake. For repeated lookups, load the offsets once. Check the cache header's
intake digest against the original intake before reusing the cache.
Keep the original pair, trusted origin and exclusions separately. The
cache is a lookup aid and carries no evidentiary authority.

## Compare two saved runs

Use two private [binding requests](#bind-a-retained-run) from independently
retained job records. Keep the original capture as `before` and the candidate
capture as `after`. Reuse the full objective pin for a targeted candidate
run. Each binding can also carry independently pinned origin entries.
The comparison keeps their provenance in `before_carry_forward` and
`after_carry_forward` and reports pending origins as holds.

To focus on one original item, set `work_id` to its saved `work_id` from
the before intake. Omit `work_ids` to select all original items. A selection
sets row flags and counts linked candidates. New findings stay in the
whole totals with an explicit selection. The full inventories and
regressions include items outside that selection.

```sh
umask 077
jq -n --slurpfile before private/before-bind.json \
  --slurpfile after private/after-bind.json --arg work "$work_id" \
  '{schema: "zazzles.agent.scan-comparison/v1", before: $before[0],
    after: $after[0], work_ids: [$work]}' > private/compare-request.json

compare_exit=0
remediate scan-compare private/compare-request.json > private/comparison.json ||
  compare_exit=$?
if [ "$compare_exit" -eq 0 ] || [ "$compare_exit" -eq 2 ]; then
  jq '{holds, whole_counts, selected_counts, new, regressions,
       selected_rows: [.rows[]? | select(.selected)]}' private/comparison.json
fi
```

On exit 2, inspect `holds` first. A binding or lineage hold may return only
diagnostics. A bound pair with local coverage holds can still return the
full inventory.

Read `rows` by the original work ID and trace each successor through
`candidates`. Keep Review items in investigation and check `new` and
`regressions` independently of the selected repair. A newly observed
finding may reflect changed coverage. Treat `candidate_resolved` as ready
for independent behavior and protection checks. One open successor keeps
the original open even when other successors are protected.

| Observation | Recovery |
| --- | --- |
| Binding or lineage failed | Recover the trusted job records, exact saved pair and immutable source. Verify the candidate history includes the original revision. |
| Caller excluded or check, path or coverage missing | Recover comparable full scope on both snapshots under the original objective. Verify the missing caller, path and check in the saved coverage ledger, including contexts with zero uses. |
| Judgment incomplete or assessment stale | Collect the missing completed assessments under comparable settings. Check judgment limits and the actual per-claim records. |
| Evaluator or check policy changed | Capture the original tree under the candidate policy, keep the original baseline, and review evaluator drift separately before comparing source revisions. |
| Caller or operand relation is ambiguous | Use the typed caller and operand evidence to distinguish each occurrence. Keep unreviewed proposals and competing candidates pending review. |
| An operation or caller is gone | Keep the original work ID and the missing relation. Supply independent removal evidence for the intended change, with verified caller coverage or an authorized retirement. |

For a reviewed move, split or merge, retain a separate relationship review
with the complete ordered capture pins, reviewer, approved decision and exact
edge set. Use its `review_ref` in every proposed edge. Each reviewed edge
records the caller, claim, operation and operand roles on both sides. A move
from SQL text to SQL parameters needs the old and new roles in the same edge.

Calculate the review's `edge_set_sha256` by hashing four length-framed fields
in order. Start with the literal UTF-8 text `scan-relationship-edges/v1` and
follow it with canonical JSON for the review's `before`, `after` and `edges`
values. Sort edges bytewise by `work_id` then `finding_id`. Encode each JSON
value as compact UTF-8 with bytewise sorted keys, literal HTML characters,
escaped U+2028 and U+2029, and no final LF. Keep the final LF on canonical JSON
files. Prefix each field with its unsigned 64-bit big-endian byte length.
The hash covers the full pins, including each run ID, and every reviewed endpoint.

```sh
python3 - private/relationship-review.json <<'PYREVIEW'
import hashlib, json, sys
from pathlib import Path

review = json.loads(Path(sys.argv[1]).read_bytes())
edges = sorted(review["edges"], key=lambda edge: (edge["work_id"], edge["finding_id"]))
digest = hashlib.sha256()
fields = [b"scan-relationship-edges/v1"]
for value in (review["before"], review["after"], edges):
    encoded = json.dumps(value, sort_keys=True, ensure_ascii=False, separators=(",", ":"))
    encoded = encoded.replace("\u2028", "\\u2028").replace("\u2029", "\\u2029")
    fields.append(encoded.encode("utf-8"))
for field in fields:
    digest.update(len(field).to_bytes(8, "big"))
    digest.update(field)
print(digest.hexdigest())
PYREVIEW
```

Record the printed digest in the independent review. Include that record
under `relationship_review` in the comparison request. Use the
[comparison schema](schema/zazzles.agent.scan-comparison.v1.schema.json).
Keep the adjacent intake schema available for offline validation. Retain the
two bindings, the comparison result and the independent review privately.

## Exit status and limits

| Exit | `scan-inspect` | `scan-compare` |
| --- | --- | --- |
| 0 | Inspected or bound evidence in stdout | Computed comparison without comparison holds, even with open work |
| 1 | Diagnostic on stderr, empty stdout | Diagnostic on stderr, empty stdout |
| 2 | Structured binding result with holds | Binding or lineage diagnostic, or computed comparison with holds |

For binding holds, compare independently retained pins for
`pin_mismatch`, establish the clean immutable source for `unbound_tree`,
reacquire authorized inputs for `inputs_changed`, recover the approved
selection for `scope_unknown`, or obtain a full coverage-profile run for
`profile_incomplete`. A missing manifest records `manifest_missing`. A
known excluded caller records `caller_excluded`, and missing positive
coverage records `coverage_incomplete`. Find the preserved origin for
`origin_unavailable`. Resolve each hold against the retained evidence.

The request ceiling is 32 MiB. Each invocation has 64 capture slots.
Each primary capture uses one slot. Within one binding, carry rows sharing
the same explicit origin location use one slot. Reading that location for
a separate binding counts again against the same invocation budget. The
other ceilings are 2 GiB cumulative pair bytes, 1,000,000 relation edges
and 64 MiB encoded response.
Individual manifests and findings follow the
[Scan pair limits](../scan/findings-schema.md#offline-validation). The
reader rejects an over-limit request atomically with `size_limit`.
