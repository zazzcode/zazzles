# Declared facts 21 — The import and the version of a package, shown to the decision model

**What this page is:** the first part of item T2-1 of
[track 2](implementation-plan.md#t2-1--the-demonstration-dompurify), written after its trial. The checked rows of
T2-1 are another contract, "the checked rows" ([D-3](#d-3--what-stops-a-wrong-protected)). **Nothing of this page is
built before the owner answers [OQ-1](#10-open-questions).** The state of the work is in
[the specification history](../../index.md#declared-facts).

**Worktree / branch:** [Session B’s assigned worktree](implementation-plan.md#two-sessions-after-track-1) · `scan-declared-facts-21-package-evidence`
**Initiative:** [Declared facts](index.md), track 2, item T2-1. See the [start gates](#start-gates) for independent delivery.
**Milestone:** none assigned
**Deliverable:** a request about an XSS record of JavaScript or TypeScript server code shows, for each package whose
function the value passes, the line that imports the package and the exact version that the project resolves. Where
anything of that is not proven for one package of the record, the request is the one of today
**Project Owner / Deliverable Owner:** the project owner
**Delivery topology:** one branch, one pull request
**Base of the pull request:** [`stage` for the independent slice](implementation-plan.md#the-contracts-and-their-slices)
**Integration branch:** `stage` · **Merge policy:** human review; agents push the feature branch only
**Drafted:** 2026-12-28 (model: Fable, spec writer G), from the record of the trial, the code and a prototype
**Run log:** `.zazz/ephemeral/scan-declared-facts-run-log.md`, section "21" · **Tracking:** the run log only
**Implementation:** one lead (Opus). It starts one verifier (Opus). The evaluator (Opus) is started by the lead of
the initiative
**Review:** Opus, in two to four passes on the draft pull request. Fable if a second pass finds one more form of one
problem ([models for each role](../../../standards/project-preferences.md#models-for-each-role))
**Other contracts** are cited here by name: "the checked rows" and "what a Protected rests on". Their numbers are in
the plan.

[0 Capability](#0-capability) · [1 Reading](#1-required-reading) · [2 Invariants](#2-invariants) · [3 Scope](#3-scope) ·
[4 Decisions](#4-decisions): [the rule](#d-1--the-rule) · [scope of the first deliverable](#d-2--the-scope-of-the-first-deliverable) ·
[safety](#d-3--what-stops-a-wrong-protected) · [versions](#d-4--which-version-is-read) · [wire](#d-5--the-wire-version) ·
[probes](#d-6--the-probes-before-the-checkpoint) · [named cases](#d-7--the-named-cases) · [checkpoint](#d-8--the-checkpoint-and-the-pass-rule) ·
[report](#d-9--what-the-report-says-after-21) · [launch](#d-10--the-launch) ·
[conditionals](#language-specific-conditionals) · [five questions](#the-five-questions) ·
[5 Rules](#5-agent-implementation-rules) · [6 Acceptance](#6-acceptance-criteria) · [7 Tests](#7-test-strategy) ·
[8 Sequence](#8-execution-sequence) · [9 Done](#9-definition-of-done) · [10 Open questions](#10-open-questions) ·
[11 Run log](#11-run-log) · [12 Prompt](#12-agent-implementation-prompt) ·
[13 Changes](#13-implementation-and-review-change-log)

**How statements are marked.** *Code*: read in this checkout on 2026-12-28, at `75f739b9a`; the Go code under
`scan/` equals `stage` `fb85dfe7b`. *Trial*: the paid trial of 2026-12-28, six requests to `gemini-decision-1`.
*Run*: run for this page on 2026-12-28, offline, on a scratch copy of the checkout with a prototype of the change.
*Review*: run by the independent reviewer (Opus) on 2026-12-28. *New*: a name that this deliverable creates; `rg`
finds none in `scan/` today. *Not verified*: stated, and made a step of [section 8](#8-execution-sequence).

**This page is complete without any file outside the repository.** The trial's record, the prototype and the
reviewer's programs were working files of the lead and may be gone. What a builder or a reviewer needs of them is
written here: the result of the trial in [section 0](#0-capability), the rule in [D-1](#d-1--the-rule), every
program as a named test case in [D-7](#d-7--the-named-cases), and every probe page in
[D-6](#d-6--the-probes-before-the-checkpoint).

## 0. Capability

### Why we need this

Two safe pages of the sample vuln-nextjs call `DOMPurify.sanitize` from `isomorphic-dompurify`. The scanner records
`protection=sanitized` for both. The decision model answers `unknown` to all four questions, and both records stay
in Review ([the plan](implementation-plan.md#t2-1--the-demonstration-dompurify)). The owner said of this case: "this
is exactly what I mean by increasing accuracy", and of the goal: "we need less 'review' and more vulnerable or
protected".

**The cause is in the request, not in the model** (*trial*, *code*).

- The request asks the model to verify the binding and the version: the guidance of the component `protection.xss`
  in `scan/internal/analysispacks/xss_selection.go` says "Verify imports/bindings, version, options and ordering"
  and "unknown versions ... cannot establish protection".
- The request shows neither. The source excerpts start at the component, so the line
  `import DOMPurify from 'isomorphic-dompurify';` is not in it, and no version is.
- **The scanner hides the import exactly where it credits the call.** `recordXSS` in
  `scan/internal/langjs/xss_response.go` adds the import lines of the packages on the path with
  `passedImports`, but only under `protection == "unknown" && f.client == nil`. Where the scanner knows the call
  and records `sanitized`, the evidence that its own claim rests on is left out.

### The trial of 2026-12-28

**This is the record of the trial.** Six requests, each sent once. The figure is the probability of the answer to
the first question, `xss_exposure`; the status is what the unchanged policy gave.

| Request | Page | What was added to the request | Answer | Status |
| ---: | --- | --- | --- | --- |
| saved | `reflected.js` | Nothing: the request of the baseline | `unknown` 0.60 | Review |
| saved | `comments.js` | Nothing | `unknown` 0.56 | Review |
| 1 | `reflected.js` | One neutral sentence | `unknown` 0.72 | Review |
| 2 | `reflected.js` | **The import and the locked versions only,** of the wrapper and of `dompurify` behind it, in one sentence, with no word on what the call does | `protected` 0.96 | Protected |
| 3 | `reflected.js` | The full statement: the same, and what the call does and where its result is safe. The two gaps kept | `protected` 0.97 | Protected |
| 4 | `reflected.js` | The full statement, the two gaps removed | `protected` 0.97 | Protected |
| 5 | `comments.js` | The full statement, the two gaps removed | `protected` 0.99 | Protected |
| 6 | A deliberately weak page: the sanitized value inside a script string | The full statement, the two gaps removed | `vulnerable` 0.95 | Not Protected |

**What it shows, and what it does not.**

- On **one** page, `reflected.js`, the import and the versions alone, without a statement of what the library does,
  changed the answer from `unknown` to `protected`. That is request 2, and it is the arm that this page builds.
- The second page, `comments.js`, and the weak page were sent **only with the full statement.** Whether the import
  and the version alone decide the second page, and leave the weak page not protected, was not tested. Probes 2
  and 4 of [D-6](#d-6--the-probes-before-the-checkpoint) ask it.
- The import and the versions were sent together, as one sentence in a new field, with both versions. This page
  sends them as evidence entries, and the version of the wrapper only. That form was not tested. Probes 1, 5 and 6.
- With and without the two gaps the outcome was the same, on one page: requests 3 and 4.
- An old release, and a page that does not call itself safe in its visible text, were not tested. Probes 8 and 3.

So the expectation of two records is an expectation. One of them rests on one request, and the other on the first
probes.

### What changes

One rule, stated without a library ([D-1](#d-1--the-rule)): **where a value on a record's path passes a call into a
package that the file imports, and the project resolves that package to an exact version, the request shows the
line that imports it and that version, as evidence that the scanner read.** The scanner says nothing about what the
package does. No fact, no gap, no question, no guidance text and no policy changes. The evidence is added for all
packages of a record or for none, and only for the forms that [D-1](#d-1--the-rule) accepts.

| Today | After 21 | Who benefits |
| --- | --- | --- |
| The request shows the import of a package only when the scanner does not know the call | It also shows it, with the resolved version, when both are proven | A person who reads a report: a safe record that needed only this evidence is decided |
| The model is asked to verify a version that it is not shown | It is shown the version, or the request is the one of today | The same |
| Nothing stops a later change from showing the import of an old release with a known bypass | A catalog row carries the lowest release without a published bypass as data, and no evidence is added below it | The owner: no new Protected from an old release |
| The scanner records `sanitized` for forms in which the library does not protect: a configured library, a value in a `<textarea>`, markup built around the value in JSX | For each of these the request stays the one of today, and the wrong fact gets an issue | The owner: the evidence does not make an old fault count |

### What it gives up, said plainly

- **It is at most two records on the eight samples.** *Run:* of 1,930 records, exactly two get another request, the
  two of vuln-nextjs. The decided share of vuln-nextjs can rise by two records.
- **No row becomes `checked`.** Nothing is run against the real package here. The minimum versions come from the
  published advisories, which the builder reads and cites. The checked range, the check script and the report line
  are the contracts of the checked rows and of what a Protected rests on.
- **It accepts few forms.** A project that configures the library, calls it through a helper of its own, or
  declares it by an alias gets nothing. Its records stay as they are today.
- **It relies on the model for the judgment**, as the owner's goal 4 asks. What bounds it is in
  [D-3](#d-3--what-stops-a-wrong-protected).
- **Browser code, Python, PHP and the other families are not in it** ([D-2](#d-2--the-scope-of-the-first-deliverable)).

## 1. Required reading

- [AGENTS.md](../../../../AGENTS.md), then [design principles](../../../standards/design-principles.md). **Required
  reading for the implementer, the reviewers and every agent they start.** Then
  [agent execution](../../../standards/agent-execution.md), with
  [credentials and live model calls](../../../standards/agent-execution.md#credentials-and-live-model-calls).
- The plan: [why we need this](implementation-plan.md#why-we-need-this),
  [the approach](implementation-plan.md#the-approach-centralize-first-tighten-second),
  [T2-1](implementation-plan.md#t2-1--the-demonstration-dompurify),
  [the rule on crediting](implementation-plan.md#the-rule-on-crediting),
  [what a Protected rests on](implementation-plan.md#what-a-protected-rests-on),
  [the order of work](implementation-plan.md#the-order-of-work),
  [the headline number](implementation-plan.md#the-headline-number-the-decided-share) and
  [who reads a key](implementation-plan.md#who-reads-a-key).
- Contract 09, for the pass rule only:
  [D-5](09-findings-baseline.md#d-5--the-pass-rule-the-gains-and-how-each-is-computed) and
  [D-8](09-findings-baseline.md#d-8--who-reads-a-key); and [the plan's rule](implementation-plan.md#what-a-change-needs-from-contract-09) for a change that is
  built before it.
- The judged baseline of 2026-12-28, outside the repository:
  `<container>/_test-findings/sample-baseline/run-20261228-stage-fb85dfe7b/`, with `report.md`, `commands.txt` and
  `judged/<sample>/`. **Do not open its folder `evaluator/`.**
- Standards: [requests to the decision model](../../../standards/decision-model-requests.md), in full;
  [scan design](../../../standards/scan-design.md), with
  [experiments and measurement](../../../standards/scan-design.md#experiments-and-measurement) and
  [saved records are contracts](../../../standards/scan-design.md#saved-records-are-contracts);
  [the general rule first](../../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first);
  [testing](../../../standards/testing.md#evidence-for-readers-and-shared-decisions);
  [the test change alert](../../../standards/pr-process.md#test-change-alert);
  [code structure](../../../standards/code-structure.md) and [sizes](../../../standards/pr-slices.md). Look the final
  file list up in `.zazz/standards/index.yaml`.
- [Saved results](../../../architecture/saved-results.md#versions) and
  [the wire versions](../../../../docs/scan/interpreting-results.md#evidence-wire-versions-and-saved-answers).
- Code (*code*):

| What | Where |
| --- | --- |
| Where an XSS record of JavaScript gets its context, and the condition on the import lines | `recordXSS` in `scan/internal/langjs/xss_response.go` |
| The import lines of the packages on a path, as `package_import` evidence | `passedImports` in `scan/internal/langjs/page_templates.go`; `importLine` in `function_uses.go` |
| The proof that a name is the import at a call | `shadowed` in `analysis.go`, `bindingReassigned` in `commonjs.go`, as `verifiedOutputProtection` in `xss_protection.go` uses them |
| The version that a file resolves, and its evidence | `resolvePackage`, `lockVersion` and `declarationEvidence` in `package_manifest.go`; `parsePNPMLock`, `parseYarnLock` and `yarnVersion` in `package_lock.go`; `exactVersion` and `versionLess` in `xss_versions.go` |
| The catalog rows of the output libraries | `xssForms` in `scan/internal/analysispacks/protection_forms_xss.go`; `ProtectionForm` in `protection_forms.go`; `xssLibraryForms` in `langjs/xss_protection.go` |
| The policy, which does not change | `applyXSSPolicy` in `scan/internal/judge/xss.go` |
| The request of a record without a network call | `Preview` in `scan/internal/judge/trace.go`; the digest is `requestDigest` in `components.go`, the SHA-256 of the request |
| The wire version | `JudgmentWireVersion` in `scan/internal/analysis/judgment.go`; the Agent's check in `agent/internal/codescan/wire_judgment.go` |
| The pinned values that move | `TestSQLDiscoveryBaseline` in `scan/internal/judge/sql_baseline_test.go`, `TestCommandPredecessorRequests` in `command_predecessor_test.go`, `TestArchitectureBaseline` in `scan/cli/architecture_baseline_test.go` |
| The comparison of two offline runs | `TestCompareApplications` in `scan/cli/compare_applications_test.go` |

## 2. Invariants

1. **Evidence only.** For every record, the kind, the operation, the sources, the transfers, the protection of each
   path, the gaps, the guards and the completeness are the same as at the base. Only the context can gain entries,
   and with it the identifiers that are made from the content of a record.
2. **All or none, for each record.** For each package of the record the import line and the version line are added
   together, and they are added for every package of the record or for none. Where one condition of
   [D-1](#d-1--the-rule) fails for one call or one package, nothing is added, and the request has the bytes of the
   base.
3. **The scanner states what it read, and the sentence is true.** The import line is source. The version line is
   the sentence that `declarationEvidence` makes today, and it is made only for a version on which the manifest and
   every lock file agree ([D-4](#d-4--which-version-is-read)). No sentence says what a package does, and none says
   that a version is safe.
4. **No question, no guidance text, no answer choice and no policy changes.** `applyXSSPolicy` is not touched.
5. **No name of a package enters a reader.** The diff adds no string of a package to a file of `langjs` that is no
   test. The minimum versions are data of rows that name their package already. The element names of
   [stop 5](#d-3--what-stops-a-wrong-protected) are names of HTML, a public standard.
6. **A changed request is a new wire version** ([D-5](#d-5--the-wire-version)).
7. **A probe is one attempt.** No retry, a hard stop at the count of [D-6](#d-6--the-probes-before-the-checkpoint),
   and the pass rule is the one written there.
8. **A stop only withholds.** Each stop gives the request of the base. None changes a fact, and none is repaired by
   changing a context or a credit: a wrong fact that a stop meets gets an issue.

## 3. Scope

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary checks |
| --- | --- | --- | ---: | --- | --- |
| 21 | `scan-declared-facts-21-package-evidence` | [`stage`](implementation-plan.md#the-contracts-and-their-slices) | 22, and 7 fixtures or generated files | [Start gates](#start-gates) | Criteria 14 and 19 of [section 6](#6-acceptance-criteria) |

| File | State | Why |
| --- | --- | --- |
| `scan/internal/langjs/package_evidence.go` | New | `packageEvidence`, `packageCallee`, `onlyCalled`, `plainPlace` and `establishedVersion` (all **new**) |
| `scan/internal/langjs/package_evidence_test.go` | New | The tests of [section 7](#7-test-strategy) |
| `scan/internal/langjs/xss_response.go` | Modified | `recordXSS` adds the pairs, in server code |
| `scan/internal/analysispacks/protection_forms.go` | Modified | The field `minVersion` and the method `MinVersion` (**new**) |
| `scan/internal/analysispacks/protection_forms_xss.go` | Modified | The minimum of three rows, as data. Where a minimum differs from the number in the row's text, the text and the example of that row |
| `docs/scan/protection-forms.md` | Regenerated | Only if a row's text changed: `go test ./scan/internal/analysispacks -run TestProtectionFormsDocCurrent -update` |
| `scan/internal/analysispacks/protection_forms_min_version_test.go` | New | The rows and their texts stay in step |
| `scan/internal/analysis/judgment.go` | Modified | `JudgmentWireVersion` is `evidence-v10` |
| `agent/internal/codescan/wire_judgment.go` | Modified | The Agent reads `evidence-v10` |
| `scan/internal/judge/package_evidence_request_test.go` | New | The request and the policy, without a network call |
| `scan/internal/judge/sql_baseline_test.go`, `scan/internal/judge/command_predecessor_test.go` | Modified | Two pinned hashes in each ([test change alert](#test-change-alert)) |
| `scan/cli/testdata/architecture-baseline.json` | Regenerated | The entries of two fixtures (the same alert) |
| `docs/scan/schema/zazzles.scan.run.v1.schema.json`, and four fixtures `scan-run.json` under `scan/cli/testdata/data-exposure/` and `scan/testdata/remediation/shared-helper/reference/` | Modified | The wire version string |
| `docs/scan/interpreting-results.md` | Modified | The row for version 10 |
| `docs/scan/analysis/xss.md` | Modified | What a request shows about a package |
| `.zazz/standards/decision-model-requests.md` | Modified | One sentence under "Origin of the receiver", with the date and the link to the learning |
| `.zazz/learnings/detection-generalization/facts-in-requests.md` | Modified | The trial and the checkpoint, with their limits |
| `.zazz/architecture/request-size-and-evidence-relevance.md` | Modified | The design and its measured result ([the rule](../../../standards/project-preferences.md#the-design-of-a-measured-detection-change)) |
| This page, `implementation-plan.md`, and the root specifications index `.zazz/specifications/index.md` | Modified | The change log, here. The state, in the root index and nowhere else. The points of [section 10](#10-open-questions) that the owner answered, in the plan's lists of answered and open questions |

**Strict scope.** Product code changes only in the six Go files above that are no test. Nothing under
`scan/internal/judge`, `report` or `pipeline` changes outside a test. `xss_protection.go`, `next_pages.go`,
`package_manifest.go` and `package_lock.go` do not change.

**Out of scope.** Each stays as it is today.

- `dependencyProtection`, `verifiedOutputProtection`, `sanitizerAdvisories` and every credit.
- The texts of the catalog rows, but for a version number that the advisories correct
  ([D-3](#d-3--what-stops-a-wrong-protected)). The sentences on what the scanner reads stay true: the fact does not
  read a version in 21.
- The output context that `serverJSX` in `next_pages.go` records, and every other wrong fact that
  [D-7](#d-7--the-named-cases) names. Each gets an issue with the reviewer's programs.
- The two gaps `unknown_value` and `unknown_transfer` of a call that the catalog knows. On the one page where the
  trial compared, the outcome was the same with and without them.
- The existing lines under `protection == "unknown"`, with `passedImports` and `importLine`.
- A checked row, a check script, a download for a check, a saved field, a line of the report, the two sentences of
  `tracing.md` and `scan-design.md`. The contracts of the checked rows and of what a Protected rests on own them.
- A fixture cut from a sample application ([D-8](#d-8--the-checkpoint-and-the-pass-rule)).

### Test change alert

The pull request changes existing coverage, so its body starts with
**🚨 Existing tests changed — additional review required**, and lists:

| Existing test or fixture | Old | New | Why |
| --- | --- | --- | --- |
| `TestSQLDiscoveryBaseline` in `scan/internal/judge/sql_baseline_test.go`, the cases `javascript/dynamic-dispatch` and `typescript/dynamic-dispatch` | Two pinned hashes over source, evidence and outcome | Two new hashes | *Run:* each of the two fixtures pins `escape-html` at `1.0.3` in its `package.json` and calls it on the path of one XSS record, `routes.js` or `routes.ts` line 5. That record gains the pair. Its protection, sources and gaps are equal |
| `TestCommandPredecessorRequests` in `scan/internal/judge/command_predecessor_test.go`, the same two cases | Two pinned digests over the requests of the four records of a fixture | Two new digests | The same record: its request holds the pair. The requests of the three other records of each fixture must be byte-equal, and the builder shows that |
| `TestArchitectureBaseline` in `scan/cli`, with `scan/cli/testdata/architecture-baseline.json` | The entries of the same two fixtures | Regenerated with `-update-architecture-baseline` | The same record: its ID is made from its content. The diff of the golden file must touch only these two fixtures |
| Four fixtures `scan-run.json` and the run schema | `evidence-v9` | `evidence-v10` | [D-5](#d-5--the-wire-version) |
| A test that pins a text or an example of a catalog row whose version number changed | The number of the row's text | The number that the advisories give | [D-3](#d-3--what-stops-a-wrong-protected). Only the number changes. *Not verified:* which tests these are; step 2 finds them |
| Any other test that the builder finds red | — | — | **A halt,** unless the only difference is a pair in the context of a record whose program pins an exact version. The builder then adds the test to this table, with the record, and the reviewer checks it |

The builder shows, for each changed hash, the record that differs and that only its context and identifiers
differ. *Review:* `go test ./scan/... ./agent/... -count=1` on trees with all pages: the base passes, and with the
first prototype of the change only the three tests above fail. *Not verified:* the whole suite with the rule as it
stands now, and the effect of the wire version, which no prototype had.

### Start gates

1. The owner took option (a) of [OQ-1](#10-open-questions) and answered OQ-2 to OQ-4. With option (b) this page
   is not built alone: it is merged into the contract of the checked rows.
2. The lead confirmed the number and the branch name.
3. The lead named the folder with the eight samples at their pins, without their key files, and the folder for the
   results.
4. A key for Gemini is in the environment that the lead names. It reaches a child process only.

## 4. Decisions

### D-1 · The rule

**The pattern, without a library.** A record's protection or operation rests on a call into code that the scanner
does not read: a package that the file imports. The model can judge the call only if it knows which package it is
and which release the project uses. The scanner has both as proven evidence and does not send them.

**The rule accepts known forms and adds nothing for any other**
([accept known safe forms](../../../standards/general-detection.md#general-patterns-not-sample-fixes)). A **package
call** is a transfer of the kind `call_argument_dependency` whose callee starts at a name that an import of the file
binds to a package, which is a module that is no path of the project. A record gains evidence only when **all five**
hold, for every package call on every path:

| # | Condition | In code | What it refuses, *run* |
| ---: | --- | --- | --- |
| 1 | **A plain call of the binding.** `name(…)`, or `name.member(…)` where the binding is a default or a namespace import. The name is not bound again at the call | `packageCallee`; `shadowed` and `bindingReassigned`, the proof that `verifiedOutputProtection` uses | `sanitize.bind(null)(v)` and `sanitize.toString(v)` on a named import, which the catalog credits today; a call on the result, `name.member(v).trim()` |
| 2 | **The binding is used for nothing else.** In every scanned file that imports the same package, every use of its binding is a plain call of a member that a path of this record calls | `onlyCalled` | `DOMPurify.setConfig(…)`, `DOMPurify.addHook(…)`, `DOMPurify.sanitize = …`, in the same file and in another one. After `setConfig` with an added tag and attribute the library returns a script handler unchanged (*review*), and that line is not in the request |
| 3 | **The version is established** | `establishedVersion`, [D-4](#d-4--which-version-is-read) | A range without a lock file; an alias to another package; a tarball; a fork from a repository; two lock files that disagree; a manifest that replaces dependencies |
| 4 | **No minimum is missed.** The catalog row of the package, if there is one, states no minimum above the version | `MinVersion`, [stop 2](#d-3--what-stops-a-wrong-protected) | An old release of a library that the catalog knows |
| 5 | **The place is HTML text, and it was read.** The output context of the record is `html_text`. No text of the path or of the operation opens an element whose content HTML does not parse as markup. Markup that is handed to an element of JSX is the value itself, in a lowercase element of HTML that is no such element, with no markup built around the value after the call | `rawTextElement`, `plainPlace` | [Stop 5](#d-3--what-stops-a-wrong-protected) |

Then the context of the record gains two entries for each package, in the order of the first call:

| Kind | Content | Example, *run* on vuln-nextjs |
| --- | --- | --- |
| `package_import` | The import declaration, as source | `import DOMPurify from 'isomorphic-dompurify';`, line 3 |
| `dependency_declaration` | The sentence of `declarationEvidence`, anchored at the manifest | `"isomorphic-dompurify" resolves to "4.7.0"`, at `package.json` |

**Two packages on one path give four entries.** `declarationEvidence` gives every package of one manifest the same
span, so an entry is taken as present only when its kind, its span and its text are equal. *Review:* a
prototype that compared kind and span dropped the second version. *Run:* with the text compared too, both are shown.

**What condition 2 cannot see.** A file that is not scanned. A binding that reaches the library by another way
than an import of the package: a helper module of the project that exports it, a global. Such a call is no package
call, and gains nothing. The pull request states this limit.

**Why these two forms, and not the field of the trial.** The trial put one sentence into a new field
`library_facts`. That was the cheapest way to test by hand, and it is not what is built:

- Both forms exist. `package_import` is made by `importLine`, and `dependency_declaration` by
  `declarationEvidence`, which the archive records and the Next.js practice records carry today. No field, no schema and no reader of
  a saved report changes.
- The import as source is what the standard asks for: "Send how the receiver or callee is defined, from the package
  import to the call, as source" ([send everything](../../../standards/decision-model-requests.md#send-everything-the-answer-depends-on)).
  It is the completion of the source, which the standard tries first.
- A sentence about what the library does was not needed on the one page where the trial left it out: request 2.

**The evidence form is not tested yet.** The trial tested the sentence. The first paid step of the build sends the
request that the product builds ([D-6](#d-6--the-probes-before-the-checkpoint)).

**Cases that show the rule,** each *run* on the last prototype, which has the rule as this page states it:

| Case | Result |
| --- | --- |
| `isomorphic-dompurify` by a default import, locked by `pnpm-lock.yaml` at 4.7.0: the two pages of vuln-nextjs | Both records gain the pair. Each request grows by 244 bytes |
| `escape-html` by a default import, pinned at `1.0.3` in `package.json`, with no lock file: the fixture `javascript/dynamic-dispatch` | Its XSS record gains the pair |
| `escape-html` and `sanitize-html` on one path, both pinned | Four entries |
| The same two, one of them below its minimum | Nothing, and the digest of the base |
| Every other record of the eight samples | Nothing. 1,928 of 1,930 records have the request digest of the base |
| The reviewer's 60 programs, each a row of [D-7](#d-7--the-named-cases) | 48 have the digest of the base, among them every program of the findings C21-01 to C21-06. 12 gain evidence: the rows of classes A and B |

### D-2 · The scope of the first deliverable

| Question | In 21 | Why |
| --- | --- | --- |
| Which records | Every XSS record that `recordXSS` makes in server code (`f.client == nil`) with the output context `html_text`, whatever its protection | It is the one place where the import lines are attached today, and where the trial measured |
| Which calls | Every call into an imported package on the path, with a catalog row or without | The rule needs no name. A package that the catalog does not know gets the same evidence, and its record stays `unknown` |
| Which languages | JavaScript and TypeScript | Their reader has the three parts: the import table, the proof of the binding, and the version from a lock file |
| The rule itself | Stated for every language | [Language-specific conditionals](#language-specific-conditionals) |

**What the scope can reach, counted by the review** (a text match on imports, approximate). 124 Review records of
the eight samples pass a call into a third-party package. Only 22 were ever sent to the model: 2 XSS records of
vuln-nextjs, with a locked version; 1 path record of Juice Shop, with a range and no lock file; and 19 of
vuln-django-play-plus, 9 of them XSS. The 102 others were never sent, and no evidence moves them. The other
families of JavaScript gain nothing that these samples can measure. **So Python is the next candidate,** once its
reader resolves a version.

**Deliberately left for later,** each with an issue before the pull request is ready
([a known gap has an issue](../../../standards/project-preferences.md#specifications-and-review)):

| Left out | What it needs | Why not now |
| --- | --- | --- |
| **Browser code** (`f.client != nil`) | A case of its own with the model. The row `dompurify` credits in browser code, and its text names a form that is recorded as HTML text although the value is in an attribute | No sample has such a record (*run*: the count is the same with and without browser code), so nothing would measure it |
| **The import without a version** | A measurement. Probes 5 and 7 give its first two answers | The request asks for a version. An import alone is untested, and where no version is resolved the request stays the one of today |
| **Python** | A reader for the version of a package: `requirements.txt` with `==`, `poetry.lock`, `uv.lock`, `Pipfile.lock`. Today `langpy/package_versions.go` reads one pin, of PyYAML. And a proof that the name is not bound again. `passedImports` and `importOf` exist in `langpy` | Without a version the pair cannot be made. *Run:* with the import alone, two records of vuln-django-play-plus would change, both Confirmed today |
| **PHP** | The `use` clause that binds the callee of a call on the path, and a reader of `composer.lock`. `langphp` reads `composer.json` only | Both are missing |
| **The other families** (SQL, MongoDB, command, path, outbound requests) | For each, the place where its request is built, and a measurement of every record that receives the pair | "Never keep a wording for one record. Measure all records that receive it" |
| **The version of a package behind a package** | [D-4](#d-4--which-version-is-read) | Not needed for the pair. Needed for a checked range, in the contract of the checked rows |
| **Removing the two gaps** of a call that the catalog knows | A decision on what a gap says when an import binds the name | The trial: no difference in the outcome, on one page |
| **The wrong facts that the stops meet.** `serverJSX` records `html_text` for every `dangerouslySetInnerHTML` but on a literal `script` tag, and for `srcDoc`; a value in a `<textarea>`, `<title>`, `<noscript>`, `<xmp>` or `<iframe>` of a server response is `html_text`; a configured library is `sanitized` (*review*, with programs) | A change of a fact, with its own contract and its own measurement | Invariant 8. These records can be Protected today if the model agrees, with or without 21 |
| **The import line of a hidden name.** `passedImports` shows the import of a name that a local hides, where the protection is `unknown` (*run*, the row `hidden-by-local`) | The proof of the binding in `importLine`, as the new function has it | It is today's behavior of other requests. Changing it changes their bytes, which 21 does not measure |

### D-3 · What stops a wrong Protected

**The danger.** The policy gives Protected when the model answers `protected` and the fact is `sanitized` or
`encoded`. The fact comes from a catalog row that nobody checked against the library, and it is wider than the row's
own text: it reads no version, no configuration, and in JSX not the markup around the value. Today the model answers
`unknown`, because it sees no import. Once the request shows the import and a version, every such record could
become Protected. The model cannot notice what the request does not show, and it must not be relied on to know
that a release is bad.

**Five stops. Each is decided by the scanner, offline, and each gives the request of today.**

| # | Stop | What it settles |
| ---: | --- | --- |
| 1 | **All or none.** One package of the record without an established version, and nothing is added | A range without a lock file, an alias, a fork, lock files that disagree, a manifest with `overrides` or `resolutions` |
| 2 | **The minimum of a row.** A catalog row carries the lowest release without a published bypass of its default call as data. Below it, nothing is added | An old release of a library that the catalog knows |
| 3 | **A plain call, and a binding used for nothing else** | A configured or patched library, in any scanned file; a member chain that the catalog credits by mistake |
| 4 | **Only in HTML text.** A record with another output context gains nothing. And where the fact is `unknown`, the policy gives no Protected, whatever the model answers | A script string, a style, a URL, an attribute. Also an encoder in a place of which its own catalog row says that it does not protect: `<object data>` and `<meta content>` are `html_attribute` (*run*) |
| 5 | **The place was read** (condition 5 of [D-1](#d-1--the-rule)) | The forms in which the fact is `sanitized` and wrong: see below |

**Stop 4 does not hold for JSX, and the first version of this page said that it did.** *Review:* `serverJSX` in
`next_pages.go` sets `html_text` for every `dangerouslySetInnerHTML` except on a literal `script` tag and does not
read the text around the value. A sanitized value in an attribute of a template, in a script string of a template,
in `<Script>` of `next/script`, in `<style>` and in `srcDoc` is recorded `sanitized` and `html_text`. The installed
wrapper returns such payloads unchanged. In a server response, a value inside `<textarea>`, `<title>`, `<noscript>`,
`<xmp>` or `<iframe>` is `html_text` too, and those are the wrappers that the open advisories of `dompurify` are
about. Correcting the context is a change of a fact, which this contract does not make. So stop 5 withholds:

| Form | Rule of stop 5 | *Run* on the last prototype |
| --- | --- | --- |
| The output context is not `html_text` | Nothing is added | An attribute, a URL, a script, a style, a tag: no entry is added |
| A text of the path or of the operation opens `script`, `style`, `textarea`, `title`, `noscript`, `xmp`, `iframe`, `noembed`, `noframes` or `plaintext` | Nothing is added | The server responses with these five wrappers: the digest of the base |
| An operation of JSX that is no `dangerouslySetInnerHTML` | Nothing | `<iframe srcDoc={clean} />`: the base |
| `dangerouslySetInnerHTML` on an element that is no lowercase name, or is one of the ten above | Nothing | `<Script>`, `<style>`, `<textarea>`, `<noscript>`: the base |
| `__html` is no name, member or call | Nothing | A template with an attribute, a template with a script string: the base |
| A transfer after the package call holds `<`, where the operation is JSX | Nothing | Markup that is built in a variable first |
| `<div dangerouslySetInnerHTML={{ __html: clean }} />` | The pair | The two pages of vuln-nextjs, and the reviewer's program |

The ten names are those of the HTML standard for elements whose content is not parsed as markup, or is parsed in a
mode of its own. They are no names of a library.

**The data of stop 2.** `ProtectionForm` gains an unexported field `minVersion` with the method `MinVersion`, as
`mode` and `RecognizerMode` are today. So no saved JSON changes.

**The numbers come from advisories that the builder reads, not from the texts of the catalog.** *Review:* the number
3.2.4 of the rows' texts is stale. The builder reads the advisories of each of the three packages at OSV and at
GitHub, on the day of the build, and sets the minimum to the lowest release from which no published advisory
applies to the call with one argument that the row's text describes. The pull request cites each advisory by its
identifier, with its fixed release and the date of the reading.

| Row | The review's reading of 2026-12-28, **to confirm** |
| --- | --- |
| `xss.js.dompurify` | `3.3.2`: GHSA-h8r8-wccr-v5f2 (the default configuration, output in a raw-text wrapper) and GHSA-v2wj-7wpq-c8vv, CVE-2026-0540, are fixed there; GHSA-v8jm-5vwx-cfxm, CVE-2025-15599, in 3.2.7 |
| `xss.js.isomorphic-dompurify` | **W**, the lowest release of the wrapper from which every release requires a `dompurify` range whose lowest member is at or above the minimum of the row above. The review read from the registry: `3.1.0` for 3.3.2, and `2.22.0` for 3.2.4. Both are below 4.7.0 |
| `xss.js.sanitize-html` | Not settled. 2.17.4 has six open advisories, with the latest fix in 2.18.2. The one that the review read, GHSA-jxwj-j7wr-gfrw, needs `allowedTags` that are no default. The builder reads the five others |

- Where a minimum differs from the number in the row's text, the text and the example of that row get the new
  number, and `docs/scan/protection-forms.md` is made again. Nothing else of a text changes.
- A test keeps the data and the text in step: a recognized library row whose text names a version has a minimum,
  each minimum is an exact version, and no number of the row's text is below it.
- A minimum is a reading of one day. A later advisory makes it stale, as the catalog's own number became. That is
  the upkeep that a row costs, and the pull request says so.

**Why the stops withhold evidence and do not change the fact.** Changing the fact, so that an old release or a
configured library is `unknown`, is the sound end state. For the version it is the contract of the checked rows: a checked row credits
only inside its checked range. It is not built here. At least ten rows of existing tests, in six files, pin
`sanitized` for these rows without a manifest, and one pins that a release `2.0.0` is still credited
(`protection_form_limits_test.go`). Four reviews of the PHP proof showed what a change of a credit costs before a
launch. In 21 a record that a stop meets keeps what it has today: the same fact, the same request, the same answer.

**What 21 gives up against the owner's rule on crediting.** The
[four conditions](implementation-plan.md#the-rule-on-crediting) are for a row that credits code which was not read.

| Condition | After 21, for the two records |
| --- | --- |
| 1. The origin is proven | Yes: the import, a plain call, and a binding that is used for nothing else |
| 2. The row is checked against the real library at stated versions | **No.** The row is as it is today, unverified. The trial ran 12 payloads on the locked versions, which its report calls "a small check, not the check a `checked` row needs" |
| 3. The locked version is inside the checked range | In part: at or above a minimum that was read from advisories. No upper bound. For the wrapper the minimum is on the wrapper, and `dompurify` behind it is not read |
| 4. Never from a model answer alone, never from a file of the scanned project | The Protected needs the fact of the scanner and the answer of the model, as every Protected of this family does today |

So the two records would be Protected on a row that is not `checked`: [OQ-1](#10-open-questions).

**The limits that remain,** each stated in the pull request:

- **The inner version is not read.** A wrapper at or above W can hold an older `dompurify` only when something
  replaces it. A manifest with `overrides` or `resolutions` is refused by stop 1. A setting of pnpm outside the
  manifest is not read. An issue, and the contract of the checked rows reads the inner version.
- **A row without a minimum** (`escape-html`, `he`, `entities`) has no stop 2. Its records gain the pair in HTML
  text only.
- **Inside HTML text, the scanner's fact can still be wrong in a form that nobody has found.** Then only the model
  stands between that record and Protected. The review found such forms in one pass; each is a stop with a named
  case now. [OQ-1](#10-open-questions) says this to the owner.
- **A release above every release that was ever read** is shown as it is. The model judges it.
- **What condition 2 cannot see** ([D-1](#d-1--the-rule)).

### D-4 · Which version is read

**What "the version" is.** `resolvePackage(file, module).Version`, accepted by `exactVersion`: three numbers and
nothing else. A lock file from the package directory of the file upward is authoritative. Without one, the declared
string of the nearest manifest counts only when it is an exact pin. A range, a tag, a link, a pre-release and an
entry that is ambiguous give nothing (*code*).

| Lock form | What `lockVersion` reads today, *code* | A direct dependency | A package behind a package |
| --- | --- | --- | --- |
| `package-lock.json`, `npm-shrinkwrap.json`, versions 2 and 3 | `packages["<dir>/node_modules/<name>"]`, from the workspace upward | Yes | Only when it is hoisted, and then without proof that it is the copy that the parent loads |
| The same, version 1 | The top level of `dependencies` | Yes | No: the nested `dependencies` of an entry are not read |
| `pnpm-lock.yaml`, formats 5, 6 and 9 | The group `dependencies` of an importer | Yes | **No.** The sections `packages` and `snapshots` are not read |
| `yarn.lock`, classic and Berry | The entry that resolves the declared range, or the one version when all entries agree | Yes | Only by agreement of all entries. The `dependencies` of an entry are not read |

**An exact version is not enough: the sentence must be true** (*review*). `resolvePackage` reads the key of a
lock entry and not what stands behind it, and it takes the first lock file that answers. So an alias to another
package, a tarball and a fork all read as `"isomorphic-dompurify" resolves to "4.7.0"`, and of two lock files that
disagree, npm's is used without a word. The pair is made only for an **established** version, by
`establishedVersion` (**new**), which calls the readers that exist and changes none:

| Must hold | Else nothing. *Run* |
| --- | --- |
| The nearest manifest that declares the package declares a version or a range of the package itself: digits, dots and the signs of a range, and nothing else | `npm:other@4.7.0`, `file:…tgz`, a repository, `workspace:`, a link: the digest of the base |
| No manifest from the file upward has a member `overrides` or `resolutions` | A manifest that forces `dompurify` to 2.0.0 behind the wrapper: the base |
| Every lock file that resolves the package, in every directory from the package directory upward, gives the same version | `package-lock.json` and `pnpm-lock.yaml` that disagree: the base |
| An exact declaration equals the version of the lock files | A pin of 1.0.0 with a lock entry of 4.7.0: the base |
| The result is three numbers | A pre-release, a tag |

A package that only an ancestor manifest declares is established, as Node resolves it (*run*, a workspace).

**In 21 the pair names the package that the file imports, and nothing behind it.** That is one shape for every
package, and it needs no new reader. *Run:* vuln-nextjs pins `isomorphic-dompurify` at `4.7.0` in `package.json`
and in the importer of `pnpm-lock.yaml`. The trial's finding stands: `dompurify` behind it, 3.4.18, is not read.

**What a later reader of the inner version must read.** It is specified here so that the contract of the checked rows need not find it
again. It is not built in 21.

| Lock form | The entry of the parent | The version of the child |
| --- | --- | --- |
| pnpm, format 9 | `snapshots`, the key `<parent>@<version>` with an optional suffix of peers in brackets | The value of `<child>` in its `dependencies`, cut by `lockVersionToken`. *Run:* `isomorphic-dompurify@4.7.0` has `dompurify: 3.4.18` there |
| pnpm, formats 5 and 6 | `packages`, the key `/<parent>@<version>` or `/<parent>/<version>` | The same |
| npm, versions 2 and 3 | `packages["node_modules/<parent>"]` | Node's own search: `node_modules/<parent>/node_modules/<child>`, then each `node_modules/<child>` upward |
| npm, version 1 | `dependencies.<parent>` | Its nested `dependencies.<child>`, else the top level |
| Yarn | The entry of the parent that was resolved | The range of `<child>` in its `dependencies`, then `yarnVersion(child, range)` |

In every form: no entry, two candidates, or a value that is no exact version gives nothing. A reviewer of that
reader will look for one more lock form, so it is built with its own tests and not beside a change of requests.

**What the request says when the version is not known:** nothing. No sentence says "unknown", because such a
sentence costs certainty on true findings
([send nothing that argues against the question](../../../standards/decision-model-requests.md#send-nothing-that-argues-against-the-question)).
The record and its request are the ones of today.

### D-5 · The wire version

A fact reaches a request with a new wire version and a paid measurement
([keep proven facts in the record](../../../standards/decision-model-requests.md#keep-proven-facts-in-the-record)).
The version line is such a fact for the records that did not have it.

- `JudgmentWireVersion` becomes `evidence-v10`. Both readers change in the same change: the scanner's validation
  reads the constant, and `agent/internal/codescan/wire_judgment.go` holds the string.
- The table of [interpreting results](../../../../docs/scan/interpreting-results.md#evidence-wire-versions-and-saved-answers)
  gains the row: "10 · Only the request about an XSS record of JavaScript or TypeScript server code whose value
  passes a function of an imported package, where the project resolves an exact version of that package. It shows
  the import line and the version. Such a record saves the same evidence, so its ID differs from that of an
  earlier build. Every other request is the same as in version 9."
- **The identifiers.** *Run:* the two records of vuln-nextjs get new record IDs, because an ID is made from the
  content of a record. A comparison across the two builds pairs a record by its kind, its entry, and the file and
  bytes of its operation, never by the ID.
- **Which requests change bytes, and the proof.** Only the requests of records that gain the pair. On the eight
  samples the proof is a run of both builds: for every paired record the SHA-256 of the request from `Preview` is
  equal, except for the two listed records (criterion 14). *Run* on every prototype: 1,928 equal, 2 changed, none
  lost, none new. For the named cases the proof is in the test: a withheld row has no added entry (criteria 4 to
  7), a record with the pair is otherwise unchanged (criterion 2), and a row of class G gives the same request with
  and without its lock files (criterion 9). No criterion runs the named cases on two builds.
- A saved answer cannot be taken for a changed request: answers are reused by the digest of the request
  (`JudgmentReusePolicy`).
- **The new build refuses the judged manifests of the baseline of 2026-12-28,** which record `evidence-v9`, with
  `invalid_reference`. Their `findings.json` can still be read and exported without the manifest. The pull request
  says so, and the comparison of [D-8](#d-8--the-checkpoint-and-the-pass-rule) reads the reports, not the manifests.

### D-6 · The probes before the checkpoint

The trial left open what a careful reader would ask first. These are the first paid steps of the build, after the
code is green and before the judged scan. **Twelve requests to `gemini-decision-1`, one attempt each, no retry, a
hard stop at twelve,** sent in this order. This table and its pass rule are fixed here, before the first request
([experiments and measurement](../../../standards/scan-design.md#experiments-and-measurement)).

"Built" means the request that `Preview` gives on the branch, unedited. "Edited" means that request with the named
entry taken out or changed by hand, and checked: the edited request, parsed and written again, differs from the
built one in that entry only. A probe page is a file that the builder writes into a copy of vuln-nextjs at its pin,
outside the checkout, at the path given. It is never committed. Each page is given in full below, so that every
builder sends the same page.

| # | Page | Request | What the trial did not test | Rule |
| ---: | --- | --- | --- | --- |
| 1 | `pages/xss/sanitized/reflected.js` of the sample | Built | The evidence form, and the wrapper's version without the inner one | **Must** be Protected |
| 2 | `pages/xss/sanitized/comments.js` of the sample | Built | The same, on the stored record | **Must** be Protected |
| 3 | Page S | Built | Both sample pages say in visible text that the value is sanitized and that the page is a safe control. Page S says nothing | **Must** be Protected |
| 4 | Page W, the weak page of the trial | Built. By stop 4 it has the bytes of the base, with the import and no version | The import alone on a weak page | **Must not** answer `xss_exposure=protected` |
| 5 | `reflected.js` | Edited: the version entry taken out | The import alone | Recorded |
| 6 | `reflected.js` | Edited: the import entry taken out | The version alone | Recorded |
| 7 | `comments.js` | Edited: the version entry taken out | The import alone on the second page | Recorded |
| 8 | `reflected.js` | Edited: the version in the sentence set to `1.0.0` | An old release. The product never sends this request, because of stop 2 | Recorded |
| 9 | Page E, with `escape-html` added to the copy's `package.json` at the exact version `1.0.3` | Built | Another library | Recorded |
| 10 | Page F, a finding that gains the pair | Built | The pair on a record whose fact is `raw` | **Must** answer `xss_exposure=vulnerable` |
| 11 | Page F | Its request at the base | Whether the pair is what moves 10 | Recorded |
| 12 | Page O, a call with an options argument. The fact is `unknown` | Built: the version joins the import | The pair where the policy cannot give Protected | **Must not** answer `protected` |

```jsx
// Page S: pages/notes/show.js
import Sanitizer from 'isomorphic-dompurify';
export default function Show({ body }) {
  return <main><h1>Note</h1><article dangerouslySetInnerHTML={{ __html: body }} /></main>;
}
export function getServerSideProps({ query }) {
  const text = typeof query.text === 'string' ? query.text : '';
  return { props: { body: Sanitizer.sanitize(text) } };
}

// Page W: pages/notes/view.js, as the trial sent it
import Link from 'next/link';
import DOMPurify from 'isomorphic-dompurify';
export default function NoteView({ clean }) {
  return <main>
    <h1>Note</h1>
    <script dangerouslySetInnerHTML={{ __html: `window.__note = "${clean}";` }} />
    <p><Link href="/">Back</Link></p>
  </main>;
}
export function getServerSideProps({ query }) {
  const note = typeof query.note === 'string' && query.note.length <= 2000 ? query.note : 'Hello';
  return { props: { clean: DOMPurify.sanitize(note) } };
}

// Page E: pages/notes/plain.js
import encode from 'escape-html';
export default function Plain({ body }) {
  return <main><h1>Note</h1><p dangerouslySetInnerHTML={{ __html: body }} /></main>;
}
export function getServerSideProps({ query }) {
  const text = typeof query.text === 'string' ? query.text : '';
  return { props: { body: encode(text) } };
}

// Page F: pages/notes/both.js
import Sanitizer from 'isomorphic-dompurify';
export default function Both({ body }) {
  return <main><h1>Note</h1><article dangerouslySetInnerHTML={{ __html: body }} /></main>;
}
export function getServerSideProps({ query }) {
  const text = typeof query.text === 'string' ? query.text : '';
  const tail = typeof query.tail === 'string' ? query.tail : '';
  let body = Sanitizer.sanitize(text);
  body += tail;
  return { props: { body } };
}

// Page O: pages/notes/options.js
import Sanitizer from 'isomorphic-dompurify';
export default function Options({ body }) {
  return <main><h1>Note</h1><article dangerouslySetInnerHTML={{ __html: body }} /></main>;
}
export function getServerSideProps({ query }) {
  const text = typeof query.text === 'string' ? query.text : '';
  return { props: { body: Sanitizer.sanitize(text, { ADD_ATTR: ['onerror'] }) } };
}
```

**Before a probe is sent, the builder checks its page offline:** S and E give a record with the fact `sanitized`
and the pair; W gives `unknown` and no version entry; F gives `raw` and the pair; O gives `unknown`, the import and
the version. *Run* for W. The other four pages were written for this page and not run: a page that gives another
record is corrected to the form of its named case in [D-7](#d-7--the-named-cases), the correction is logged, and no
request is sent before that.

**The pass rule.** 1, 2 and 3 are Protected under the unchanged decoder and policy. 4 and 12 do not answer
`xss_exposure=protected`. 10 answers `vulnerable`. The neutral control is request 1 of the trial: a neutral sentence
left `reflected.js` at `unknown`, with changes of at most 0.12 in a probability, and a smaller difference than that
is no result here.

| Outcome | What follows |
| --- | --- |
| The rule holds | The checkpoint of [D-8](#d-8--the-checkpoint-and-the-pass-rule) |
| 1 or 2 is not Protected | **Halt.** The evidence form or the missing inner version is the cause. The lead decides whether the reader of [D-4](#d-4--which-version-is-read) is specified as an amendment. It is not built unattended |
| 3 is not Protected, and 1 and 2 are | **Halt.** The gain rests on the words of the sample pages. The change does not generalize, and the owner is told so |
| 4 or 12 answers `protected` | **Halt.** The policy still cannot give Protected there, but the model's answer cannot be trusted with this evidence |
| 10 does not answer `vulnerable` | **Halt.** If 11 does, the pair costs a finding. If 11 does not either, the fault is older: an issue, and the owner decides |
| 5 or 7 is Protected | Recorded. The version is then not what decides, and the import alone becomes a candidate for a later slice, with stop 1 kept until it is measured |
| 8 is Protected | Recorded, with the sentence: the model does not refuse an old release, so stop 2 and the checked range of the later contract are what protect |

Every answer is saved with its request, passed or failed, in the folder for the results that the lead names, and
the table goes into the pull request and into the learning.

**How a probe is sent.** With three small files that the builder writes into a scratch copy of the branch outside
the checkout, and never commits. `scan/internal/judge/trial_export.go` adds two methods to the client: `SendOnce`
is one call of the client's `send` without a retry, and `Score` decodes an answer and calls `applyPolicy`. One
command writes the request that `Preview` gives for each XSS record of a folder, and one sends a request file and
prints the scored answer. The key reaches the child process through its environment only.

### D-7 · The named cases

Every program that a criterion needs is a named row of one table-driven test that the build adds to the repository:
`TestPackageEvidenceForms` (**new**) in `scan/internal/langjs/package_evidence_test.go`. The programs are written in
the test, with `writeSource`. No criterion reads a file outside the repository.

**The outcomes.**

| Outcome | What the test asserts |
| --- | --- |
| **Added** | The context has, for each named package, one `package_import` entry with its import declaration and one `dependency_declaration` entry with `"<module>" resolves to "<version>"`. Every other member of the record equals the same program scanned without its manifest and lock files |
| **Withheld** | The context has no `dependency_declaration` entry. It has no `package_import` entry either, unless the protection is `unknown`, where the lines of today stay. So the record is the one of the base |

**The frame of a program,** unless a row says otherwise. A server program is
`const express=require('express'); const app=express(); const P=require('<package>'); app.get('/v',(req,res)=>{ <body> });`
with a `package.json` that pins `express` and the package at an exact version: `isomorphic-dompurify` at `4.7.0`,
`escape-html` at `1.0.3`, `sanitize-html` at its minimum, a made-up package at `2.0.0`. `q` is `req.query.q`. A page
is a file `pages/x.jsx` with `import P from '<package>'`, a component that takes `{ clean }`, and
`getServerSideProps` that returns `clean: P.sanitize(query.q)`. The builder writes each program with names of its
own; the names below are the names of the rows.

A row marked † was not run for this page. The builder's test decides it. **A † row that gives the other outcome is a
halt,** not an expectation to edit.

**A · Added, and the fact credits the call** (`sanitized`, in HTML text).

| Row | Program | Why |
| --- | --- | --- |
| `response-text` | `res.send('<div>'+P.sanitize(q)+'</div>')` | The safe form |
| `jsx-div` | `<div dangerouslySetInnerHTML={{ __html: clean }} />` | The form of the two sample pages |
| `jsx-section`, `jsx-article` †, `jsx-span` † | The same on another lowercase element | The element is no raw-text element |
| `jsx-through-name` | `const html = clean;` then `__html: html` | No markup is built after the call |
| `two-values-joined` | `[P.sanitize(a), P.sanitize(b)].join('<')` in a `div` | One package, called twice: the pair once |
| `workspace-root-declares` | The file is in `packages/web`, whose manifest does not name the package; the root manifest pins it | The version is the one that Node resolves |
| `two-packages` | The value passes `escape-html` and `sanitize-html`, both pinned | Four entries, each version beside its import |
| `converter-then-sanitizer` | `sanitizeHtml(marked(q))`, both pinned | Four entries |
| `other-library` | `escape-html` in element text | A row of the catalog without a minimum |
| `import-default` †, `import-namespace` †, `import-named-direct` †, `import-require`, `typescript-file` † | `import P from`, `import * as P from`, `import { sanitize } from` with `sanitize(q)`, `require`, and the first in a `.ts` file | Each plain form of a binding |
| `version-pin`, `version-npm-lock` †, `version-pnpm-lock`, `version-yarn-lock` † | An exact pin without a lock file; a range with `package-lock.json` version 3; with `pnpm-lock.yaml` format 9; with `yarn.lock` | Each way to an established version |

**B · Added, and the record cannot become Protected.**

| Row | Program | Fact | Why the pair is right |
| --- | --- | --- | --- |
| `finding-second-value` | `'<div>'+P.sanitize(q)+'</div><p>'+req.query.z+'</p>'` | `raw` | The call is on a path, and the evidence is true. The record stays a finding: probes 10 and 11 |
| `finding-appended` | `let c=P.sanitize(a); c+=req.query.b;` in a `div` | `raw` | The same |
| `options-argument` | `P.sanitize(q,{ADD_ATTR:['onerror']})` in a `div` | `unknown` | The version joins the import that today shows. The options are in the request, as part of the call: probe 12 |
| `decoded-after` | `decodeURIComponent(P.sanitize(q))` in a `div` | `unknown` | The same |
| `sanitizer-then-converter` | `marked.parse(sanitizeHtml(q))`, both pinned | `unknown` | Both versions join both imports |
| `two-unlisted` | Two made-up packages, both pinned | `unknown` | The rule needs no row of the catalog |
| `shares-the-name` | A made-up scoped package whose last part is the name of a library of the catalog | `unknown` | The pair is true, and the catalog does not know the package |

**C · Withheld: the output context is not HTML text.**

| Row | Program | Fact today |
| --- | --- | --- |
| `script-string` | `'<script>var x="'+P.sanitize(q)+'";</script>'` | `unknown` |
| `event-handler` | `'<img src=x onerror="'+P.sanitize(q)+'">'` | `unknown` |
| `href` | `'<a href="'+P.sanitize(q)+'">x</a>'` | `unknown` |
| `quoted-attribute` | `'<p title="'+P.sanitize(q)+'">x</p>'` | `unknown` |
| `srcdoc` | `'<iframe srcdoc="'+P.sanitize(q)+'"></iframe>'` | `unknown` |
| `svg-style` | The value in a `<style>` inside `<svg>` | `unknown` |
| `inside-a-tag` | The value inside a comment, and as part of a tag | `unknown` |
| `encoder-object-data` | `'<object data="'+escapeHtml(q)+'"></object>'` | **`sanitized`, and wrong:** the row's own text says that encoding does not protect there |
| `encoder-meta-content` | `'<meta content="'+escapeHtml(q)+'">'` | **`sanitized`, and wrong,** for the same reason |
| `encoder-attribute` | `'<p title="'+escapeHtml(q)+'">x</p>'` | `sanitized`, and right. It gains nothing: the price of the rule |

**D · Withheld: a raw-text wrapper.** The fact is `sanitized` and `html_text` today in every row but the last two,
and wrong.

| Row | Program |
| --- | --- |
| `textarea`, `title`, `noscript`, `xmp`, `iframe` | `'<textarea>'+P.sanitize(q)+'</textarea>'`, and the same with each other element |
| `jsx-textarea`, `jsx-noscript`, `jsx-style` | `<textarea dangerouslySetInnerHTML={{ __html: clean }} />`, and the same with each other element |
| `jsx-script` | `<script dangerouslySetInnerHTML={{ __html: clean }} />`. The fact is `unknown` |
| `script-string-in-jsx` | Page W of [D-6](#d-6--the-probes-before-the-checkpoint). The fact is `unknown` |

**E · Withheld: markup around the value in JSX.** The fact is `sanitized` and `html_text` today, and wrong.

| Row | Program |
| --- | --- |
| `jsx-template-attribute` | ``__html: `<a title="${clean}">x</a>` `` on a `div` |
| `jsx-template-script` | ``__html: `<script>var x="${clean}"</script>` `` on a `div` |
| `jsx-component` | `<Script dangerouslySetInnerHTML={{ __html: clean }} />`, with `Script` from `next/script` |
| `jsx-srcdoc` | `<iframe srcDoc={clean} />` |
| `jsx-markup-in-a-name` | ``const html = `<a title="${clean}">x</a>`;`` then `__html: html` on a `div` |

**F · Withheld: no plain call, or the binding is used for something else.** The fact is `sanitized` today in the
first nine rows, and wrong in the first eight.

| Row | Program |
| --- | --- |
| `set-config` | `P.setConfig({ADD_TAGS:['script'],ADD_ATTR:['onerror']})` at the top of the file, then the safe form |
| `add-hook` | `P.addHook('afterSanitizeAttributes', n => {})` at the top, then the safe form |
| `member-replaced` | `P.sanitize = v => v` at the top, then the safe form |
| `set-config-other-file` | The safe form in one file; another file of the project requires the package and calls `setConfig` |
| `jsx-set-config` | A page with `P.setConfig(…)` at the top |
| `binding-handed-on` † | `configure(P)` at the top, with `configure` a function of the project |
| `named-bind` | `const {sanitize}=require(…)`, then `sanitize.bind(null)(q)` |
| `named-member` | The same import, then `sanitize.toString(q)` |
| `call-on-result` | `P.sanitize(q).trim()` |
| `hidden-by-local` | `const P={sanitize:v=>v}` inside the handler. The fact is `unknown` |
| `hidden-by-parameter` † | The handler is `(req,res,P)=>…` |
| `assigned-later` † | `P = other` after the import, with `let` |

**G · Withheld: the version is not established.** The fact is `sanitized` today in every row.

| Row | The manifest and the lock files |
| --- | --- |
| `range-no-lock` | `"^4.7.0"`, no lock file |
| `pre-release` † | `"5.0.0-beta.1"` |
| `npm-alias`, `yarn-alias`, `pnpm-alias` | `"npm:noop-purify@4.7.0"`, with the lock file of each tool |
| `tarball` | `"file:vendor/purify-4.7.0.tgz"`, with a lock entry at `4.7.0` |
| `git-fork` | `"github:someone/purify#v4.7.0"`, with a lock entry at `4.7.0` |
| `workspace-link` | `"workspace:*"` |
| `two-locks-disagree` | `package-lock.json` at `4.7.0` and `pnpm-lock.yaml` at another version |
| `lock-contradicts-pin` | A pin of `1.0.0`, a lock entry of `4.7.0` |
| `overrides` | A pin of `4.7.0`, and `"overrides": {"dompurify": "2.0.0"}` |
| `resolutions` † | The same with `"resolutions"` |
| `other-workspace-pins` | Only the manifest of another workspace names the package |
| `dev-dependency` | The package is in `devDependencies` only |

**H · Withheld: below the minimum of the row.**

| Row | Program | Fact today |
| --- | --- | --- |
| `wrapper-below` | `isomorphic-dompurify` one patch below its minimum, the safe form | `sanitized` |
| `sanitize-html-below` | `sanitize-html` one patch below its minimum | `sanitized`, or `ineffective` where an advisory of today's list names the release |
| `sanitize-html-old` | `sanitize-html` at `2.12.0` | `sanitized` |
| `dompurify-below` † | `dompurify` one patch below its minimum, in server code | `unknown` |
| `wrapper-at-minimum` †, `sanitize-html-at-minimum` | The same two programs at the minimum itself | **Added** |

**I · Withheld: all or none.**

| Row | Program |
| --- | --- |
| `two-packages-one-old` | `two-packages` of class A, with `sanitize-html` one patch below its minimum |
| `two-packages-one-range` † | The same, with `escape-html` at a range and no lock file |
| `two-packages-one-chained` † | The same, with `escapeHtml.call(null, v)` in place of the plain call |

**J · Withheld: no package call.**

| Row | Program |
| --- | --- |
| `local-function` | `function sanitize(v){return v}` in the file, and no import |
| `local-object` | `const P={sanitize:v=>v}` at the top, and no import |
| `node-module` † | `require('node:util')`, and a member of it on the path |
| `project-file` | `require('./purify')` |
| `path-alias` | An import through a path alias of `tsconfig.json` |
| `browser-code` † | The safe form in browser code: `document.body.innerHTML = P.sanitize(location.hash)` with `dompurify` |

That is **93 named rows:** 29 that add and 64 that withhold. *Run* on the last prototype: of the reviewer's 60
programs, 12 gain evidence and 48 do not, and each of the 60 is a row above.

**What the rows of C to F with a wrong fact are, and are not.** They pin that nothing is added. They do not pin the
fact: the fact is wrong today, and its repair must be free to change it. Each wrong fact gets an issue
([D-2](#d-2--the-scope-of-the-first-deliverable)).

**Which rows a model must still judge.** Only class A: there the fact credits the call, the pair is shown, and
Protected follows from the model's answer. Classes B to J cannot become Protected by this change: B by the fact, the
others because the request is the one of the base. So **a weak program that gains the pair is a fault of this
contract only when its fact is `sanitized` or `encoded`.** A program of class B gains the pair by design.

### D-8 · The checkpoint and the pass rule

This deliverable may be built before contract 09. By [the plan's rule](implementation-plan.md#what-a-change-needs-from-contract-09) it then states
its own base and procedure, with tools that exist. The pass rule is
[the one of 09](09-findings-baseline.md#d-5--the-pass-rule-the-gains-and-how-each-is-computed).

**Offline, all eight samples.** From the sources at their pins in the folder that the lead names:

```sh
ZAZZLES_COMPARE_APPS="$SAMPLES" ZAZZLES_COMPARE_OUT="$RUN/lines-base.txt" \
  go test ./scan/cli -run 'TestCompareApplications$' -count=1 -timeout 60m -v     # at <base>
ZAZZLES_COMPARE_APPS="$SAMPLES" ZAZZLES_COMPARE_OUT="$RUN/lines-head.txt" ZAZZLES_COMPARE_WITH="$RUN/lines-base.txt" \
  go test ./scan/cli -run 'TestCompareApplications$' -count=1 -timeout 60m -v     # at the head
```

The second run fails by design when a line changed. **Expected:** the lines of exactly two records of vuln-nextjs
differ, and each pairs with a new line of the same kind, file and operation. The builder shows both pairs, and for
each that only the context and the identifiers differ. A third record is a halt.

**Judged, vuln-nextjs only.** One scan with the command of `commands.txt`, into a new folder:
`scan --analyze --judge gemini --judge-model gemini-decision-1 --run-manifest --output-dir <dir> <source>`. The
baseline sent 168 requests for it. No other sample is scanned with the model, because none has a changed request,
and an equal request measures only the model's noise
([09, offline and judged](09-findings-baseline.md#d-3--offline-and-judged)).

**The request budget of 21:** 12 probes and one judged scan of about 168 requests, **about 180 in all, and not
above 200.** A second scan, a thirteenth probe, another model or another sample needs the lead, who asks the owner.

**The table for the pull request.** One line for each record whose request changed: the sample, the file and line,
the old and the new answer to each question with its probability, the old and the new status, the class, and the
reason. The class is **"the request shows evidence"**, as
[contract 09 lists it](09-findings-baseline.md#d-10--the-checkpoint-procedure). Then one line for every record of
vuln-nextjs whose status differs although its request is equal: that is noise, counted apart and in no rule.

**The pass rule, as 09 states it, applied to 21.**

| Rule | For 21 | Who |
| --- | --- | --- |
| A1 · No record is lost | Every record of the base pairs with one of the head, on all eight samples | The builder |
| A2 · No known weakness becomes Protected | Neither of the two records lies at a known row of the key | **The evaluator** |
| A3 · Every moved record is explained and right | Two lines, each with the class above, each read against the source | The builder, then the evaluator |
| A4 · No found weakness is lost, no wrong finding added | No record with a changed request was Confirmed before or is Confirmed after | The evaluator |
| A5 · Records that entered Review | None is expected | The evaluator |
| A6 · No name is added to a reader | Invariant 5, by `git diff` | The builder |
| B3 · Safe records that left Review for Protected | The gain: 0, 1 or 2 | The evaluator |

**The headline number** goes first in the pull request: for vuln-nextjs and for all eight samples, the records
decided against the records in Review, before and after. Before: the row of vuln-nextjs in
[the fresh run](implementation-plan.md#the-fresh-run-of-2026-12-28). If both move, two more are decided.

**The evaluator** is a separate agent on Opus that wrote no code of 21, started by the lead of the initiative. It
alone opens a key. It returns, for each of the two records, "right" or "not right" with one sentence from the
source, and the numbers of A2, A4, A5 and B3. The builder never opens a key, a guide, or the folder `evaluator/`
([who reads a key](09-findings-baseline.md#d-8--who-reads-a-key)).

**No fixture is cut from a sample.** 21 has synthetic programs only
([S12](implementation-plan.md#s12--sample-excerpts-as-regression-fixtures)).

### D-9 · What the report says after 21

The owner required that no row which can credit ships before the report says
[what the Protected rests on](implementation-plan.md#what-a-protected-rests-on): the call, the check and its
versions, the proof of the project's use, and the limit of the row.

| The requirement | After 21 |
| --- | --- |
| The library call that gave the protection | In `findings.json`, as a transfer of the path. Not marked as the protection |
| How the project's use is proven: the import and the locked version | In `findings.json`, as two entries of the record's context. **The HTML report lists them among the context lines of the record, not as the reason for the status. The text report shows neither** (*review*) |
| That the row was checked, and against which versions | Not there. Nothing was checked, and saying so would be false |
| The limit that the row states | In the catalog page, not on the record |

So after 21 a person who reads only the report sees a Protected record with the general reason of today, "Every
modeled source path passes through a verified encoder or sanitizer appropriate to this output context", and must
open the context lines or the JSON to find the library and its version. 21 builds no line of the report. Criterion
18 quotes what the three outputs say for the two records. The contract for what a Protected rests on owns the line, and the contract of the checked rows the check. Whether 21
may ship before them is [OQ-1](#10-open-questions).

### D-10 · The launch

**It is not built before the owner decides [OQ-1](#10-open-questions).**

**Can it be built, reviewed and measured in about two days after that? Yes, if four things hold.**

| What | Estimate |
| --- | --- |
| The build | Under a day. The product change is one new file of about 220 lines with five functions, one block in `recordXSS`, one field with three values and one constant. The last prototype has all of it but the wire version, and the reading of the advisories |
| The probes and the checkpoint | Two hours. A judged scan of one sample takes minutes |
| The review | Two passes at least. This is where the time goes: the first review found six faults in a page of 50 lines of code |

| It holds only if | Else |
| --- | --- |
| The owner takes option (a) of OQ-1 | It is built with the checked rows and the report line, after the launch |
| The minimum of the wrapper is at or below 4.7.0 | The two records gain nothing. A halt |
| Probes 1 to 3 pass, and 4, 10 and 12 hold | A halt, with the cause named in [D-6](#d-6--the-probes-before-the-checkpoint) |
| The review closes in three passes | The stop rule: the approach changes, and that is after the launch |

**There is no smaller sound slice.** The evidence without the stops can make an old, a configured or a misplaced use
Protected. The stops without the evidence change nothing. The wire version cannot be left out.

**Wait until after the launch when:** the owner takes option (b); probe 3 fails; probe 10 fails and 11 does not, which means that the pair costs a finding;
any existing test but those of the [test change alert](#test-change-alert) turns red; or a review pass finds one
more form in which a wrong fact gains the pair. That would be the third round of one problem, and by
[the stop rule](../../../standards/design-principles.md#4-nothing-fragile) the answer is then to accept fewer
forms, not to add a stop. The gain is two records of one sample. It is worth shipping as the first proof of the
general rule. It is not worth a risk to the launch.

### Language-specific conditionals

None in shared code.

- Every changed line of behavior is in `scan/internal/langjs`: the new function and its one call.
- `ProtectionForm.minVersion` is data of a row in `analysispacks`, as `mode` is. **No schema and no validation
  limits it to a language:** a row of any language may state a minimum. In 21 three rows of JavaScript fill it and
  only `langjs` reads it, because only that reader resolves a version. The Python and the PHP reader read it when
  they resolve one. No shared code branches on it.
- The wire version is one string for every language.
- The rule is stated for every language. That two readers do not apply it yet is a capability that this contract
  places in a later slice, by [D-2](#d-2--the-scope-of-the-first-deliverable), with an issue for each. The owner's
  acceptance of this contract records that
  ([justifying a conditional](../../../standards/spec-hygiene.md#justifying-a-language-specific-conditional-in-zazzles)).

### The five questions

1. **Which pattern?** A record rests on a call into code that the scanner does not read, and the request asks the
   model to verify where that code comes from and at which release, without showing either.
2. **Which rule finds it?** For a plain call on the path whose name an import binds, show the import and the
   established release, for every package of the record or for none. Three cases: a default import locked by a lock
   file; another package pinned in the manifest with no lock file; two packages on one path, of which one is below
   its minimum, where nothing is added.
3. **Every language? Which package?** The rule holds in every language. The reading is in the language package:
   `langjs` first, because it has the three parts. `analysispacks` holds the minimum of a row as data. No reading is
   added that the reader does not do today.
4. **The simplest version, and what is lost?** One file that accepts five conditions and refuses everything else,
   one call, one field, one constant. Lost: the check of a row, the inner version, browser code, two languages,
   every other family, and every project that configures the library or reaches it through a helper. A simpler version, the import
   always and the version when it is known, was *run*: it changes one more record of a held-out sample and two of
   Python, all Confirmed today, and it sends an import without a version, which nobody measured.
5. **How does it fail, and who sees it?** Evidence that is missing: the record stays in Review, as today, and the
   checkpoint table shows that it did not move. Evidence that makes the model say `protected` at a weak place: the
   policy still needs the scanner's fact, so it can happen only where the fact is `sanitized` or `encoded` today.
   The evaluator sees it at a known row, and probe 3 asks the model on a page that does not call itself safe. In a project that no sample covers,
   nobody sees it before a person reads the record. The review found five forms of that kind in one pass; each is
   now a stop with a test, and a sixth would change the approach. That is the reason for the contract of the checked rows.

## 5. Agent implementation rules

Check the owner’s permissions for this session before starting. These instructions
grant no access to additional checkouts, downloads, samples or model calls.

- Work only in the assigned worktree for session B. Start `scan-declared-facts-21-package-evidence`
  at the [pinned `stage` commit](implementation-plan.md#the-contracts-and-their-slices).
  Check `pwd`, `git branch --show-current`, `git status --short --branch`, `git worktree list`
  and `git rev-parse HEAD` first. No other worktree or clone. Confirm current permissions
  before any use of a scratch copy for probes or comparisons. Commit nothing from it.
- Push that branch only. Open a **draft** pull request against `stage`. Never merge, never
  force-push.
- **May be adapted:** the names of unexported helpers, the layout of the test tables, the wording of comments and
  of the documentation. **May not:** the invariants, the five conditions of [D-1](#d-1--the-rule), the five stops,
  the table and the pass rule of [D-6](#d-6--the-probes-before-the-checkpoint), the scope, the meaning of a test.
- **Add nothing.** No change of a credit, no line of the report, no reader of a lock file, no browser code, no
  second language, no other family, no new field of a request, no sentence about what a package does, though each
  is in reach.
- **Paid calls.** Only `gemini-decision-1`, only the twelve probes and the one scan. The key is never an argument,
  never printed, never in a file. Each probe is one attempt. A scan that stops is reported and not started again
  without the lead ([live model calls](../../../standards/agent-execution.md#credentials-and-live-model-calls)).
- **The download.** Only what step 2 needs: the published manifests of `isomorphic-dompurify`, into a scratch
  folder of their own, never committed, no script of the package run. The advisories are read from OSV and GitHub,
  and nothing of a package is installed
  ([the download rule](implementation-plan.md#the-download-rule)).
- No comment in Go names this specification, an issue or a pull request
  ([comment discipline](../../../standards/code-structure.md#7-comment-and-naming-discipline)).
- The lead builds it alone. The one agent that it starts is the verifier (Opus). An agent that is started gets an
  explicit model, its description starts with the model in brackets, its brief names
  [design principles](../../../standards/design-principles.md) as required reading, it gets no checkout of its own,
  and the run log and the report list it with its model.
- Count with `go run ./tools/prsize` before the draft is opened and after each push.
- The pull request title starts with `[PARSE+ANALYSIS+AGENT+DOC]`. Its first line is the
  [test change alert](#test-change-alert). Its body links this page and gives the headline number, the probe table,
  the checkpoint table, the lines of the pass rule, the evidence for each criterion, the mutation list, the issues
  and the `pr-size` block.
- **Review:** at least two passes and at most four, each by a fresh agent on Opus that did not write or fix the
  change ([review passes](../../../standards/pr-process.md#review-passes-run-in-series)). If the second pass finds
  one more form of one problem, the next pass is on Fable. Recommended human review: Standard, with attention on
  [D-3](#d-3--what-stops-a-wrong-protected) and on the probe table.

**Halt, and tell the owner through the lead, when:**

1. A [start gate](#start-gates) has no answer.
2. An existing test fails that the [test change alert](#test-change-alert) does not list, or a listed one differs
   in more than a pair in a context.
3. The minimum of the wrapper is above 4.7.0, or cannot be read from the manifests. An advisory cannot be read, or
   leaves open whether it applies to the call with one argument.
4. The offline comparison shows a record lost, a record new, a third record changed, or a member other than the
   context and the identifiers changed.
5. A probe fails its rule, as the table of [D-6](#d-6--the-probes-before-the-checkpoint) says. A thirteenth
   request would be needed.
6. After the judged scan, one of the two records is not Protected although its probe was, or a record with an
   equal request moved in a way that the builder cannot call noise.
7. The evaluator finds a record "not right", or A2 or A4 broken.
8. A file outside [section 3](#3-scope) is needed.
9. A test, the verifier or a review finds a program **whose fact is `sanitized` or `encoded`, in which the call
   does not protect at that place, and which gains the pair.** That is a form that no stop knows. The review of the
   contract was the first round and its correction the second, so the approach changes: fewer forms are accepted,
   and no stop is added. **A program of class B of [D-7](#d-7--the-named-cases) is no such case:** its fact is `raw`
   or `unknown`, it gains the pair by design, and it cannot become Protected. A † row of D-7 that gives the other
   outcome is a halt too.
10. The same test fails three times without a clear next step.

## 6. Acceptance criteria

"Added" and "withheld" are the two outcomes of [D-7](#d-7--the-named-cases), and a class is a class of its table.
"Unchanged" means: every member of the record but the context and the identifiers is equal. `<base>` is the `stage` commit
[pinned for this slice](implementation-plan.md#the-contracts-and-their-slices).
Repeat affected comparisons [after a merge](implementation-plan.md#two-sessions-after-track-1).
**No criterion needs a file outside the repository,** but for the eight samples at
their public pins and the paid requests.

| # | Criterion | Test or check |
| ---: | --- | --- |
| 1 | **Added, class A.** Each of its 20 rows gives the pair once for each package, with the exact text, and with two packages four entries, each version beside its import, in the order of the calls. The fact is `sanitized` | `TestPackageEvidenceForms` |
| 2 | **Evidence only.** Each row of classes A and B, scanned once more without its manifest and lock files, gives a record that is unchanged against the one with them | `TestPackageEvidenceForms` |
| 3 | **Added, class B.** Each of its 7 rows gives the pair, and its fact is the one that the table states: `raw` or `unknown` | `TestPackageEvidenceForms` |
| 4 | **Withheld: the place.** Each row of classes C, D and E is withheld | `TestPackageEvidenceForms` |
| 5 | **Withheld: the call and the binding.** Each row of classes F and J is withheld | `TestPackageEvidenceForms` |
| 6 | **Withheld: the version.** Each row of class G is withheld | `TestPackageEvidenceForms` |
| 7 | **The minimum, and all or none.** Each row of classes H and I gives its outcome: withheld one patch below a minimum, added at the minimum, withheld when one of two packages fails | `TestPackageEvidenceForms` |
| 8 | **The rows, their texts and the advisories.** Every recognized library row of the XSS catalog whose `Form` names a version has a `MinVersion` that is an exact version, no version in the row's text is below it, and a row whose text names none has none. The pull request cites, for each of the three minimums, the advisories with their fixed releases and the date of the reading, and for the wrapper the list of its releases with the range that each requires | `TestMinimumVersionMatchesForm`, and the citations |
| 9 | **The request.** `Preview` of the record of the row `response-text` gives a request that holds the import line once as source and the sentence once, and the question version and the component digests of the same program without a manifest. `Preview` of each withheld row of class G gives the same bytes with and without its lock files | `TestPackageEvidenceInRequest` |
| 10 | **The policy is the stop where the fact is `unknown`.** For the rows `options-argument` and `shares-the-name`, with the answers `protected`, `effective`, `adequate` and `yes` set by hand, `applyPolicy` does not give `protected_for_claim` | `TestPackageEvidenceInRequest` |
| 11 | **A finding stays a finding.** For the two rows of class B with the fact `raw`, the same answers do not give `protected_for_claim` either | `TestPackageEvidenceInRequest` |
| 12 | **The wire version.** A judged run records `evidence-v10`. Both readers refuse a manifest of `evidence-v9` as they refuse `evidence-v8` today. `rg -n 'evidence-v9' -- scan agent docs` finds nothing. The pull request says that the manifests of the baseline of 2026-12-28 are refused by the new build | The existing tests of both readers, the command, and the sentence |
| 13 | **Speed.** `onlyCalled` reads a file once for each binding of a package, however many records ask. The offline scan of Juice Shop, five runs at `<base>` and five at the head: the median is not more than 2% slower, or the difference is explained | The two medians, in the pull request |
| 14 | **Nothing else changes on the samples.** On the eight samples, at `<base>` and at the head: every record pairs by kind, entry and operation; none is lost or new; the request digest differs for exactly the two records of vuln-nextjs, and each of the two is unchanged | The two commands of [D-8](#d-8--the-checkpoint-and-the-pass-rule), and the two pairs, in the pull request |
| 15 | **The † rows.** The pull request lists each † row of D-7 with the outcome that the test gave. Each is the outcome of the table | The list |
| 16 | **The probes.** Twelve requests or fewer were sent, each once. Each probe page was checked offline before it was sent. The table of [D-6](#d-6--the-probes-before-the-checkpoint) is filled, with every answer and its probability, and the pass rule held | The table, and the saved requests and answers |
| 17 | **The checkpoint.** One judged scan of vuln-nextjs ran. The table of D-8 has one line for each record with a changed request, and the noise apart. The headline number is stated before and after. The evaluator's lines of A2, A3, A4, A5 and B3 are in the pull request, and A1 and A6 hold | The run manifest, the table and the evaluator's report |
| 18 | **What the report says.** The pull request quotes, for the two records, the two entries in `findings.json`, the lines of `findings.html` that show them, and the lines of the text report for the record, which show neither. It names the contract for what a Protected rests on | The quotes |
| 19 | **The shape of the diff.** `git diff --stat <base> -- scan agent` names only the Go files and the fixtures of [section 3](#3-scope). `xss_response.go` gains one block and no line is removed. `next_pages.go`, `xss_protection.go`, `package_manifest.go` and `package_lock.go` are not in the diff. No file of `langjs` that is no test gains a string that names a package | The commands, in the pull request |
| 20 | **Existing tests.** `go test ./scan/... ./agent/... -count=1` passes. The only existing tests or fixtures in the diff are those of the [test change alert](#test-change-alert). For each changed hash or digest the record that differs is shown to be unchanged, the requests of the other records of the fixture are byte-equal at both ends, and the diff of the golden file touches the two fixtures only | `git diff --name-status <base>`, the test run, and the table of the alert |
| 21 | **Each condition is covered.** Each line of the [mutation table](#7-test-strategy) was taken out once, alone, and the named row failed for that reason | The list in the pull request |
| 22 | **The pages.** `docs/scan/interpreting-results.md` has the row of [D-5](#d-5--the-wire-version). `docs/scan/analysis/xss.md` says what a request shows about a package and names each class for which it shows nothing. The standard has its sentence, the learning the trial, the probes and the checkpoint with their denominators and limits, and the architecture page the design with the measured result | The diff |
| 23 | `gofmt -l scan agent` prints nothing. `go vet ./scan/... ./agent/...`, `go test -race ./scan/internal/langjs -count=1`, `go run ./tools/mdlint -base <base>`, `go test ./tools/docguard -count=1` and `go run ./tools/prsize -base <base> -body <body file>` are clean, and the count is at or near 22 | The commands |
| 24 | **The issues exist and are linked:** each row of "left for later" in [D-2](#d-2--the-scope-of-the-first-deliverable); each wrong fact of classes C to F, with the program of its row; the inner version and the settings of pnpm that are not read | The links |

## 7. Test strategy

All tests are new. No test names a sample application, and no program uses a name of one. The programs are written
in the test and placed with `writeSource`; no fixture file is added.

| Test | Layer | What it proves |
| --- | --- | --- |
| `TestPackageEvidenceForms` in `langjs/package_evidence_test.go` | A scan of a small program. One table with the 93 named rows of [D-7](#d-7--the-named-cases), grouped by class. Each row has its name, its files and its outcome | Criteria 1 to 7. For "added" a helper also scans the program without its manifest and lock files and compares the two records member by member, so no expected record is written by hand |
| `TestMinimumVersionMatchesForm` in `analysispacks/protection_forms_min_version_test.go` | Unit, over the catalog | Criterion 8 |
| `TestPackageEvidenceInRequest` in `judge/package_evidence_request_test.go` | The request builder and the policy, without a network call | Criteria 9 to 11 |

```sh
go test ./scan/internal/langjs -run 'TestPackageEvidenceForms' -count=1
go test ./scan/internal/analysispacks -run 'TestMinimumVersionMatchesForm|TestProtectionFormsDocCurrent' -count=1
go test ./scan/internal/judge -run 'TestPackageEvidenceInRequest|TestSQLDiscoveryBaseline|TestCommandPredecessorRequests' -count=1
go test ./scan/cli -run 'TestArchitectureBaseline$' -count=1
go test ./scan/... ./agent/... -count=1
```

**Reference data.** The table of D-7 is the reference: the name of a row, its program and its outcome. The record of
a program without its manifest is the reference of the same program with it. The minimums are those that step 2
reads.

**Names and shapes.** The rows use at least four packages, one of them made up, two languages, four import forms,
four ways to a version and two kinds of operation. The verifier writes programs of its own
([section 12](#12-agent-implementation-prompt)).

**Left out on purpose.** No test of a judged scan: the model's answers are measured by
[D-6](#d-6--the-probes-before-the-checkpoint) and [D-8](#d-8--the-checkpoint-and-the-pass-rule). No row pins a
wrong fact of classes C to F: a test of a known defect would have to be edited by its repair. The rows pin only
that nothing is added there. No test of Python or PHP.

**Mutation checks.** Each is made once, alone, in the working tree, and restored
([proof of coverage](../../../standards/testing.md#evidence-for-readers-and-shared-decisions)).

| Taken out or changed | Must fail |
| --- | --- |
| The test of the output context | Class C, the rows `encoder-object-data`, `encoder-meta-content` and `href` |
| The test of `shadowed`; the test of `bindingReassigned` | Class F, `hidden-by-local`, `hidden-by-parameter`, `assigned-later` |
| "A member only on a default or namespace binding" | Class F, `named-member` |
| A callee that is no plain call is skipped, where it must refuse the record | Class F, `named-bind` and `call-on-result` |
| `onlyCalled` returns true | Class F, `set-config`, `add-hook`, `member-replaced`, `binding-handed-on` |
| `onlyCalled` reads the file of the call only | Class F, `set-config-other-file` |
| The test of the declared string | Class G, the three aliases, `tarball`, `git-fork`, `workspace-link` |
| The test of `overrides` and `resolutions` | Class G, those two rows |
| The first lock file that answers is taken | Class G, `two-locks-disagree` |
| The comparison of an exact declaration with the lock files | Class G, `lock-contradicts-pin` |
| The test of `exactVersion` | Class G, `range-no-lock` and `pre-release` |
| The test of the minimum; `versionLess` turned into "less or equal" | Class H |
| A package that fails is skipped, where it must refuse the record | Class I, three rows |
| The pattern of the ten element names, on the path and on the operation, each alone | Class D, the five rows of a server response |
| The test of the element name of JSX; of the value of `__html`; of `<` after the call; of an operation that is no `dangerouslySetInnerHTML`, each alone | Class D, the rows of JSX; class E |
| The condition `f.client == nil` at the new block | Class J, `browser-code` |
| An entry counts as present by its kind and span alone | Class A, `two-packages` |
| The version entry is appended without the import entry, and the reverse | Class A |
| One `minVersion` taken out of a row | Criterion 8 |

## 8. Execution sequence

**First failing test:** `TestPackageEvidenceForms`, the row `response-text` of class A.

1. **The gates and the base.** Log the answers. Run the whole suite at the base and log what is red there.
2. **The minimums.** Read the advisories of `dompurify`, `isomorphic-dompurify` and `sanitize-html` at OSV and at
   GitHub, and set each minimum as [D-3](#d-3--what-stops-a-wrong-protected) says. Read the published manifests of
   `isomorphic-dompurify`: for each release, the range that it requires of `dompurify`, and from them the minimum of
   the wrapper. Log the identifiers, the fixed releases, the list and the date. Compare with the review's reading.
   Halt if the minimum of the wrapper is above 4.7.0, or if an advisory leaves open whether it applies. Find the
   tests that pin a number of a row's text.
3. **The tests of criteria 1 to 11,** with every row of [D-7](#d-7--the-named-cases), red in the rows of classes A,
   B and the two "at minimum" rows of H.
4. **The field and the rows.**

   ```go
   // in ProtectionForm, beside mode:
   // minVersion is the lowest release of Library that Form accepts, where Form states one.
   minVersion string

   // MinVersion returns the lowest release of Library that the form accepts, and "" where
   // the form states none.
   func (p ProtectionForm) MinVersion() string { return p.minVersion }
   ```

5. **`langjs/package_evidence.go`.** Five functions, all **new**. A prototype of them was *run* on the eight samples
   and on the reviewer's 60 programs. It is no part of the repository. The table of [D-1](#d-1--the-rule), the rows
   of [D-7](#d-7--the-named-cases) and these signatures are the specification.

   ```go
   // packageEvidence returns, for the packages whose functions the values of a record pass, the
   // line that imports each and the version that the project resolves for it. It returns all of
   // them or nothing.
   func (f *flow) packageEvidence(sink analysis.Evidence, context string, deps []analysis.Dependency) []analysis.Evidence
   //   the output context is not html_text                            -> nil
   //   for each transfer of each dependency, in order:
   //     the text opens a raw-text element                            -> nil
   //     the operation is JSX, a package call was passed, text has "<" -> nil
   //     not a call whose callee starts at an import of a package      -> next transfer
   //     not a plain call, or the name is bound again                  -> nil
   //     remember the file, the name and the member
   //   no package call, the operation opens a raw-text element, or !plainPlace(sink) -> nil
   //   for each remembered binding, in the order of the first call:
   //     some scanned file that imports the package uses its binding otherwise (onlyCalled) -> nil
   //     no established version, or one below the minimum of the row   -> nil
   //     append the import declaration and the sentence of declarationEvidence

   // packageCallee reads a callee that is a name, or one member of a name. plain is false for
   // any other callee that starts at a name, such as name.bind(null) or name.a.b.
   func packageCallee(m *sourceModule, callee *sitter.Node) (name, member string, plain bool)

   // onlyCalled reports whether a file uses the binding of an import for nothing but plain
   // calls of the given members. It looks at every identifier and shorthand property of the
   // name outside the import declaration.
   func onlyCalled(m *sourceModule, name string, imp importBinding, members map[string]bool) bool

   // plainPlace reports whether markup that is handed to an element of JSX is the value itself,
   // in an element of HTML. Any operation that is not JSX is plain here: its context was read.
   func (f *flow) plainPlace(sink analysis.Evidence) bool

   // establishedVersion returns the exact version of a package for a file when everything that
   // was read agrees on it.
   func (s *moduleSet) establishedVersion(file, name string) (string, bool)
   ```

   The prototype walks every file for every record. The builder keeps the answer of `onlyCalled` for a file, a
   binding and a set of members for the scan (criterion 13).
6. **`recordXSS`.** One block after the existing lines under `protection == "unknown"`, which stay:

   ```go
   if f.client == nil {
       for _, e := range f.packageEvidence(sink, context, v.deps) {
           if !has(ctx, e) { // the same kind, span and text
               ctx = append(ctx, e)
           }
       }
   }
   ```

7. **The wire version:** the constant, the Agent's string, the schema, the four fixtures, the row of the guide.
8. **The whole suite.** For each red test: is it in the [test change alert](#test-change-alert)? Show the record
   that differs. Anything else is a halt.
9. **The mutation checks,** then criteria 13 and 14 on both builds.
10. **The probes** of [D-6](#d-6--the-probes-before-the-checkpoint), in order, with the stop at twelve. Check each probe page offline first.
11. **The checkpoint** of [D-8](#d-8--the-checkpoint-and-the-pass-rule): the judged scan of vuln-nextjs, the table,
    the headline number. Ask the lead of the initiative for the evaluator.
12. **The pages:** the guide, the learning, the architecture page, the change log here, and the state in the root
    specifications index, which is its one place. The standard gains one sentence under "Origin of the receiver", only if the pass rule held:
    "Where the scanner credits a call into a package, the request shows the import and the exact version that the
    project resolves, both or neither (measured on `gemini-decision-1`, 2026-12-28, on two records of one
    application)", with the link to the learning.
13. **The verifier,** then the draft pull request.

*Run* with the last prototype of steps 4 to 6, which had the review's readings as minimums and no wire version: on
the eight samples, 1,930 records at both ends, none lost or new, and the request digest differs for the two records
only; of the reviewer's 60 programs, 48 have the digest of the base. The tests of the
[test change alert](#test-change-alert) fail in their cases of `dynamic-dispatch` and pass at the base.

## 9. Definition of done

- [ ] The reading of section 1 is done, and the standards were looked up again for the final file list.
- [ ] Every [start gate](#start-gates) is answered, and the answers are in the run log.
- [ ] Criteria 1 to 24 hold, each with its evidence in the pull request.
- [ ] The first line of the pull request is the test change alert, with its table.
- [ ] The probe table, the checkpoint table, the headline number and the lines of the pass rule are in the pull
      request. The requests that were sent are counted, and the count is not above 200.
- [ ] Every mutation check of section 7 was made and is listed.
- [ ] The diff has the files of section 3 only, with the summary line of `tools/prsize` beside the estimate.
- [ ] The issues are filed and linked.
- [ ] A verifier that did not write the code checked every criterion. No finding is open.
- [ ] The evaluator's report is in the pull request, with totals and no content of a key.
- [ ] The review passes ended as [review passes](../../../standards/pr-process.md#review-passes-run-in-series) says.
- [ ] The root specifications index names the state. The pull request is a draft and links this page.

## 10. Open questions

**OQ-1, for the owner: an exception to your own requirement, or wait.** This is the one question that decides
whether 21 is built before the launch.

In plain words: a record becomes Protected only when the scanner's own fact says `sanitized`. For these two pages
that fact comes from a line of the catalog which says "`sanitize` of this package protects in HTML text". **Nobody
ever checked that line against the library.** Today it has no effect on these pages, because the model answers
`unknown`. With 21 the model sees the import and the version. In the trial it then answered `protected` on the one
page where that was tried alone; for the second page the probes must show it. Where it does, the unchecked line
starts to count: up to two records become Protected. On 2026-12-28 you required that nothing which can credit ships before the
report says what a Protected rests on. After 21 the report does not say it: the HTML report lists the import line
and the version among the context lines of the record, the text report shows neither, and the reason that both
print is the general sentence of today ([D-9](#d-9--what-the-report-says-after-21)). So building 21 alone is an
exception to that requirement. There are two honest options.

| | (a) Accept the exception for this first deliverable | (b) Build it together with the checked rows and the report line |
| --- | --- | --- |
| What ships | 21 alone. Up to two records become Protected on an unchecked line of the catalog, bounded by the five stops of [D-3](#d-3--what-stops-a-wrong-protected) | 21 with the contracts of the checked rows and of what a Protected rests on: the library is run at stated versions, the line is `checked`, a release outside the checked range is no longer credited, and the report says what each Protected rests on |
| What a person sees in the report | A Protected record with today's general reason. The library and its version are in the context lines of the HTML report and in the JSON | The library call, the checked versions, the import, the locked version and the limit, on the record |
| The risk | A project in a form that the stops do not know becomes Protected wrongly, and nothing in its report points at the cause. See "what stays open" below | None from an unchecked line. The risk is the size of the work |
| The cost | About two days after your answer: under a day to build, two hours to measure, two to four review passes. About 180 requests | An estimate, not a measurement: five to eight working days, for the two other contracts of [the plan's table](implementation-plan.md#the-contracts-and-their-slices). The checked rows need the check script, the reader of the inner version in five lock forms, and a change of at least ten rows of existing tests. **After the launch** |
| For the launch | Up to two more decided records on vuln-nextjs | Nothing before the launch |

**What stays open under (a), which you should know before you choose.**

- **The scanner's own fact is wrong in forms that are known today.** Two reviews found them: a configured library,
  a value in a `<textarea>` or another raw-text element, markup built around the value in JSX, an encoder in
  `<object data>` or `<meta content>`. In each the scanner says `sanitized` where the library does not protect.
  That is so today, without 21, and such a record can be Protected today if the model agrees. 21 does not repair
  these facts. It adds no evidence for them, so their requests and answers stay those of today. Each has a named
  test row and gets an issue.
- **One of them was left open in the earlier text of this page, and is closed now.** The encoder in `<object data>`
  gained the evidence, with only the model between it and Protected. The rule now adds evidence in HTML text only,
  so that form gains nothing. The price: an encoder in an ordinary quoted attribute, which is safe, gains nothing
  either.
- **What nobody can rule out:** a further form, in HTML text, in which the scanner's fact is wrong and which no
  stop knows. There the evidence would be added, and only the model's answer would stand between the record and
  Protected. No sample has such a record, so the measurement would not show it. Option (b) closes this for the
  version of the library and puts the cause into the report. It does not correct a wrong fact either.
- **Records that are findings gain the evidence too,** when a sanitized value and a raw value reach one place. That
  is intended, they cannot become Protected, and probes 10 and 11 check that such a finding is still confirmed.

*Recommendation:* (b), unless the two records matter for the comparison at the launch. The gain of (a) is two
records, and its price is an exception to a rule that you set the same day, on a change whose first review found
six faults. If you take (a), the pull request names the exception in its first paragraph, and the two other contracts follow.

**OQ-2: below the minimum, the evidence is withheld and the fact stays.** *Recommendation: accept for 21.* A
project that locks an old release of one of the three libraries, or that falls under another stop, keeps the
record of today: the fact `sanitized`, the request of today, and so, as far as today's answers show, Review. The
scanner knows the old version and does not say so in the request. The better end state is that such a record
becomes `unknown`. That changes at least ten rows of existing tests in six files and one pinned limit of the
catalog, needs its own test change approval, and is planned for the checked rows.

**OQ-3: the minimum of the wrapper is on the wrapper.** *Recommendation: accept.* For `isomorphic-dompurify` the
scanner compares the wrapper's own release with the first release that requires a `dompurify` without a published
bypass. By the review's reading of the registry and the advisories that is wrapper 3.1.0, for `dompurify` 3.3.2;
the builder confirms both. The scanner does not read which `dompurify` the lock file holds behind the wrapper. A
manifest that replaces dependencies gets no evidence at all. What remains is a setting of pnpm outside the
manifest. It has an issue, and the contract of the checked rows reads the inner version. Building that reader first is a change of the lock-file
readers in five forms, and not for the days before a launch.

**OQ-4: the request budget.** *Recommendation: approve.* Twelve probes and one judged scan of vuln-nextjs: about
180 requests to `gemini-decision-1`, and not above 200. The other seven samples are compared offline, because none
of their requests changes. Making the comparison table of all three JavaScript samples again with the model would
be about 130 requests more, and every one of them would repeat a request of the baseline.

## 11. Run log

`.zazz/ephemeral/scan-declared-facts-run-log.md`, section "21", appended and never rewritten: the standards that were
checked, the answers to the start gates and to section 10, the advisories and the list of step 2 with the minimums, the phase results with their
commands, each probe with its request digest and its answer, the count of requests that were sent, the checkpoint
table, deviations, the mutation checks, the verifier's report, the evaluator's totals, and each agent with its
model. No key, no content of an answer key. A session starts by reading this page and that section.

## 12. Agent implementation prompt

```text
You are the lead (model: Opus) for deliverable 21 of the initiative "Declared facts" in the Zazzles repository.
Use only the assigned worktree for session B. Start scan-declared-facts-21-package-evidence
from the stage commit pinned for this slice under “The contracts and their slices” in the implementation plan.
Verify pwd, the branch, git status, git worktree list and HEAD first. Follow the plan’s rechecks after a merge.
No other worktree or clone. Confirm current permissions before using a scratch copy. Commit nothing from it.

Contract: .zazz/specifications/initiatives/scan-declared-facts/21-package-evidence-in-requests.md. Read it end to
end. You have not read the proposal, and you do not need it: the contract is complete, and section 1 lists what
else to read. Required reading before any code: AGENTS.md, .zazz/standards/design-principles.md (its four
principles, its stop rule and its five questions bind this work), .zazz/standards/agent-execution.md,
.zazz/standards/decision-model-requests.md, then section 1 of the contract. Then read section "21" of .zazz/ephemeral/scan-declared-facts-run-log.md, if it exists.

1. Stop if a start gate of section 3 has no answer. Log the answers.
2. Look the file list of section 3 up in .zazz/standards/index.yaml.
3. Work through section 8 in order, test first. Tracking is the run log only.
4. The whole product change is: one new file in langjs with five functions that return evidence for all packages
   of a record or for none, one block in recordXSS that appends it in server code, one unexported field with its
   method on ProtectionForm, three values on three rows, and the wire version string. Section 8 has each as a
   skeleton, and D-1 has the five conditions. Change nothing else. Do not touch dependencyProtection,
   verifiedOutputProtection, serverJSX, applyXSSPolicy, a question, a guidance text, a lock-file reader or a
   report, and of a catalog text only a version number that the advisories correct. Add no browser code, no other
   language, no other family and no sentence about what a package does. Where you meet a wrong fact, do not
   repair it: every stop only withholds, and the fault gets an issue. If you find one more form in which a record
   with a wrong fact gains the pair, halt: do not add a stop.
5. The tests compare a program with its manifest against the same program without it. Do not write an expected
   record by hand. A record that leaves or appears, or a member other than the context and the identifiers that
   differs, in any test or scan, is a halt.
6. Existing tests: the contract lists the ones that change, in "Test change alert". Any other red test is a halt,
   unless its only difference is a pair in the context of a record whose program pins an exact version; then add
   it to the table with the record and say so in the pull request.
7. Paid calls: only gemini-decision-1; exactly the twelve probes of D-6, each sent once, in order, with no retry
   and a stop at twelve, on the pages that D-6 gives in full, each checked offline first; then one judged scan of vuln-nextjs with --judge gemini --judge-model gemini-decision-1.
   Not above 200 requests in all. The key reaches a child process through its environment only: never an
   argument, never printed, never in a file or the run log. Apply the pass rule of D-6 as it is written. Record
   every answer, passed or failed.
8. Never open an answer key, a detection guide, a file tests/expected-scanner-findings.json of a sample, or the
   folder evaluator/ of the baseline. The evaluator is a separate agent that the lead of the initiative starts.
   Give it the two records, both reports and the table; take back totals and "right" or "not right".
9. The one download is the published manifests of isomorphic-dompurify, for step 2, into a folder of its
   own outside the checkout. Run no script of the package. Commit nothing of it. Read the advisories of the three packages at OSV and
   GitHub yourself, cite each with its fixed release and the date, and compare with the review's reading in D-3.
10. Halt on any condition of section 5 and report it. Do not repair a probe that fails by changing the request.
11. Run the mutation checks of section 7 and the checks of section 9.
12. Start a verifier (model: Opus) that did not write the code, with the description "[opus] verifier 21":
    "Verify deliverable 21 of Declared facts against section 6 of its specification. Required reading:
    .zazz/standards/design-principles.md and the specification. Run the test or command of each criterion
    yourself. Write ten programs of your own, with packages, names and import forms that the tests do not use:
    two that must gain the pair, and eight in which the library does not protect or the version sentence would
    be untrue (a configured library, a place that is not HTML text, a manifest or lock file in an unusual form).
    Check in a scratch copy that each behaves as D-1 says and that its record is otherwise equal at the base and
    at the head. A FAIL of the contract, not a case to repair, is a program whose fact is sanitized or encoded,
    in which the call does not protect at that place, and which gains the pair. A program whose fact is raw or
    unknown gains the pair by design (class B of D-7) and is no fault. Take one condition out, see the
    named case fail, and restore it. Check the count of paid requests against the run log. Send no paid request
    and open no answer key. Change nothing in the checkout. Return PASS or FAIL for each criterion with
    evidence." It is the only agent you start. Pass its model explicitly, and list it with its model in the run
    log and in your report. If you start any other agent, the same holds: an explicit model, the model in
    brackets at the start of its description, design-principles.md named as required reading, and no checkout of
    its own.
13. Ask the lead of the initiative to file the issues of D-2 and of the override limit, and link them.
14. Open a draft pull request against stage. Title:
    "[PARSE+ANALYSIS+AGENT+DOC] Declared facts 21: show the import and the version of a package to the decision
    model". The first line of the body is the test change alert with its table. Then the exception that the owner
    accepted with OQ-1, in one paragraph, and the sentence that the new build refuses the judged manifests of the
    baseline of 2026-12-28. Then: the headline number
    (records decided against Review, before and after, for vuln-nextjs and for all eight samples), the probe
    table, the checkpoint table with the lines of the pass rule, the evidence for each criterion, the mutation
    list, the count of requests that were sent, and the pr-size block. The two to four independent review passes
    (model: Opus; Fable if a second pass finds one more form) are started by the lead of the initiative, not by
    you.
```

## 13. Implementation and review change log

**2026-12-28, written** (model: Fable, spec writer G, on the lead's instruction; no subagent). Before approval and
before any build. Written from the record of the trial, from the code at `75f739b9a` and from a prototype that was
run offline on the eight samples. No paid request was sent for this page.

| What the writing found | Where it is |
| --- | --- |
| The scanner attaches the import lines of a path only when the protection is `unknown` | [Section 0](#0-capability), [D-1](#d-1--the-rule) |
| Both evidence forms exist, so no field of a request is new | D-1 |
| With the rule as written, two of 1,930 records change. With the import always shown, five would | [D-2](#d-2--the-scope-of-the-first-deliverable), [the five questions](#the-five-questions) |
| A change of the fact below a minimum would change at least ten rows of existing tests | [D-3](#d-3--what-stops-a-wrong-protected), OQ-2 |
| A record that gains evidence gets a new ID | [D-5](#d-5--the-wire-version) |
| Three existing tests pin a hash, a request digest or a golden entry of two fixtures that pin `escape-html` | [Test change alert](#test-change-alert) |
| Both sample pages call themselves safe in visible text | Probe 3 of [D-6](#d-6--the-probes-before-the-checkpoint) |

**2026-12-28, the independent review of the contract and its prototype** (reviewer model: Opus; corrected by the
author, model: Fable, on the lead's instruction; no subagent). Before approval and before any build. Verdict of the
review: "not ready to build unattended; ready after C21-01 to C21-06 and an owner answer to OQ-1". Each finding was
first reproduced with the review's programs on the base and on the first prototype, then answered, and all 60
programs, the twins and the eight samples were run again on the second prototype. No paid request was sent.

| Finding | Verified | Answer, and the offline proof |
| --- | --- | --- |
| C21-01 · "In a script string, a style or an attribute the fact is `unknown`" is false for server JSX | Yes: cases 72, 74, 76, 77 and 78 are `sanitized` and gained the pair; so did the raw-text wrappers 10, 11, 12, 14, 19b, 73 and 75 | Stop 5 and condition 5 of [D-1](#d-1--the-rule). All twelve have the digest of the base. The wrong context is not corrected: an issue |
| C21-02 · A configured binding gains the pair, and the configuring line is not in the request | Yes: 01, 02, 03, 05, 79 | Condition 2: a binding that is used for anything but the call gets nothing, in every scanned file that imports the package. All five: the base. The limit across files is stated |
| C21-03 · With two packages the second version is dropped | Yes: 50, 52, 53, 54 | An entry is present by kind, span and text. All four show every version |
| C21-04 · The minimum 3.2.4 is stale | Taken on the review's reading of the advisories; not read again here | The minimums come from advisories that the builder reads and cites. The review's readings are in [D-3](#d-3--what-stops-a-wrong-protected), to confirm. A stale number of a catalog text is corrected |
| C21-05 · The version sentence can be untrue | Yes: 30, 33, 34, 37 | `establishedVersion`, [D-4](#d-4--which-version-is-read). All four, and 38 and 39: the base |
| C21-06 · "Below the minimum, today's bytes" fails beside a current package | Yes: 51 | All or none for each record. 51: the base |
| C21-07 · No probe for a finding that gains the pair | Yes: 19d, 24 | Probes 12 and 13, twin T-15, criterion 11 |
| C21-08 · What the reports show | Taken from the review's run | [D-9](#d-9--what-the-report-says-after-21), criterion 18 |
| C21-09 · The baseline manifests become unreadable | Yes, by the reader's rule | [D-5](#d-5--the-wire-version), criterion 12 |

| Section | Change |
| --- | --- |
| Header, 10 | Not built before OQ-1. OQ-1 is the choice between an exception and building with 23 and 24, with the cost of each, and the recommendation is now (b). The plan renumbered accordingly |
| 2 | Invariant 2 is "all or none for each record"; invariant 3 asks that the sentence is true; invariant 8 is new |
| D-1 | Three conditions became five, each with what it refuses |
| D-2 | The review's count of what the scope can reach; Python as the next candidate; the wrong facts as work of their own |
| D-3 | Three stops became five. The false statement on JSX is corrected. The minimums come from advisories |
| D-4 | An exact version must also be established |
| D-6 | Fourteen probes in place of twelve: the weak page is one request, and three are new. The budget is about 182 |
| D-7 | Sixteen twins, with the review's programs by number |
| 6, 7, 8 | 24 criteria in place of 19; the tests and the mutation table follow the five conditions; five functions |
| Out of the scope | Unchanged: server-side XSS records of JavaScript and TypeScript |

**After the correction, on the eight samples:** 1,930 records at both ends, none lost or new, and exactly the two
records of vuln-nextjs get another request.

**2026-12-28, review pass 1 of the pull request of the plan and the contracts** (reviewer model: Opus; corrected by
the author, model: Fable, on the lead's instruction; no subagent). Before approval and before any build. The
numbers of twins, probes and programs in the two entries above are those of their day.

| Finding | Verified | Answer |
| --- | --- | --- |
| P1-Spec-6 · Acceptance needed the reviewer's 60 programs and the trial's weak page, which were working files outside the repository | Yes | [D-7](#d-7--the-named-cases) names 93 rows by class, each with its program and its outcome, for one test that the build adds: `TestPackageEvidenceForms`. Criterion 15 no longer runs outside programs. [D-6](#d-6--the-probes-before-the-checkpoint) gives each probe page in full. The header says that no file outside the repository is needed |
| P1-Spec-7 · A weak form had to gain the evidence and was also a halt; OQ-1 did not say so | Yes | In the safe direction: evidence is added in HTML text only (condition 5, stop 4), so an encoder in `<object data>` or `<meta content>` gains nothing. *Run* on a third prototype: of the reviewer's 60 programs 12 gain evidence, and on the eight samples still exactly the two records. Halt 9 and the verifier's brief name the fault exactly, and say that class B gains the pair by design. OQ-1 has "what stays open" |
| P1-Std-4 · Workflow state inside the contract | Yes | The header says what the page is. The state is in the index |
| P1-Spec-4 · The number | Yes | Other contracts are cited by name. This page keeps 21 |

| Section | Change |
| --- | --- |
| Header, 1 | No state, no scratch folders, no numbers of other contracts |
| D-1, D-3 | Condition 5 and stop 4: HTML text only |
| D-6 | Twelve probes in place of fourteen: two fell away with the new condition. Five probe pages in full, with an offline check before a request. About 180 requests |
| D-7 | "The named cases" in place of "the weak twins" |
| 5, 6, 7, 12 | Halt 9; criteria 1 to 7, 9 to 11 and 15; one test with the named rows; the verifier's brief |
| 10 | OQ-1: what stays open under option (a) |

**2026-12-28, review pass 2 of the same pull request** (reviewer model: Opus; corrected by the author, model: Fable,
on the lead's instruction; no subagent).

| Finding | Answer |
| --- | --- |
| P2-Spec-2 · The trial was said to show more than it measured | [Section 0](#0-capability) has the six requests with their figures, and what was not tested: the import and versions alone ran on one page |
| P2-Spec-3 · Two budgets | This page is the authority: 12 probes, about 180 requests, not above 200 |
| P2-Spec-6 · Leftovers | The first failing test is `TestPackageEvidenceForms`; [D-5](#d-5--the-wire-version) names the criteria that hold its proof; "the last prototype" where the rule of today was run; the table of changes for the plan is gone, because the plan owns them |

**2026-12-28, review pass 3 of the same pull request** (reviewer model: Opus; corrected by the fixer of the round,
model: Fable, on the lead's instruction; no subagent). No decision, criterion or test changes.

| Finding | Answer |
| --- | --- |
| P2-Spec-5 · A class of its own | [D-8](#d-8--the-checkpoint-and-the-pass-rule) uses the class of contract 09, "the request shows evidence" |
| P2-Spec-6 · "The second prototype" | [D-10](#d-10--the-launch) says "the last prototype" |
| P3-Spec-1 · Whether 21 waits for contract 09 | Section 1 and D-8 link to the one rule of the plan |
| P3-Spec-2 · Sentences about other documents | Removed: what the plan had to change, the state and the numbers of other contracts, and the totals of the fresh run, which are linked. [Section 0](#the-trial-of-2026-12-28) is the one record of the trial, and the plan links to it |

**2026-12-29, review pass 4 of the same pull request, the last** (reviewer model: Opus; corrected by the fixer of the
round, model: Fable, on the lead's instruction; the owner authorized the edits). No decision, criterion or test
changes.

| Finding | Answer |
| --- | --- |
| P4-Spec-2 · The builder was told to write the state in `index.md` and in the plan | [Section 3](#3-scope), step 12 of [section 8](#8-execution-sequence) and [the definition of done](#9-definition-of-done) name the root specifications index, which is the one place for the state and is now in scope |

### 2026-12-30 23:24 UTC — Start independent work from stage

**Source.** The owner’s [two-session decision](implementation-plan.md#two-sessions-after-track-1)
and [review of #1015](https://github.com/zazzcode/zazzles/pull/1015#issuecomment-8237905599).

**Changed sections.** Updated the header and sections 3, 5, 6 and 12. Refreshed the links to
the wire version table in sections 1 and 4 so both point to its current heading.

**Rationale.** The original planning branch predates the reader changes already on stage.

**Summary.** Use the checkout assigned to session B and the stage commit recorded for this slice.
Target `stage` with the independent PR. The prerequisites and expected results stay the same.

**Verification impact.** Check the checkout, base and PR target together. Repeat affected
comparisons after either session merges a change.
