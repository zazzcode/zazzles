# 03a — Protection-form catalog and drift tests

Parent: [Remediation evidence](README.md). The per-finding list, saved rows and guidance are in
[03b](03b-protection-forms-per-finding.md). Branch `scan-protection-catalog`, base `stage`.
Recommendation: **1.0.0 release** — 03b needs a catalog that cannot drift from the recognizers; this slice changes no
outcome.

## 1. Capability

Code Scan gets one catalog, in code, of JS/TS protection forms per finding kind and output or operand context, with
three bases: `recognized` (a recognizer records the protection fact the family's policy requires), `judged` (the
scanner supplies evidence and the model decides), `not_recognized` (a common form no recognizer accepts). The JS XSS
module table is read from the catalog. Tests tie the catalog to the production recognizers in both directions: a row
that the recognizer no longer accepts fails, and a recognizer accepting a form or context the catalog does not list
fails. Every scanner outcome is byte-identical.

## 2. Required reading

- Analysis guides: [XSS](../../../../docs/scan/analysis/xss.md), [path traversal](../../../../docs/scan/analysis/path-traversal.md),
  [open redirect](../../../../docs/scan/analysis/open-redirect.md), [database injection](../../../../docs/scan/analysis/database-injection.md),
  [command injection](../../../../docs/scan/analysis/command-injection.md), [SSRF](../../../../docs/scan/analysis/ssrf.md),
  [calibration](../../../../docs/scan/analysis/calibration.md#regression-pairs).
- Recognizers: `scan/internal/langjs/xss_protection.go` (`verifiedOutputProtection`: one argument, direct
  unshadowed and unreassigned import binding; `dependencyProtection`: only `call_argument_dependency` transfers on the
  value's own chain, a later unknown transform resets to `unknown`; `replacementMode`, `jsonStringifyCall`,
  `xssPathProtection`); `scan/internal/analysis/path.go` (`pathEnforcingKind`); `scan/internal/langjs/path_guards.go`;
  `scan/internal/langjs/redirect_fixed_origin.go` (`fixedOriginDestination`), `redirect_guards.go`;
  `scan/internal/analysispacks/guard_contracts.go` (`guardSemantics`: its `allow_list` pattern matches names, so its
  rows stay `judged`).
- Policy: `scan/internal/judge/xss.go`, `path.go`, `code_redirect.go`, `policy.go`; `scan/internal/analysis/saved_protection.go`
  (native MongoDB protection rests on the model's `data_only` answer).
- Standards: as in [01](01-work-item-packet.md#2-required-reading).

## 3. Invariants

1. **Phase A is JS/TS only.** Python and PHP produce no rows.
2. **Exact shapes.** Each `recognized` row states the accepted call shape and environment exactly as the recognizer
   accepts it; nearest rejected shapes are negative fixtures.
3. **Both directions tested over production code.** Tests call the production recognizers and accessors, never
   in-test copies.
4. **No outcome change.** Every existing scanner test passes unchanged; request bytes are unchanged.

## 4. Semantics

### 4.1 Catalog

```go
// scan/internal/analysispacks/protection_forms.go
type ProtectionForm struct {
	ID          string   `json:"id"`          // "xss.js.escape-html"
	Kinds       []string `json:"kinds"`       // finding kinds
	Languages   []string `json:"languages"`   // phase A: ["javascript"]
	Basis       string   `json:"basis"`       // recognized, judged, not_recognized
	Library     string   `json:"library"`     // module, "" for a language construct
	Methods     []string `json:"methods"`     // imported names or methods the recognizer accepts; [] when not a call
	Form        string   `json:"form"`        // exact accepted shape
	Environment string   `json:"environment"` // "any", "client", "server"
	Contexts    []string `json:"contexts"`    // XSS output contexts or 02a slots; [] = not context-specific
	Effect      string   `json:"effect"`      // encoded, sanitized, contained, fixed_origin, bound_parameter, model_judged, none
	NeedsModel  bool     `json:"needs_model"` // Protected also needs complete claim evidence and a consistent assessment
	Limit       string   `json:"limit"`       // one sentence
	Recognizer  string   `json:"recognizer"`  // owning accessor or test table; "" for not_recognized
	mode        string   // unexported: mode verifiedOutputProtection returns for a library row
}

func ProtectionForms() []ProtectionForm // sorted by ID, defensive copy
func ProtectionCatalogDigest() string    // lowercase hex SHA-256 of canonical JSON of ProtectionForms()
```

### 4.2 Phase A rows

| ID | Basis | Form and environment | Contexts | Effect |
| --- | --- | --- | --- | --- |
| `xss.js.escape-html` | recognized | `escapeHtml(value)`: the default import of `escape-html`, called directly with exactly one argument on the value's own transfer chain; any | `html_text`, `html_attribute` | encoded |
| `xss.js.he-encode` | recognized | `he.encode`, `he.encodeHTML` or `he.escapeHTML` from `he`, one argument; any | `html_text`, `html_attribute` | encoded |
| `xss.js.entities-encode` | recognized | the same three methods from `entities`, one argument; any | `html_text`, `html_attribute` | encoded |
| `xss.js.sanitize-html` | recognized | `sanitizeHtml(value)`, default import of `sanitize-html`, one argument; any; ineffective when the installed version has the recorded bypass advisory | `html_text` | sanitized |
| `xss.js.isomorphic-dompurify` | recognized | `DOMPurify.sanitize(value)` from `isomorphic-dompurify`, one argument; any | `html_text` | sanitized |
| `xss.js.dompurify` | recognized | `DOMPurify.sanitize(value)` from `dompurify`, one argument; client | `html_text` | sanitized |
| `xss.js.json-script-escape` | recognized | `JSON.stringify(value)` then a replacement that `replacementMode` classifies as escaping every `<`; any | `script` | encoded |
| `xss.js.allowlist-replace` | recognized | a replacement that `replacementMode` classifies as keeping only allow-listed characters; any | `html_text`, `html_attribute`, `unquoted_attribute`, `url` | sanitized |
| `xss.js.delete-angles` | recognized | a replacement deleting every `<` (with quotes also deleted for `html_attribute`); any | `html_text`, `html_attribute` | sanitized |
| `xss.js.template-autoescape` | recognized | an output position the JS template adapters record as escaped (`recordXSS` with `escaped` true): Vue text interpolation, Angular interpolation or binding without a trust bypass, and server template expressions `xss_templates.go` classifies as escaped; any | `html_text`, `html_attribute` | encoded |
| `path.js.<kind>` (one row per `pathEnforcingKind` kind) | recognized | the guard kind on the same value, on a rejecting branch that terminates before use; any | `path`, `destination` | contained |
| `redirect.js.fixed-origin` | recognized | a destination whose origin `fixedOriginDestination` shows fixed by construction; any | `destination` | fixed_origin |
| `redirect.js.origin-prefix` | recognized | a literal full-origin prefix test with a trailing slash on every path; any | `destination` | fixed_origin |
| `sql.js.bound-parameters` | judged | request values only in the `sql_parameters` slot; any | `sql_parameters` | bound_parameter |
| `nosql.js.mongodb-data-only` | judged | native MongoDB operation the model answers `data_only`, with the scanner's scalar-operand facts as evidence; server | `filter`, `update`, `document` | model_judged |
| `command.js.guard-contracts` | judged | a dominating rejecting control on each path; adequacy judged with the `guardSemantics` contracts; server | `executable`, `shell_command` | model_judged |
| `ssrf.js.host-allowlist` | judged | URL parse with a scheme and host allow-list on the same value, redirects not followed; server | `destination` | model_judged |

Every `recognized` row has `NeedsModel: true` except where the policy needs no model answer (phase 1 confirms per row
from the policy code and records it). Path rows whose kind no JS fixture produces get `Languages: []` and appear in no
per-finding list.

`not_recognized` rows (each scoped to its kinds, each with a fixture proving the recognizer records no protection
fact):

| ID | Kinds | Form |
| --- | --- | --- |
| `xss.js.encoder-with-options` | `xss_candidate` | a listed encoder or sanitizer called with a second argument |
| `xss.js.wrapped-encoder` | `xss_candidate` | a project function that calls a listed encoder |
| `xss.js.unlisted-sanitizer` | `xss_candidate` | an imported sanitizer module not in the rows above |
| `xss.js.script-serializer` | `xss_candidate` | a serializer module for script context other than the `JSON.stringify` row |
| `redirect.js.parsed-origin-compare` | `open_redirect_candidate` | `new URL(value)` followed by a comparison of its `origin` or `host` with a fixed value |
| `redirect.js.table-lookup` | `open_redirect_candidate` | a destination read from a constant object or `Map` by a request key |

### 4.3 Contexts

The XSS output contexts for this slice are `html_text`, `html_attribute`, `unquoted_attribute`, `url` and `script`,
declared as `XSSOutputContexts` in `protection_forms.go`. Phase 1 confirms from the JS XSS adapters that they emit no
other single context (`mixed` and `unknown` are not single contexts); an unlisted value halts the slice. 02a uses the
same list for its `xss_context` slots.

### 4.4 Catalog-driven recognizer

`verifiedOutputProtection` reads its module and method table from the `recognized` XSS rows that have a `Library`
(`Library` plus `Methods`). Each such row carries an unexported mode (`encode`, `sanitize_html`, `sanitize_dom`,
`sanitize`) that the function returns, so the returned mode strings are unchanged. The `marked` case stays in code,
returns `markdown` as today (which leads to `ineffective`, not a protection), and is excluded from the bijection. The
replacement, `JSON.stringify` and template rows are tested by fixtures and the context matrix, not by the table
bijection.

## 5. Scope and review shape

**Allowed directories:** `scan/internal/analysispacks/`, `scan/internal/langjs/`, `scan/internal/analysis/`,
`docs/scan/`. One draft PR.

| File | New or modified | Reason |
| --- | --- | --- |
| `scan/internal/analysispacks/protection_forms.go` | new | Catalog, digest, lookup |
| `scan/internal/analysispacks/protection_forms_test.go` | new | Well-formed, unique IDs, disjoint bases, non-empty limits |
| `scan/internal/langjs/xss_protection.go` | modified | Module table from the catalog |
| `scan/internal/analysis/path.go` | modified | `EnforcingPathGuardKinds()` returning the list `pathEnforcingKind` uses |
| `scan/internal/langjs/protection_forms_test.go` | new | Context matrix, bijections, not-recognized fixtures |
| `docs/scan/protection-forms.md` | new | Table of the catalog; `TestProtectionFormsDocCurrent` compares and rewrites it under `-update` |

**Non-goals.** New recognizers; per-finding lists and presentation (03b); Python and PHP rows.

**Risk.** Moving the XSS table must keep every XSS outcome identical (AC-4).

## 6. Decisions

**D-1. Three bases.** **Why.** SQL, NoSQL, command and SSRF protection rests on the model's answer; calling those
forms recognized would be untrue, and calling them not recognized would steer agents away from correct repairs.

**D-2. Context matrix instead of a hand list check.** **Why.** The mode-to-context mapping lives in a `switch`; only
running each row against every context catches a recognizer that starts accepting a new one.

## 7. Agent implementation rules

Shared rules: [README](README.md#agent-implementation-rules-shared-by-every-slice). `[opus]` throughout. Halts: any
outcome change; a row cannot get a positive fixture; a not-recognized fixture shows a protection fact (move the row
and record it).

## 8. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC-1 | Phase 1 census in the run log lists each recognizer in §2 with its accepted shapes; each recognized row cites one | Run log, review |
| AC-2 | Context matrix: for each recognized XSS row, a synthetic fixture applying the form is run through the production flow for every context in `XSSOutputContexts` (§4.3); the path protection is `encoded` or `sanitized` exactly for the row's contexts | `TestProtectionFormContexts` |
| AC-3 | Negative shapes: two-argument call, aliased or reassigned import, wrapper helper, a later unknown transform, server-side `dompurify` give no protection | `TestProtectionFormNegativeShapes` |
| AC-4 | All existing `scan/...` tests pass unchanged | `go test ./scan/... -count=1` |
| AC-5 | Bijections: the XSS modules and methods `verifiedOutputProtection` accepts, other than `marked`, equal the recognized rows with a `Library`, each returning its row's mode; `EnforcingPathGuardKinds()` equals the set of path row kinds; each redirect row has a fixture the redirect policy accepts | `TestProtectionCatalogBijection` |
| AC-6 | Each not-recognized row's fixture records no protection fact for its kinds | `TestNotRecognizedForms` |
| AC-7 | Catalog well-formed and the doc page current | `TestProtectionCatalogWellFormed`, `TestProtectionFormsDocCurrent` |
| AC-8 | Gates in the README pass | Run log |

## 9. Test strategy

Synthetic inline fixtures per row; one matrix table for AC-2. No sample code.

## 10. TDD entry point and execution sequence

First failing test: `TestProtectionCatalogBijection` on XSS modules. Then the census, catalog, catalog-driven table,
the matrix and the not-recognized fixtures.

## 11. Definition of done

- [ ] AC-1 to AC-8 verified; scope diff matches §5; independent `[opus]` review PASS.

## 12. Open questions

Resolved 2026-12-14 as a lead default under the owner's direction (the owner may revisit): list not-recognized forms,
each scoped by kind with a no-fact fixture.

## 13. Run log protocol

`.zazz/ephemeral/remediation-evidence-run-log.md`, section "03a protection catalog"; the census goes there.

## 14. Agent implementation prompt

```text
In the assigned worktree read AGENTS.md, README.md and 03a-protection-catalog.md in
.zazz/specifications/scan/remediation-evidence/, and the analysis guides in its section 2.
Act as [opus] lead on branch scan-protection-catalog. Start with TestProtectionCatalogBijection failing.
No recognizer may change what it accepts. Report an agent/role/model table with explicit models.
```

## 15. Implementation and review change log

2026-12-14 · Independent review r1 · Split from the former 03. JS/TS only; exact shapes and environment; context matrix
and bijections over production code; not-recognized rows with fixtures; native MongoDB row states the `data_only`
basis; `guardSemantics` rows judged.

## 16. Follow-up: candidate recognizers

Out of scope, recorded from the pilot: the not-recognized rows above are the candidate recognizers. Each needs its own
specification with twin fixtures; when one lands, its row moves to `recognized` and AC-6 enforces the move.

2026-12-14 · Confirmation review r2 · `marked` stays in code outside the bijection; each library row carries its
unexported mode; template auto-escaping row added; contexts enumerated in §4.3.

2026-12-15 · Implemented on `scan-protection-catalog`, stacked on `agent-judgment-incomplete-label` · Every row was
probed through the JS analyzer and narrowed to what the code accepts. Readings chosen where the spec and the code
disagree, keeping the invariants (no outcome change, rows no wider than the recognizers):

- §4.3: the JS adapters emit nine single contexts, not five: `html_text`, `html_attribute`, `unquoted_attribute`,
  `url`, `script`, `style`, `html_tag`, `active_attribute`, `template_code` (from `parse.HTMLOutputContext`, the
  template-compilation flow and the browser and Angular adapters). `XSSOutputContexts()` lists them and a test keeps
  them equal to the `output_context` choices other than `unknown`; the halt is resolved by listing the real set.
- `redirect.js.origin-prefix` is dropped. The redirect policy returns Protected for a full-origin prefix, but the
  saved-report check has no `prefix_or_substring` case, so a report presenting that Protected record fails
  `ValidateSaved`. The row cannot promise that a rescan recognizes the form; the defect is reported for its own fix.
- `redirect.js.parsed-origin-compare` moves from not recognized to judged: the scanner records the guarded path and
  predicate bypass facts, and the policy and saved check accept `parsed_origin_check`.
- `xss.js.wrapped-encoder` is dropped. The flow follows the value into some project helpers (function declarations,
  const functions, `exports.name` functions, function values in an exported object literal) and not others
  (object-literal and class methods, a shorthand export reached through `require`), so neither basis is true in one
  sentence. Library rows promise the direct call and say
  in their limit that a helper counts only when the scanner follows it.
- `xss.js.template-autoescape` covers EJS, Handlebars and Pug escaped output, Vue text interpolation and React JSX
  text; Angular's protection is set by `angularPathProtection`, not by the escaped branch. A new row `xss.js.angular-default-sanitization` states what
  `angularPathProtection` accepts (`[innerHTML]` as `html_text`, `[href]` and `[src]` as `url`, effect sanitized).
- `redirect.js.fixed-origin` is split: `fixed-origin` (`fixedOriginDestination`) and `fixed-prefix`
  (`fixedLiteralPrefixRedirect`); both suppress the candidate, so `NeedsModel` is false.
- Path rows use the slots the guards cover (`path`; `archive` for `library_entry_check`). A JS fixture produces
  `commonpath` (the shared classifier matches the call name), so that row keeps `javascript`.
- Judged rows: the MongoDB row has no slots (02a is not on this stack) and the command row is not slot-specific.
- AC-3: a renamed import is accepted; "aliased" is read as a local alias of the method, which is rejected. A wrapper
  helper is accepted when followed, so AC-3 uses a class-method wrapper, which is not.
- Each limit is one sentence. Recognizer looseness is stated, not hidden: the y flag, a single-backslash `<`, a
  call between `JSON.stringify` and the escape, a named binding's member chain, `new URL(path, base)` with any base,
  a tab or line break after a leading `/`, `startsWith(path.sep)` alone. `TestProtectionFormLimits` pins each, so a
  recognizer fix forces the row to change. These are reported as recognizer defects; none is fixed here because
  this slice changes no outcome.

2026-12-15 · Review r1 BLOCKING (7, all row text) resolved · Rule for every recognized row: `form` is one canonical
shape that is safe against the finding's attack and that the recognizer accepts, in short sentences; every other
shape the recognizer accepts is named in `limit` as "also accepted, but not this form", with its danger; `limit` may
be several sentences. Each recognized row carries an `example` (a new field; files marked `// file: <path>`).
`TestProtectionFormExamples` runs every example through the analyzer; `TestProtectionFormExampleLogic` emulates the
example's logic in Go against the attack for the replacement, path and redirect rows and records a reasoned argument
for library and framework escapers; `TestProtectionFormLimits` pins each limit statement. Changes:
JSON script escape only as a complete expression; canonical prefix_boundary, relative and single_component shapes
with their accepted unsafe neighbours named; component_sanitizer `replace` with flags exactly `g`, no `.` in the kept
class, no later decoding; template row split into EJS, Handlebars, Pug (text only), Vue and React rows; html_attribute
rows restricted to quoted attributes that hold no URL, script or style, with `<object data>`, `xlink:href`,
`<animate values>` and `<meta content>` named; only existing library methods named in forms (the recognizer's method
table is unchanged, so `he.encodeHTML`, `he.escapeHTML` and `entities.escapeHTML` are named in limits); framework
root `/` named; constant base in the fixed-origin form. `path.js.commonpath` has no JavaScript form and no language.
The catalog is split into four files by area to stay under the file-size threshold.

2026-12-15 · Review r2 BLOCKING (3) resolved · The Pug row is dropped: `script #{v}` and `style #{v}` are element
text that runs, and the scanner records every `#{}` outside an attribute list as encoded HTML text, so no truthful
recognized row exists and the not-recognized basis would be false; `TestPugEscapedOutputRecorded` pins today's
behaviour. EJS and Handlebars forms state the view-engine setup (`app.set('view engine', 'ejs')` or `'hbs'` with the
hbs package, no other engine registered for that extension); `app.engine('html', require('ejs').renderFile)` and
express-handlebars are named as not recognized and pinned (recorded unknown). The DOMPurify and isomorphic-dompurify
forms require a current release, 3.2.4 or later, with no open advisory; the repository holds no DOMPurify advisory
data, and the limits say the scanner does not read the version. Also: "outside script and style elements" in the
encoder, sanitizer, EJS, Handlebars, Vue and React forms, with React's script or style child pinned; framework root
"holds only files meant to be served"; jsdom wording for isomorphic-dompurify; the fixed-prefix limit names the
redirect-body link; path examples end in `res.download`, and every example is checked to open no finding of another
kind (input_validation_candidate, the field-policy record, excepted); lexical-containment notes on the path rows;
the page header names all catalog files.
