# Import Code Scan evidence

Use `remediate scan-inspect REQUEST.json` to inspect a saved Code Scan
baseline or bind it to an independently retained run record. Use
[`remediate scan-packet`](#hand-one-item-to-an-implementer) to hand selected
work items to an implementer,
[`remediate scan-locate`](#find-an-entry-after-editing-its-registration) to retrieve a changed entry,
`remediate scan-compare` to compare saved runs and `remediate scan-verify`
to check that rescans and independent caller proof meet the requested
review conditions. These read-only commands return JSON evidence for the
operator and coding agent. The owning workflow plans and authorizes changes,
runs behavior tests and rescans, and accepts the proof.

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
The reader reads reports of this build only. A report of another schema,
presentation or shared code rule, or one that carries
`source_schema_version`, fails with `invalid_schema` and one message that
names the version found and asks for a rescan with this build, the message
the scanner gives. No inspection or packet is built. A key of
`findings.json` that this build does not write is ignored, except inside a
finding's `strategy`, which is closed: an unknown key there is refused.
A malformed pair fails before stdout. The command
reads fixed files through bounded opens. It does not open report-supplied
paths or execute report content.

Each saved Finding ID gets a work item, including members displayed
under another caller's group. Items retain the contextual Use ID and
join to typed entry, invocation and operation evidence. Practice
observations remain a separate count. The saved `confirmed_vulnerability`,
`confirmed_data_exposure` and `poor_practice` statuses enter the repair list. `needs_review`,
`needs_evidence` and `supported_potential` enter investigation. Eligible
investigation items go to [triage](#triage-investigation-items). Preserve
protected claims as regression controls and retain inapplicable claims as
context. Look up `coverage_incomplete` by the item's `work_id` (`sc-…`).
A paired claim gets this hold for an active blocker, unclassified gap,
unresolved judged limit, empty row list or any unmeasured row in
`coverage_row_ids`. Resolving a limit can leave a row incomplete.
A subject beginning with `row:` identifies an inventory coverage row.
Inspect the held claim in the original report before deciding what evidence
to collect. These holds preserve the saved status and action.

A focused assessment on unchanged baseline source can inform investigation.
Keep it as a separate observation. The original investigation and the full,
independently bound captures remain the basis for comparison and verification.
A valid inspection of historical native evidence remains unbound. One
original report in the measured nine-report corpus fails
strict validation because two outbound folds lack supporting proof. The
separately named corrected test derivative removes those folds
and preserves all 772 evidence records across the corpus.

### Triage investigation items

Code Scan surfaces potential vulnerabilities. The remediation agent reads
the code and decides whether each one needs a change. A Review item is not
"probably safe": the scan could not settle it, and its `blockers` and
`finding.use_protection` say why. A probability limit exists only between
Review and Protected
([how a result is decided](../scan/interpreting-results.md#how-a-result-is-decided)).
The installed
[source handoff](../../agent/assets/remediate/references/sources.md#triage-investigation-items)
defines this triage. The agent meets it before selecting work.

Triage reads `scan-inspect --evidence` and joins each item's `use_id` to
its `judgments` row. An item is eligible when all of these hold:

- Its `kind` is `nosql_query_candidate` and the row's `api_model_id` names
  one of the listed operations: `mongodb-document-query-v1`, the MongoDB
  document operation, or a Mongoose operation contract
  (`mongoose-model-query-v1`, `mongoose-model-query-v2`,
  `mongoose-path-id-objectid-v1` or `mongoose-find-by-id-objectid-v1`).
- The intake is bound and the item's `action` is `investigate`.
- Its `status` is `needs_review`, `needs_evidence` or `supported_potential`.
- Its `assessment_state` is `completed` and the row shows `completed`, or
  `reused` from a completed origin.

By owner decisions on 2026-12-14, triage covers only these operations. The
kind alone is not enough: the scanner also uses `nosql_query_candidate`
for other operation contracts, such as ORM filter objects
(`prisma-filter-object-v1`) and MarsDB collections (`marsdb-collection-v1`).
Those items, items of other kinds such as judged SQL or XSS Review items,
and rows with a null `api_model_id` stay open until fresh Scan evidence
supports a repair. A later decision adds an entry to the single triage
operation list in the source handoff.

A false `execution_complete` means the judgment is partial. It stays
inconclusive for verification. For triage the agent records it as a limit
and covers the unexamined paths in its own reading. The agent also records
the item's holds and blockers, including `coverage_incomplete`, with the
disposition. An item whose assessment did not run stays an investigation.
This covers `not_run`, `failed` and skipped uses such as `evidence_gate` or
`observation_only`. To make it eligible, resolve the recorded reason and
run the eligible judgment within the grant, then inspect the fresh capture.

The agent records one disposition per eligible item:

| Disposition | Required proof |
|---|---|
| `repaired` | The repair rules: permission, a behavior test that fails before and passes after, and the smallest supported change |
| `no_change` | A test pinning the protective behavior, a negative control that fails without the protection, and a short reason citing the protective lines |
| `needs_owner` | The open question about intended scope, ownership or business rules |

For each caller the agent also states whether an ordinary, well-typed
request value can reach data or effects the route appears meant to
restrict. The same question applies to repair items. The agent looks for
the intended limit in the project's own code, such as a comparable route on
the same collection, and applies one consistent limit with its own test.
Missing or contradictory evidence gives `needs_owner`, with the plausible
answers and an expected-fail test of what is still reachable. A repair item
can also end with `no_change` under the same proof. The triage record
keeps the original `work_id`, `status` and `action`. Triage never rewrites
scanner evidence or turns an investigation into a repair item. A
disposition is the agent's claim. Every triaged item stays open, with its
disposition attached, until an independent disposition, independent
verification and a comparable rescan accept it. An item the scanner still
reports stays open regardless, and a missing report closes nothing.
Evaluation material stays out of triage, as it does for repairs.

### Check judgment for one caller

Run `remediate scan-inspect --evidence REQUEST.json` in either mode.
Join each current item's `use_id` to the same ID in `judgments`, including
folded members. Inspect carried work in its own original run. Only a
coverage manifest supplies this array. An empty array records zero uses.
An absent array means judgment records are unavailable.

Read the saved `outcome` alongside the finding status. For `reused`,
follow `reused_from` to the direct origin. A `completed` outcome can still
have incomplete split groups or a failed follow-up. `execution_complete`
requires complete execution for that use and any reuse origin. Treat
false as inconclusive. For `skipped`, `failed` or `not_run`, check the
`reason` and any `gate` against the [run ledger](../scan/findings-schema.md#coverage-and-judgment-evidence)
before an authorized retry. Check run-wide stops and policy separately.

Each row also carries `api_model_id`, the operation contract saved on that
use in `findings.json`, or null when the use has none. Two uses of one
kind can name different contracts.

Each row counts logical `requests` across primary, split and follow-up
work. `transport_attempts` includes `retries`. Discovery has no caller.
Reuse adds no requests. These counts cannot establish billing, binding,
claim coverage or repair acceptance. The flag leaves the work list and
exit status unchanged within the response limit.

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

For a registration-file scan, `entry_inventory_unrecorded` limits the
caller inventory. Binding still requires the selected file and the full
source tree to match the independent Git evidence, including file contents
for every excluded registration or runner path. If the worktree is unknown,
repeat the scan with a scope that can establish those observations. A valid
binding qualifies the recorded selection only. It cannot resolve omitted
callers or satisfy a final full-scope check.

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
operation and `Type.field`, qualified gRPC service and method, browser
category, event and target, or the name and file of a function. A label or fingerprint selects candidates.
Confirm the typed caller, check, operation and claim in the original report, then use
Finding ID and contextual Use ID to open the exact record. A folded
caller still needs its own review.

Open the [paired HTML view](../scan/running-scans.md#open-a-saved-run-in-html)
to inspect the evidence and copy the Finding ID. Query the private intake
locally by exact ID and give the coding agent the matching rows and source
excerpts it needs. Keeping unrelated evidence out of the model context matters
when provider charges depend on input tokens. Retain the full intake and its
holds, along with the saved findings and manifest.
[Saved evidence lookup benchmark](../../.zazz/evaluation/saved-evidence-benchmark.md)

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
manifest = read(folder / "scan-run.json", 128 << 20)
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

### Keep every affected caller in scope

Suppose five endpoints share a helper and the baseline records an actionable
finding for each caller. A targeted rescan after a helper change covers two
endpoints. The three findings missing from that rescan stay open with coverage
holds. Keep all five caller obligations under the original objective, even
when the HTML or SARIF groups their findings under one display row.

Before closure, compare a full rescan of the final revision against the original
scope and check that coverage is comparable for all five endpoints. Independently
verify the intended behavior and protection for each affected caller on that
revision. Shared tests can supply proof when their assertions distinguish each
caller's behavior.
[Compare two saved runs](#compare-two-saved-runs) ·
[Verify a rescan sequence](#verify-a-rescan-sequence)

## Plan by card

A shared function with forty callers is one thing to repair and forty
things to check. `remediate scan-index REQUEST.json` lists the settings,
[shared places](../scan/interpreting-results.md#shared-code) and routes
with problems of their own of a report, one line each, in the
[order of repair](../scan/interpreting-results.md#the-order-of-repair). It
is a query: it selects nothing and closes nothing.

```json
{
  "schema": "zazzles.agent.scan-index/v1",
  "capture": { "schema": "zazzles.agent.scan-intake/v1", "mode": "inspect", "bundle_dir": "private/run" },
  "kinds": ["card", "route", "setting"],
  "cursor": null
}
```

A line of kind `card` is one row of the report's shared code part: a
function that several entries reach, or the operation when no function is
recorded. A line of kind `setting` is one group of the settings part. A
line of kind `route` is one entry's own problems: its `work_ids` list each
of its records, and `name`, `function_id`, `kinds` and `problems` are null.
Ask for the kinds you need; the ranks stay those of the whole report. See
the [index schema](schema/zazzles.agent.scan-index.v1.schema.json).

```json
{ "kind": "card", "id": "card:v1:…", "repair_rank": 1, "path": "lib/webhook.ts", "start_line": 12,
  "name": "notify", "worst": "review", "entries_active": 44, "entries_total": 44, "impact_entries": null,
  "vulnerable": 0, "exposed": 0, "poor_practice": 0, "review": 3, "protected": 0, "not_applicable": 0, "records": 116,
  "problems": [ { "key": "9c…", "type": "outbound-request-safety", "start_line": 18, "worst": "review",
    "entries": 43, "records": 72, "work_id": "sc-…" } ] }
```

- The six counts are problems, each counted once by its worst result.
  `exposed` counts confirmed data exposures. They are as urgent as
  `vulnerable` ones: a problem with both counts as `vulnerable`.
  `entries_total` counts the entries behind the line and `entries_active`
  those with an open result. Both are null for a setting whose reach the
  report does not record.
- `repair_rank` is the place in the order of the whole report: repairs
  first, Vulnerable and Exposed together before Poor practice, then Review,
  then the rest; within a result, the most affected entries first.
  `impact_entries` counts the distinct entries whose own worst result at
  the item is its top result. It is null when the item has no repair work
  or its reach is not recorded, never zero. The page shows the same rank
  and impact wherever the report records shared code. The order helps to
  plan. Every work ID is still repaired and verified alone.
- A saved packet is checked when the review log reads it. Its
  `repair_order` rows must stand in this order, with entry counts that are
  possible, and no row's `worst` may be below a record that the row holds.
  A response that fails is refused with `invalid_schema` and the reason:
  request the packet again from the same capture.
- A page holds 256 lines. Repeat the request with `next_cursor` as `cursor`
  until it is null. A cursor of another report is refused.

**Each work ID is in exactly one repair item, its home**: its setting
group, its card, or the entry it belongs to
([where each problem is shown](../scan/interpreting-results.md#where-each-problem-is-shown)).
Selectors and index lines are queries. They may overlap each other, and
they never move an item.

A problem on a card is queried like any other finding:

| Question | Query |
| --- | --- |
| What is shared, and in what order? | `scan-index` |
| What is on this card, who calls it and with what result? | `scan-packet` v2 with the `work_id` of one problem. The card, its problems and its callers come as context |
| The full evidence of one record | `scan-packet` with that work ID, or the intake by work, finding or use ID |
| Everything one caller has | `scan-packet` with `entry_ids` |
| Every record of the card | `scan-packet` v2 with `card_ids`, in pages |
| Which lines name a function, such as middleware, for this route? | `scan-packet` v2 with `entry_ids`: [registered functions](#registered-functions) |
| Which problems are inside the function that this line names? | `scan-packet` v2 with `registration_ids`, in pages: [select by a line](#select-by-a-line) |
| I change a login check. What did the scan find on the routes behind it? | `scan-packet` v2 with `protection_ids`, in pages: [select by a line](#select-by-a-line) |
| Every record of a setting group | `scan-packet` with the `work_ids` of its line, at most 256 in one request |

Save the response and read it with `jq`. Do not put the packet of a whole
card into a model's context.

```sh
jq -c '.lines[] | {repair_rank, kind, name, path, worst, entries_total}' private/index.json
```

## Hand one item to an implementer

Use `remediate scan-packet REQUEST.json` to give an implementer one or more
work items without joining files by hand. Nest a complete inspect or bind
request as `capture`, without `carry_forward`, and select either `work_ids`
or `entry_ids`. Each list holds 1 to 256 distinct values in ascending byte
order. Entry selection includes folded members and fails when it reaches more
than 256 items. See the [packet schema](schema/zazzles.agent.scan-packet.v1.schema.json).

```json
{
  "schema": "zazzles.agent.scan-packet/v1",
  "capture": { "schema": "zazzles.agent.scan-intake/v1", "mode": "inspect", "bundle_dir": "private/run" },
  "work_ids": ["sc-…"]
}
```

The request above asks for packet v1. The same request with the schema
`zazzles.agent.scan-packet/v2` asks for [packet v2](#read-a-packet-v2),
which the installed guide uses by default.

The command reads only the request and the saved pair, plus the Git objects a
bind request checks. It keeps every work ID and leaves `scan-inspect` output
unchanged. Each packet carries the entry, caller, operation and cited evidence
locations with saved repository-relative paths and line spans. It also carries
the finding's title, summary and recommendation, the claim with its operand
roles, and the blockers. `path_base` is `repository` for a bound capture and
`scan_root` otherwise. The packet holds scanner-authored text that can quote
short source fragments, so keep it private like `findings.json`.

Each packet hold lists its `triggers`, the saved conditions behind the intake
hold. A trigger's `meaning` describes those saved fields. For an inventory row,
`to_verify` quotes the [saved row reasons](../scan/findings-schema.md#coverage-and-judgment-evidence)
and names evidence for the operator to obtain. It is not proof. Reasons that share a
text list it once. Other triggers leave `to_verify` empty.

A packet shows the rows its claim cites. The intake can hold another row for the same
caller, so check the `scan-inspect` holds as well.

For some SQL uses, `operation.name` names the request input the scanner read, such as
`http`. Use `operation.location` to find the call to change. The `judgment`
view adds `assessed`, which is false for `skipped`, `not_run` and `failed`
uses. A partial judgment stays assessed with `execution_complete: false`.
`unassessed` counts the capture's unassessed judgment rows by outcome and
reason.

`group` names the representative or folded members. `linked` lists linked
claims. `same_operation` lists the other items whose saved operation has the
same file and byte span, so a shared helper's callers appear together. It
lists only callers the saved report has a use for. A sink without a byte range
or a file digest, such as a setting without a range, is no operation: its
`same_operation` is empty and its packet v2 `site` is null, as in the
[shared code list](../scan/findings-schema.md#shared-code). Capped lists report
how many entries they left out.

Each packet's `shared_places` names the places of the report's saved
[shared code list](../scan/findings-schema.md#shared-code) that its use is
listed at, with the role and, for a function the input passes through,
`input_source_here`. It is `[]` when none is listed. The response's
`shared_places` holds each of those places once, in saved order: its
location, title, counts, `siblings_without` and every entry that reaches it.
Each entry lists its uses at the place with `work_id`, `finding_id`, status
and `selected`, which is false for a caller outside the selection; request
a packet for that work ID to read it.

```json
"shared_code_recorded": true,
"shared_code_notes": ["Several entries reach each of these places, or the function that holds it, so ...",
  "Middleware is not listed in this report. ...", "Only entries with a recorded use are listed, ..."],
"shared_places": [
  { "id": "place:v1:…", "role": "value_step", "evidence_kind": "helper_definition",
    "location": { "path": "lib/theme.js", "file_id": "sf-…", "start_line": 12, "end_line": 15, "sha256": "…" },
    "title": "function themeName(req) {",
    "counts": { "entries": 2, "entries_to_repair": 2, "vulnerable": 0, "exposed": 0, "poor_practice": 2,
      "review": 0, "protected": 0, "not_applicable": 0 },
    "entries": [
      { "entry_id": "entry:v1:…", "statuses": ["poor_practice"], "input_source_here": "inside",
        "uses": [ { "use_id": "candidate:v1:…", "work_id": "sc-…", "finding_id": "finding:…",
          "status": "poor_practice", "selected": true } ] },
      { "entry_id": "entry:v1:…", "statuses": ["poor_practice"], "input_source_here": "inside",
        "uses": [ { "use_id": "candidate:v1:…", "work_id": "sc-…", "finding_id": "finding:…",
          "status": "poor_practice", "selected": false } ] } ],
    "siblings_without": [] } ]
```

`shared_code_notes` holds fixed sentences on what the list leaves out: only
entries with a recorded use, or that record a listed wrapper, are listed.
Middleware is not in this list. A report without [registered
functions](../scan/interpreting-results.md#registered-functions) says so in a note. For a report with some,
packet v2 [lists their lines](#registered-functions), and packet v1 says nothing of them. For a run of selected
entries the notes say that places are counted only within them, and for a
run of selected analyzer families that unjudged records are counted with
their unjudged status, as the HTML report and the console say. An empty
`shared_places` is then no proof that a place has no other caller. An entry
with `uses: []` at a wrapper place and an entry in `siblings_without` have
no item at the place; look them up by `id` in the report's `entries`. A report from a build before shared
code gives `shared_code_recorded: false`, null `shared_places` in the
response and in every packet, and the note that the build records no list.
Sharing is a fact. It does not show that one repair is enough, that a caller
without a finding is safe, or that items at one place close together. The
installed [shared-code guide](../../agent/assets/remediate/references/shared-code.md)
says how to decide and how to prove each caller.

`model_answers` shows what the decision model answered and how sure it was
of each answer; [How Code Scan decides a result](../scan/interpreting-results.md#how-a-result-is-decided)
says what that means for the status. Each row has two separate figures.
`probability` is the probability the provider reported for this answer.
`confidence` is the provider's separate figure for how sure the model was.
Neither is the probability that the code is vulnerable. The array has one row for
each saved answer of a `completed` assessment, sorted by question, and is
empty otherwise, even when a `failed` assessment holds answers.

```json
"status_from_assessment": true,
"question_version": "document-operation-v3",
"model_answers_note": "The answers and their meanings are the model's claims, not proof; ...",
"model_answers_from": { "source": "record", "group_key": null },
"model_answers": [
  { "question": "request_control", "answer": "operator",
    "meaning": "Yes: a JSON object or array such as {\"$ne\": \"\"} arrives where ...",
    "probability": 0.44, "confidence": 0.23,
    "runner_up": { "answer": "data_only", "meaning": "No: on every path ...",
      "probability": 0.41 } }
]
```

- `probability` is the saved probability of the chosen answer, or null.
  `confidence` is the saved value, or null when the provider reported none.
  `runner_up` is the most probable other choice in the saved probabilities,
  ties broken by choice name, or null. The three are independent: compare
  `runner_up` with `probability`, never with `confidence`. Values are shown
  as saved. Values of different providers or models are not comparable.
- The document and SQL text operation protocols leave out
  `injection_protection`, which the scanner writes itself.
- A reused assessment shows the answers saved on the use. A record judged in
  path groups saves the answers of one group: the first confirmed group,
  otherwise the first completed one. `model_answers_from.source` is then
  `path_group` with that group's `group_key`. The record's status combines
  every group, while the rows show that one group's answers.
- `status_from_assessment` is false when a scanner rule set the status, for
  example a poor-practice finding. Then the answers did not set it. For a
  `confirmed_data_exposure` it is true when the model's completed
  confirmation or poor practice is the basis of the exposure, and false when
  only a scanner rule proved it.
- `meaning` says what the model claimed by choosing the answer, and
  `runner_up.meaning` what the next choice would have claimed. The text
  comes from a catalog built into `remediate` from the scanner's question
  definitions; it is not in the saved report.
  It is null when this build has no text for the item's `question_version`,
  that question or that answer. It never borrows the text of a similar entry.
- `question_version` is the saved question version of a `completed`
  assessment, otherwise null.
- `model_answers_note` is the same fixed line on every item: "The answers and their meanings are the model's claims, not proof; they never close an item." It keeps
  the rule with an item that is read on its own.

The response also carries `answer_meanings`: a fixed `note`, that a meaning
is a claim of the model and not proof and never closes an item, and
`questions`, keyed by question version and then question. Each holds `asks`,
the question in one short sentence, and `general_form`, true when the
scanner can add record-specific text to the question, such as a declared
requirement; `asks` is its general form. It does not say that a given record
got such text. Only questions that have a row in the response appear.

Confidence and meanings change no item, status, action, hold or order. Use
confidence to decide what to check first, never to skip, close or rank down
an item. The HTML report shows the same rows under each finding, with the
meanings in a closed note under each answer. No cut-off separates true
findings from false ones.

`finding.strategy` names the repair pattern the scanner chose from the finding
kind, the final status and the saved answers. It is null for a report from a
build before strategies. Otherwise it holds the saved
[strategy](../scan/findings-schema.md) and `cards`, the installed card of the
primary and of each `also`:

```json
"strategy": {
  "primary": "restrict-destination", "also": [], "established": true,
  "basis": "answer", "matched": { "destination_control": "full_url" }, "reason": null,
  "cards": [ { "id": "restrict-destination", "title": "Restrict where outbound requests and redirects go",
    "path": "references/strategies/restrict-destination.md" } ]
}
```

- `established` is false for a Review item. The strategy is then the pattern
  to check, not an established defect.
- `matched` names the answers that selected the strategy. Their confidence is
  in `model_answers` under the same question.
- A card `path` is relative to the installed skill directory and is the same
  in both installed copies. An ID this build does not know has a null title
  and path.
- The strategy is the scanner's choice. Read the code: when another strategy
  fits, or none does, use it and record why.

### Read a packet v2

Packet v2 gives the same facts for each selected item and adds where the
item belongs. What several items share stands once in a table of the
response. See the [v2 schema](schema/zazzles.agent.scan-packet.v2.schema.json).

```json
{
  "schema": "zazzles.agent.scan-packet/v2",
  "capture": { "schema": "zazzles.agent.scan-intake/v1", "mode": "inspect", "bundle_dir": "private/run" },
  "card_ids": ["card:v1:…"]
}
```

Select with one of `work_ids`, `entry_ids`, `card_ids`, `registration_ids`
or `protection_ids`. The last three come in pages: a response holds at most
256 items and `next_cursor`. Repeat the request with that value as `cursor`
until it is null.

**Save it, then read the item first.** A v2 response for one record is
mostly context and usually larger than packet v1. Give an implementer the
path of the saved file, not its text. Read `packets` first, then the rows
that the item names.

```sh
# Each selected item with its hold triggers, its entry and the locations it points to
jq '. as $r | .packets[] | . as $p | {
  item: ($p | .holds |= map(.triggers |= map($r.hold_triggers[.]))),
  entry: ($r.entries[] | select(.id == $p.entry_id)),
  locations: ([$p.evidence[].location, $p.blockers[].at, $p.operation.location,
    $p.caller.definition, $p.caller.registration] | map(values) | unique
    | map({key: tostring, value: $r.locations[.]}) | from_entries)}' private/packet.json
```

**Selected work and context.** Only `packets` is selected work. `members`
has one row for every record the response refers to, with `selected`. A
member that is not selected is context: request its packet before you
change the place, and never record a result for it from this response.

**What is left out.** A large place has more callers than a packet lists.
Each cut list has its total and how many it left out, such as
`members_total` and `members_omitted`, and `context_complete` is false.
One cut does not make it false: the entries of a line, also of an access
line, or of an object have only their own `entries_omitted`.
The counts of `cards`, `applications`, `setting_groups` and `repair_order`
always cover the whole report. Where the rest of a cut list is:

| Cut list | The rest |
| --- | --- |
| Callers of a card: `cards`, its `places` | Every page of `card_ids` |
| Any other place, `linked` | Packet v1 for the same work ID, or the [shared code list](../scan/findings-schema.md#shared-code) of the report |
| `groups` | Packet v1 for the representative |
| `sites`, `same_operation_omitted` | `uses` of `findings.json` with the same `sink.span` file and byte range |
| `functions[].other_members` | `uses` of `findings.json` with the same `function_id` |
| Entries of `applications`, `setting_groups` | `applications[].entry_ids` and `uses[].setting_scope.entry_ids` of `findings.json` |
| `evidence_omitted` | The record's `use_id` in `uses` of `findings.json` |
| Entries of a line named in `protection_ids`: `entries_omitted` | Every page of `protection_ids` |
| `entries_without_items_omitted`, only for `protection_ids` | `entries[].access.sources` of `findings.json` with the file and byte range of the line |
| `registrations_omitted` | `shared_code.registrations` of `findings.json` |
| Entries of `registrations` and `objects` | `entry_ids` of the same line or object in `shared_code` of `findings.json` |
| `registration_context[].work_ids` | The intake: the items whose operation lies between the lines of the function |

A place names every entry without a record there, in `entries` or in
`siblings_without`, by its ID alone, so no limit cuts them. Such an ID can
have no row in the response's `entries`: find its route by `id` in the
`entries` of `findings.json`.

| Key | What it holds |
| --- | --- |
| `packets[].home` | Where the item belongs: `settings`, `shared` (a card), `route`, or `unknown` when the report records no cards |
| `packets[].function_id`, `functions` | The function around the operation, with other work inside it that stands on no card |
| `packets[].setting_scope` | How far a setting reaches, with its own qualifier |
| `locations`, `sites`, `groups` | Tables. Evidence, callers, places and items name a location by its position. `site` and `group.roster` name the other records at the operation and in the group |
| `hold_triggers` | Each trigger of the items' holds once, whole, as packet v1 writes it. A hold names its triggers by position in `hold_triggers`; the command above resolves them. The review log refuses a saved v2 packet without this table, or with a position that names no row: request the packet again from the same capture |
| `entries[].access`, `protections` | The access facts recorded for an entry, and each line they come from, once |
| `entries[].prefix_unread` | Present when the route's router is handed, together with a second router or application of the project, to code that was not read: the sentence that the path can lack a prefix, and the call in `locations`. Test the route at its full path |
| `cards`, `setting_groups`, `repair_order` | What to repair, with counts, problems and rank |
| `registrations`, `objects`, `registration_context`, `registration_ids`, `registered_in` | The lines that name a function, such as middleware: [registered functions](#registered-functions). Null, and `registered_in` left out, when the report has none |

```sh
# The callers of the selected items, with their status
jq -c '.entries as $e | .members[] | . as $m | {work_id, status, selected,
  route: ($e[] | select(.id == $m.entry_id) | .path)}' private/packet.json
```

#### Registered functions

A registered function is one that a line hands to an object or names, such
as middleware
([what the report says about them](../scan/interpreting-results.md#registered-functions)).
Packet v2 has the lines that name a function for a selected or requested
entry, and every line of the registered functions around the selected items
and the listed cards.

| Key | What it holds |
| --- | --- |
| `registrations` | One row for each saved line, with its own `placement`, `limits` and `lines_left_out` as saved |
| `entries[].registration_ids` | The lines that name this entry. When `registrations_omitted` is not 0, some can be missing. Null for an entry that is only context: request it by `entry_ids` |
| `objects` | What the functions are handed to, such as an application or a router, with its entries. `functions_total` counts the functions on it |
| `registration_context` | One row for each function, with the counts of the report's page and the work IDs of the records inside it |
| `packets[].registered_in`, `cards[].registered_in` | The function around this code, or null. For a card, the first one around its problems |
| `repair_order[].place_kind` | `registered` for a card with a problem inside a registered function |

Function entries are in none of these lists and counts, since no handler is
known for them. `shared_code_notes` says what the rows mean:

- **They are facts about lines.** An entry on a line means that the line names
  the function for it, not that the function runs for it. A line can also
  remove a function. Which routes a function runs for is not established,
  and the packet names no route as affected. No line says that a function protects something, and an entry
  without a line proves nothing.
- **A `placement` settles one case.** It holds for exactly the entries of its
  line when its `source` is `reader`, its `reach` is `these_entries`, its
  `runs` is not `cannot_tell`, and the line's `limits` do not hold
  `object_unresolved`. With another `reach` it is not known for which entry of
  the line it holds: in `app.get('/two', first, check, last)` the check runs
  before `last` and not before `first`. An answer of a model gives no route.
- **Test a repair at the weak line.** Find a request that runs the weak line,
  not only the function: middleware often runs for nearly every request, and
  its weak line only behind a condition on the path, the method or a header.
  Read the conditions before that line in the code. The item's `evidence`
  names those that the scan recorded, such as `branch_false_precondition` and
  `terminating_guard`, and can lack one, for example an early return in PHP.
  Then read the registration line and the framework's own code. Where the
  application can run, send the same request before and after the repair and
  compare the effect.
- **One request proves the repair for that request only.** The other
  conditions, registration lines and callers still need their check. Finding
  no such request does not show that the code is unreachable.

A packet without a line says that this proves nothing about an entry.

```sh
# The lines that name a function for each requested entry
jq -c '.registrations as $lines | .entries[] | select(.registration_ids)
  | {path, lines: [.registration_ids[] as $id | $lines[] | select(.id == $id)
    | {name, site, limits, placement}]}' private/packet.json
```

#### Select by a line

Two selectors start at a line instead of an item. Take the IDs from a packet
that you already have, for example of one route by `entry_ids`:

```sh
# The access lines of the requested entries, and the lines that name a function for them
jq -c '(.protections[] | {id, path, start_line, label}),
  (.registrations // [] | .[] | {id, site, name})' private/packet.json
```

| Selector | What it selects |
| --- | --- |
| `registration_ids`, from `registrations[].id` | Every item inside the functions that these lines name. A function without a problem gives no item: the response then holds its lines, its objects and its row in `registration_context` only |
| `protection_ids`, from `protections[].id` | Every item of the entries for which one of these access lines is recorded, also the protected ones |

Use `protection_ids` when you change a login or role check, to check again
what is behind it:

- **Read each item's own answer.** `protection_answer` is the saved answer of
  that item's check, for its own claim. The line does not say that it protects
  anything.
- **Entries without an item** are in `entries_without_items` of the first page,
  at most 256, with one of each requested line that has any. They still need a
  request after the change, and so do those that no page names:
  `entries_without_items_omitted` counts them on every page, and
  `context_complete` is then false.
- **Every requested line has a row in `protections`** on each page that lists
  one of its entries, so on at least one. Read all pages before you say that a
  line is missing.
- **The requested line has counts for the whole report.** `entries_total` are the
  entries that record it and `entries_omitted` those not listed in this
  response. `entries_not_established` counts entries with an access source that
  has no usable range: it can be this line or another one. They are not
  selected; read them in the code.
- **This is not every route behind the check.** The scan can miss an entry, and
  a check that is handed over on several lines has one ID for each line.
  Request the check's own line by `registration_ids`: the response lists every
  line of that function with its entries. Request those entries by `entry_ids`
  to get the IDs of their access lines.

**The check answer.** Each item and each member has the answer of its own
check, for its own claim: `protects`, `does_not_protect` or `not_judged`
([a finding's status and a check's answer](../scan/interpreting-results.md#status-and-check-answer)).
When `answer_with_status` is true, read it only together with the record's
status and its reason or limit. `saved_protection` is the saved word.
The Agent derives the answer from the saved record. A report that also
saves `protection_answer` must agree with it, or it is refused with a
request for a new scan; the row never takes the saved key alone.

**A line that runs is not a line that protects.** `protections` lists
lines recorded as an access source, with the entries they run for. Say
“runs here; this record's check answer for SQL injection: protects”, never
“this line protects”. Which line protects a record is not saved
([issue 340](https://github.com/zazzcode/zazzles/issues/340)). Null
`access` proves nothing about an entry.

Ask for v1 when the installed `remediate` is older and refuses v2, or for
a tool that reads v1. Both versions keep the same work IDs, and the review
log reads both.

After an edit changes an entry ID, run [`scan-locate`](#find-an-entry-after-editing-its-registration),
read `current_entry_id` and request a packet over the current capture with
`entry_ids`. Work IDs in that packet belong to the current capture. The
original work ID stays with the original capture.

## Find an entry after editing its registration

An edit can change the entry ID even if the HTTP method and route stay the
same. Use `remediate scan-locate` to find the current entry in saved evidence.
Keep the original work ID and both sets of run pins. A navigation hint
cannot transfer a finding, verdict, ticket or acceptance.

Prepare two independently verified [bind requests](#bind-a-retained-run)
for full runs with distinct execution IDs and the same repository, objective,
scanner and runners. Use each retained origin separately. Leave out
`carry_forward` (even when empty), work selection and proposed relationships. Keep those
records for comparison and verification. See the [navigation schema](schema/zazzles.agent.scan-location.v1.schema.json).

```sh
jq -n --slurpfile a private/original-bind.json --slurpfile b private/current-bind.json '
  if ($a|length)==1 and ($b|length)==1 then
    {schema:"zazzles.agent.scan-location/v1", before:$a[0], after:$b[0]}
  else error("expected one request per file") end
' > private/locate.json
rc=0
remediate scan-locate private/locate.json > private/navigation.json || rc=$?
case "$rc" in
  0|2) jq '.holds, (.entries[]? | select(.work_ids | length > 0))' private/navigation.json ;;
  *) exit "$rc" ;;
esac
```

Each row lists one original `entry_id`, its sorted `work_ids` including
folded members, and a nullable `current_entry_id`. Empty work lists preserve
entries without findings. Look up the original work IDs in the original
intake. Open the current entry in the new report and verify each invocation,
caller, operation and claim. Use [a focused rescan](../scan/running-scans.md#rescan-one-caller-during-a-repair)
for iteration and [the integrated tree](#final-on-the-integrated-tree) for final proof.

| Result | Next action |
|---|---|
| Unique hint | Check both registrations. The framework, exact HTTP method, path and registration file must agree. A PHP file entry without a verb must agree with its recorded source file and path. |
| `entry_ambiguous` or `registration_unproved` | Review competing entries and registration origins on both sides, including entries with zero uses. An unchanged ID cannot break a tie. |
| `entry_missing` or `entry_unsupported` | Inspect changes of file, route or method, missing evidence and intentional retirement. Use native evidence directly for GraphQL, gRPC and browser entries. |
| Inventory or policy hold | Reacquire comparable, unfiltered inventories. File, entry, route and family filters, optional discovery, incomplete source inventory or runner drift prevent hints. |
| Binding or lineage diagnostic | Recover the independent evidence. No entries are returned. |

A hold affecting one entry leaves other unique hints visible. A global
hold suppresses all hints. Navigation uses the same bounded file reader
and output limits as comparison. It never changes the original backlog.
A scoped run can still support [caller comparison](#compare-two-saved-runs).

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

A claim whose Finding ID and Use ID survive in the candidate is `matched`
with successor basis `snapshot` when it is unchanged. Each ID must be unique
on its side, and the entry, caller and operation evidence must agree. Every
file the claim's saved records cite must have the same digest in both input
inventories. This applies even when the claim records incomplete operand
evidence. Other candidates then cannot make that row ambiguous. The scanner's
IDs record only the sink's path and offset. An edit to a cited file, such as
a helper that holds the sink, therefore leaves the claim to the typed and
weak rules. Files the scanner did not cite can still change, so a match is
not proof that the behavior is unchanged. The outcome always comes from the
candidate scan's own status. A matched row still carries its own coverage and
judgment holds. When that status moves to `candidate_resolved` or `regressed`
over unchanged cited files, the successor and row also list the informational
reason `cited_source_unchanged`. It is not a hold and does not change the
outcome; it tells a reviewer that no cited code moved, so the change came from
judgment or from code the scanner did not cite.

Two judgment hold reasons name which side lacks a complete judgment.
`judgment_incomplete_both`: neither capture has a complete judgment for this
use. Read each side's `judgments` row from `scan-inspect --evidence` for the
outcome and reason. `judgment_lost`: the original capture has a complete
judgment for this use and the candidate does not, or the candidate lacks the
original's follow-up.

| Observation | Recovery |
| --- | --- |
| Binding or lineage failed | Recover the trusted job records, exact saved pair and immutable source. Verify the candidate history includes the original revision. |
| Caller excluded or check, path or coverage missing | Recover comparable full scope on both snapshots under the original objective. Verify the missing caller, path and check in the saved coverage ledger, including contexts with zero uses. |
| Judgment incomplete or assessment stale | Collect the missing completed assessments under comparable settings. Check the recorded judgment gates, the stop state and the actual per-claim records. |
| Evaluator or check policy changed | Capture the original tree under the candidate policy, keep the original baseline, and review evaluator drift separately before comparing source revisions. |
| `sensitive_fields_changed` on a log record | A name that found this record is not in the list of the later scan any more, or is no longer under `credentials`. Put it back as it was in `sensitive-data-fields.yaml`, scan again and verify the repair. A name that is only spelled another way holds too. A change of names that did not find the record holds nothing. |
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

## Verify a rescan sequence

Run `remediate scan-verify REQUEST.json` on saved captures. Use the
[verification schema](schema/zazzles.agent.scan-verification.v1.schema.json)
with the adjacent intake and comparison schemas available locally.

Build the request from the independently retained job and review records.

1. Put complete `scan-inspect` bindings in `captures` in execution order,
   starting with the original baseline. Set `repository_id` to the same
   repository in every binding. A fresh execution can rescan the same commit,
   with a new independently recorded run ID even if the report bytes repeat.
   Every capture after the first names its previous retained execution in
   `prior_ref`. Omit `prior_ref` from the first capture. Git ancestry is
   checked separately.
2. Supply the operator-managed `catalog_dir`, independently pinned
   `objective_ref` and ordered `capture_refs`. The objective fixes the
   workflow, baseline, requested full scope, retained execution sequence,
   affected callers and expected assertions. Use the contextual entry ID
   for a Scan caller. Inventory additional callers under independent IDs
   even when Scan does not observe them. An independently retained capture
   can include `purpose` of `baseline`, `batch`, `change` or `final`.
   The terminal capture for final verification must designate `final`.
   Batch and change require a terminal capture without that designation.
3. Reference the applicable review records in `relationship_refs`,
   `behavior_refs`, `disposition_refs`, `dependency_refs` and `history_refs`.
   Use exact lowercase SHA-256 references. Keep capture and history
   references chronological and sort the other reference arrays bytewise.
   Store each file as `<digest>.json` in the private catalog, including
   opaque evidence bytes.
   Hash the bytes exactly as retained, including the final LF when present.
   Keep job and reviewer authority in the independent workflow and source the
   pins from those records. The digest checks the bytes against those pins.
4. Keep the receipts, full ordered run records, checkpoint references and
   original ticket links privately, including accepted items removed from
   the active queue. Preserve the first-seen origin of additions and earlier
   obligations when a dependency migration begins a linked objective.

Behavior evidence joins both run references and commit/tree pairs to
a reviewed caller, assertion, expectation, harness and test. Include the
observed and expected exits and results, execution and skip counts,
successful setup and teardown, artifact digest and reviewer. Include a test
that distinguishes the old behavior where applicable. When an informational,
protected or Review observation first becomes actionable at a later capture,
use that actionable capture as the before side of the repair proof. If A is
the original observation, B is first actionable and C shows restored
protection, supply a comparable B-to-C result with positively observed
protection. For this recovery path, supply positive independent proof for
every affected caller, including at least one actual discriminating
observation per actionable caller. Unrelated assertions may remain unchanged. When A was protected,
both A-to-C protection proof and B-to-C discriminating repair proof can make
the evidence ready for review before independent acceptance. A-to-C evidence
alone leaves the repair held. Repair counts and later recurrence require
independent acceptance for every affected caller.
Keep each investigation disposition tied to the comparison that observed
the Review work. If A-to-B opened an investigation and the caller is
protected at C, retain the A-to-B investigation and its exact disposition.
Later A-to-C behavior proof, approval, retirement or a new objective
leaves that investigation outstanding until the original comparison is
reviewed. Check the original and later obligations through ordinary moves,
splits and merges. An outstanding investigation holds final and affected
batch or change review and prevents repair credit. A
successor that is only a Review observation keeps an earlier repair or lost
control held, even after the investigation disposition is recorded. This
includes a control first observed after the initial finding and a control
established by an independently accepted repair. After an interruption,
bind fresh independent caller proof from a positively protected occurrence
to the recovered control. Check the reviewed after result and after exit at
both executions, along with the usual caller, test, artifact and execution
checks. If A was actionable, B was protected, C interrupted the control and
D restored it, supply both B-to-D protection evidence and separate
discriminating A-to-D repair evidence. Restoration alone earns no repair
credit. An actionable anchor supplied by a reviewed policy bridge uses the
repair proof rules. A single, unambiguous branch that stays comparable from
protected to actionable to protected can use the first actionable capture as
the sole proof anchor. That exception requires positive independent proof
and repair acceptance for every affected caller, at least one actual
discriminating observation per actionable caller, and compatible baseline
protection. Keep the recorded loss and change holds in history. Missing or Review-only observations, an interruption after the
actionable capture, and sibling branches keep separate protection obligations.
When a split adds a protected caller, inventory it and retain independent
proof for the exact source and split captures. A positively protected source
uses the reviewed after result and exit at both endpoints. An informational,
Review or actionable source uses the reviewed before result and exit at the
source and the after result and exit at the split. An equal observation is
valid only when the reviewed assertion allows a non-discriminating result.
Check every earlier split caller's proof before evaluating the current
relationship, including removal. A later removal with its own proof and
approval leaves any earlier split proof outstanding. Keep historical proof
references separate from the current-pair evidence that supports removal,
retirement or repair acceptance. This protection proof earns no repair
credit. Keep the original split caller identity through each reviewed
reciprocal move, including moves while the branch is still actionable.
Use that original caller for the inventory and for protection or removal
proof at a later capture. Proof for a substituted caller leaves the original
obligation outstanding. A reviewed investigation or an accepted residual on
another branch leaves the new caller
proof outstanding, including when the affected work is open or residual
outside the batch selection. Keep the residual visible.

When callers from the reviewed A-to-B split first gain protection at C, retain a separate reviewed A-to-C mapping for the same split.
Each B-to-C branch must have one measured reciprocal match or move with
complete and unambiguous coverage. Use independent discriminating B-to-C
proof on each actionable caller that qualifies as a repair candidate. An
informational or independently investigated Review branch can also gain
protection directly through that measured continuation. Supply independent
B-to-C behavior for the original caller and keep any required investigation
disposition. An interruption leaves earlier actionable obligations in force.
Use the B caller identity across a reviewed move. If A was informational,
independently investigated or protected and the reviewed split at B includes
one or more newly actionable callers, check every branch against its own
B-to-C proof. Require discriminating behavior for each actionable caller
and the reviewed expectations for other callers. Together those reciprocal
continuations must cover exactly the protected candidates in the reviewed
A-to-C split. Keep A-to-C group assertions separate. For a protected A,
check the reviewed after behavior and exit at both ends of that group pair.
Bind each caller's repair approval to A-to-C. Partial approvals earn zero
repair credit. Complete evidence and approvals count one accepted original.
After a reviewed same-tree policy bridge, use the effective reviewed
counterpart under the new policy as the group proof anchor. A protected
counterpart uses retention proof with the reviewed after behavior and exit
at both endpoints. An actionable counterpart uses new repair proof.
Qualifying uninterrupted protection preserves the earlier acceptance
without new repair credit. Keep the original work ID and earlier proofs
in history. If C was accepted and D
shows uninterrupted, fully proved protection, retain C's acceptance as the
basis for a later recurrence even when D has no new acceptance. A fresh
review at D earns no additional repair credit without its own approvals.
The same rule applies to an accepted removal that remains continuously
absent. Keep the earlier acceptance as the basis for a later return only
when a full measured comparison, unchanged caller scope and exact
independent removal review and proof cover the current pair. Bare absence
or an interruption leaves that continuity unproved.
Missing or ambiguous adjacent evidence leaves the repair held. Check each
earlier actionable branch before combining duplicate candidate IDs. If two
branches from that split merge into one candidate, the required reciprocal
continuity is missing. Keep the original actionable branch identities
through intervening protected observations. Their later convergence holds
even if the intervening protection was independently accepted.
Keep the original work ID in the proof records. The receipt retains the
original ticket and the earlier history. Missing comparable evidence or caller proof leaves the repair held.
A later scanner policy change can supply a new proof anchor through the
reviewed same-tree bridge when the reviewed counterpart is itself actionable. A comparable coverage
record and a missing finding alone leave behavior unverified. Removal and
retirement require independent review and caller proof. Counting a repair
also requires independent acceptance for every affected caller, including
after removal. If a reviewed protected policy counterpart at C becomes
actionable at D and the operation is absent at E, require measured D-to-E
absence and exact discriminating behavior for the actionable caller, with
proof for all affected callers. Keep this evidence separate from the C-to-E
protected expectations and independent removal or retirement review. Bind
that review and the repair approvals to their exact C-to-E proof references.
An informational counterpart cannot supply the actionable proof. When
protection continues to removal without an actionable interruption, use the
ordinary removal requirements. A later loss counts as a recurrence only when the history
establishes that acceptance. Keep accepted
residual risk visible with its owner, reason, scope and review trigger or
expiry. Residual review requires `review_at` in that capture's trusted
record. The terminal capture and objective review instants must agree,
including when equivalent offsets are used. Expiry must be strictly later
than the capture review instant. A trigger-only disposition records that
exact instant in `trigger_checked_at`. Fractional seconds may contain one
to nine digits. Omit unused optional fields. When both expiry and trigger
evidence are supplied, both timestamps must be valid.
Source evidence and independently accepted dispositions remain distinct in
the receipt.

### Retain a history checkpoint

After independent review, retain the complete receipt and the inputs needed
to recompute it. Store each emitted value in `history_records` as its own
canonical JSON file, with compact UTF-8, bytewise sorted keys, literal HTML
characters, escaped U+2028 and U+2029, and one final LF. Hash the file bytes
and verify the resulting digests form the `prior_ref` chain through
`history_head`. The records commit to the stable `objective_sha256`, the
capture reference and the recomputed observations. To reproduce
`observations_sha256`, take each work row as it stood at that execution with
only its last observation in `observations`. Sort rows bytewise by `work_id`.
Encode these values as canonical JSON without final LF, prefix each with an
unsigned 64-bit big-endian byte length, and hash the concatenated frames.
Pin the reviewed head separately in the operator's independent record.

Supply the retained prefix as ordered `history_refs` on the next invocation.
The new objective record names the independently pinned
`expected_history_head`. When linking objectives, set `predecessor_ref` to
the preceding objective record's digest. Keep all captures in the request
and give the new objective the suffix beginning at the new baseline. The
independent `reconcile` disposition pins each carried original, the comparison
to the new baseline, observed candidate IDs and the continued caller inventory.
The reviewed mapping preserves the original caller and assertion inventory
and merges the current obligations. Conflicting assertions hold review.
Pin the required checkpoint for every predecessor within its own history
prefix. The new objective file receives its own digest after its references
are fixed.
Retain the earlier records and their original work and ticket links when
extending the chain. Recompute each earlier residual at the original
capture's pinned review instant. Check current work at the new capture's
instant so an earlier valid review stays in history after the exception
expires. A missing checkpoint, broken prefix or unreconciled prior
obligation holds readiness.

### Batch on a selected repair

For each edit, [rescan the affected entry](../scan/running-scans.md#rescan-one-caller-during-a-repair)
and repeat its behavior test. Use the registration file to narrow local
analysis and the exact entry to focus model judgment. If the file-scoped
run cannot bind, retain it for inspection and retry with the route or entry
ID alone. Check the applied scope, original caller identity and completed
checks before interpreting a changed result. Save the new pair and independent job record at each step.
A batch can qualify selected work while other callers stay open.

A full scan includes a default JavaScript runner, even on a Python-only
or PHP-only tree. A file-scoped run may omit that idle runner. The
comparison requires evidence from both runs that it had no work before
treating the runner sets as equivalent. Keep the original and selected
scope records even in that case.

In the [shared-helper fixture](../../scan/testdata/remediation/shared-helper/README.md),
the baseline has two actionable callers. In `private/batch-verify.json`
select the original `/one` work ID with `work_ids`, keep both callers in the
objective, and retain the targeted candidate and reviewed move for `/one`.
With its caller assertion still missing, the batch returns exit 2. `/two`
remains in history with the coverage gap. Batch readiness also checks
affected controls outside the selection, including lost protection and
callers that become actionable. A newly held control can block the batch
when an intermediate capture first established the protection or recorded
independent acceptance. Include a newly protected branch and its caller
proof even when its original work ID is outside the selection. After the independently reviewed
`/one` assertion qualifies, the selected batch can return exit 0 with zero
accepted repairs. An independent disposition for the exact pair and proof
can count that repair. Recover full-scope evidence for `/two` before final
review.

```sh
rc=0
remediate scan-verify private/batch-verify.json > private/batch-result.json || rc=$?
test "$rc" -eq 2
```

### Final on the integrated tree

In `private/final-verify.json` use `final` with the original full objective and
a fresh full execution independently recorded with `purpose` set to `final`.
A full batch and a terminal final scan can run on the same tree with distinct
execution records. The request mode leaves the job designations unchanged.
A distinct execution of the shared-helper baseline
on the same integrated tree still observes both original issues. The
fixture models independently accepted Audit evidence on that tree in both
dependency scopes. The command returns exit 2 for the remaining source work. A repaired final
tree needs its own full run, caller proof and independently accepted final
Audit records for production and all dependencies on the exact commit and
tree. Both the private Audit result and acceptance carry the wrapper's
`capture_ref` for that execution. Use distinct Audit run identities for the
integrated baseline and final handoff, including after a linked migration.
If both open callers receive valid independent residual-risk dispositions,
the same fixture can return exit 0 with `ready_for_review_with_residuals` and
zero accepted repairs. A wrong-tree final Audit record holds combined
readiness even when the source evidence qualifies.

```sh
rc=0
remediate scan-verify private/final-verify.json > private/final-result.json || rc=$?
test "$rc" -eq 2
```

Combined is the default workflow. Select `source_only` explicitly in the
independent objective when working solely on source. The receipt then reports
combined readiness as unavailable. Keep the source baseline at the integrated
dependency revision for a combined objective.

### Change against the last reviewed base

In `private/change-verify.json` use `change` with the reviewed shared-helper
base and a separately retained control execution on the same tree. Comparable
coverage and unchanged controls yield exit 0 for this regression check.
The existing work stays visible as debt. On a proposed change, investigate new
actionable findings, lost protection, increased exposure or unresolved
coverage before advancing. These changes hold the gate even when a residual
is accepted. An independently accepted recovery leaves any regression since
the active baseline visible and holds that change check. A resolved regression
from an earlier reviewed objective stays in history without holding a clean
change from the current baseline. After a reviewed objective transition,
classify new work, unchanged debt and regressions against the reconciled
active baseline using comparable adjacent evidence. A clean result requires
measured coverage and resolved comparison holds. A retained historical
regression by itself does not establish a fresh loss. A measured loss
since the active baseline or the return of an independently accepted removal
can still hold the check. Carry the earlier work ID, observations and
independent approvals in history.
For a scanner upgrade, retain the last full capture under the old evaluator
and start a linked objective with a fresh full capture of the same Git tree
under the new evaluator. Pin the reviewed history prefix. For each retained
work item, supply a `reconcile` disposition for the adjacent old and new
captures and their exact comparison ID. Record the original Finding ID, the
single reviewed successor Finding ID and the continued caller inventory.
Require a one-to-one bridge so each successor has exactly one retained
original. Both evaluator captures need independently measured full coverage,
including when there are no findings. The new capture
anchors later comparisons under the new policy. Original tickets and
first-seen observations stay in history. Review newly detectable issues
separately. A simultaneous source and evaluator change or an unresolved
mapping holds readiness.

```sh
remediate scan-verify private/change-verify.json > private/change-result.json
```

## Exit status and limits

| Exit | `scan-inspect` | `scan-packet`, `scan-index` | `scan-locate` | `scan-compare` | `scan-verify` |
| --- | --- | --- | --- | --- | --- |
| 0 | Inspected or bound evidence in stdout | Packets or index lines for an inspected or bound capture | All original entries have navigation hints | Computed comparison without comparison holds, even with open work | Evidence ready for the requested review or a measured zero |
| 1 | Diagnostic on stderr, empty stdout | Invalid request, unknown selection or exceeded limit on stderr, empty stdout | Invalid input or limit, no receipt | Diagnostic on stderr, empty stdout | Invalid request or exceeded limit on stderr, empty stdout |
| 2 | Structured binding result with holds | Packets or index lines for a held binding, with its holds | Held entries or diagnostic | Binding or lineage diagnostic, or computed comparison with holds | Remaining in-mode work or holds in stdout |

For binding holds, compare independently retained pins for
`pin_mismatch`, establish the clean immutable source for `unbound_tree`,
reacquire authorized inputs for `inputs_changed`, recover the approved
selection for `scope_unknown`, or obtain a full coverage-profile run for
`profile_incomplete`. A missing manifest records `manifest_missing`. A
known excluded caller records `caller_excluded`, and missing positive
coverage records `coverage_incomplete`. Find the preserved origin for
`origin_unavailable`. For `scan-locate`, read each hold's `subject` and `reason`.
Entry holds identify the original entry. Global holds identify the side,
lineage, scanner or runners. For `scan-verify`, read `next_actions` for
the ordered evidence needed to resolve holds, including early binding
and catalog diagnostics.

The request ceiling is 32 MiB. Each invocation has 64 capture slots.
Each primary capture uses one slot. Within one binding, carry rows sharing
the same explicit origin location use one slot. Reading that location for
a separate binding counts again against the same invocation budget. The
other ceilings are 2 GiB cumulative input bytes, 1,000,000 references and
relation edges, and 64 MiB encoded response. The reference budget counts
catalog lookups before resolution, including nested references, cache hits
and misses. Verification includes typed
catalog records and streamed attachments in the cumulative byte budget,
and each typed catalog record has a 32 MiB limit.
A packet holds at most 256 selected items and an index page 256 lines.
Around the selected items, packet v2 lists at most 128 more entries and 512
more records for each function, card, place or other list, and 1,024 more
entries and 4,096 more records in all. Entries that a place names by ID alone
do not count.
Individual manifests and findings follow the
[Scan pair limits](../scan/findings-schema.md#offline-validation). The
reader rejects an over-limit request atomically with `size_limit`.
