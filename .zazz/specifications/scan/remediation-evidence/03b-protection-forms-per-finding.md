# 03b — Protection forms per finding

Parent: [Remediation evidence](README.md). Depends on [03a](03a-protection-catalog.md) (catalog) and
[01](01-work-item-packet.md) (packet). Uses the 02a slots when present ([02a](02a-operand-positions-record.md)), else
the XSS output context. Branch `scan-protection-forms`, base: the later of `scan-protection-catalog` and
`agent-scan-packet`, then `stage` once both merge. Recommendation: **1.0.0 release** — it tells the agent, before a
repair, which forms a rescan can record for this operation.

## 1. Capability

For reports written by a build with the catalog, each use gets `uses[].protection_forms`: the catalog IDs that apply
to its kind, language and contexts, grouped by basis. The report saves every referenced catalog row once as
`protection_form_catalog` with the catalog digest, so readers, including the Agent, read the rows from the saved pair.
The recommendation gains one generated action; SARIF and the packet carry the field. Reports written earlier have no
field and render as before. Nothing is sent to the model.

## 2. Required reading

- [03a §4](03a-protection-catalog.md#4-semantics).
- Code: `scan/cli/analysis.go` (the `reportpkg.Enrich` call), `scan/internal/report/findings.go` (`Enrich`),
  `guidance.go`, `scoped_guidance.go`, `html.go` (`HTMLSaved` renders saved native findings without `Enrich`),
  `sarif.go`; `scan/internal/analysis/analysis.go` (`AnalysisReport`), `saved_evidence.go`;
  `agent/internal/codescan/wire_scan.go` (`report`, `scanUse`), `packet.go`.

## 3. Invariants

1. The field and the saved rows exist only in reports written by this build. No code fills them for an older saved
   report; HTML of older reports is unchanged.
2. The action text is generated from saved catalog rows only.
3. Request bytes and Use IDs are unchanged; both are top-level fields.

## 4. Semantics

### 4.1 Saved fields

- On the use: `"protection_forms": { "language": "javascript", "contexts": ["html_text"], "context_source":
  "operand_positions | xss_output_context | none", "recognized": [ids], "judged": [ids], "not_recognized": [ids] }`.
  Lists are ascending IDs.
- On the report: `"protection_form_catalog": { "sha256": "…", "rows": [ProtectionForm…] }` holding exactly the rows any
  use references, ascending by ID; omitted when no use references a row.
- Selection, computed in `scan/cli/analysis.go` right before `reportpkg.Enrich(report)`: rows whose `Kinds` contains
  the use kind, whose `Languages` contains the language of the use's dispatch callable, and whose `Contexts` is empty or
  intersects the use's contexts. Contexts are the use's 02a slots when it has located entries, else its single XSS
  output context, else none (no context filter, `context_source: none`).
- Saved validation (both readers): every referenced ID is in `protection_form_catalog.rows`; rows unique and sorted;
  `sha256` is 64 lowercase hex.

### 4.2 Recommendation action

`report/protection_guidance.go`, called by `guidance`, `scopedGuidance` and the investigation guidance in `Enrich`,
appends at most one action when the use has the field and the finding is not a protection record. `Enrich` passes
the report's saved `protection_form_catalog` rows down to `guidance`, `scopedGuidance` and `investigationGuidance`
(today they receive only the use), so the text is built from the saved rows:

"A rescan can record these protections for this operation: FORM (CONTEXTS), …[; Protected also needs complete claim
evidence and a consistent assessment]. The decision model weighs these from the evidence: FORM, …. A rescan cannot
record these forms as protection: FORM, …. Another form may be correct, but the rescan will not record it."

FORM is the row's `form`; each list shows at most 6 and "and N more"; an empty list's sentence is omitted; the bracket
appears when a listed recognized row has `needs_model`. Because `Enrich` runs at scan time for new reports, the saved
recommendation and HTML include the action; SARIF export re-runs `Enrich` and includes it whenever the use has the field.

### 4.3 Presentation and Agent

- SARIF: `scan.protectionForms` result property (the use field). HTML: the action only.
- Packet: `protection_forms` with each ID expanded to its saved row (`form`, `environment`, `contexts`, `effect`,
  `needs_model`, `limit`); absent field: null.
- Installed guidance (`sources.md`, "Choose the repair"): prefer a `recognized` form the project rules allow; a
  `judged` form also needs the model's answer; a `not_recognized` form will not be recorded by a rescan, so plan
  independent proof or choose a recognized form. Never drop a project-standard protection only because it is not
  recognized.

## 5. Scope and review shape

**Allowed directories:** `scan/cli/`, `scan/internal/analysis/`, `scan/internal/analysispacks/`, `scan/internal/report/`,
`scan/internal/judge/` (tests only), `agent/internal/codescan/`, `agent/assets/remediate/references/`,
`agent/install/`, `docs/scan/`, `docs/agent/`. One draft PR.

| File | New or modified | Reason |
| --- | --- | --- |
| `scan/internal/analysis/analysis.go`, `saved_evidence.go` | modified | Use field, report field, validation |
| `scan/internal/analysispacks/protection_forms.go` | modified | `SelectProtectionForms` |
| `scan/cli/analysis.go` | modified | Selection call site |
| `scan/internal/report/protection_guidance.go`, `guidance.go`, `scoped_guidance.go`, `sarif.go` | new, modified | Action and SARIF |
| `scan/internal/report/protection_guidance_test.go`, `scan/internal/judge/document_operation_test.go` | new, modified | Text and request bytes |
| `agent/internal/codescan/wire_scan.go`, `packet.go`, `packet_test.go` | modified | Decode, validate, packet |
| `docs/scan/schema/zazzles.scan.findings.v4.schema.json`, `docs/scan/findings-schema.md`, `docs/agent/schema/zazzles.agent.scan-packet.v1.schema.json`, `docs/agent/code-scan-evidence.md` | modified | Fields |
| `agent/assets/remediate/references/sources.md`, `agent/install/source_navigation_test.go` | modified | Guidance |

**Non-goals.** Catalog changes (03a); backfilling old reports.

## 6. Decisions

**D-1. Field on the use, rows on the report, computed at scan time.** **Why.** `Enrich` rebuilds findings, so a
finding field would be lost on SARIF export; a use field survives, and saved rows let the Agent read them without
importing the scanner.

**D-2. Name `protection_forms`.** **Why.** "Verifiable" overstated what recognition means.

## 7. Agent implementation rules

Shared rules: [README](README.md#agent-implementation-rules-shared-by-every-slice). `[sonnet]` may implement after the
lead reviews selection.

## 8. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | Selection: a JS `html_text` XSS use lists the `html_text` rows and not `xss.js.json-script-escape`; a use with no context lists all rows for its kind and language with `context_source: none`; a Python use gets no field | `TestSelectProtectionForms` |
| AC-2 | The report catalog holds exactly the referenced rows; validation rejects a missing or unsorted row in both readers | `TestSavedProtectionForms` |
| AC-3 | Action generated from saved rows; a protection record gets none; a report without the field renders byte-identical HTML | `TestProtectionGuidance`, existing saved-HTML tests |
| AC-4 | Request bytes and Use IDs unchanged | `TestRequestIgnoresProtectionForms` |
| AC-5 | Packet expands rows; guidance in both installed copies | `TestScanPacketProtectionForms`, `TestInstallSourceNavigation` |
| AC-6 | Gates in the README pass | Run log |

## 9. Test strategy

03a fixtures; one table per AC.

## 10. TDD entry point and execution sequence

First failing test: `TestSelectProtectionForms`. Then saved fields, action, SARIF, packet, docs and guidance.

## 11. Definition of done

- [ ] AC-1 to AC-6 verified; scope diff matches §5; independent `[opus]` review PASS.

## 12. Open questions

None.

## 13. Run log protocol

`.zazz/ephemeral/remediation-evidence-run-log.md`, section "03b protection forms".

## 14. Agent implementation prompt

```text
In the assigned worktree read AGENTS.md, README.md, 03a and 03b in .zazz/specifications/scan/remediation-evidence/.
Branch scan-protection-forms after 03a and 01. Start with TestSelectProtectionForms failing.
Report an agent/role/model table with explicit models.
```

## 15. Implementation and review change log

2026-12-14 · Independent review r1 · Split from the former 03. Renamed to `protection_forms`; rows saved at report
level; field only in reports from this build; action wording names complete claim evidence.

2026-12-14 · Confirmation review r2 · Stated that `Enrich` passes the saved catalog rows to the three guidance
functions.

2026-12-15 · Implemented on `scan-protection-forms`, stacked on `scan-protection-catalog`, without operand
slots (02a is not on this stack) · Readings chosen where the spec, the 03a catalog as built and the code disagree,
keeping the invariants (reported only, saved rows as the source of the action, a listed recognized form is one a
rescan records):

- A row is listed only where its recognizer reads the form at the reported operation, not by kind, language and
  context alone. `SelectProtectionForms` also checks the row's environment against the entry (client for a
  browser entry, server otherwise) and the operation: value-chain XSS rows at HTML responses, browser outputs, Vue
  `v-html` and EJS or hbs views; each view-engine and framework row at its own output; `json-script-escape` at
  server responses and views; `framework_root` and `single_component` at `res.sendFile`, the latter only for a
  route parameter; `library_entry_check` at `adm-zip.extractAllTo`; `component_sanitizer` in a Next.js entry; the
  redirect rows at `res.redirect`; the SQL row for the `sql-text-v1` contract; the MongoDB row for
  `mongodb-document-query-v1`. Angular outputs list only the Angular row, because a listed encoder there is
  recorded unknown. Pug views list no recognized row, because the scanner records every `#{}` as HTML text (03a
  r2). The React text-child row is not listed when the report shows a Next.js entry or `next.config` file, or
  when an entry filter applied, because a Next.js client module records nothing for it.
  `TestProtectionFormsRescan` writes every listed recognized form at sixteen synthetic operations, rescans and
  checks the recorded protection; two fixture errors it caught (a named `relative` import, a replaced
  package.json) were in the test's own repairs.
- AC-1, "a use with no context lists all rows": a row with contexts is never listed when the scanner established
  no context; only context-free rows (the not-recognized rows, the MongoDB and command rows) are. The action then
  says that no recognized form is listed.
- Context source `operand_slots` is added beside `xss_output_context` and `none`: the slots request values reach in
  path, redirect and SSRF facts, and the text and parameter slots of an SQL statement-text record. Without it, a
  file read would list the archive row and a path row would list nothing.
- §4.2: the catalog gains a `summary` phrase per row (catalog digest and generated page change). The action names
  each listed row by summary and ID, at most four per list then "and N more", with the use's contexts once, and
  points to `protection_form_catalog` and the packet for the full form, example and limit. Reason: an engineer
  reads the action inside a finding, and the full forms run to several sentences each. The first sentence reads
  "Forms a rescan recognizes here" rather than "can record these protections", because the redirect rows suppress
  the record instead of recording a protection. A context no recognized row covers is named. The closing sentence
  says recognition is not proof of safety and an unlisted repair can be correct. The action is appended once, where
  the finding's recommendation is set from `scopedGuidance`, which covers `guidance` and `investigationGuidance`.
- Saved validation, in both readers, also rejects a row no use references and a listed ID whose saved row has
  another basis or does not name the use's kind.
- The packet adds `catalog_sha256`, and each expanded row also carries `id`, `summary` and `example`.
- Tests outside §5's files: the scanner-side `TestSavedProtectionForms` runs in `scan/cli` on real scanner output;
  the Agent-side checks and the rescan test run in `agent/cli` (scanner output through `scan-inspect` and
  `scan-packet`); the installed guidance test is `TestInstallSourceProtectionForms`.

2026-12-15 · Review r1 BLOCKING (2) resolved · An XSS output context counts only on positive evidence from the saved
sink and transfers: every request value reaches the output with no markup built around it (no concatenation,
template text, `+=`, joining or formatting call, or string literal that can carry markup), and a server response's
own markup has only literals besides the request values. Otherwise `context_source` is `none` and no recognized
form is listed; this covers element HTML assigned from strings, `insertAdjacentHTML`, `document.write`, helpers that
return markup, Vue `v-html`, React `dangerouslySetInnerHTML`, view locals and response markup built in a variable.
Attacking the same question further, an `html_attribute` context now also needs the markup to show a quoted
attribute that holds no URL, script, style or document (`<object data>`, `xlink:href`, `content` and event
handlers are excluded), and a `script` context a whole expression outside quotes and comments; the JSON script escape
is listed at server responses only. The empty-list sentences say that no recognized form is listed and that this
does not mean a rescan recognizes none. The React text-child row is withheld when a scanned package manifest
declares `next` (the scanner's own project rule is not available at selection time). Sentence order: encoders,
sanitizers, other forms, then forms whose summary says they remove characters; saved lists stay sorted. The
parenthesised contexts are those the listed forms cover. The request-bytes test adds an analysed app with path, SQL
text and XSS uses. Reader strictness is unchanged.

2026-12-15 · Review r2 BLOCKING (2) resolved · The r1 lexical rejections are replaced by allow-lists of known good
shapes; anything else is context not established and lists no recognized form. A transfer keeps the value whole
only as a name, member read, destructuring, request read (`req.query.q`, `x.get('k')`, `new URLSearchParams(…)
.get('k')`, `new URL(…).searchParams.get('k')`), or one of these inside `await`, `String()`, `.trim()`, parentheses
or a `??`/`||` default whose other side is a string literal without `<`, `"`, `'`, `&` or `=`; an assignment is read
by its assigned value, whatever receiver it targets. A whole-output sink must write exactly such a value. The
script context accepts one shape: nothing in the script before the value but `var|let|const NAME = ` or
`window.NAME = ` (optional `(`), and after it an optional `)` then `;` or `</script>`. Attacking the result once
more, URL positions now need the literal text around the value to hold no `:` or `&` (a `javascript:` prefix with a
value such as `name` runs script even after the allow-list replacement), quoted and unquoted attributes need a name
from a short list of plain-text attributes, and a value written in several positions of one response is checked at
every position rather than per position. `formRank` reads an explicit ID list. The manifest read notes that it
re-reads files already in the input inventory.
