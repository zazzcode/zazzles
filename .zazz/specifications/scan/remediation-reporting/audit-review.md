# What transfers from Dependency Audit

## Comparison of the two implementations

The original measurements use `1a48d723`. The integrated reference at
`431b00c1` includes the Audit lifecycle, capture and advisory changes.
Scan and the nine saved findings files are unchanged between these revisions.
The numbered layers are proposed. No Audit change is required.

| Evidence from remediation testing | Implementation inspected | Requirement for Code Scan |
| --- | --- | --- |
| Two zero totals can hide an unobserved input or a change of source. Independent member locks can also fall outside a parent run. | [Audit 16](../../audit/16-member-lockfiles.md) and [run evidence](../../../../docs/audit/findings-schema.md#run-evidence) record excluded locks, original counts, coverage states and evidence needs. | [03](03-inputs-and-scope.md) inventories applied scope. [04](04-coverage-and-claims.md) requires positive evidence for a checked zero. A missing caller stays visible. |
| One repaired copy can clear only one of several advisory associations. Counts from different scopes can agree while their receipts differ. | [Audit 15](../../audit/15-bundle-comparison.md) binds each side. [Audit 18B](../../audit/18b-comparison-evidence.md) projects partial results, ambiguity, new units, individual reasons and required follow-up. | [07](07-revision-comparison.md) tracks each original claim with all successors. Two callers sharing one change may have different outcomes. |
| Reviewers need comparable units and a way to recover missing evidence. | [Audit 18A](../../audit/18a-run-evidence.md) produces a derived `evidence.json`. [The schema guide](../../../../docs/audit/findings-schema.md#run-evidence) specifies deterministic rebuilding, cuts and unavailable counts. | [02](02-run-manifest.md) binds the exact findings bytes. [05](05-reviewer-view.md) derives the view from the pair. A missing required section blocks qualification even when rendering is possible. |
| Scope and source identity must survive copying an artifact. | [Bundle validation](../../../../audit/internal/schema/bundle.go) constrains reads. [Agent binding](../../../../agent/internal/intake/binding.go) independently checks committed input bytes. | [06](06-agent-intake.md) checks immutable, independently supplied pins before import. A digest supplied solely by the bundle proves internal consistency at most. |
| Comparing adjacent changes can conceal a regression against the starting point. | [Audit comparison evidence](../../../../docs/audit/findings-schema.md#comparison-evidence) computes the parent step, immediate step and full stack separately. | [08](08-rescan-verification.md) checks both the previous accepted state and the original objective. Never add their transitions. |

### Merged interfaces

[Runtime replay](../../../../audit/cli/runtime_schedules.go) saves a schedule
snapshot and digest when applicable, validates the saved bytes and checks
baseline references. [Bundle validation](../../../../audit/internal/schema/bundle.go)
checks the embedded shape. A replay reconstructs an observation from retained
inputs. Fresh advisory checks still need a new run. Preserve partial scope and
unknowns when reading [run evidence](../../../../docs/audit/findings-schema.md#run-evidence).

[Comparison capture](../../../../audit/cli/compare_capture.go) fixes an inventory
including Python requirement sources and compares pre/post observations.
[Candidate advisory validation](../../../../audit/internal/freshness/candidate_advisories.go)
distinguishes an empty response object from malformed pages and bounded
pagination failures. Carry the distinction between measured absence and
missing evidence into Scan. Capturing the actual reads also matters because a
file can change and revert between two inventory passes.

The workspace example has a concrete regression guard. Audit 16 fixed the
earlier failure of the whole owner project. [Discovery tests](../../../../audit/internal/run/detect_test.go)
and [member evidence tests](../../../../audit/cli/evidence_member_test.go)
require owner results to survive and a separate lock to be identified. Add a
regression case for each reproducible miss in a supported example. Do not
treat historical failures as expected behavior on current targets.

Carry over three decisions. Store the versions and effective inputs used on the
original run. Keep an assumed or unavailable fact distinct from an observation.
Isolate planning advice from verification. In particular, changed model questions,
component digests or selector semantics require fresh comparable scans. A model
answer from an old request cannot be reused for changed evidence. Report replay
can reconstruct a display but cannot prove a repair on a different tree.

## Measured baseline

Read the nine uncompressed `docs/samples/*/findings.json` files at `1a48d723`.
Each has evidence schema 4 and presentation 7. The digest prefixes identify
the measurement set for review. Use the full digests from the pinned revision
for test fixtures. A display group is one finding without `grouped_into` before filters.

| Sample | SHA-256 prefix | Uses | Groups | Report gaps | Uses with gaps |
| --- | --- | ---: | ---: | ---: | ---: |
| ThreatByte | `ec72fbebc366` | 64 | 64 | 47 | 38 |
| juice-shop | `5878d455f6e6` | 347 | 210 | 70 | 292 |
| nodejs-goof | `871733547012` | 36 | 36 | 0 | 36 |
| oss-oopssec-store | `8f70dfc0d6ac` | 128 | 95 | 48 | 126 |
| python-insecure-app | `cab6724dfd1e` | 2 | 2 | 0 | 2 |
| vuln-nextjs | `c8d6b8fc0f84` | 54 | 54 | 0 | 44 |
| vuln-symfony | `08e5de8771af` | 84 | 71 | 0 | 23 |
| vulnerable-flask-app | `787391cf5ee3` | 30 | 30 | 0 | 23 |
| vulnerable-typescript-app | `ee37c75a27f9` | 27 | 27 | 0 | 27 |

The nine reports contain 772 distinct use records within their respective files,
772 matching presentation records and 589 groups. The 183 folded rows have
reciprocal memberships. All 772 Finding IDs use the current `finding:` prefix.
The 28 directed linked-use edges form 14 reciprocal pairs. The 18 related
finding edges are presentation references. Their [reverse links](../../../../scan/internal/report/application_findings.go)
are conditional. There are 165 top-level gaps, 611 uses with gaps and 53
separate framework practice observations. Five Symfony sink paths by occurrence
lie outside the report file list. Check hashes against available whole files,
including auxiliary inputs, never excerpts. There are 174 confirmed vulnerability records and five
poor practices, 454 needing review and 48 needing evidence, 86 protected and five
not applicable. These are historical record counts. They do not predict the number
of edits or how many claims an agent can verify.

Reproduce the measurement at the pinned revision with Python 3 from the repo root.

```python
import collections, hashlib, json, pathlib

statuses = collections.Counter()
totals = collections.Counter()
for path in sorted(pathlib.Path("docs/samples").glob("*/findings.json")):
    raw = path.read_bytes()
    r = json.loads(raw)
    uses = r["uses"]
    findings = {f["id"]: f for f in r["findings"]}
    assert len(findings) == len(r["findings"]) == len(uses)
    assert {u["id"] for u in uses} == {f["use_id"] for f in findings.values()}
    assert len({u["id"] for u in uses}) == len(uses)
    assert all(f["id"] == "finding:" + f["use_id"] for f in findings.values())
    links = [(f["use_id"], u) for f in findings.values() for u in f.get("linked_use_ids", [])]
    assert len(links) == len(set(links))
    assert all(a != b and (b, a) in set(links) for a, b in links)
    related = [(f["id"], x) for f in findings.values() for x in f.get("related_findings", [])]
    assert len(related) == len(set(related)) and all(a != b and b in findings for a, b in related)
    expected = {(f["grouped_into"], f["use_id"]) for f in findings.values() if f.get("grouped_into")}
    actual = [(f["id"], m) for f in findings.values() for m in f.get("grouped_use_ids", [])]
    assert expected == set(actual) and len(expected) == len(actual)
    files = {e["span"]["file"] for e in r["files"]}
    totals.update(uses=len(uses), findings=len(findings), folded=len(actual),
                  groups=len(uses)-len(actual), gaps=len(r["gaps"] or []),
                  gapped=sum(bool(u["gaps"]) for u in uses),
                  linked=len(links), related=len(related),
                  practices=len(r.get("practice_observations") or []),
                  outside=sum(u["sink"]["span"]["file"] not in files for u in uses))
    statuses.update(f["status"] for f in findings.values())
    print(path.parent.name, hashlib.sha256(raw).hexdigest()[:12], len(uses),
          len(uses) - len(actual), len(r["gaps"] or []), sum(bool(u["gaps"]) for u in uses))
print(statuses, totals)
```

## Export baseline

At `1a48d723`, a local build of `./scan/cmd/scan` exported minimal reports with
empty `entries`, `uses`, `files` and `gaps` arrays to HTML and SARIF for evidence
versions 1, 2 and 4. Both exports returned exit 1 and empty stdout on version 3.
The diagnostic listed v3 among the expected inputs. The existing schema export
test passes because its table exercises only v1 and v2. This reproduces the guard
defect. [01](01-saved-reports.md#acceptance-criteria) adds nonempty historical cases
to verify the actual saved judgments too.

Nonempty offline controls on `1a48d723` and `7a30ea26` reproduce the same
version matrix. v3 used a current sample shape with version 3 plus a separate
[decoder test](../../../../scan/internal/analysis/report_compatibility_test.go).
Current exports also render after a broken saved join because [enrichment](../../../../scan/internal/report/findings.go)
regenerates presentation. Successful export cannot establish integrity.

## Agent boundary

The [framework architecture](../../agent/framework-rebuild/architecture.md#finding-sources-and-future-code-scan-support)
already separates workflow from finding sources. The [current handoff](../../../../docs/agent/how-it-works.md#code-scan-handoff)
preserves original fingerprints, affected callers and behavioral obligations.

The separation is incomplete in code. [Trial checks](../../../../agent/internal/control/work.go)
require resolver, version and runtime evidence. [Audit receipts](../../../../agent/internal/comparison/receipt.go)
validate advisory objectives and feed identity. [Final verification](../../../../agent/internal/control/verify.go)
expects all original members and behavior evidence. Passing fabricated resolver
facts or marking a disappearing ID as cleared would break those contracts.

Keep dependency receipts intact. Give the source adapter its own baseline, comparison
and rescan evidence with explicit holds. Reuse the existing review and behavior requirements
when the controller accepts source work. The signed transition, source writer and authority
to execute target tests stay outside this reporting stack.
