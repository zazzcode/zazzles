# 05 — Review every caller in a report

## Capability and required reading

Make the evidence behind one displayed row inspectable offline. Read
[04](04-coverage-and-claims.md#evidence-contract), [counts](../../../../docs/scan/interpreting-results.md#counts-and-categories)
and [group membership](../../../../scan/internal/report/grouping.go).

## Scope and review shape

One renderer PR. Modify `scan/internal/report/{html.go,html_test.go,report.html,report-sort.js,bundle.go}`
for the view and optional run context, `scan/cli/{main,export}.go` for explicit paired
export and `docs/scan/{running-scans,interpreting-results}.md` for usage.
Reuse the paired reader and publication helpers in
`scan/internal/report/{run,run_files,run_publication}.go` to validate and
render the same closed findings bytes before publishing the marker.
Add `scan/internal/report/{review.go,review_test.go}`,
`scan/cli/{review_test,shared_helper_test}.go` and
`scan/testdata/remediation/shared-helper/` with a tiny synthetic target,
paired reports, provenance and expected counts. No changes to membership, SARIF,
model answers, existing published samples or Agent code.

## Decisions and invariants

- Preserve the findings-first view and entry navigation. Show run conditions,
  selected surfaces, checked zeros, omitted paths, judgment coverage and reasons
  for open evidence. Distinguish whole-report counts from filtered counts.
  Give contextual records, displayed groups and practice observations separate
  labels. Do not add overlapping categories.
- Expand a representative to every caller, including itself. Label **Finding ID** and give Use ID in evidence details. Include
  entry, invocation, declaration and operation locations, status, blockers and linked
  claims. Link back from the caller's entry even when another entry owns the group.
  Preserve native disclosure and keyboard navigation with scripting disabled.
- The existing [HTML renderer](../../../../scan/internal/report/html.go) calls
  `Enrich`. For paired output validate the saved records first and render those
  records without recomputing authority. Keep the original report immutable.
  Reuse the prepublication manifest values after the JSON stream closes. HTML
  and SARIF must finish before 02 publishes the manifest.
- Keep `--export-html FILE` standalone. Allow `--export-html FILE --run-manifest-file FILE`
  for the matching pair in one bundle. A mismatched pair fails with exit 1 before
  output. Invalid combinations exit 2. Without a manifest show provenance as
  unavailable. Never search adjacent directories implicitly. Distinguish the
  original scanner from a later renderer. Retain CSP, escaping and offline operation.

Use typed joins even if the arrays are independently reordered. Generate safe
unique anchors and keep all members reachable from folded-only entries. Preserve
the scripted default filter but allow native keyboard access to inapplicable-only
entries without scripts. Update the existing hidden-markup test to check the two
behaviors. Display the actual presentation version instead of the fixed v6 label.
Require explicit paired paths to be the fixed siblings from 02. Treat a supplied
missing file as an error. Never mutate saved bytes or execute embedded content.

Follow [operator prioritization](../../../../README.md#review-findings-and-prioritize-issues).
Show the evidence behind impact, exposure and controls when available. Keep
established security-relevant practices visible, including preventive work that
materially reduces exposure. Preserve uncertainty and separate framework
observations. Do not add a score or let priority determine identity.
An operator can copy **Finding ID**, the private report reference, revision,
scope, caller, operation, risk rationale and verification check to an approved
ticket. Share only authorized links. No publishing or scheduling here.

## Acceptance criteria

1. **AC1** — `TestReviewSampleCounts` shows 347 contextual records and 210 groups
   in Juice Shop including 51 confirmed in 40 groups. Next.js shows zero report
   gaps and 44 of 54 uses with gaps. Framework practices remain separate.
2. **AC2** — `TestGroupedCallerNavigation` reaches each member exactly once per
   expanded group and preserves its blocker and entry anchor. Filtering,
   shuffled arrays, folded-only and inapplicable-only entries in both script
   modes, sorting and collapse do not alter the original counts or report bytes.
3. **AC3** — `TestReviewExport` compares the original and explicit offline export
   for semantic parity. Exercise a missing and swapped manifest, historical report,
   hostile text and disabled JavaScript. SARIF output remains byte-identical.
4. **AC4** — `TestSharedHelperBundle` reproduces a two-caller, one-group capture
   and a changed capture with a protected caller and an excluded caller. Hand-check
   expected IDs, coverage, versions and byte digests. Publish neither real source
   data nor secrets. Pin one private-path-free reference and regeneration
   command. Compare semantic results across two roots. Explain root and build
   digest differences separately. Record per-artifact bytes and median of five
   offline renders per sample on the same machine and parent, plus manual
   keyboard results. Review cost and freeze the fixture before 06.
5. **AC5 — Parent diff.** Only the scope above may change. Run
   `git diff --exit-code scan-claim-coverage...HEAD -- scan/internal/report/grouping.go scan/internal/report/sarif.go scan/internal/analysis audit agent` and inspect
   `git diff --name-status scan-claim-coverage...HEAD` against the allowlist.
   Use the [post-merge rule](README.md#cross-branch-acceptance) after the parent lands.

## Test strategy and execution sequence

1. Start `TestGroupedCallerNavigation` red on the two-caller disclosure. Generate the small fixture through
   the CLI with a local judge stub and deterministic synthetic Git history.
   Pin producer inputs and expected semantic results. Document which checkout,
   build and artifact hashes must be regenerated together. Use the measured
   corpus only for historical grouping.
2. Add `BuildReview(r *analysis.AnalysisReport, run *analysis.RunManifest) (Review, error)`
   with ID indexes built once. Render disclosures and entry links without copying
   raw source into new fields. Wire bundle and explicit export.
3. Test the CLI and template, then open the generated HTML offline, traverse
   by keyboard, toggle filters with scripts enabled and check disclosure without
   scripts. Compare bytes and time to the parent. Record the measurement method.

## Agent implementation rules

Apply the [shared reading](README.md#required-reading), [open questions](README.md#halt-conditions-and-open-questions)
and [log protocol](README.md#agent-implementation-rules) before editing. The AC tests are proposed.

Build `scan-review-evidence` on `scan-claim-coverage` in the assigned checkout.
Follow the [shared rules and halt conditions](README.md#agent-implementation-rules).
This layer owns the shared fixture. Later layers use copies for mutation tests.

## Definition of done

- [ ] Reading and standards checked, no unresolved scope decisions.
- [ ] AC1–AC5 demonstrated, including `go test ./scan/internal/report ./scan/cli -count=1` and the shared gates.
- [ ] Evidence, review notes and parent diff recorded for the draft PR.

## Agent implementation prompt

```text
In code-scan-updates-for-remediation open AGENTS.md and
.zazz/specifications/scan/remediation-reporting/05-reviewer-view.md.
Read README.md in that directory, its branch table and the prior contract if present.
Act as the sole writer on scan-review-evidence. Use spec-driven, gh-stack and
doc-check. Check scope, standards and halt rules. Start with the failing test.
Append evidence to .zazz/ephemeral/code-scan-updates-for-remediation-run-log.md.
Prepare the parent-relative draft PR and use the README independent review prompt.
```

## Implementation and review change log

2026-12-13 · Specification review · [Revised requirements](#acceptance-criteria). Position and default filtering can hide members. Retest both script modes, hostile text and 06 fixture parity.

2026-12-13 · Implementation review · [Paired rendering](#decisions-and-invariants).
Reuse the bounded run reader for the explicit HTML pair. Require the fixed
filenames and shared directory and reject parent traversal before resolving
paths. The original publication reads closed findings once, retains the
validated report and finalized manifest for the view, and holds the file
snapshot through the final marker check. HTML finishes before SARIF and
marker publication. Retest matching original and offline HTML, historical
standalone export, strict argument and path failures, escaped persisted text,
unchanged SARIF, and interrupted publication.

2026-12-13 · Synthetic fixture · [Shared-helper provenance](../../../../scan/testdata/remediation/shared-helper/README.md).
Use two pinned captures from the parent archive, built with Go 1.27.3 on
Darwin arm64 using `-trimpath -buildvcs=false` and an in-process judge stub.
Keep the runner digest and file digests in the fixture. Preserve unavailable
producer version and revision as null. Check deterministic source and canonical
findings across two roots, the folded caller in the first capture, and the
protected and explicitly excluded callers in the second. Measure offline
rendering against the same parent and record browser traversal separately.

2026-12-13 · Ingress review · [Entry identities and coverage](../../../../docs/scan/interpreting-results.md#entry-identities-and-coverage).
Start with HTTP method and route pattern, GraphQL operation and `Type.field`,
qualified gRPC service and method, or browser event and target. A fingerprint
helps locate records. Preserve typed caller and check joins before using a
Finding ID and its contextual Use ID. A disappearing ingress or narrower
scope needs independent proof and a full-scope retest before closure.
Native standalone and paired HTML retain saved presentation. Historical
standalone HTML derives its view from saved raw uses and answers on a copy.
Retest both with and without a supplied manifest.

2026-12-13 · Early review · [Paired display](#decisions-and-invariants).
Show the original scanner separately from the current renderer. Label a
historical presentation regenerated from raw evidence. Preserve the paired
reference digest. Render the 04 partition of active, resolved, coverage and
unclassified claim gaps through its recorded references. Show request
omissions, partial split path groups and typed skip reasons. Bound repeated
navigation labels and reveal a selected backlink target hidden by a filter
while retaining whole-report counts. Retest producer and renderer identity
with the fixed capture, legacy standalone labels and immutable paired
bytes, citation ledgers, judgment limits and scripted and native navigation.

2026-12-13 · Review follow-up · [Saved presentation and caller navigation](#decisions-and-invariants).
Standalone exports with an absent or zero presentation version display a
regenerated view, including evidence schema v4. Shared callable names and
definition labels use one indexed display value with links to full metadata.
Retest both legacy markers against native v4/p7 and check bounded output with
many entries sharing one callable.
