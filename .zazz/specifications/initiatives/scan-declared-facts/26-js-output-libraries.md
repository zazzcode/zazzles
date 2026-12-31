# Declared facts 26 — The output libraries and template engines of the JavaScript reader, as rows

**State:** in [the specification history](../../index.md#declared-facts). A track 1 contract: it changes no finding.

**These names credit, and this slice does not check them.** An output library's name leads to an XSS record that
says `encoded` or `sanitized`. This slice moves such names as they are. Every row is unverified: no row was compared
with its package, and the reader binds a call to an import as it does today. **Moving a name does not make its credit
checked.** No credit is added and none is lost. The owner's
[rule on crediting](implementation-plan.md#the-rule-on-crediting), a checked row with a proven origin, applies when a
later contract checks a row.

**Worktree / branch:** `scan-app-iteration` · `scan-declared-facts-26-js-output-libraries` (*new*)
**Initiative:** [Declared facts](index.md), item T1-3 of [track 1](implementation-plan.md#track-1--the-roadmap)
**Milestone:** none assigned
**Deliverable:** new tables and constants in `scan/internal/analysispacks/declared_facts_javascript.go`
([D-5](#d-5--the-rows)). The reader of JavaScript and TypeScript asks them at the places
([D-1](#d-1--the-46-literals-and-what-replaces-each)) where it quoted the name of an output library, of a template
engine or of one of their members. The packages that the protection-form catalog names stay rows of the catalog, which
is their source ([invariant 4](#2-invariants)), and the reader asks for them through a table. Scan output is
byte-identical
**Project Owner / Deliverable Owner:** the project owner
**Delivery topology:** one branch, one pull request, stacked on the second slice
**Base of the pull request:** `scan-declared-facts-22-js-module-operations` (pull request #904, ready for review).
The branch of this slice is cut from `origin/scan-declared-facts-22-js-module-operations`, at `90430e20d` or later.
**If #904 is merged before the build starts, the branch is cut from `origin/stage`** and the pull request has the
base `stage`. Nothing else on this page changes: start gate 4 compares the code either way. On 2026-12-29
`origin/stage` holds the plan and the contracts 09, 20 and 21. Contract 22 and the plan's section on the analyzer
are on the branch of #904 only, so the links of this page to them resolve on the base of this slice
**Integration branch:** `stage` · **Merge policy:** human review; agents push the feature branch only
**Drafted:** 2026-12-29 (model: Fable), from the code and from a prototype that was built and run for this page
**Run log:** `.zazz/ephemeral/scan-declared-facts-run-log.md`, section "26" · **Tracking:** the run log only
**Implementation:** one lead (Opus). It needs no subagent but the verifier
**Review:** Opus, in two to four passes on the draft pull request. Fable if a second pass finds one more form of one
problem ([models for each role](../../../standards/project-preferences.md#models-for-each-role))

**The number.** This slice is 26 in
[the plan's table of contracts](implementation-plan.md#the-contracts-and-their-slices). That table is the record of
the number, the branch and the base of every contract.

[0 Capability](#0-capability) · [1 Reading](#1-required-reading) · [2 Invariants](#2-invariants) · [3 Scope](#3-scope) ·
[4 Decisions](#4-decisions): [literals](#d-1--the-46-literals-and-what-replaces-each) ·
[first test](#d-2--the-test-that-is-green-on-the-base-first) · [catalog](#d-3--the-catalog-stays-the-source-of-its-six-names) ·
[shared code](#d-4--what-the-shared-code-gains) · [rows](#d-5--the-rows) · [reader](#d-6--how-the-reader-asks) ·
[names test](#d-7--the-names-test-and-the-name-of-a-package) · [cost](#d-8--the-count-and-the-cost-of-a-lookup) ·
[proof](#d-9--the-proof-that-nothing-moved-and-that-no-credit-changed) · [what stays](#d-10--what-stays-in-the-reader-named) ·
[conditionals](#language-specific-conditionals) · [five questions](#the-five-questions) ·
[5 Rules](#5-agent-implementation-rules) · [6 Acceptance](#6-acceptance-criteria) · [7 Tests](#7-test-strategy) ·
[8 Sequence](#8-execution-sequence) · [9 Done](#9-definition-of-done) · [10 Open questions](#10-open-questions) ·
[11 Run log](#11-run-log) · [12 Prompt](#12-agent-implementation-prompt) ·
[13 Changes](#13-implementation-and-review-change-log)

**How statements are marked.** *Code*: read on 2026-12-29 in an export of the second slice's branch at `90430e20d`;
`scan/internal/langjs` was last changed at `d94f67e56`, `scan/internal/analysispacks` and `scan/cli` at `c591b7c85`.
*Run*: run for this contract on 2026-12-29 in that export, outside the checkout. *Prototype*: the change of
[section 8](#8-execution-sequence), built in a second export and run. *New*: a name that this deliverable creates;
a search finds none in `scan/` today.

**The prototype** is in a scratch folder outside the repository and may be gone when this is built. The lead names
the folder to the implementer. This page is complete without it.

- `prototype.diff`: every hand-written file of the change against the export with the first test.
- `output_library_call_shapes_test.go` and `output-library-call-shapes.golden.txt`: the first test and its golden file.
- `out/`: the output of each run of [D-9](#d-9--the-proof-that-nothing-moved-and-that-no-credit-changed).

Where a file of the prototype and this page differ, this page holds.

## 0. Capability

### Why we need this

The owner, 2026-12-28: "I also do not want any library or function names hard coded", and "the idea was to
centralize 'names' for functions and libraries in the Go data structure instead of scattered through the code".
The first two slices moved names that only add a record. This slice is the first whose names decide what a record
says about a protection.

`scan/internal/langjs` knows what an output library and a template engine do at these kinds of place (*code*):

- which package encodes or sanitizes a value for a page, and which only makes markup;
- which package's declared version is asked for a published bypass;
- which class of Handlebars holds markup that an escaping page does not escape;
- which engine compiles the source of a template, once for a record of the family `code` and once, with another list
  of members, for the page that the compiled template gives;
- which engine Express may be given for the pages of an extension.

A person who asks "which sanitizers does the scanner credit?" finds the packages in the protection-form catalog,
`marked` in an `if` of `xss_protection.go`, `sanitize-html` again in the reader, and the engines in lists that differ.

### What changes

| Today | After this slice |
| --- | --- |
| `xssLibraryForms` in `xss_protection.go` builds a map from the catalog when the package starts. `marked` is an `if` beside it | `NodeOutputLibraries` (*new*) holds all of them as rows. Those of the catalog are taken from it, as today. The row of `marked` is written in the rows file |
| `sanitize-html` and `marked` are quoted again as the package whose version is asked, in `dependencyProtection` and in `sanitizerAdvisories`, and `sanitize-html` once more in `htmlSanitizerCall` | The constants `NodeMarked` and `NodeSanitizeHTML` (*new*), each held to its row by a test |
| `handlebarsSafeString` compares with `SafeString`, `handlebars` and `hbs` | `NodeUnescapedMarkups` (*new*): the module, and the names of the class after the binding |
| `jsTemplateEngines` in `code_redirect.go` holds the engines, and `templateEngineCall` names `lodash.template` again | `NodeTemplateEngines` (*new*), of the category `code` |
| `templateCall` in `xss_template_flow.go` compares with `pug`, `ejs` and `handlebars`, and with `compile` and `render` | `NodePageCompilers` (*new*) |
| `verifiedTemplateEngine` in `xss_templates.go` compares with modules, members and extensions | `NodeViewEngines` (*new*): the module, its extension and what of it is the engine |

**A scan gives the same bytes.** No record, protection, reason, gap, status or text differs.

### What it gives up, said plainly

- **No row is checked, and some rows lead to a credit** ([D-5](#d-5--the-rows) counts them). A call that a row of
  `NodeOutputLibraries` other than `marked` names can make a path `encoded` or `sanitized`. A row of `NodeViewEngines`
  lets the reader read a page itself, and an escaped field of that page is then `encoded`. Both rest on an import and a
  spelling, as before this slice. The rows are the list of what still rests on a spelling: that is what track 1 is for.
- **Where today's reading is odd, it stays odd.** [D-2](#d-2--the-test-that-is-green-on-the-base-first) pins what the
  reader does, not what a package does. [Section 10](#10-open-questions) lists such readings in two groups: those that
  can give a wrong Protected today, and those that cannot. This slice repairs none and makes none worse.
- **The rows of the catalog are not written in the rows file.** The catalog is the source of their names, with the one
  exception of [invariant 4](#2-invariants), and `NodeOutputLibraries` reads it. [OQ-1](#10-open-questions) asks the
  owner whether that is the layout that the owner wants.
- **Some places keep a word that is now the name of a row,** each with one line in the file of other meanings.
  [D-7](#d-7--the-names-test-and-the-name-of-a-package) gives the lines and what each word means there.
- **The names test does not see a member name that is the value of a row,** such as `SafeString` or `renderFile`. It
  looks for the names of rows. A reader that quotes such a member again passes.
- **Not every name of an output library or an engine leaves.** [D-10](#d-10--what-stays-in-the-reader-named) names
  what stays, with the reason for each.
- **No finding improves.** That is the
  [stated expectation](implementation-plan.md#the-approach-centralize-first-tighten-second) for track 1.

## 1. Required reading

- [AGENTS.md](../../../../AGENTS.md), then [design principles](../../../standards/design-principles.md). **Required
  reading for the implementer, the reviewers and every agent they start.** Then
  [agent execution](../../../standards/agent-execution.md).
- [Contract 20](20-python-command-calls.md) and [contract 22](22-js-module-operations.md), each end to end with its
  change log. This page builds on their code and uses their words: the row, the rows file, the names test with rule A
  and rule B, the file of other meanings, the counted words.
- The plan: [the approach](implementation-plan.md#the-approach-centralize-first-tighten-second),
  [shared design](implementation-plan.md#shared-design), [the roadmap](implementation-plan.md#track-1--the-roadmap),
  [the rule on crediting](implementation-plan.md#the-rule-on-crediting),
  [what a Protected rests on](implementation-plan.md#what-a-protected-rests-on) and
  [verification](implementation-plan.md#verification-and-review). Where the plan differs from this page, this page
  holds, and [section 10](#10-open-questions) lists the differences.
- Standards: [the general rule first](../../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first),
  [code structure](../../../standards/code-structure.md), [testing](../../../standards/testing.md#protect-existing-tests-during-a-repair),
  [scan design](../../../standards/scan-design.md#one-rule-for-every-language),
  [pull request process](../../../standards/pr-process.md) and [sizes](../../../standards/pr-slices.md). Look the
  final file list up in `.zazz/standards/index.yaml`.
- Code (*code*):

| What | Where |
| --- | --- |
| The shared types, and the tables of the first two slices | `scan/internal/analysispacks/declared_facts.go`, `declared_facts_python.go`, `declared_facts_javascript.go`, `declared_facts_test.go` |
| The names test | `scan/cli/reader_names_test.go`, `reader_names_collector_test.go`, `testdata/reader-names-other-meanings.txt` |
| The protection-form catalog | `ProtectionForm`, `protectionForms` and `ProtectionCatalogDigest` in `scan/internal/analysispacks/protection_forms.go`; the rows in `protection_forms_xss.go` |
| The output libraries in the reader | `verifiedOutputProtection`, `xssLibraryForms`, `dependencyProtection` and `handlebarsSafeString` in `scan/internal/langjs/xss_protection.go`; `sanitizerAdvisories` and `bypassAdvisory` in `xss_versions.go`; `htmlSanitizerCall` in `code_stored_links.go` |
| The engines in the reader | `jsTemplateEngines` and `templateEngineCall` in `code_redirect.go`; `libraryObject` and `templateCall` in `xss_template_flow.go`; `renderTemplate` and `verifiedTemplateEngine` in `xss_templates.go` |
| Tests that call these functions, and are not edited | `testXSSModuleBijection` and `probeOutputProtection` in `scan/internal/langjs/protection_catalog_bijection_test.go`; `TestAdvisoryRangesAreHalfOpen` in `xss_hardening_test.go` |
| The families | `Families` in `scan/internal/analysispacks/families.go` |
| Test helpers that the new test uses | `writeTree` in `command_test.go`, the flag `update` in `parse_test.go`, both in `scan/internal/langjs`; and, since review pass 1, `skipUnderRace` in `race_skip_test.go` there |
| The two proofs of equal output | `TestArchitectureBaseline` in `scan/cli/architecture_baseline_test.go`; `TestCompareApplications` in `scan/cli/compare_applications_test.go` |

## 2. Invariants

1. **Scan output is byte-identical.** For any scanned tree the report of the head equals the report of the base.
2. **No credit is added or lost.** Every XSS record has the same place, protection, reason, protection of each path
   and status as on the base.
3. **No row is called checked.** No field, comment, test or sentence of the pull request says that a row was compared
   with its package.
4. **Each name has one source.** In the product code of `scan/`, the name of a package of the catalog is a string
   literal of its own in `protection_forms_xss.go` only. **The one exception is `sanitize-html`:** the rows file has it
   once more, as the constant `NodeSanitizeHTML`, which `TestNodeOutputPackageNames` holds to its row. Longer texts can
   contain a name, as the saved reason of `ineffective` does. No file `protection_forms*.go` is in the diff.
5. **No name of a row is quoted in the reader of its language,** but at the places that the file of other meanings
   lists with their meaning.
6. **A lookup is one map read and allocates nothing.** A reader goes through no interface and no registry.
7. **The first test is not edited, but for one line.** The golden file is the same bytes in the commit that adds it and
   at the head. `TestOutputLibraryCallShapes` gains `skipUnderRace(t)` as its first statement and nothing else. That is
   the lead's decision of 2026-12-29 ([the change log](#13-implementation-and-review-change-log) has the reason).
8. **No existing test, fixture or golden file changes,** but for the files that [criterion 13](#6-acceptance-criteria)
   lists. Those of them that concern `skipUnderRace` rest on the same decision of the lead. The files of the names test
   do not change.
9. **`analysispacks` imports no reader.** Each reader asks only the tables of its own language.
10. **`Get` keeps its meaning,** `Table` gains no method, and `declare` does not change.
11. **A row is never needed to find a weakness.** This slice adds no detection and removes none.

## 3. Scope

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary checks |
| --- | --- | --- | ---: | --- | --- |
| 26 | `scan-declared-facts-26-js-output-libraries` | `scan-declared-facts-22-js-module-operations`, or `stage` once #904 is merged | See [criterion 19](#6-acceptance-criteria) | [Start gates](#start-gates) | Criteria 2, 9, 10 and 13 of [section 6](#6-acceptance-criteria) |

| File | State | Why |
| --- | --- | --- |
| `scan/internal/langjs/output_library_call_shapes_test.go` | New | `TestOutputLibraryCallShapes` ([D-2](#d-2--the-test-that-is-green-on-the-base-first)) |
| `scan/internal/langjs/testdata/output-library-call-shapes.golden.txt` | New, a fixture, made by the test on the base | What the reader does today |
| `scan/internal/analysispacks/declared_facts_javascript.go` | Modified | The constants, types and tables ([D-5](#d-5--the-rows)) |
| `scan/internal/analysispacks/declared_facts_javascript_output_test.go` | New | The table against the catalog, the names of the constants, the allocation test, the benchmarks ([D-8](#d-8--the-count-and-the-cost-of-a-lookup)) |
| `scan/internal/analysispacks/declared_facts.go` | Modified | `TagXSS` and `TagCode` ([D-4](#d-4--what-the-shared-code-gains)) |
| `scan/internal/analysispacks/declared_facts_test.go` | Modified, an existing test | New lines in the count of `TestDeclaredFactsCount` ([D-8](#d-8--the-count-and-the-cost-of-a-lookup)) |
| `scan/internal/langjs/xss_protection.go`, `xss_versions.go`, `code_stored_links.go`, `code_redirect.go`, `xss_template_flow.go`, `xss_templates.go` | Modified | Each asks a table or a constant where it quoted a name ([D-6](#d-6--how-the-reader-asks)) |
| `scan/internal/langjs/node_module_call_shapes_test.go`, `race_skip_test.go` | Modified, existing tests | [criterion 13](#6-acceptance-criteria) says what changes |
| `scan/cli/testdata/reader-names-other-meanings.txt` | Modified, a fixture | New lines ([D-7](#d-7--the-names-test-and-the-name-of-a-package)) |
| This page, `index.md`, `implementation-plan.md`, `.zazz/specifications/index.md` | New and modified | The contract, its link and row, its state in the root index only, and what [section 10](#10-open-questions) asks of the plan |

**Strict scope.** Product code changes only in the files of the table above. Nothing under `scan/internal/analysis`,
`judge`, `report`, `pipeline`, `parse`, `langpy`, `langphp` or `langjava` changes. No file `protection_forms*.go`
changes. No standard changes: the names test keeps its rule, so
[its passage](../../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first) stays true.

**Out of scope.** Each stays as it is today.

- Any change of a binding: `verifiedOutputProtection`, `libraryObject`, `templateEngineCall` and
  `verifiedTemplateEngine` decide as today which call is which member of which module.
- Any check of a row against its package, any field for the status of a row, any saved field, report line,
  generated page or lock-file reader. Those are [contracts 23 and 24](implementation-plan.md#the-contracts-and-their-slices).
- A move of names out of the catalog, and any change of the catalog
  ([D-3](#d-3--the-catalog-stays-the-source-of-its-six-names)).
- The list `sanitizerAdvisories` with its identifiers and version ranges. Only its names become constants.
- Every other table of `langjs`, and every name of [D-10](#d-10--what-stays-in-the-reader-named).
- A repair of one of the odd readings of [section 10](#10-open-questions). Each is a change of behavior.
- A change of the names test, a second lookup method, a key of two parts.
- Any sentence of a standard, and any page under `docs/`.

### Start gates

1. This contract passed its review, and the lead settled for the build that [OQ-1 to OQ-3](#10-open-questions) are
   taken as recommended. The owner authorized on 2026-12-28 that each next slice is built unattended on the
   recommended answers of its contract, as a draft pull request. The owner answers the questions in the review of
   that pull request. **The build does not wait for the owner.**
2. The review passes of the second slice are done and their findings resolved.
3. The lead names the folder `<SAMPLES>` with the eight samples of
   [contract 09](09-findings-baseline.md#d-2--the-sample-set), one folder for each. **An entry of that folder can be a link,
   and a linked folder as the root of a scan with the binary gives an empty report,** on which every comparison is
   equal. `TestCompareApplications` follows a link itself. The commands of
   [D-9](#d-9--the-proof-that-nothing-moved-and-that-no-credit-changed) that run a binary resolve it with
   `cd "<SAMPLES>/$app" && pwd -P`, and criterion 10 fails on a report without records.
4. The code under `scan/` on the base equals `90430e20d`: `git diff --quiet 90430e20d <base> -- scan`. If it does
   not, list the files that differ. If a file of `scan/internal/langjs` or a file `protection_forms*.go` differs, do
   [step 1](#8-execution-sequence), then stop and tell the lead which lines of the golden file differ from the hash of
   [D-2](#d-2--the-test-that-is-green-on-the-base-first), and run the search of
   [D-1](#d-1--the-46-literals-and-what-replaces-each) again. If only other files differ, go on: tell the lead in the
   report, and expect other line numbers in D-1 and other counts in
   [D-7](#d-7--the-names-test-and-the-name-of-a-package) for the packages that changed.

## 4. Decisions

### D-1 · The 46 literals, and what replaces each

Searched for each module name and for each member name, quoted, in every Go file under `scan/internal/langjs`,
`scan/internal/parse` and `scan/internal/analysispacks`; for each name inside a longer literal and inside a pattern; and
for every use of the functions and tables that read them (*code*). The collector of the names test made the same search
on the prototype and found no other place. Line numbers are of `d94f67e56`.

| # | File and line | Literal | How it is matched today | After |
| ---: | --- | --- | --- | --- |
| 1 to 7 | `code_redirect.go:477` and `478` | The keys of `jsTemplateEngines`: `ejs`, `handlebars`, `pug`, `nunjucks`, `lodash`, `underscore`, `lodash.template` | The whole module name of the import that binds the root of the callee (line 488) | The keys of `NodeTemplateEngines`. `Get` at that place |
| 8 to 16 | The same lines | The member names in the values: `render` twice, `compile` three times, `renderString`, `template` twice, `default` | The member after a default or namespace import, or the imported name of a named import (lines 491 and 493) | `Methods` of the row |
| 17 | `code_redirect.go:495` | `lodash.template` | The whole module name, where the binding itself is called | `Itself` of the row |
| 18 | `code_redirect.go:496` | `lodash.template` | No match: the name of the operation that the record shows | `imp.module`, which is that text at that place |
| 19 | `code_stored_links.go:211` | `sanitize-html` | The whole module name of an import that a helper of a setter calls by a bare name | The constant `NodeSanitizeHTML` |
| 20 | `xss_protection.go:88` | `marked` | No match: the package whose declared version is asked, after the mode `markdown` | The constant `NodeMarked` |
| 21 | `xss_protection.go:94` | `sanitize-html` | No match: the same, after the mode `sanitize_html` | The constant `NodeSanitizeHTML` |
| 22 | `xss_protection.go:195` | `marked` | The whole module name of the import | A key of `NodeOutputLibraries`, the one row that is written in the rows file |
| 23 | `xss_protection.go:197` | `parse` | The member, or the imported name | `Methods` of that row |
| 24 | `xss_protection.go:260` | `SafeString` | The last name of the constructor of a `new` expression | `Class` of the row of `NodeUnescapedMarkups` |
| 25 to 27 | `xss_protection.go:264` | `handlebars`, `hbs`, and `handlebars` as the member between | The module name, with the number of names after the binding | The two keys of `NodeUnescapedMarkups`, and `Class` |
| 28 to 30 | `xss_template_flow.go:155` | `pug`, `ejs`, `handlebars` | The whole module name that `libraryObject` returns: a second way of proving a module | The keys of `NodePageCompilers` |
| 31, 32 | The same line | `compile`, `render` | The member. `handlebars.render` counts here, and not in `jsTemplateEngines` | `Methods` of the row |
| 33 to 37 | `xss_templates.go:463` | `ejs` as an extension, then `ejs-locals`, `ejs`, `__express`, `renderFile` | The extension of the page, the module name, and the member that is given to `app.engine` | `Extension`, `Itself` and `Methods` of the rows of `NodeViewEngines` |
| 38 to 43 | `xss_templates.go:464` | `hbs` as an extension, `hbs`, `__express`; `pug` as an extension, `pug`, `renderFile` | The same | The same |
| 44 to 46 | `xss_versions.go:15` to `17` | `marked`, and `sanitize-html` twice | Compared with the library that `bypassAdvisory` is asked for | The two constants |

- **Of the packages of the catalog, the reader quotes `sanitize-html` only,** at the literals 19, 21, 45 and 46.
  `escape-html`, `he`, `entities`, `dompurify` and `isomorphic-dompurify` are quoted in no file of `langjs` or `parse`
  that is no test. `xssLibraryForms` at `xss_protection.go:217` to `225` is no list of names: it builds a map from the
  catalog. [D-3](#d-3--the-catalog-stays-the-source-of-its-six-names) says where it goes.
- **No name is matched by a part of its spelling** at these places. `pollution_lodash.go` cuts the prefixes `lodash/`
  and `lodash.` from a module name, for another family ([D-10](#d-10--what-stays-in-the-reader-named)).
- **The tables have no other reader.** Test files call `verifiedOutputProtection` and read `sanitizerAdvisories`
  ([section 1](#1-required-reading)). Both keep their name and their form, so neither test is edited.
  `protection_forms.go` names `langjs.verifiedOutputProtection` as the recognizer of those rows, and that stays true.
- **What quotes a row name after the move** is listed in [D-7](#d-7--the-names-test-and-the-name-of-a-package).
  `analysispacks/code_redirect.go` names the engines in the text of an operation contract, and the catalog names the
  packages in its repair texts. They are no reader.
- **Tests of `scan/internal/langjs` quote the names many times.** Tests are not part of a reader, and none is edited.
- **The search that proves it,** attached to the pull request with its output. It uses `grep`, which every shell
  has. A line that is a comment is left out. On the base it prints 32 lines: 16 with the literals of this table and
  the 16 that stay. At the head it must print exactly those 16 (*run*, *prototype*):

```bash
for n in marked sanitize-html escape-html he entities dompurify isomorphic-dompurify handlebars hbs ejs ejs-locals pug \
  nunjucks lodash underscore lodash.template SafeString __express renderFile renderString; do
  grep -rn -F --include='*.go' --exclude='*_test.go' "\"$n\"" scan/internal/langjs scan/internal/parse
done | grep -v -E '^[^:]+:[0-9]+:[[:space:]]*//' | sort -u
```

The 16 lines that stay are `path_render.go:72`, `89` and `95`; `pollution_lodash.go:118`, `124`, `178` and `214`;
`template_tags.go:60`, `61`, `63`, `74` and `85`; and four lines of `xss_templates.go`, which are `260`, `295`,
`332` and `334` on the base and one line lower at the head. The search finds a name as a whole literal. It does not
search for `parse`, `render`, `compile`, `template` and `default`, which are ordinary words of the reader: the diff
of [D-6](#d-6--how-the-reader-asks) shows those eleven literals.

### D-2 · The test that is green on the base first

**Why it comes first.** The fixtures and the samples run almost none of the code that this slice replaces (*run*,
counted in the sources of the JavaScript samples and in the fixtures under `scan/internal/langjs/testdata` and
`scan/cli/testdata`):

| Name | Fixtures | Juice Shop, vuln-nextjs, oss-oopssec-store |
| --- | --- | --- |
| `sanitize-html` | No | Juice Shop, two imports |
| `isomorphic-dompurify` | No | vuln-nextjs, two imports |
| `escape-html` | Two projects | No |
| `pug`, by `pug.compile` | No | Juice Shop, two files |
| `marked`, `he`, `entities`, `dompurify`, `handlebars`, `hbs`, `ejs`, `ejs-locals`, `nunjucks`, `lodash` as an engine, `underscore`, `lodash.template`, `SafeString`, an engine given to `app.engine` | **No** | **No** |

So an equal output on the fixtures and the samples would pass a wrong row for most of the names.
`TestOutputLibraryCallShapes` (*new*) runs the replaced code for every name, and it is written and green before any
product code changes. The tests of `langjs` cover some of these names too, each with a few forms.

**What it does.** It writes 2,718 small projects, reads each with `Analyze`, and writes each report as lines that it
compares with a golden file. It runs for 10 to 30 seconds on one computer.

| Part | Projects | What it tells apart |
| --- | ---: | --- |
| 1 · An output library: every way of binding | 12 modules × 13 ways | `require` and `import`; a default, a namespace and a named import; a destructured and a renamed member; `var`; TypeScript; a member of a member; a binding that is assigned again, shadowed or missing. Each with 7 members and the call of the binding itself. 5 of the modules are controls that are no row |
| 2 · An output library: every place and every form | 13 on a server, 13 in a browser | Element text, a quoted and an unquoted attribute, a URL, a script, a style, a tag, an event handler; the call concatenated, assigned, sent whole. The call with no argument, with two, with an options object, with a comment, with a spread, twice, before and after an unknown call, with a replacement, with `JSON.stringify`, beside a raw value, in a helper and in a helper of a helper. In a browser: the whole markup of an element, a link, an attribute inside markup, a timer |
| 3 · An output library: the declared version | 4 packages × 13 versions | No `package.json`; an exact version before, at and after each published range; a range with `^` and `~`; a version with a suffix. `marked`, `sanitize-html`, and two packages that have no advisory |
| 4 · A setter of a stored field | 5 modules × 5 forms × 2 versions | A helper that calls the import by a bare name, by a member, through one wrapper and through two. The stored value is shown in a page and is run as code |
| 5 · Markup that Handlebars does not escape | 5 modules × 6 ways | `new m.SafeString(v)` and ten forms near it, in a page that escapes, in a page that does not, and in a page with the extension `.handlebars` |
| 6 · An engine that is given the source of a template | 11 modules × 13 ways, and 11 in a browser | Each of 7 members and the call of the binding itself, with the source first and with the source second |
| 7 · An engine whose compiled template gives a page | 7 modules × 10 ways | `require`, an alias, the member `default`, another member, three imports, a dynamic import; `compile`, `render` and two controls; the result sent, called and kept; a template read from a file |
| 8 · The engine that Express is given | 5 extensions × 8 modules × 8 ways, each with up to 8 forms | The binding, a call of it, each of 4 members, a member of a member; no engine, an engine of another extension, two engines in each order |

- **A line** is the project, the entry, and one record. An XSS record is written with its type, its place, its content
  type, its protection, the protection of each path, the kinds of the transfers of each path and the whole reason. A
  record of code that runs, which a template source is, is written with its operation, its contract and the transfers of
  each path. Any other record is written with its kind and the number of its dependencies. Each line ends with the kinds
  of the gaps and of the blockers. The records of input validation are left out. A project without a record is one line.
- **The whole reports, for the builder.** With `ZAZZLES_OUTPUT_SHAPES_REPORTS=<absolute path>` the test also writes
  every report as JSON, with the temporary folder replaced. Two commits can then be compared byte for byte. The
  golden file holds chosen fields only, so that an unrelated change of a reader does not have to rewrite it.
- **The golden file** has 7,725 lines and the SHA-256
  `2e3928a281ee63301cfc6dcb1d0b163fb9a1c1514823f41b984dc0a3ba10a6be` when `langjs` is at `d94f67e56` (*run*). Three
  runs on the base gave the same file.
- **What it holds,** counted in the whole reports: 7,324 XSS records, of which 658 are `encoded`, 336 `sanitized`, 26
  `ineffective`, 525 `raw` and 5,779 `unknown`; 239 records of a template source; and 63 other records of code that
  runs.

**The whole test,** as it ran (*prototype*) and as step 1 commits it. After review pass 1 its first statement is
`skipUnderRace(t)` ([invariant 7](#2-invariants)). It takes its names from its own lists on purpose, not from the code under
test.

```go
package langjs

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// The names of modules and members below are written out on purpose: the test must not take
// them from the code under test. The names after the bar of each list are controls: modules
// and members that the reader does not know, which must keep giving what they give today.
var (
	outputShapeLibraries       = strings.Fields(`escape-html he entities sanitize-html dompurify isomorphic-dompurify marked | xss he-fork ./he lodash handlebars`)
	outputShapeLibraryMembers  = strings.Fields(`encode encodeHTML escapeHTML sanitize parse | escape default`)
	outputShapeEngines         = strings.Fields(`ejs handlebars pug nunjucks lodash underscore lodash.template | mustache eta ./ejs hbs`)
	outputShapeEngineMembers   = strings.Fields(`render compile renderString template default | renderFile precompile`)
	outputShapeCompilers       = strings.Fields(`pug ejs handlebars | nunjucks hbs mustache ./pug`)
	outputShapeCompilerMembers = strings.Fields(`compile render | renderFile template`)
	outputShapeViewModules     = strings.Fields(`ejs ejs-locals hbs pug | handlebars express-handlebars consolidate ./ejs`)
	outputShapeViewMembers     = strings.Fields(`__express renderFile | render compile`)
	outputShapeMarkupModules   = strings.Fields(`handlebars hbs | express-handlebars ./handlebars pug`)
	outputShapeVersions        = strings.Fields(`- 0.0.0 0.3.5 0.3.6 1.4.2 1.4.3 2.17.2 2.17.3 2.17.4 4.0.0 ^0.3.5 ~2.17.3 2.17.3-beta.1`)
)

// An outputShapeBinding is one way in which a file binds a module and calls its member K, or
// the binding itself. head has S for the module spelling, NAMES for the members by their own
// names, RENAMED and AS for the members with other local names. member has K for the member
// and is the callee of a call of that member. direct is the callee of a call of the binding
// itself, and empty where the form binds members only.
type outputShapeBinding struct{ name, file, head, member, direct string }

var outputShapeBindings = []outputShapeBinding{
	{"require", "app.js", "const m = require('S');", "m.K", "m"},
	{"require-var", "app.js", "var m = require('S');", "m.K", "m"},
	{"require-destructured", "app.js", "const { NAMES } = require('S');", "K", ""},
	{"require-destructured-renamed", "app.js", "const { RENAMED } = require('S');", "z_K", ""},
	{"import-default", "app.mjs", "import m from 'S';", "m.K", "m"},
	{"import-namespace", "app.mjs", "import * as m from 'S';", "m.K", "m"},
	{"import-named", "app.mjs", "import { NAMES } from 'S';", "K", ""},
	{"import-named-renamed", "app.mjs", "import { AS } from 'S';", "z_K", ""},
	{"typescript-default", "app.ts", "import m from 'S';", "m.K", "m"},
	{"member-chain", "app.js", "const m = require('S');", "m.inner.K", "m.inner"},
	{"reassigned", "app.js", "let m = require('S'); m = other();", "m.K", "m"},
	{"shadowed", "app.js", "const m = require('S');", "((m) => m.K)(other())", "((m) => m)(other())"},
	{"unbound", "app.js", "", "m.K", "m"},
}

// The places of a page at which a value is written. X stands for the value.
var outputShapeContexts = []struct{ name, text string }{
	{"text", "res.send(`<p>${X}</p>`)"},
	{"attribute", "res.send(`<input value=\"${X}\">`)"},
	{"unquoted", "res.send(`<input value=${X}>`)"},
	{"url", "res.send(`<a href=\"${X}\">x</a>`)"},
	{"script", "res.send(`<script>var d=${X}</script>`)"},
	{"style", "res.send(`<style>${X}</style>`)"},
	{"tag", "res.send(`<div ${X}>`)"},
	{"active", "res.send(`<div onclick=\"${X}\">`)"},
	{"concatenated", "res.send('<p>' + X + '</p>')"},
	{"assigned", "const v = X; res.send(`<p>${v}</p>`)"},
	{"assigned-attribute", "const v = X; res.send(`<input value=\"${v}\">`)"},
	{"whole", "res.send(X)"},
}

// The forms of the call itself. Q stands for the callee, and $A and $B for two request values.
var outputShapeCalls = []struct{ name, text string }{
	{"one", "Q($A)"},
	{"none", "Q()"},
	{"two", "Q($A, $B)"},
	{"options", "Q($A, { strict: true })"},
	{"empty-options", "Q($A, {})"},
	{"comment", "Q($A /* checked */)"},
	{"spread", "Q(...$A)"},
	{"constant", "Q('fixed')"},
	{"twice", "Q(Q($A))"},
	{"then-trim", "Q($A).trim()"},
	{"then-unknown", "other(Q($A))"},
	{"unknown-then", "Q(other($A))"},
	{"then-strip", "Q($A).replace(/<[^>]*>/, '')"},
	{"then-json", "JSON.stringify(Q($A))"},
	{"json-then", "Q(JSON.stringify($A))"},
	{"beside-raw", "Q($A) + $B"},
	{"beside-itself", "Q($A) + Q($B)"},
	{"helper", "clean($A)"},
	{"helper-twice", "wrap($A)"},
	{"awaited", "await Q($A)"},
}

const (
	outputLibraryCallShapesGolden = "testdata/output-library-call-shapes.golden.txt"
	// With this variable set to an absolute path, the test also writes every whole report
	// to that file, so that two commits can be compared byte for byte.
	outputLibraryCallShapesReports = "ZAZZLES_OUTPUT_SHAPES_REPORTS"
)

// TestOutputLibraryCallShapes pins how the reader reads the calls of an output library and
// of a template engine: which module, in which way of binding, with which member and in which
// form of the call counts, and what the record then says. For an output library that is the
// protection of an XSS record at each place of a page, with the version of the package that
// the project declares. For an engine it is the record of a template source, the page that a
// compiled template gives, the engine that Express is given for a page, and the markup that
// Handlebars does not escape. It was written and green before the names moved into tables,
// and must pass unchanged after.
func TestOutputLibraryCallShapes(t *testing.T) {
	var out []string
	reports := map[string]json.RawMessage{}
	run := func(project string, files map[string]string) {
		root := t.TempDir()
		writeTree(t, root, files)
		r, err := Analyze(root, "")
		if err != nil {
			t.Fatal(err)
		}
		out = append(out, outputShapeLines(project, r)...)
		raw, err := json.Marshal(r)
		if err != nil {
			t.Fatal(err)
		}
		reports[project] = json.RawMessage(strings.ReplaceAll(string(raw), root, "<root>"))
	}
	values := strings.NewReplacer("$A", "req.query.a", "$B", "req.query.b").Replace
	express := func(file string) string {
		if file == "app.js" {
			return "const express = require('express');\n"
		}
		return "import express from 'express';\n"
	}
	all := func(list []string) []string {
		return slices.DeleteFunc(slices.Clone(list), func(s string) bool { return s == "|" })
	}
	head := func(b outputShapeBinding, module string, members []string) string {
		var renamed, as []string
		for _, k := range members {
			renamed, as = append(renamed, k+": z_"+k), append(as, k+" as z_"+k)
		}
		return strings.NewReplacer("S", module, "NAMES", strings.Join(members, ", "), "RENAMED", strings.Join(renamed, ", "), "AS", strings.Join(as, ", ")).Replace(b.head)
	}
	// The members that a form can bind by their own names: default is a word of the language.
	bindable := func(members []string) []string {
		return slices.DeleteFunc(all(members), func(k string) bool { return k == "default" })
	}
	// The callee by which a library is usually called.
	usual := func(module string) string {
		switch module {
		case "he", "entities", "he-fork", "./he":
			return "m.encode"
		case "dompurify", "isomorphic-dompurify":
			return "m.sanitize"
		}
		return "m"
	}

	// 1. An output library: every way of binding, for every module and every member.
	for _, module := range all(outputShapeLibraries) {
		for _, b := range outputShapeBindings {
			members := bindable(outputShapeLibraryMembers)
			var src strings.Builder
			src.WriteString(express(b.file) + head(b, module, members) + "\nconst app = express();\n")
			for _, k := range all(outputShapeLibraryMembers) {
				if k == "default" && b.member != "m.K" {
					continue
				}
				fmt.Fprintf(&src, "app.get('/%s', (req, res) => { res.send(`<p>${%s(req.query.a)}</p>`) });\n", k, strings.ReplaceAll(b.member, "K", k))
			}
			if b.direct != "" {
				fmt.Fprintf(&src, "app.get('/direct', (req, res) => { res.send(`<p>${%s(req.query.a)}</p>`) });\n", b.direct)
			}
			run("library binding "+b.name+" "+module, map[string]string{b.file: src.String()})
		}
	}
	// 2. An output library: every place of a page, and every form of the call.
	for _, module := range all(outputShapeLibraries) {
		callees := []string{usual(module)}
		if module == "marked" {
			callees = append(callees, "m.parse")
		}
		for _, callee := range callees {
			var src strings.Builder
			src.WriteString(express("app.js") + "const m = require('" + module + "');\nconst app = express();\n" +
				"function clean(x) { return " + callee + "(x) }\nfunction wrap(x) { return clean(x) }\n")
			for _, context := range outputShapeContexts {
				fmt.Fprintf(&src, "app.get('/context/%s', (req, res) => { %s });\n", context.name, strings.ReplaceAll(context.text, "X", callee+"(req.query.a)"))
			}
			for _, call := range outputShapeCalls {
				text := values(strings.ReplaceAll(call.text, "Q", callee))
				fmt.Fprintf(&src, "app.get('/call/%s', async (req, res) => { res.send(`<p>${%s}</p>`) });\n", call.name, text)
				fmt.Fprintf(&src, "app.get('/call/%s/script', async (req, res) => { res.send(`<script>var d=${%s}</script>`) });\n", call.name, text)
			}
			run("library forms "+module+" "+callee, map[string]string{"app.js": src.String()})

			// The same in code of a browser, where a sanitizer has a window.
			browser := "import m from '" + module + "';\nconst q = new URLSearchParams(location.search).get('q');\n" +
				"document.body.innerHTML = " + callee + "(q);\n" +
				"document.querySelector('a').href = " + callee + "(q);\n" +
				"document.querySelector('p').innerHTML = '<b title=\"' + " + callee + "(q) + '\">';\n" +
				"document.querySelector('i').innerHTML = " + callee + "(q, {});\n" +
				"setTimeout(" + callee + "(q), 1);\n"
			run("library browser "+module+" "+callee, map[string]string{"browser.js": browser})
		}
	}
	// 3. An output library: the version of the package that the project declares.
	for _, module := range []string{"marked", "sanitize-html", "isomorphic-dompurify", "he"} {
		for _, version := range outputShapeVersions {
			callee := usual(module)
			src := express("app.js") + "const m = require('" + module + "');\nconst app = express();\n" +
				"app.get('/text', (req, res) => { res.send(`<p>${" + callee + "(req.query.a)}</p>`) });\n" +
				"app.get('/attribute', (req, res) => { res.send(`<input value=\"${" + callee + "(req.query.a)}\">`) });\n" +
				"app.get('/parse', (req, res) => { res.send(`<p>${m.parse(req.query.a)}</p>`) });\n" +
				"app.get('/unknown-then', (req, res) => { res.send(`<p>${" + callee + "(other(req.query.a))}</p>`) });\n" +
				"app.get('/then-unknown', (req, res) => { res.send(`<p>${other(" + callee + "(req.query.a))}</p>`) });\n" +
				"app.get('/encoded-then', (req, res) => { res.send(`<p>${" + callee + "(require('escape-html')(req.query.a))}</p>`) });\n" +
				"app.get('/beside-raw', (req, res) => { res.send(`<p>${" + callee + "(req.query.a)}${req.query.b}</p>`) });\n"
			files := map[string]string{"app.js": src}
			if version != "-" {
				files["package.json"] = `{"dependencies":{"express":"4.21.2","` + module + `":"` + version + `"}}`
			}
			run("library version "+module+" "+version, files)
		}
	}
	// 4. A setter of a stored field that only strips markup: which library its helper calls.
	for _, module := range []string{"sanitize-html", "isomorphic-dompurify", "he", "marked", "./sanitize-html"} {
		for _, style := range []struct{ name, lib string }{
			{"import-default", "import lib from 'S'\nexport const clean = (h: string) => lib(h)\n"},
			{"import-named", "import { sanitize } from 'S'\nexport const clean = (h: string) => sanitize(h)\n"},
			{"import-namespace-member", "import * as lib from 'S'\nexport const clean = (h: string) => lib.sanitize(h)\n"},
			{"wrapper", "import lib from 'S'\nconst inner = (h: string) => lib(h)\nexport const clean = (h: string) => inner(h)\n"},
			{"wrapper-twice", "import lib from 'S'\nconst a = (h: string) => lib(h)\nconst b = (h: string) => a(h)\nexport const clean = (h: string) => b(h)\n"},
		} {
			for _, version := range []string{"1.4.2", "2.17.4"} {
				run("library setter "+style.name+" "+module+" "+version, map[string]string{
					"package.json": `{"dependencies":{"` + module + `":"` + version + `"}}`,
					"lib.ts":       strings.ReplaceAll(style.lib, "S", module),
					"note.ts":      "import { Model, DataTypes } from 'sequelize'\nimport * as lib from './lib'\nexport class Note extends Model {}\nexport const init = (sequelize: any) => { Note.init({ body: { type: DataTypes.STRING, set (body: string) { body = lib.clean(body); this.setDataValue('body', body) } } }, { tableName: 'Notes', sequelize }) }\n",
					"app.ts":       "import express from 'express'\nimport { Note } from './note'\nconst app = express()\napp.post('/n', async (req, res) => { await Note.create({ body: req.body.b }); res.redirect('/n') })\napp.get('/n', async (_req, res) => { const n = await Note.findByPk(1); res.send(`<p>${n.body}</p>`) })\napp.get('/run', async (_req, res) => { const n = await Note.findByPk(1); res.send(String(eval(n.body))) })\n",
				})
			}
		}
	}
	// 5. Markup that Handlebars does not escape, in a page that escapes.
	for _, module := range all(outputShapeMarkupModules) {
		for _, b := range []struct{ name, file, head string }{
			{"require", "app.js", "const m = require('S');"},
			{"import-default", "app.mjs", "import m from 'S';"},
			{"import-namespace", "app.mjs", "import * as m from 'S';"},
			{"import-named", "app.mjs", "import { SafeString, handlebars } from 'S'; const m = { SafeString, handlebars };"},
			{"reassigned", "app.js", "let m = require('S'); m = other();"},
			{"local", "app.js", "const m = { SafeString: function (v) { this.v = v } };"},
		} {
			var src strings.Builder
			src.WriteString(express(b.file) + strings.ReplaceAll(b.head, "S", module) + "\nconst app = express();\napp.set('view engine', 'hbs');\n")
			for _, form := range []struct{ name, text string }{
				{"plain", "req.query.a"},
				{"class", "new m.SafeString(req.query.a)"},
				{"class-of-member", "new m.handlebars.SafeString(req.query.a)"},
				{"class-of-other-member", "new m.inner.SafeString(req.query.a)"},
				{"class-deeper", "new m.handlebars.inner.SafeString(req.query.a)"},
				{"other-class", "new m.Other(req.query.a)"},
				{"other-class-of-member", "new m.handlebars.Other(req.query.a)"},
				{"lower-case", "new m.safeString(req.query.a)"},
				{"called", "m.SafeString(req.query.a)"},
				{"shadowed", "((m) => new m.SafeString(req.query.a))(other())"},
				{"bare", "new SafeString(req.query.a)"},
			} {
				fmt.Fprintf(&src, "app.get('/%s', (req, res) => { res.render('page', { name: %s }) });\n", form.name, form.text)
				fmt.Fprintf(&src, "app.get('/%s/raw', (req, res) => { res.render('raw', { name: %s }) });\n", form.name, form.text)
				fmt.Fprintf(&src, "app.get('/%s/other-extension', (req, res) => { res.render('page.handlebars', { name: %s }) });\n", form.name, form.text)
			}
			run("markup "+b.name+" "+module, map[string]string{
				b.file:                  src.String(),
				"views/page.hbs":        "<p title=\"{{name}}\">{{name}}</p>\n",
				"views/raw.hbs":         "<p>{{{name}}}</p>\n",
				"views/page.handlebars": "<p>{{name}}</p>\n",
			})
		}
	}
	// 6. A template engine that is given the source of a template.
	for _, module := range all(outputShapeEngines) {
		for _, b := range outputShapeBindings {
			members := bindable(outputShapeEngineMembers)
			var src strings.Builder
			src.WriteString(express(b.file) + head(b, module, members) + "\nconst app = express();\n")
			for _, k := range all(outputShapeEngineMembers) {
				if k == "default" && b.member != "m.K" {
					continue
				}
				q := strings.ReplaceAll(b.member, "K", k)
				fmt.Fprintf(&src, "app.get('/%s', (req, res) => { %s(req.query.a); res.end() });\n", k, q)
				fmt.Fprintf(&src, "app.get('/%s/second', (req, res) => { %s('fixed', req.query.a); res.end() });\n", k, q)
				fmt.Fprintf(&src, "app.get('/%s/text', (req, res) => { %s('<p>' + req.query.a + '</p>', { a: req.query.b }); res.end() });\n", k, q)
			}
			if b.direct != "" {
				fmt.Fprintf(&src, "app.get('/direct', (req, res) => { %s(req.query.a); res.end() });\n", b.direct)
				fmt.Fprintf(&src, "app.get('/direct/second', (req, res) => { %s('fixed', req.query.a); res.end() });\n", b.direct)
			}
			run("engine source "+b.name+" "+module, map[string]string{b.file: src.String()})
		}
		// The same in code of a browser.
		run("engine browser "+module, map[string]string{"browser.js": "import m from '" + module + "';\nconst q = new URLSearchParams(location.search).get('q');\nm.render(q);\nm.compile(q);\nm.renderString(q);\nm.template(q);\nm(q);\n"})
	}
	// 7. A template engine whose compiled template gives a page.
	for _, module := range all(outputShapeCompilers) {
		for _, b := range []struct{ name, file, head string }{
			{"require", "app.js", "const m = require('S');"},
			{"require-alias", "app.js", "const lib = require('S'); const m = lib;"},
			{"require-default", "app.js", "const m = require('S').default;"},
			{"require-member", "app.js", "const m = require('S').inner;"},
			{"import-default", "app.mjs", "import m from 'S';"},
			{"import-namespace", "app.mjs", "import * as m from 'S';"},
			{"import-named", "app.mjs", "import { compile, render, renderFile, template } from 'S'; const m = { compile, render, renderFile, template };"},
			{"dynamic-import", "app.mjs", "const m = (await import('S')).default;"},
			{"reassigned", "app.js", "let m = require('S'); m = other();"},
			{"unbound", "app.js", ""},
		} {
			var src strings.Builder
			src.WriteString(express(b.file) + "const fs = require('fs');\n" + strings.ReplaceAll(b.head, "S", module) + "\nconst app = express();\n")
			for _, k := range all(outputShapeCompilerMembers) {
				fmt.Fprintf(&src, "app.get('/%s/sent', (req, res) => { res.send(m.%s(req.query.a)) });\n", k, k)
				fmt.Fprintf(&src, "app.get('/%s/called', (req, res) => { res.send(m.%s('<p>' + req.query.a + '</p>')()) });\n", k, k)
				fmt.Fprintf(&src, "app.get('/%s/kept', (req, res) => { const show = m.%s('p ' + req.query.a); res.send(show()) });\n", k, k)
				fmt.Fprintf(&src, "app.get('/%s/none', (req, res) => { const show = m.%s(); res.send(show(req.query.a)) });\n", k, k)
				fmt.Fprintf(&src, "app.get('/%s/constant', (req, res) => { const show = m.%s('p hello'); res.send(show({ a: req.query.a })) });\n", k, k)
				fmt.Fprintf(&src, "app.get('/%s/file', (req, res) => { let text = fs.readFileSync('views/page.pug', 'utf8'); text = text.replace('_name_', req.query.a); res.send(m.%s(text)()) });\n", k, k)
				fmt.Fprintf(&src, "app.get('/%s/shadowed', (req, res) => { ((m) => res.send(m.%s(req.query.a)))(other()) });\n", k, k)
			}
			run("engine page "+b.name+" "+module, map[string]string{b.file: src.String(), "views/page.pug": "p _name_\n"})
		}
	}
	// 8. The engine that Express is given for the pages of an extension.
	pages := map[string]string{"ejs": "<p title=\"<%= value %>\"><%= value %></p>\n", "hbs": "<p title=\"{{value}}\">{{value}}</p>\n", "pug": "p #{value}\np !{value}\n", "html": "<p><%= value %></p>\n", "handlebars": "<p>{{value}}</p>\n"}
	for _, extension := range []string{"ejs", "hbs", "pug", "html", "handlebars"} {
		route := "app.set('view engine', '" + extension + "');\napp.get('/page', (req, res) => { res.render('page', { value: req.query.a }) });\n"
		files := func(file, src string) map[string]string {
			return map[string]string{file: src, "views/page." + extension: pages[extension]}
		}
		run("view "+extension+" no engine", files("app.js", express("app.js")+"const app = express();\n"+route))
		for _, module := range all(outputShapeViewModules) {
			for _, b := range []struct{ name, file, head, engine string }{
				{"require", "app.js", "const m = require('S');", "m"},
				{"import-default", "app.mjs", "import m from 'S';", "m"},
				{"import-namespace", "app.mjs", "import * as m from 'S';", "m"},
				{"import-named", "app.mjs", "import { __express, renderFile, render, compile } from 'S';", ""},
				{"reassigned", "app.js", "let m = require('S'); m = other();", "m"},
				{"shadowed", "app.js", "const m = require('S');", ""},
				{"direct", "app.js", "", "require('S')"},
				{"unbound", "app.js", "", "m"},
			} {
				var forms []string
				switch {
				case b.name == "import-named":
					forms = append(forms, all(outputShapeViewMembers)...)
				case b.name == "shadowed":
					forms = append(forms, "((m) => m.__express)(other())", "((m) => m)(other())")
				default:
					forms = append(forms, b.engine, b.engine+"()", b.engine+".inner.__express", b.engine+".inner.renderFile")
					for _, k := range all(outputShapeViewMembers) {
						forms = append(forms, b.engine+"."+k)
					}
				}
				for _, form := range forms {
					src := express(b.file) + strings.ReplaceAll(b.head, "S", module) + "\nconst app = express();\napp.engine('" + extension + "', " + strings.ReplaceAll(form, "S", module) + ");\n" + route
					run("view "+extension+" "+module+" "+b.name+" "+form, files(b.file, src))
				}
			}
		}
		// An engine for another extension says nothing of this one, and two engines are read in turn.
		run("view "+extension+" engine of another extension", files("app.js", express("app.js")+"const app = express();\napp.engine('tpl', require('some-engine'));\n"+route))
		run("view "+extension+" two engines", files("app.js", express("app.js")+"const m = require('"+extension+"');\nconst app = express();\napp.engine('"+extension+"', other);\napp.engine('"+extension+"', m.__express);\n"+route))
		run("view "+extension+" two engines, the other last", files("app.js", express("app.js")+"const m = require('"+extension+"');\nconst app = express();\napp.engine('"+extension+"', m.__express);\napp.engine('"+extension+"', other);\n"+route))
	}

	if path := os.Getenv(outputLibraryCallShapesReports); path != "" {
		raw, err := json.MarshalIndent(reports, "", " ")
		if err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, raw, 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got := strings.Join(out, "\n") + "\n"
	if *update {
		if err := os.WriteFile(filepath.FromSlash(outputLibraryCallShapesGolden), []byte(got), 0o644); err != nil {
			t.Fatal(err)
		}
		return
	}
	raw, err := os.ReadFile(filepath.FromSlash(outputLibraryCallShapesGolden))
	if err != nil {
		t.Fatal(err)
	}
	want := strings.Split(strings.TrimSuffix(string(raw), "\n"), "\n")
	if len(want) != len(out) {
		t.Errorf("%d lines, want %d", len(out), len(want))
	}
	for i := 0; i < len(out) && i < len(want); i++ {
		if out[i] != want[i] {
			t.Errorf("line %d\n got: %s\nwant: %s", i+1, out[i], want[i])
		}
	}
}

// outputShapeLines gives one report as lines, one for each record, with the entry that it
// belongs to. An XSS record is written with its place, its protection, the protection and the
// transfers of each path, and the reason. A record of code that runs, which a template source
// is, is written with its operation, its contract and the transfers of each path. Another
// record is written with its kind. Each line ends with the kinds of the gaps and of the
// blockers. The records of input validation are left out. A project without a record gives
// one line.
func outputShapeLines(project string, r *analysis.AnalysisReport) []string {
	gaps := func(list []analysis.Gap) string {
		var kinds []string
		for _, g := range list {
			kinds = append(kinds, g.Kind)
		}
		sort.Strings(kinds)
		return strings.Join(slices.Compact(kinds), ",")
	}
	// The kinds of the transfers of each path, with the key of a stored value before them.
	transfers := func(u analysis.CandidateUse) string {
		var paths []string
		for _, d := range u.Dependencies {
			var kinds []string
			for _, tr := range d.Transfers {
				kinds = append(kinds, tr.Kind)
			}
			paths = append(paths, d.StorageKey+strings.Join(kinds, ">"))
		}
		return strings.Join(paths, " | ")
	}
	names := map[string]string{}
	for _, e := range r.Entries {
		names[e.ID] = e.Kind + " " + e.Name
	}
	var lines []string
	for _, u := range r.Uses {
		if u.Kind == "input_validation_candidate" {
			continue
		}
		blockers := ""
		if u.Completeness != nil {
			blockers = gaps(u.Completeness.Blockers)
		}
		line := fmt.Sprintf("%s dependencies=%d", u.Kind, len(u.Dependencies))
		switch {
		case u.XSS != nil:
			f := u.XSS
			var paths []string
			for _, p := range f.Paths {
				paths = append(paths, fmt.Sprintf("%d:%s", p.Dependency, p.Protection))
			}
			line = fmt.Sprintf("%s %s place=%s content=%s protection=%s paths=[%s] transfers=[%s] reason=%q", u.Kind, f.Type, f.OutputContext, f.ContentType, f.Protection, strings.Join(paths, " "), transfers(u), f.ProtectionReason)
		case u.Code != nil:
			f := u.Code
			line = fmt.Sprintf("%s %s %s context=%s shape=%s model=%v dependencies=%d transfers=[%s]", u.Kind, f.Operation, f.ContractID, f.ExecutionContext, f.Shape, u.APIModel != nil && u.APIModel.ID == f.ContractID, len(u.Dependencies), transfers(u))
		}
		lines = append(lines, fmt.Sprintf("%s\t%s\t%s [gaps: %s] [blockers: %s]", project, names[u.EntryID], line, gaps(u.Gaps), blockers))
	}
	if len(lines) == 0 {
		return []string{fmt.Sprintf("%s\tno record, in %d entries", project, len(r.Entries))}
	}
	sort.Strings(lines)
	return lines
}
```

**The test is strong enough** (*prototype*). 37 wrong changes were tried one by one in a copy, and
each failed it:

| Wrong change | Fails |
| --- | --- |
| The row of `marked` without `Itself`; without `parse`; with the mode `encode` | Yes, each |
| The constant `NodeSanitizeHTML` as `sanitize_html`; `NodeMarked` as `markedjs` | Yes, each |
| The rows from the catalog: `Itself` for every row; for none; no methods; the row of `dompurify` left out; the row of `he` left out | Yes, each |
| `NodeUnescapedMarkups`: `handlebars` with the class of `hbs`; `hbs` with the class of `handlebars`; no row `hbs`; the class spelled `safeString` | Yes, each |
| `NodePageCompilers`: `handlebars` without `render`; a row `nunjucks`; `ejs` with `renderFile` | Yes, each |
| `NodeViewEngines`: `ejs` without `renderFile`; `ejs-locals` by a member; `hbs` for the extension `handlebars`; `pug` by `__express`; `ejs` itself; no row `pug` | Yes, each |
| `NodeTemplateEngines`: `handlebars` with `render`; `lodash.template` not itself; without `default`; `lodash` itself; no row `underscore`; `nunjucks` by `render`; a row `mustache` | Yes, each |
| The reader: the engine of Express without the test of the extension; without the test of an identifier; the class of markup by its last name; the stored field with the name of `marked`; the advisory of `sanitize-html` asked for `marked`; the engine that is the module with a member name; the page compiler without the test of the member | Yes, each |

The first run of the trials let two of them pass. `pug` with `__express` passed because the page of the test was one
that the reader does not read with any engine. The stored field with the name of `marked` passed because the test
showed no record of code that runs. The page was replaced and one route was added, and the golden file was made
again on the base.

### D-3 · The catalog stays the source of its six names

**What is true today** (*code*). The protection-form catalog in `scan/internal/analysispacks` has 33 rows. Six of them
name a library: `escape-html`, `he`, `entities`, `sanitize-html`, `dompurify` and `isomorphic-dompurify`, each with its
methods and with the mode that the reader returns. The reader does not quote these names where it reads a call.
`xssLibraryForms` copies these rows into a map when the package starts, and `verifiedOutputProtection` asks that map. So
for a call on a path to a page **the catalog is the source of the name at every place, and the reader holds a copy of
the catalog, not a list of names.** `marked` is the exception: it is no protection, the catalog leaves it out on
purpose, and the reader compares with its name.

The catalog is more than names. Each row has the repair text, an example and the limits of the form. The catalog is
printed with its digest, `ProtectionCatalogDigest`, as the page `docs/scan/protection-forms.md` of the user
documentation, and `TestProtectionFormsDocCurrent` fails when the page and the catalog differ.

**The decision.** `NodeOutputLibraries` is declared in the rows file like every table, and its rows are made from the
catalog at the place of declaration, by the rule that `xssLibraryForms` had: a recognized row with a library and the
kind `xss_candidate`. The row of `marked` is written there by hand. No name moves, no file of the catalog changes,
and so neither the digest nor the page can change.

| Answer | What it costs | Why not, or why |
| --- | --- | --- |
| Leave `xssLibraryForms` in the reader | Nothing | **No.** The names would be no rows: the count of [contract 09](09-findings-baseline.md#d-12--the-centralization-metric) would not see names that credit, the names test would not fail for `"dompurify"` in the reader, and contract 23 would have to make the table |
| Write these rows in the rows file, and let the catalog take `Library`, `Methods` and the mode from them | A link by the ID of a catalog row in both files, a function that fills those fields of the catalog, and a field of the row that no reader reads. A risk for the digest and the user page, which a test holds | **Not in this slice.** It is a second design of the catalog for no change that a reader or a user sees. [OQ-1](#10-open-questions) asks the owner whether it is wanted |
| **A table in the rows file whose rows are made from the catalog** | A few lines. The rows file does not show these rows: its comment says where they are | **Yes.** One source for each name, the catalog untouched, and the names are rows for the count, for the names test and for the later slices |

**What the later contracts build on.** Contract 23 checks rows of `dompurify` and `isomorphic-dompurify`, and
contract 24 lets a record say which row its protection rests on. Both find the table, its name and its keys here.
What a checked row must hold, and whether it is written on the row of the catalog or on the row of the table, is
their decision: a name does not move a second time either way.

**One table, not two.** `marked` is a row of the same table. The reader then makes one map read where it made one
comparison and one map read, and the branch for `marked` is gone: a row says whether the binding itself counts and
which members count. A second table for the one package that protects nothing was built first and cost a second map
read for every call (*prototype*). `TestNodeOutputLibrariesAreTheCatalog` holds that `marked` is the only row that is
no library of the catalog, and that no row of the catalog has its mode.

### D-4 · What the shared code gains

**Two constants.** `declared_facts.go` gains these and nothing else:

```go
// TagXSS marks what an output library, a template engine and a class of markup do to a
// value that a page shows: the family "xss".
const TagXSS Tag = "xss"

// TagCode marks the calls that make a record of the family "code".
const TagCode Tag = "code"
```

`xss` and `code` are families of `Families` with an adapter for JavaScript and for TypeScript (*code*:
`families.go`), so `TestDeclaredFactsCount` accepts both. A record of a template source has the kind
`template_injection_candidate`, which is of the family `code` (*code*: `code_redirect.go:220`).

`NodeTemplateEngines` has the category `code`, and the other tables of D-5 have `xss`. Each has a row type of its own,
as [the plan asks](implementation-plan.md#the-tags-one-table-for-each-category) where a family has names of several
sorts.

### D-5 · The rows

This is what `declared_facts_javascript.go` gains, at its end (*prototype*). The import of the file becomes a block
with `slices` and `lang`.

```go
// The two packages whose declared version the reader asks for a published bypass
// (sanitizerAdvisories of the reader). Each is the name of a row of NodeOutputLibraries.
const (
	NodeMarked       = "marked"
	NodeSanitizeHTML = "sanitize-html"
)

// NodeOutputLibrary is what the reader holds for a package whose call changes a value on its
// way to a page.
type NodeOutputLibrary struct {
	// Itself: a direct call counts of any name that the file imports from the module. That is
	// the default import, as in escapeHtml(value), and also every named import, whichever
	// member it is.
	Itself bool
	// Methods: the members whose call counts, as in he.encode(value). After a named import of
	// one, a call of any member of it counts too, as in encode.other(value).
	Methods []string
	// Mode: what the reader takes the call to do. The reader makes the protection of a path
	// from it and from the place of the output (dependencyProtection).
	Mode string
}

// NodeOutputLibraries are the packages whose call on a path to a page the reader knows, by
// the name of the module: those that encode or sanitize, and marked, which makes markup from
// text and protects nothing. The reader binds the call to the import and takes the rest from
// the row. No row is checked against its package.
//
// Only the row of marked is written here. The other rows are the rows of the protection-form
// catalog that name a library (protection_forms_xss.go). The catalog stays the one source of
// those names: it also holds the repair text of each, and a page of the user documentation
// prints it with its digest.
var NodeOutputLibraries = declare(lang.JavaScript, TagXSS, func() map[string]NodeOutputLibrary {
	rows := map[string]NodeOutputLibrary{
		// Rich-HTML conversion, never a protection; kept out of the catalog.
		NodeMarked: {Itself: true, Methods: []string{"parse"}, Mode: "markdown"},
	}
	for _, p := range protectionForms {
		if p.Basis == ProtectionRecognized && p.Library != "" && slices.Contains(p.Kinds, xssKind) {
			// A row of the catalog without methods accepts only a direct call of the binding.
			rows[p.Library] = NodeOutputLibrary{Itself: len(p.Methods) == 0, Methods: p.Methods, Mode: p.mode}
		}
	}
	return rows
}())

// NodeUnescapedMarkup is a class whose content an escaping page of Handlebars writes as it is.
type NodeUnescapedMarkup struct {
	// Class: the names after the binding of the module, as in new m.handlebars.SafeString(v).
	Class []string
}

// NodeUnescapedMarkups are the classes of markup that Handlebars does not escape, by the
// name of the module. A value of one makes the path raw. It never protects.
var NodeUnescapedMarkups = declare(lang.JavaScript, TagXSS, map[string]NodeUnescapedMarkup{
	"handlebars": {Class: []string{"SafeString"}},
	"hbs":        {Class: []string{"handlebars", "SafeString"}},
})

// NodePageCompiler is what the reader holds for an engine whose call makes a page from the
// source of a template.
type NodePageCompiler struct {
	Methods []string // the members whose first argument is the source
}

// NodePageCompilers are the engines whose compiled template the reader follows to the page
// that it gives, by the name of the module (templateCall of the reader). A request value in
// the source is an XSS record at the place "template_code".
var NodePageCompilers = declare(lang.JavaScript, TagXSS, map[string]NodePageCompiler{
	"pug":        {Methods: []string{"compile", "render"}},
	"ejs":        {Methods: []string{"compile", "render"}},
	"handlebars": {Methods: []string{"compile", "render"}},
})

// NodeViewEngine is what the reader holds for a package that Express is given as the engine
// of the pages of an extension, as in app.engine('ejs', ejs.__express) with ejs bound by an
// import or a require. A require written in the call itself is not bound.
type NodeViewEngine struct {
	Extension string // the extension whose pages the reader reads as pages of this engine
	// Methods: the members that are the engine. The reader compares the last name only, so
	// ejs.other.renderFile counts too.
	Methods []string
	// Itself: any name that the file imports from the module is the engine when it is given
	// with no member: the default import, and also every named import.
	Itself bool
}

// NodeViewEngines are the engines that leave the reader's reading of a page as it is, by the
// name of the module. With any other engine for the extension the record is unknown.
var NodeViewEngines = declare(lang.JavaScript, TagXSS, map[string]NodeViewEngine{
	"ejs":        {Extension: "ejs", Methods: []string{"__express", "renderFile"}},
	"ejs-locals": {Extension: "ejs", Itself: true},
	"hbs":        {Extension: "hbs", Methods: []string{"__express"}},
	"pug":        {Extension: "pug", Methods: []string{"renderFile"}},
})

// NodeTemplateEngine is what the reader holds for an engine that compiles the source of a
// template.
type NodeTemplateEngine struct {
	Methods []string // the members whose first argument is compiled as the source of a template
	// Itself: the module is the function, as lodash.template is. Only the default and the
	// namespace import count.
	Itself bool
}

// NodeTemplateEngines are the engines whose call makes a record of a template source, by the
// name of the module. The record shows the module and the member, as "ejs.render", or the
// module alone where the call is of the binding itself.
var NodeTemplateEngines = declare(lang.JavaScript, TagCode, map[string]NodeTemplateEngine{
	"ejs":             {Methods: []string{"render", "compile"}},
	"handlebars":      {Methods: []string{"compile"}},
	"pug":             {Methods: []string{"render", "compile"}},
	"nunjucks":        {Methods: []string{"renderString"}},
	"lodash":          {Methods: []string{"template"}},
	"underscore":      {Methods: []string{"template"}},
	"lodash.template": {Methods: []string{"default"}, Itself: true},
})
```

- **Each row type is what the reader held beside the name.** Every field is read by the reader.
- **23 rows with 16 different names.** [D-8](#d-8--the-count-and-the-cost-of-a-lookup) has the number for each table.
- **A module is a row of several tables, on purpose.** `handlebars`, `ejs`, `pug` and `hbs` are. Each table says another
  thing of the module, with another list of members, and
  [a name with two meanings is two rows in two tables](implementation-plan.md#risks-and-who-sees-each-failure).
  `NodePageCompilers` gives `handlebars` the member `render`, which `NodeTemplateEngines` does not: the reader held it
  so ([section 10](#10-open-questions)).
- **Ten rows lead to a credit:** the rows of `NodeOutputLibraries` but `marked`, and the rows of `NodeViewEngines`. A
  row of `NodeUnescapedMarkups` takes a credit away. A row of `NodePageCompilers` and of `NodeTemplateEngines` gives a
  record its place or adds a record.
- **The constants are the packages whose version the reader asks.** Each is the name of a row, which
  `TestNodeOutputPackageNames` holds, as `TestNodeModuleNames` does for the constants of the second slice.

### D-6 · How the reader asks

The whole change of the reader (*prototype*). Nothing else in them changes.

```diff
=== code_redirect.go
@@ -473,11 +473,6 @@ func mergeInterpreterUse(a, b analysis.CandidateUse) analysis.CandidateUse {
 
-// jsTemplateEngines maps an engine module to the calls that compile their
-// first argument as template source (close-findings-gaps D-24).
-var jsTemplateEngines = map[string][]string{
-	"ejs": {"render", "compile"}, "handlebars": {"compile"}, "pug": {"render", "compile"},
-	"nunjucks": {"renderString"}, "lodash": {"template"}, "underscore": {"template"}, "lodash.template": {"default"},
-}
-
 // templateEngineCall recognises a verified engine call on an unshadowed
-// import binding: engine.method(source, ...).
+// import binding: engine.method(source, ...). The engines and the calls that
+// compile their first argument as template source are the rows of
+// analysispacks.NodeTemplateEngines (close-findings-gaps D-24).
 func templateEngineCall(m *sourceModule, call *sitter.Node, name, root string) (string, bool) {
@@ -487,11 +482,11 @@ func templateEngineCall(m *sourceModule, call *sitter.Node, name, root string) (
 	}
-	methods := jsTemplateEngines[imp.module]
+	engine, _ := analysispacks.NodeTemplateEngines.Get(imp.module)
 	parts := strings.Split(name, ".")
 	switch {
-	case len(parts) == 2 && (imp.name == "default" || imp.name == "*") && containsString(methods, parts[1]):
+	case len(parts) == 2 && (imp.name == "default" || imp.name == "*") && containsString(engine.Methods, parts[1]):
 		return imp.module + "." + parts[1], true
-	case len(parts) == 1 && containsString(methods, imp.name):
+	case len(parts) == 1 && containsString(engine.Methods, imp.name):
 		return imp.module + "." + imp.name, true
-	case len(parts) == 1 && imp.module == "lodash.template" && (imp.name == "default" || imp.name == "*"):
-		return "lodash.template", true
+	case len(parts) == 1 && engine.Itself && (imp.name == "default" || imp.name == "*"):
+		return imp.module, true
 	}
=== code_stored_links.go
@@ -9,2 +9,3 @@ import (
 	"github.com/zazzcode/zazzles/scan/internal/analysis"
+	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
 )
@@ -210,3 +211,3 @@ func (s *moduleSet) htmlSanitizerCall(m *sourceModule, call *sitter.Node, depth
 			if imp, ok := target.imports[callee.Utf8Text(target.src)]; ok {
-				found = found || imp.module == "sanitize-html"
+				found = found || imp.module == analysispacks.NodeSanitizeHTML
 			} else if !found && inner != call {
=== xss_protection.go
@@ -87,3 +87,3 @@ func (f *flow) dependencyProtection(dependency analysis.Dependency, context stri
 		if mode == "markdown" {
-			if _, ok := f.set.bypassAdvisory(m.file, "marked"); ok {
+			if _, ok := f.set.bypassAdvisory(m.file, analysispacks.NodeMarked); ok {
 				mode = "ineffective"
@@ -93,3 +93,3 @@ func (f *flow) dependencyProtection(dependency analysis.Dependency, context stri
 			mode = "sanitize"
-			if _, ok := f.set.bypassAdvisory(m.file, "sanitize-html"); ok {
+			if _, ok := f.set.bypassAdvisory(m.file, analysispacks.NodeSanitizeHTML); ok {
 				mode = "ineffective"
@@ -194,10 +194,3 @@ func verifiedOutputProtection(m *sourceModule, call *sitter.Node) string {
 	}
-	if imp.module == "marked" {
-		// Rich-HTML conversion, never a protection; kept out of the catalog.
-		if len(parts) == 1 || method == "parse" {
-			return "markdown"
-		}
-		return ""
-	}
-	row, ok := xssLibraryForms[imp.module]
+	row, ok := analysispacks.NodeOutputLibraries.Get(imp.module)
 	if !ok {
@@ -205,7 +198,6 @@ func verifiedOutputProtection(m *sourceModule, call *sitter.Node) string {
 	}
-	// A row without methods accepts only a direct call of the import binding.
 	// dompurify's mode (sanitize_dom) applies only in browser code: without a
 	// DOM window, for example in Node, DOMPurify returns its input.
-	if len(row.Methods) == 0 && len(parts) == 1 || slices.Contains(row.Methods, method) {
-		return row.RecognizerMode()
+	if row.Itself && len(parts) == 1 || slices.Contains(row.Methods, method) {
+		return row.Mode
 	}
@@ -214,14 +206,2 @@ func verifiedOutputProtection(m *sourceModule, call *sitter.Node) string {
 
-// xssLibraryForms maps a module to its recognized XSS library row in the
-// protection-form catalog, the only source of the module and method table.
-var xssLibraryForms = func() map[string]analysispacks.ProtectionForm {
-	out := map[string]analysispacks.ProtectionForm{}
-	for _, p := range analysispacks.ProtectionForms() {
-		if p.Basis == analysispacks.ProtectionRecognized && p.Library != "" && slices.Contains(p.Kinds, "xss_candidate") {
-			out[p.Library] = p
-		}
-	}
-	return out
-}()
-
 // neutralStringCall reports a call that keeps its string content: join, toString, trim.
@@ -259,9 +239,7 @@ func (f *flow) handlebarsSafeString(dependency analysis.Dependency) bool {
 		parts := strings.Split(n.ChildByFieldName("constructor").Utf8Text(m.src), ".")
-		if len(parts) < 2 || parts[len(parts)-1] != "SafeString" || shadowed(n, parts[0], m.src) || bindingReassigned(m, parts[0]) {
+		row, ok := analysispacks.NodeUnescapedMarkups.Get(m.imports[parts[0]].module)
+		if !ok || !slices.Equal(parts[1:], row.Class) || shadowed(n, parts[0], m.src) || bindingReassigned(m, parts[0]) {
 			continue
 		}
-		imp, ok := m.imports[parts[0]]
-		if ok && ((imp.module == "handlebars" && len(parts) == 2) || (imp.module == "hbs" && len(parts) == 3 && parts[1] == "handlebars")) {
-			return true
-		}
+		return true
 	}
=== xss_template_flow.go
@@ -4,2 +4,3 @@ import (
 	"path/filepath"
+	"slices"
 
@@ -154,3 +155,3 @@ func (f *flow) templateCall(call, fn, args *sitter.Node) (value, bool) {
 	}
-	if (library == "pug" || library == "ejs" || library == "handlebars") && (method == "compile" || method == "render") && args.NamedChildCount() > 0 {
+	if compiler, _ := analysispacks.NodePageCompilers.Get(library); slices.Contains(compiler.Methods, method) && args.NamedChildCount() > 0 {
 		v := f.eval(args.NamedChild(0))
=== xss_templates.go
@@ -11,2 +11,3 @@ import (
 	"github.com/zazzcode/zazzles/scan/internal/analysis"
+	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
 	"github.com/zazzcode/zazzles/scan/internal/parse"
@@ -461,5 +462,5 @@ func (f *flow) verifiedTemplateEngine(extension string) bool {
 		}
-		verified = ok && !bindingReassigned(m, name) && !shadowed(call, name, m.src) &&
-			((extension == "ejs" && ((imp.module == "ejs-locals" && engine.Kind() == "identifier") || (imp.module == "ejs" && (method == "__express" || method == "renderFile")))) ||
-				(extension == "hbs" && imp.module == "hbs" && method == "__express") || (extension == "pug" && imp.module == "pug" && method == "renderFile"))
+		row, known := analysispacks.NodeViewEngines.Get(imp.module)
+		verified = ok && !bindingReassigned(m, name) && !shadowed(call, name, m.src) && known && row.Extension == extension &&
+			(row.Itself && engine.Kind() == "identifier" || slices.Contains(row.Methods, method))
 	})
=== xss_versions.go
@@ -2,3 +2,7 @@ package langjs
 
-import "fmt"
+import (
+	"fmt"
+
+	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
+)
 
@@ -14,5 +18,5 @@ type sanitizerAdvisory struct {
 var sanitizerAdvisories = []sanitizerAdvisory{
-	{"marked", "CVE-2016-10531", [3]int{0, 0, 0}, [3]int{0, 3, 6}, "https://github.com/advisories/GHSA-vfvf-mqq8-rwqc", "sanitize: true lets entity-encoded javascript: link URIs through"},
-	{"sanitize-html", "CVE-2016-1000237", [3]int{0, 0, 0}, [3]int{1, 4, 3}, "https://advisories.gitlab.com/pkg/npm/sanitize-html/CVE-2016-1000237", "sanitization is not applied recursively"},
-	{"sanitize-html", "CVE-2026-44990", [3]int{2, 17, 3}, [3]int{2, 17, 4}, "https://github.com/advisories/GHSA-rpr9-rxv7-x643", "default options pass xmp raw text through as live markup"},
+	{analysispacks.NodeMarked, "CVE-2016-10531", [3]int{0, 0, 0}, [3]int{0, 3, 6}, "https://github.com/advisories/GHSA-vfvf-mqq8-rwqc", "sanitize: true lets entity-encoded javascript: link URIs through"},
+	{analysispacks.NodeSanitizeHTML, "CVE-2016-1000237", [3]int{0, 0, 0}, [3]int{1, 4, 3}, "https://advisories.gitlab.com/pkg/npm/sanitize-html/CVE-2016-1000237", "sanitization is not applied recursively"},
+	{analysispacks.NodeSanitizeHTML, "CVE-2026-44990", [3]int{2, 17, 3}, [3]int{2, 17, 4}, "https://github.com/advisories/GHSA-rpr9-rxv7-x643", "default options pass xmp raw text through as live markup"},
 }
```

**Why each gives the same answer.**

| Changed place | Why it is the same |
| --- | --- |
| `verifiedOutputProtection` | For `marked` the reader returned `markdown` when the binding itself is called or the member is `parse`: the row has `Itself` and the method `parse`. For a row of the catalog it took the binding itself when the row has no methods, or a listed member: `Itself` is "no methods". A module that is no row gives the empty string in both |
| `xssLibraryForms` | The same rows by the same rule, made in `analysispacks`. `row.Mode` is what `RecognizerMode` returned |
| `handlebarsSafeString` | `handlebars` with exactly `SafeString` after the binding, or `hbs` with `handlebars` and `SafeString`: `slices.Equal` with `Class` says both, and a constructor of one name equals no class. The same conditions are joined in another order. `shadowed` and `bindingReassigned` read and change nothing, and are asked after the cheap test, as before |
| `templateEngineCall` | `engine.Methods` is the value of the map, and the zero row has none, as a missing key had. `Itself` is true for `lodash.template` only, and `imp.module` is then that text |
| `templateCall` | The same modules with `compile` and `render`. A library that is no row gives the zero row, whose methods contain nothing |
| `verifiedTemplateEngine` | For each module the extension, and either the binding as an identifier or one of the members. `method` is empty when the engine is no member, and no row has an empty method |
| The constants | The same text |

### D-7 · The names test and the name of a package

**The rule does not change.** [Rule A as the second slice left it](22-js-module-operations.md#d-6--the-names-test-and-a-name-of-one-word)
treats the name of a package as it treats the name of a function. No file of the names test is edited.

- **A name with a dot** is looked for in every reader and wherever it stands in a literal. This slice has one:
  `lodash.template`.
- **A name of one word** is looked for in `langjs` and in `parse`, as a whole literal or between spaces. The test
  takes a hyphen as a part of a word, so `sanitize-html`, `escape-html`, `ejs-locals` and `isomorphic-dompurify` are
  names of one word, as `he`, `ejs` and `marked` are.

**What was weighed** against [nothing fragile](../../../standards/design-principles.md#4-nothing-fragile):

| Answer | What it costs | Why not, or why |
| --- | --- | --- |
| A rule of its own for a package name: it fails only where a literal is compared with the module of an import | The test reads literals and not what a literal is compared with. It would need the types of the reader | **No.** That is [the analyzer](implementation-plan.md#enforcement-by-an-analyzer), contract 27, and not a form to add to a test |
| The words `ejs`, `pug`, `hbs` and `handlebars` on a list of words that are also extensions | One line for a word | **No.** A new `"ejs"` that is compared with a module would pass. The plan and the second slice refused such a list for the same reason |
| Names for the extensions in the reader, so that each word stands once | An edit of more reader files for the sake of a test | **No.** It moves nothing into a table |
| **The rule as built, with a line for each place of another meaning** | The lines below | **Yes.** It is the stopgap that the plan describes, and the lines are the list that the analyzer takes over |

**The 13 lines** (*prototype*), added to `scan/cli/testdata/reader-names-other-meanings.txt`, which is kept sorted.
With the 16 of the second slice the file has 29. The fields are separated by tabs.

```text
langjs	path_render.go	flow.pathRenderCall	hbs	the view engine of Express whose layout option names a file: the setting, the extension and the package, of a path record
langjs	pollution_lodash.go	lodashMergeVersion	lodash	the same package, read for the family pollution: its names have not moved to a table yet
langjs	pollution_lodash.go	lodashPollutionVersion	lodash	the same package, read for the family pollution: its names have not moved to a table yet
langjs	pollution_lodash.go	pollutionImport	lodash	the same package, read for the family pollution: its names have not moved to a table yet
langjs	template_tags.go	readTemplate	ejs	the extension of a page file, which selects the reader of its tags
langjs	template_tags.go	readTemplate	handlebars	the extension of a page file, which selects the reader of its tags
langjs	template_tags.go	readTemplate	hbs	the extension of a page file, which selects the reader of its tags
langjs	template_tags.go	readTemplate	pug	the extension of a page file, which selects the reader of its tags
langjs	xss_protection.go	flow.xssPathProtection	marked	a word of the saved reason of the protection "ineffective"
langjs	xss_protection.go	flow.xssPathProtection	sanitize-html	a word of the saved reason of the protection "ineffective"
langjs	xss_templates.go	flow.renderFields	pug	the extension of a page file
langjs	xss_templates.go	flow.renderTemplate	ejs	the extension of a page file
langjs	xss_templates.go	flow.writeField	ejs	the extension of a page file
```

- **7 lines are the extension of a page file.** `ejs`, `hbs`, `handlebars` and `pug` are also what a page file is
  called. The reader chooses how it reads a page by that word.
- **3 lines are no other meaning.** `lodash` in `pollution_lodash.go` is the same package, read for the family
  `pollution`, whose names have not moved. The lines say so, and the move of that family removes them.
- **2 lines are words of a saved sentence,** the reason of the protection `ineffective`, which names `marked` and
  `sanitize-html`.
- **1 line is `hbs` in `pathRenderCall`,** where one word is the setting of Express, the extension and the package
  whose version is asked ([D-10](#d-10--what-stays-in-the-reader-named)).

**The cases, shown on the prototype** (*prototype*). Each was added to a copy, the test was run, and the copy was
restored.

| Added | Result |
| --- | --- |
| `"sanitize-html"`, `"dompurify"`, `"ejs"` or `"he"` in a new declaration of `langjs`; `"isomorphic-dompurify"` in `parse` | Fails. A name that the table takes from the catalog is held like any other |
| `"lodash.template"` in `langpy`; `"call of lodash.template("` in `langphp` | Fails: a name with a dot is looked for in every reader |
| `analysispacks.NodeOutputLibraries` in `langpy` | Fails by rule B |
| `"ejs"`, `"marked"`, `"sanitize-html"` and `"he"` in `langphp`; `"entities"` in `langpy` | Passes: a name of one word is no name in the reader of another language |
| `".ejs"`, `"ejs.render"`, `"hbs.render.layout"`, `"sanitize-html/lib"`, `"he.encode"`, `"marked@0.3.5"`, `"pug,ejs"` in `langjs` | Passes: a name of one word joined to other text, as [the second slice lists it](22-js-module-operations.md#what-passes-the-names-test-after-the-change) |
| `"SafeString"`, `"__express"`, `"renderFile"` in `langjs` | **Passes, and this is new.** They are values of a row, not names of a row |
| `analysispacks.NodeMarked` in `langpy` | **Passes.** Rule B looks for the tables of another language, and a constant is no table |
| A new comparison with `"sanitize-html"` or `"marked"` inside `xssPathProtection`, such as a test of `imp.module` against both names that returns `sanitized`; a new comparison of a module with `"ejs"` inside `renderTemplate` | **Passes.** A line of other meanings is keyed by file, declaration and word, so it hides every new use of that word in that declaration. It holds for every line of the file, as [the second slice says](22-js-module-operations.md#what-passes-the-names-test-after-the-change). Here it would hide a new credit |
| `"he said so"`, `"a value marked as safe"`, `"HTML entities are kept"`, `"an underscore"` in `langjs`; `"the value is marked"` in `parse` | **Fails, although none is a name of a library.** `he`, `marked`, `entities` and `underscore` are ordinary words. It is loud, and each costs one line with the reviewer's reading |

**What this says about the test.** It holds these names with the lines above, each of which opens its declaration to the
word. It has new blind places, and ordinary words will give false alarms. None of that is a reason to change the rule in
this slice. It is evidence for [the analyzer](implementation-plan.md#enforcement-by-an-analyzer): a check that knows
what a literal is compared with needs none of these lines, sees a member name, and does not read a sentence. Until it
covers `langjs`, the reviewer of a change to this reader looks for the member names with the search of
[D-1](#d-1--the-46-literals-and-what-replaces-each).

**The counted words** (*prototype*). 7 words leave `langjs`, and no word comes into or leaves another reader:
`__express`, `ejs-locals`, `lodash.template`, `nunjucks`, `renderFile`, `renderString` and `underscore`. The printed
counts of `langjs` go from 3,019 to 3,012 words and from 18,639 to 18,603 places when `langjs` is at `d94f67e56`.
`marked`, `sanitize-html`, `handlebars`, `hbs`, `ejs`, `pug` and `lodash`, and the other member names, stay words of the
reader at other places: an extension, a sentence, or an ordinary word such as `render`. The other packages of the
catalog were no words of the reader before this slice either.

### D-8 · The count and the cost of a lookup

- **`TestDeclaredFactsCount`** gets these lines, in the map that a change of a table edits by design:
  `"javascript/code/NodeTemplateEngine": 7`, `"javascript/xss/NodeOutputLibrary": 7`,
  `"javascript/xss/NodePageCompiler": 3`, `"javascript/xss/NodeUnescapedMarkup": 2` and
  `"javascript/xss/NodeViewEngine": 4`. No existing line changes. This test is the one place that states a number of
  rows.
- **`declared_facts_javascript_output_test.go`** (*new*; *prototype*) is this:

```go
package analysispacks

import (
	"slices"
	"testing"
)

// TestNodeOutputLibrariesAreTheCatalog holds the table of the output libraries to its one
// source: each recognized row of the protection-form catalog that names a library is a row of
// the table with the same methods and the same mode, and the table has one other row, the
// package that makes markup and protects nothing. TestDeclaredFactsCount holds the number.
func TestNodeOutputLibrariesAreTheCatalog(t *testing.T) {
	catalog := map[string]ProtectionForm{}
	for _, p := range ProtectionForms() {
		if p.Basis == ProtectionRecognized && p.Library != "" {
			if _, twice := catalog[p.Library]; twice {
				t.Errorf("%s: two rows of the catalog name this library", p.Library)
			}
			catalog[p.Library] = p
		}
	}
	for library, p := range catalog {
		row, ok := NodeOutputLibraries.Get(library)
		if !ok || !slices.Equal(row.Methods, p.Methods) || row.Itself != (len(p.Methods) == 0) || row.Mode != p.RecognizerMode() || row.Mode == "" {
			t.Errorf("%s: row %+v, found %v; the catalog has the methods %q and the mode %q", library, row, ok, p.Methods, p.RecognizerMode())
		}
	}
	var other []string
	for _, name := range NodeOutputLibraries.Names() {
		if _, ok := catalog[name]; !ok {
			other = append(other, name)
		}
	}
	if !slices.Equal(other, []string{NodeMarked}) {
		t.Errorf("rows that are no library of the catalog: %q, want only %q", other, NodeMarked)
	}
	// No mode of the catalog is the mode of the package that protects nothing.
	converter, _ := NodeOutputLibraries.Get(NodeMarked)
	for library, p := range catalog {
		if p.RecognizerMode() == converter.Mode {
			t.Errorf("%s has the mode %q of %s, which protects nothing", library, converter.Mode, NodeMarked)
		}
	}
}

// TestNodeOutputPackageNames holds the two names that the reader asks a version for to
// their rows, and says what a row of an engine of Express and of a class of markup must have.
func TestNodeOutputPackageNames(t *testing.T) {
	if row, ok := NodeOutputLibraries.Get(NodeMarked); !ok || row.Mode != "markdown" {
		t.Errorf("%s: row %+v, found %v", NodeMarked, row, ok)
	}
	if row, ok := NodeOutputLibraries.Get(NodeSanitizeHTML); !ok || row.Mode != "sanitize_html" {
		t.Errorf("%s: row %+v, found %v", NodeSanitizeHTML, row, ok)
	}
	for _, name := range NodeViewEngines.Names() {
		if row, _ := NodeViewEngines.Get(name); row.Extension == "" || row.Itself == (len(row.Methods) > 0) {
			t.Errorf("%s: row %+v has no extension, or both a member and the binding itself, or neither", name, row)
		}
	}
	for _, name := range NodeUnescapedMarkups.Names() {
		if row, _ := NodeUnescapedMarkups.Get(name); len(row.Class) == 0 {
			t.Errorf("%s: no class", name)
		}
	}
}

// TestNodeOutputLookupAllocatesNothing fails when a lookup of one of the five tables
// allocates: the reader asks for every call on a path to a page.
func TestNodeOutputLookupAllocatesNothing(t *testing.T) {
	names := []string{"sanitize-html", "marked", "handlebars", "ejs", "lodash.template", "express", ""}
	found := 0
	allocations := testing.AllocsPerRun(1000, func() {
		for _, name := range names {
			if _, ok := NodeOutputLibraries.Get(name); ok {
				found++
			}
			if _, ok := NodeUnescapedMarkups.Get(name); ok {
				found++
			}
			if _, ok := NodePageCompilers.Get(name); ok {
				found++
			}
			if _, ok := NodeViewEngines.Get(name); ok {
				found++
			}
			if _, ok := NodeTemplateEngines.Get(name); ok {
				found++
			}
		}
	})
	if allocations != 0 {
		t.Errorf("a lookup allocates %v times, want 0", allocations)
	}
	if found == 0 {
		t.Error("no name was found")
	}
}

// BenchmarkNodeOutputLookup measures the lookup that the reader makes for two calls of an
// import on a path to a page: one of a package that protects and one of a package that is no
// row. BenchmarkNodeOutputReaderLookup is the same as the reader had it before: one
// comparison with a name, then one read of a plain map of the rows of the catalog.
func BenchmarkNodeOutputLookup(b *testing.B) {
	found := 0
	b.ReportAllocs()
	for b.Loop() {
		found += nodeOutputLookup("isomorphic-dompurify") + nodeOutputLookup("express")
	}
	if found == 0 {
		b.Fatal("no name was found")
	}
}

//go:noinline
func nodeOutputLookup(module string) int {
	if row, ok := NodeOutputLibraries.Get(module); ok {
		return len(row.Mode)
	}
	return 0
}

func BenchmarkNodeOutputReaderLookup(b *testing.B) {
	plain := map[string]ProtectionForm{}
	for _, p := range ProtectionForms() {
		if p.Basis == ProtectionRecognized && p.Library != "" {
			plain[p.Library] = p
		}
	}
	lookup := func(module string) int {
		if module == NodeMarked {
			return 2
		}
		if row, ok := plain[module]; ok {
			return len(row.RecognizerMode())
		}
		return 0
	}
	found := 0
	b.ReportAllocs()
	for b.Loop() {
		found += lookup("isomorphic-dompurify") + lookup("express")
	}
	if found == 0 {
		b.Fatal("no name was found")
	}
}
```

On an Apple M6, with other work running, in three runs of five: 15.6 to 17.3 ns for `BenchmarkNodeOutputLookup`,
median 16.8, and 20.9 to 24.4 ns for `BenchmarkNodeOutputReaderLookup`, median 22.2, with 0 allocations for both
(*prototype*). The ratio is 0.76: the row of the table is smaller than the row of the catalog that the reader's map
copied. `BenchmarkPipelineMixed` gave a median of 33,326 `allocs/op` on the base and 33,327 with the change, and for
its second case 33,355 and 33,361 (*prototype*).

**How many lookups there are.** `verifiedOutputProtection` asks for a call with one argument on a path to a page
whose callee starts with an import: one map read, where it made one comparison and one map read.
`templateEngineCall` and `templateCall` make the one map read that they made, or one in place of three comparisons.
`verifiedTemplateEngine` and `handlebarsSafeString` make one map read in place of up to four comparisons.

**Scan time** is measured as [contract 20 gives it](20-python-command-calls.md#d-7--the-count-and-the-cost-of-a-lookup),
with Juice Shop as the sample of this slice and vuln-django-play-plus as the control that has no JavaScript. Wall
times are recorded and gate nothing. **The builder reports the `user` line of `time` beside the `real` line,** because
other work on the computer changes the first far less than the second.

For this page the two binaries were run in turn while other agents used the computer (*prototype*). Five runs of
Juice Shop took 18.1 to 24.6 s with the base and 19.8 to 33.6 s with the change, medians 19.7 and 28.2, and three
more runs in the same hour took 25.6 to 66.5 s with either. That spread is the load of the computer: in those three
runs the processor time was 32.6, 32.7 and 33.4 s with the base and 32.8, 32.9 and 34.0 s with the change. The
control took 1.2 to 2.1 s with the base and 1.1 to 2.0 s with the change. So no slower scan was measured, and no
quiet measurement was made.

### D-9 · The proof that nothing moved, and that no credit changed

| What | Command | On the base (*run*) | With the change (*prototype*) |
| --- | --- | --- | --- |
| The code that the slice replaces | `go test ./scan/internal/langjs -run 'TestOutputLibraryCallShapes$' -count=1` | Green, by construction, three times | Green, golden file unchanged |
| The whole reports of its projects | The same with `ZAZZLES_OUTPUT_SHAPES_REPORTS`, then `cmp` | A file of 220 MB | The same bytes: `cmp` prints nothing |
| The fixtures | `go test ./scan/cli -run 'TestArchitectureBaseline$' -count=1` | Not run apart | `ok`, the golden file `scan/cli/testdata/architecture-baseline.json` not in the diff |
| The samples | The commands below | 3,429 lines written | `0 lines gone and 0 lines new, with 0 reports that have another digest` |
| The whole saved reports of the three JavaScript samples | The two binaries, then `cmp` | 18.2 MB, 16.6 MB and 6.9 MB | The same bytes for each |
| Every XSS record of those three, of both kinds | The script below | `xss_candidate`: Juice Shop 27, vuln-nextjs 7, oss-oopssec-store 13. `xss_data_candidate`: 25, 110 and 0 | Every saved field of every record equal, the protection, the reason, the paths and the assessment among them |
| The catalog | `go test ./scan/internal/analysispacks -count=1` | — | `ok`: the page of the catalog and its digest are as before, and no file `protection_forms*.go` is in the diff |
| Every package that imports the changed code | The command below | Not run | `ok` for every one |
| Format and vet | `gofmt -l scan` and `go vet ./scan/...` | — | Both print nothing |

```bash
# on the base, after step 2 of section 8; all paths absolute
ZAZZLES_OUTPUT_SHAPES_REPORTS="$SCRATCH/reports-base.json" \
  go test ./scan/internal/langjs -run 'TestOutputLibraryCallShapes$' -count=1
ZAZZLES_COMPARE_APPS="<SAMPLES>" ZAZZLES_COMPARE_OUT="$SCRATCH/lines-base.txt" \
  go test ./scan/cli -run 'TestCompareApplications$' -count=1 -timeout 60m -v
go build -o "$SCRATCH/scan-base" ./cmd/scan
# at the head: the equal mode fails on any difference
ZAZZLES_OUTPUT_SHAPES_REPORTS="$SCRATCH/reports-head.json" \
  go test ./scan/internal/langjs -run 'TestOutputLibraryCallShapes$' -count=1
cmp "$SCRATCH/reports-base.json" "$SCRATCH/reports-head.json"
ZAZZLES_COMPARE_APPS="<SAMPLES>" ZAZZLES_COMPARE_OUT="$SCRATCH/lines-head.txt" \
  ZAZZLES_COMPARE_WITH="$SCRATCH/lines-base.txt" ZAZZLES_COMPARE_EQUAL=1 \
  go test ./scan/cli -run 'TestCompareApplications$' -count=1 -timeout 60m -v
go build -o "$SCRATCH/scan-head" ./cmd/scan
# the saved protection and status of every XSS record of the three JavaScript samples.
# pwd -P resolves a linked sample folder: a linked root gives an empty report.
for app in juice-shop vuln-nextjs oss-oopssec-store; do root="$(cd "<SAMPLES>/$app" && pwd -P)"; for b in base head; do
  "$SCRATCH/scan-$b" --analyze --json --output-dir "" "$root" > "$SCRATCH/$app-$b.json"
done; cmp "$SCRATCH/$app-base.json" "$SCRATCH/$app-head.json" && echo "$app: equal"; done
python3 - "$SCRATCH" <<'EOF'
import json, sys
failed = False
for app in ["juice-shop", "vuln-nextjs", "oss-oopssec-store"]:
    for kind in ["xss_candidate", "xss_data_candidate"]:
        rows = {}
        for b in ["base", "head"]:
            report = json.load(open(f"{sys.argv[1]}/{app}-{b}.json"))
            rows[b] = [json.dumps(u, sort_keys=True) for u in report["uses"] if u["kind"] == kind]
        equal = rows["base"] == rows["head"]
        print(app, kind, len(rows["base"]), len(rows["head"]), "equal" if equal else "DIFFERENT")
        failed = failed or not equal or (kind == "xss_candidate" and not rows["base"])
sys.exit("a record differs, or a report has no XSS record: is the sample folder a link?" if failed else 0)
EOF
# every package that imports the changed code, found and not listed by hand
go test -count=1 $(go list -f '{{.ImportPath}} {{join .Imports " "}} {{join .TestImports " "}} {{join .XTestImports " "}}' ./... \
  | grep -E 'scan/internal/(langjs|analysispacks)( |$)' | cut -d' ' -f1 | sort -u)
```

- `TestCompareApplications` is skipped without `ZAZZLES_COMPARE_APPS`, so `-v` is needed to see that it ran.
- **The ten packages** that the last command finds on the base are `scan/cli`, and `analysispacks`, `judge`,
  `langjava`, `langjs`, `langphp`, `langpy`, `parse`, `pipeline` and `report` under `scan/internal` (*run*).
- **The two kinds of XSS record.** A record of the kind `xss_candidate` holds the protection of an output. A record of
  the kind `xss_data_candidate` is about data that a page receives. The script compares every saved field of both. It
  must print the counts of the table above on both sides, when the samples are those of 2026-12-29. If the base moved,
  the counts of the base hold, and none of the first kind is 0.
- **A status without a model.** These scans send no request, so the assessment of every record is `not_run` on both
  sides. The comparison of the whole reports covers every other saved field. An equal offline report sends equal
  requests, so no judged scan is needed.
- **What the samples cannot show** is in the table of [D-2](#d-2--the-test-that-is-green-on-the-base-first). The whole
  reports of the generated projects close that gap for the forms of the test. For a form that neither has, nothing is
  shown.
- **Two samples are held out** by [contract 09](09-findings-baseline.md#d-2--the-sample-set). The builder does not open
  the two files of lines. The summary line of the test is the evidence. If the equal mode fails, the builder reports the
  number of differing lines for each sample and stops. The JavaScript samples are not held out, and the builder may read
  their reports.
- **The reports of the generated projects are made by the test and hold no sample.** The builder may read them.

### D-10 · What stays in the reader, named

Each is a name of an output library, of an engine or of a page that `langjs` still quotes after this slice.

| What | Where | Why it stays | When it moves |
| --- | --- | --- | --- |
| `ejs`, `hbs`, `handlebars`, `pug` and `jade` as the extension of a page file | `readTemplate` in `template_tags.go`; `renderTemplate`, `renderFields` and `writeField` in `xss_templates.go`; with a dot in `xss_response.go`, `xss_template_flow.go` and `js_summary_witness.go` | A word for how a page is written. Each arm reads a page with code of its own | With the framework names, T1-10, or never: it is a word of a file format |
| `hbs` as the engine of Express, and the operation `hbs.render.layout` | `pathRenderCall` in `path_render.go`, four literals | An operation of the family `path` with its own contract. The plan did not list it for this step | The next move of the path operations of this reader |
| `lodash`, with the prefixes `lodash/` and `lodash.` and the names of its members | `pollution_lodash.go` | The family `pollution`, with spelling logic of its own | A move of its own. It removes its lines of other meanings |
| The list `sanitizerAdvisories`: identifiers, version ranges, links | `xss_versions.go` | It is data about versions, which contract 23 gives a place with the checked range of a row. A test reads the list by its name and its fields | Contract 23 |
| The reason of `ineffective`, and the reason for a `SafeString` | `xssPathProtection` in `xss_protection.go`; `recordXSS` in `xss_response.go` | Saved sentences. A change of one is a change of output | With contract 24, if the report line replaces them |
| `SafeString`, `registerHelper`, `addFilter` and the like, in a pattern | `helperFile` in `page_templates.go` | A pattern over the text of a file, which [a table does not hold](implementation-plan.md#where-the-tag-approach-fails-or-is-weak) | T1-9, or it stays and is counted |
| The modes `markdown`, `encode`, `sanitize`, `sanitize_html`, `sanitize_dom` | `dependencyProtection` in `xss_protection.go` | The scanner's own words for what a call does, and no name of a library | They do not move |
| `vm`, `node:vm`, `vm2`, `notevil`, `safe-eval`, `static-eval`, `mathjs`, `expr-eval` and their members | `interpreterCall` in `code_redirect.go` | Libraries that run code. They are no template engine | A next move of this reader, of the category `code` |
| `mongodb` in `storePackages` | `package_origin.go` | A database package of the family `nosql`. [The roadmap names it under T1-3](#10-open-questions), and it is no output library | With the database names, T1-7 |
| `view engine`, `engine`, `set`, `render` | `xss_templates.go`, `path_render.go` | Names of Express | T1-10 |
| `dangerouslySetInnerHTML`, and the trusted values of Angular | `xss_react.go`, `next_pages.go`, `xss_angular_links.go` | Framework names | T1-10 |

### Language-specific conditionals

**There is none in shared code.** `declared_facts.go` gains constants and no branch. `lang.JavaScript` in the
declarations is a registration entry: no behavior of a scan reads it. The row types and the constants of
`declared_facts_javascript.go` are data for one language in a shared package; only `langjs` reads them, and rule B fails
when another reader reads a table.

**The catalog is read by the rows file, inside one package.** `NodeOutputLibraries` reads the rows of the catalog
whose kind is `xss_candidate`. Every such row has the language `javascript` today (*code*). The declaration tests no
language: it takes the rule of `xssLibraryForms` as it was. If the catalog gains a row of another language with a
library, that row must not become a row of this table, and its contract says how.

### The five questions

1. **Which pattern is this?** A reader decides what a call does to a value by comparing the module of a proven import,
   and a member of it, with names that it holds. The names are data, and data belongs in one place. The proof of the
   import and the comparison stay in the reader.
2. **Which rule finds it, and which three cases show that?** The reader asks the table where it compared strings. The
   three cases are a package that changes a value on its way to a page (`verifiedOutputProtection`), an engine that
   takes the source of a template, at two places with two lists (`templateEngineCall`, `templateCall`), and a name
   that says something else of the same module (`verifiedTemplateEngine`, `handlebarsSafeString`).
3. **Does it hold in every supported language?** The types and the names test are shared and name no language.
   `analysispacks` owns them. This slice moves names of JavaScript and TypeScript only. No form needs new reading.
4. **What is the simplest version, and what would be lost?** Moving `jsTemplateEngines` and `marked` and leaving the
   rest. Lost: the other lists of engines and `sanitize-html` would stay quoted, the names of the catalog would be no
   rows, and the next slice would meet them as this one did. Two tables for the output libraries and a rewrite of the
   catalog were both built or drawn and left out ([D-3](#d-3--the-catalog-stays-the-source-of-its-six-names)).
5. **How does it fail, and does somebody see it?** A row that differs from what the reader held fails
   `TestOutputLibraryCallShapes`, as the wrong changes of [D-2](#d-2--the-test-that-is-green-on-the-base-first)
   showed. A table that leaves the catalog fails `TestNodeOutputLibrariesAreTheCatalog`. A name of a row that comes
   back fails `TestReaderNames`. A member name that comes back does not: the search of
   [D-1](#d-1--the-46-literals-and-what-replaces-each) and the reviewer see it. A lookup that allocates fails its
   test. The builder sees each before the pull request opens.

## 5. Agent implementation rules

- Work only in the assigned checkout and branch. Verify both before the first edit. Commit and push the feature
  branch; never merge. Open a draft and run `pr-review-fix-loop`.
- Follow [section 8](#8-execution-sequence) in order. Step 1 is committed before any product file is touched.
- No paid model call, no judged scan, no download.
- Scan only the folder `<SAMPLES>` that the lead named. Do not open the files of lines that
  `TestCompareApplications` writes.
- Put scratch files, the two binaries, the reports of the first test, the saved reports and the files of lines outside
  the repository. Write no path of one computer into a tracked file or into the pull request.
- A subagent gets an explicit model, and its description starts with the model in brackets. The report lists each
  one with its model. No Fable subagent.
- Record phases, deviations and evidence in the run log.

**Halt and tell the lead when**

- the golden file of step 1 has another hash than [D-2](#d-2--the-test-that-is-green-on-the-base-first) gives while
  `langjs` is at `d94f67e56`, or the test is not green on the base, or two runs on the base give different files;
- `TestOutputLibraryCallShapes` fails after the change, and the cause is not a slip in a row or in the edit of
  [D-6](#d-6--how-the-reader-asks). Never edit the test or its golden file to make it pass;
- the two files of whole reports differ, the equal mode of `TestCompareApplications` reports a difference, a saved
  report of a JavaScript sample differs, the protection or the status of one XSS record differs, or
  `TestArchitectureBaseline` fails. **A part whose difference cannot be removed without a change of behavior does not
  move in this slice:** put its literals back, and report it;
- an existing test, fixture or golden file would have to change, other than those of
  [criterion 13](#6-acceptance-criteria), or a file `protection_forms*.go` would have to change;
- the search of [D-1](#d-1--the-46-literals-and-what-replaces-each) prints a line that this page does not list, or the
  names test asks for a line of other meanings that [D-7](#d-7--the-names-test-and-the-name-of-a-package) does not give;
- the words that leave `langjs` are not exactly those of [D-7](#d-7--the-names-test-and-the-name-of-a-package), or a
  word comes into or leaves any other reader;
- the diff needs a file outside [section 3](#3-scope), a method on `Table`, or a change of `declare`;
- a step cannot be built as written. Do not change a definition: report it.

## 6. Acceptance criteria

1. **The first commit** adds only `output_library_call_shapes_test.go` and its golden file, and the test is green on
   it. The golden file has the hash of [D-2](#d-2--the-test-that-is-green-on-the-base-first). *Check:* the commands
   of D-2 at that commit, and `shasum -a 256` of the golden file.
2. **The golden file is unchanged at the head, and the first test but for one line.**
   *Check:* `git diff --exit-code <first commit> HEAD -- scan/internal/langjs/testdata/output-library-call-shapes.golden.txt`;
   the same command for `scan/internal/langjs/output_library_call_shapes_test.go` shows one added line,
   `skipUnderRace(t)`, and none removed; the test is green at the head without `-race`; and
   `go run ./tools/testselect -base <base>` lists it in the line `without -race [scan]`.
3. **`declared_facts_javascript.go` gains what [D-5](#d-5--the-rows) gives:** the constants, the types and the tables,
   row by row. *Check:* `TestDeclaredFactsCount` with its new lines, `TestNodeOutputLibrariesAreTheCatalog`,
   `TestNodeOutputPackageNames`, and criterion 2.
4. **The shared code gains the constants of D-4 only.** *Check:*
   `git diff <base> HEAD -- scan/internal/analysispacks/declared_facts.go` adds the lines of
   [D-4](#d-4--what-the-shared-code-gains) and nothing else; `go doc ./scan/internal/analysispacks Table` shows the
   methods `Get` and `Names` only.
5. **The catalog is not touched, and it is the source of its names as [invariant 4](#2-invariants) says.** *Check:*
   `git diff --quiet <base> HEAD -- 'scan/internal/analysispacks/protection_forms*.go'`; and
   `grep -rn -E '"(escape-html|he|entities|dompurify|isomorphic-dompurify|sanitize-html)"' scan --include='*.go' --exclude='*_test.go'`
   prints lines of `protection_forms_xss.go` and the one line of the exception, and no other.
6. **`jsTemplateEngines` and `xssLibraryForms` are gone,** and the reader reads the rows as
   [D-6](#d-6--how-the-reader-asks) shows. *Check:* `grep -rn -E 'jsTemplateEngines|xssLibraryForms' scan` prints
   nothing.
7. **No name of a row is quoted in `langjs` or `parse`,** but at the places of the file of other meanings. *Check:* the
   search of [D-1](#d-1--the-46-literals-and-what-replaces-each) prints on the base and at the head what D-1 says; both
   outputs are in the pull request.
8. **`TestReaderNames` is green and unchanged,** and the file of other meanings has the lines that D-7 counts. *Check:*
   `git diff --quiet <base> HEAD -- scan/cli/reader_names_test.go scan/cli/reader_names_collector_test.go`; the test,
   `TestReaderNamesOfOneWord` and `TestReaderNamesCollector`; and the builder shows each row of the table of cases of
   [D-7](#d-7--the-names-test-and-the-name-of-a-package) once, by hand, and reverts it. The pull request gives the
   results.
9. **Exactly the words of [D-7](#d-7--the-names-test-and-the-name-of-a-package) leave `langjs`,** and no word comes into
   or leaves another reader. *Check:*
   `ZAZZLES_READER_WORDS=<file> go test ./scan/cli -run 'TestReaderNames$' -count=1 -v` at the commit of step 1 and at
   the head. `diff` of the two files has one line `< langjs` for each of these words and no other.
10. **The output is equal, and no credit changed.** *Check:* every row of the table of
    [D-9](#d-9--the-proof-that-nothing-moved-and-that-no-credit-changed) with its command: `cmp` of the two files of
    whole reports prints nothing; `TestArchitectureBaseline` is green with
    `scan/cli/testdata/architecture-baseline.json` not in the diff; the equal mode of `TestCompareApplications` gives
    `0 lines gone and 0 lines new, with 0 reports that have another digest`; the saved reports of the JavaScript samples
    are the same bytes; and the script prints `equal` for the XSS records of each, with the counts of that table on both
    sides, or the counts of the base if the base moved. **A report with no XSS record fails this criterion:** it is the
    sign of a linked sample folder, and an equal comparison of two empty reports is no evidence.
11. **A lookup allocates nothing.** *Check:* `TestNodeOutputLookupAllocatesNothing`, `TestNodeLookupAllocatesNothing`
    and `TestDeclaredLookupAllocatesNothing`.
12. **The cost is as before.** In one run of
    `go test ./scan/internal/analysispacks -run '^$' -bench 'NodeOutputLookup|NodeOutputReaderLookup' -benchmem -count=5`
    the median of the five values of `BenchmarkNodeOutputLookup` is at most 1.5 times the median of the five of
    `BenchmarkNodeOutputReaderLookup`. One slow value fails nothing. Run it when no other build or test runs on the
    computer; if the medians fail under load, run it again quiet before it counts as a failure, and report both runs.
    The median `allocs/op` of each case of `BenchmarkPipelineMixed` is within 0.1% of the base. The wall times of
    [D-8](#d-8--the-count-and-the-cost-of-a-lookup) are recorded and gate nothing.
13. **No existing test file, fixture or golden file is in the diff,** but the files that this criterion names. *Check:*
    `git diff --name-status <base>...HEAD` shows `M` for a test file or a file under `testdata` only at
    `scan/cli/testdata/reader-names-other-meanings.txt`, `scan/internal/analysispacks/declared_facts_test.go`,
    `scan/internal/langjs/node_module_call_shapes_test.go` and `scan/internal/langjs/race_skip_test.go`. The diff of the
    first adds the new lines of D-7 and removes none, of the second the lines of D-8 and none, and of the third
    `skipUnderRace(t)` and none. The diff of the fourth changes the comment and the message of `skipUnderRace`. The
    golden file of `TestNodeModuleCallShapes` is not in the diff.
14. **The pull request says what the move does not do.** After the test change alert, its first paragraph is the
    statement of [section 12](#12-agent-implementation-prompt) on credits, word for word. It names the rows that lead to
    a credit, says that none is checked, and lists the edited files of criterion 13 with what each gains. It does not
    say that a moved name cannot come back: it gives the table of cases of
    [D-7](#d-7--the-names-test-and-the-name-of-a-package) with what passes.
15. **`analysispacks` imports no reader.**
    *Check:* `go list -deps ./scan/internal/analysispacks | grep -E 'scan/internal/(lang(js|py|php|java)|parse)$'` prints nothing.
16. **No standard and no page under `docs/` changed.** *Check:* `git diff --quiet <base>...HEAD -- .zazz/standards docs`;
    `go test ./tools/docguard`; `go run ./tools/mdlint -base <base>`.
17. **The packages are green:** `gofmt -l scan` prints nothing; `go vet ./scan/...`; and the last command of
    [D-9](#d-9--the-proof-that-nothing-moved-and-that-no-credit-changed), which finds every package that imports
    `langjs` or `analysispacks`.
18. **The documents are true to what was built.** *Check:* each number of this page that the build can change is the
    number of the head: the lines of the golden file, the words and places, the lines of the search, the counted files.
    The state of this contract and its pull request stand in [the root index](../../index.md#declared-facts) only.
    `index.md` has the link, and the plan has the row, the link and the items. [Section 10](#10-open-questions) says for
    each point for the lead where it is settled.
19. **The size is reported:** `go run ./tools/prsize -base <base>` with its summary line, 17 counted files, 1
    fixture and 1 generated file, beside the estimate of 15 counted files and 2 fixtures. The golden file is declared as
    `generated` with its command.

## 7. Test strategy

| Test | Layer | Asserts | Criteria |
| --- | --- | --- | --- |
| `TestOutputLibraryCallShapes`, new | The reader of `langjs`, through `Analyze` on generated projects | Every module, every way of binding, every member, every place of a page, every declared version, and the engines at their four places | 1, 2, 3, 6, 10 |
| `TestNodeModuleCallShapes`, existing, one new line | The same reader, for the names of the second slice | As before. It runs without `-race` only, as the first test does | 13 |
| `TestNodeOutputLibrariesAreTheCatalog`, new | The table and the catalog | The rows from the catalog equal its rows; `marked` is the only other row, and its mode is no mode of the catalog | 3, 5 |
| `TestNodeOutputPackageNames`, new | The new tables | The constants are rows with their modes; a row of an engine of Express has an extension and one way of being the engine | 3 |
| `TestNodeOutputLookupAllocatesNothing`, `BenchmarkNodeOutputLookup`, `BenchmarkNodeOutputReaderLookup`, new | The new tables | No allocation; the cost beside what the reader did | 11, 12 |
| `TestDeclaredFactsCount`, existing, new lines | The package list | Rows by table; each category is a family with an adapter for the language | 3 |
| `TestReaderNames`, existing, unchanged | The reader packages as they are | No row name where it can be matched, but at the listed places; the printed count | 7, 8, 9 |
| `testXSSModuleBijection`, `TestAdvisoryRangesAreHalfOpen`, the tests of the catalog, existing, unchanged | The reader and the catalog | As before | 10, 13 |
| `TestArchitectureBaseline`, existing | The fixtures | Equal output | 10 |
| `TestCompareApplications` in its equal mode, existing | The samples | Equal output | 10 |

- **The pull request starts with the test change alert,** because `TestNodeModuleCallShapes` no longer runs under the
  race detector. No existing test changes what it asserts. The count map and the file of other meanings are edited as
  they were built to be. The pull request names every file of [criterion 13](#6-acceptance-criteria).
- **Other names and other shapes.** `TestOutputLibraryCallShapes` covers all module names, with modules and members that
  are no row as controls, not the names of a sample.
- **Not tested here:** whether a row is right about its package. No row claims that.

## 8. Execution sequence

The build makes three commits: step 1 alone; steps 3 to 5 together; and step 7. The fixes of review follow in commits of
their own, and so does the line `skipUnderRace(t)` of [invariant 7](#2-invariants). Steps 2 and 6 commit nothing.
`<base>` is the tip from which the branch was made.

1. **The first test, on the unchanged reader.** Add `output_library_call_shapes_test.go` from
   [D-2](#d-2--the-test-that-is-green-on-the-base-first). Make the golden file with `-update`, run the test twice
   without the flag, compare the hash and the line count. Commit only these two files:
   `[TEST] Pin how the JavaScript reader reads output libraries and template engines`.
2. **The base for the comparisons.** Write the whole reports of the first test, the lines of the samples, the saved
   reports of the JavaScript samples and the counted words of the readers
   ([D-9](#d-9--the-proof-that-nothing-moved-and-that-no-credit-changed), criterion 9). Build `scan-base` and run the
   benchmark of the pipeline. Run the search of [D-1](#d-1--the-46-literals-and-what-replaces-each). Nothing is
   committed.
3. **The rows.** Add `TagXSS` and `TagCode`, the rows of [D-5](#d-5--the-rows),
   `declared_facts_javascript_output_test.go`, and the lines of `TestDeclaredFactsCount`. `TestReaderNames` now fails at
   the literals of D-1 that are the whole name of a row and at the places of
   [D-7](#d-7--the-names-test-and-the-name-of-a-package). Do not commit a red test: go on.
4. **The reader.** Make the edits of [D-6](#d-6--how-the-reader-asks). `TestOutputLibraryCallShapes` is green unchanged.
   `TestReaderNames` fails at the places of D-7 only.
5. **The lines.** Add the lines of [D-7](#d-7--the-names-test-and-the-name-of-a-package). `TestReaderNames` is green.
   Commit steps 3 to 5 together:
   `[PARSE+ANALYSIS] Move the output libraries and template engines from the JavaScript reader into tables`.
6. **The proof.** Run every check of [section 6](#6-acceptance-criteria): the whole reports and `cmp`, the equal mode,
   the saved reports and the XSS records of the JavaScript samples, the architecture baseline, the packages, the words
   that left, the search, the benchmarks, the scan time with `scan-head`, the cases of criterion 8.
7. **The documents.** Put the state and the pull request in the root index only. Put the link in `index.md`, and in the
   plan the row of the contract and what [section 10](#10-open-questions) asks of it. Update the change log of this page
   with every number that the build found different. In
   [the plan's list of track 2](implementation-plan.md#the-ordered-list) add item **T2-14**: "Wrong facts of the
   JavaScript reader that contract 26 kept", with the readings of the first group of OQ-3, the records that it can
   decide "Not known. Each can give a wrong Protected today", the evidence "Run by the writer and the reviewer of
   contract 26", "An issue for each" as what it needs, and "Outline" as its contract. Add the readings of the second
   group to item T2-12. T2-14 can move a record, so the sentence of the plan that counts the changes that can each need
   a judged scan gains it, and its number goes up by one. Run `mdlint` and `docguard`. Commit:
   `[DOC] Record contract 26 as built in the plan and the indexes`.
8. **The draft pull request** against `<base>`'s branch, with the body of
   [section 12](#12-agent-implementation-prompt), and `pr-review-fix-loop`.

## 9. Definition of done

- [ ] All criteria of [section 6](#6-acceptance-criteria) hold, each with its command and result in the pull request.
- [ ] The pull request body starts with the test change alert. The statement on credits is the first paragraph after it.
      The body has the rows that lead to a credit, the search of D-1 with its output on the base and at the head, the
      words that left, the words and places for each reader before and after, the new lines of other meanings, the table
      of what passes the names test, the result of `cmp`, the summary line of the equal mode, the result for the XSS
      records of the JavaScript samples, the benchmarks, the scan times, and the `pr-size` block.
- [ ] The run log has each phase with its commit.
- [ ] The review passes are done and their findings resolved.
- [ ] The owner approved the changed test, answered OQ-1 to OQ-3 in the review, and merged. No agent merges.

## 10. Open questions

**For the owner.** The contract is written on the recommended answer to each, and the build takes it. The owner
confirms or changes each in the review of the pull request.

- **OQ-1 · Where the package names of the catalog are written.** The owner's layout is one rows file for each language.
  Some names of this slice are written in the protection-form catalog, which also holds their repair texts and is
  printed as a page of the user documentation. **Recommended, and written:** they stay there, with the one exception of
  [invariant 4](#2-invariants). The rows file declares the table and says where its rows are; a test holds the table to
  the catalog. **In plain words, what the owner accepts with it:** a person who opens `declared_facts_javascript.go`
  sees the table of the output libraries and the row of `marked`, and reads the other names one file further, in
  `protection_forms_xss.go`. **The other answer:** those rows are written in the rows file and the catalog takes its
  library, its methods and its mode from them. That is a change of the catalog with a link by the ID of a row in two
  files. It can be a slice of its own after this one, and it would move no name of a reader.
- **OQ-2 · The names test, for a package name that is also another word.** `ejs`, `pug`, `hbs` and `handlebars` are
  extensions of page files, and `he`, `marked`, `entities` and `underscore` are ordinary words. **Recommended, and
  written:** the test keeps its rule. The lines of D-7 say what such a word means at each place where it stays, and a
  new sentence with one of the ordinary words costs a line. **What the owner accepts with it:** the test does not see a
  member name such as `SafeString` or `renderFile`, because it is a value of a row and not its name, and a reviewer has
  to look for those until the analyzer of contract 27 covers `langjs`. The other answers are in
  [D-7](#d-7--the-names-test-and-the-name-of-a-package), and each makes the test see less.
- **OQ-3 · The odd readings that this slice keeps.** They were found by the writer and by the reviewer of this page,
  each shown by a program (*prototype*). Track 1 repairs none: the first test pins each as it is. **Recommended:** those
  that can give a wrong Protected today become item T2-14 of
  [the plan's list of track 2](implementation-plan.md#the-ordered-list), and those that cannot join item T2-12, so that
  all outlive the slice. The owner says whether a reading of the first group is an issue of its own, as the wrong facts
  of T2-11 are. The answer changes nothing in this build.

  **Readings that can give a wrong Protected today.** In each the record says `encoded` or `sanitized` for a value
  that no code encoded or sanitized.

  1. **A direct call of any named import of a package that is called by itself.**
     `import { anything } from 'sanitize-html'` and then `anything(value)` is read as the sanitizer, and the path is
     `sanitized`. The same with `escape-html`. The reader asks whether the callee is one name, not which name was
     imported.
  2. **Any member chain after a named import of a listed member.** `import { sanitize } from 'isomorphic-dompurify'`
     and then `sanitize.anything(value)`, or `encode.anything(value)` from `he` or `entities`, is `sanitized`. The
     catalog names this form in its limits.
  3. **`SafeString` bound by its own name.** With `const { SafeString } = require('handlebars')`, or the named import
     of it, `new SafeString(value)` shown by two braces in a page of Handlebars is saved as `encoded`.
     `new h.SafeString(value)` is `raw`. Handlebars escapes neither. `const { handlebars } = require('hbs')` with
     `new handlebars.SafeString(value)` is `encoded` too. The reader knows the class only after the binding of the
     module. The golden file of the first test pins it, in the lines of `markup import-named handlebars` with the
     route `/bare`.
  4. **A member of a member as the engine of Express.** `app.engine('ejs', m.other.renderFile)` counts as the engine
     of `ejs`, and an escaped field of the page is `encoded`. The reader takes the last name of the member.
  5. **Any named import of `ejs-locals` as the engine.** `const { foo } = require('ejs-locals')` and then
     `app.engine('ejs', foo)` counts as the engine, and the field is `encoded`.

  **Readings that give no wrong Protected.**

  6. **A direct call of any named import of `marked`** is read as the conversion to markup. The path is then
     `unknown`, or `ineffective` at a version with a published bypass. No credit results.
  7. **`handlebars.render` counts as an engine that makes a page,** and not as one that takes a template source.
     Handlebars has no `render`. The place of the record is `template_code`, which no row credits.
  8. **The catalog takes `he.encodeHTML`, `he.escapeHTML` and `entities.escapeHTML`,** which the packages do not
     export, so the call throws and the page is not sent. The catalog says so in its limits.
  9. **`lodash.template` gives two names of one operation:** `lodash.template.default` for a default import and
     `lodash.template` for a namespace import.
  10. **The reason of `ineffective` names both `marked` and `sanitize-html`,** whichever of them the path has.

**For the lead: where this page differs from the plan,** and what the build corrects there. **Settled in the plan by the
build:** the first four points, in [the roadmap](implementation-plan.md#track-1--the-roadmap),
[the table of contracts](implementation-plan.md#the-contracts-and-their-slices),
[where the approach is weak](implementation-plan.md#where-the-tag-approach-fails-or-is-weak) and
[T2-1](implementation-plan.md#t2-1--the-demonstration-dompurify). The fifth is settled in
[the root index](../../index.md#declared-facts). The sixth stays here: D-10 is its record.

- **The table of contracts and the roadmap disagree on what T1-3 holds.** The table says "the output libraries and
  template engines". The roadmap's row of T1-3 also names `storePackages`, which is a table of database packages with
  one row, `mongodb`, of the family `nosql`. This page follows the table. `storePackages` is listed in
  [D-10](#d-10--what-stays-in-the-reader-named) for T1-7.
- **The count.** The plan had "about 30" names and 10 counted files.
  [D-1](#d-1--the-46-literals-and-what-replaces-each), [D-5](#d-5--the-rows) and [criterion 19](#6-acceptance-criteria)
  have the numbers. The plan did not know of the further places of `sanitize-html` in the reader, of the list of engines
  in `templateCall`, or of the list in `verifiedTemplateEngine`.
- **"It decides whether the six packages become rows that the catalog reads."** Decided: they become rows that are
  read from the catalog ([D-3](#d-3--the-catalog-stays-the-source-of-its-six-names)), and OQ-1 asks the owner.
- **[The build of the checked rows](implementation-plan.md#t2-1--the-demonstration-dompurify)** says that no file of
  `langjs` quotes `dompurify` or `isomorphic-dompurify`. That is true. After this slice the two are also rows of
  `NodeOutputLibraries`, and the plan's sentence "T2-1 needs nothing from T1-2 or T1-3" becomes "T2-1 finds its two
  rows in the table of T1-3".
- **The root index says of the first slice "Not merged".** Pull request #899 is merged, and #904 has the base
  `stage`. The build corrects the line of contract 20 with the line that it adds for this contract.
- **`hbs` in `pathRenderCall` and the libraries that run code in `interpreterCall`** are names of this reader that no
  step of the roadmap lists. Both are in [D-10](#d-10--what-stays-in-the-reader-named).

**Not verified.**

- The scan times on a quiet computer. Those of [D-8](#d-8--the-count-and-the-cost-of-a-lookup) were taken under load,
  and only the processor time of three runs is evidence that the scan is no slower.
- Whether a row is right about its package. No package was downloaded or run.
- `tools/prsize` ran on the prototype without the three documents that the build updates. The build gives the size of
  the whole in the pull request.
- That the second slice's branch does not change the code under `scan/` again before this slice starts. Start gate 4
  checks it.
- The names of `pollution_lodash.go` and of `interpreterCall` were not searched beyond what D-10 says.

## 11. Run log

`.zazz/ephemeral/scan-declared-facts-run-log.md`, section "26": the standards lookup, the base commit and the
commit of `langjs`, the folder `<SAMPLES>`, the lead's word that OQ-1 to OQ-3 are taken as recommended, with its
date, each step with its commit and command result, the hash of the golden file, the result of `cmp`, the result for
the XSS records, the words that left, the summary line of the equal mode, the benchmarks and the scan times,
deviations, and the review findings. Never a key or a secret.

## 12. Agent implementation prompt

```text
You implement deliverable 26 of the initiative "Declared facts" in Zazzles (Code Scan): the third slice of track
1. You are an Opus agent. You move the names of the output libraries and of the template engines out of the
reader of JavaScript and TypeScript into tables and constants. You change no behavior: scan output must be
byte-identical, and no XSS record may gain or lose a protection.

These names credit. A row of this slice can lead to a record that says "encoded" or "sanitized". You move the
names as they are. You check no row against its package, and you never write that a row is checked.

Checkout: the worktree scan-app-iteration. Branch: scan-declared-facts-26-js-output-libraries, created by the
lead from scan-declared-facts-22-js-module-operations, or from stage if pull request #904 is merged. Verify with
pwd, git branch --show-current and git status before any edit. Use no other worktree and no copy of the
repository.

Read first, in this order:
1. AGENTS.md, .zazz/standards/design-principles.md (required: its four principles and five questions bind this
   change) and .zazz/standards/agent-execution.md.
2. .zazz/specifications/initiatives/scan-declared-facts/26-js-output-libraries.md, end to end. It is the
   contract. It holds the full text of the first test, of the rows, of the new test file of analysispacks, of
   every edit of the reader and of the new lines of other meanings.
3. .zazz/specifications/initiatives/scan-declared-facts/22-js-module-operations.md and
   20-python-command-calls.md, for the code that you build on and for their words.
4. The code of the table in section 1 of the contract.

The lead gives you: the folder <SAMPLES> with the samples, and a scratch folder outside the repository. An entry
of <SAMPLES> can be a link: use the commands of D-9 as written, which resolve it, and treat a report with no XSS
record as a failed check, not as an equal one. OQ-1 to OQ-3 of the contract are built on their recommended
answers: the lead settled that, and the owner answers them in the review of the pull request. Do not wait for
the owner. Check start gate 4 before step 1.

Do, in the order of section 8 of the contract. Commit after step 1, after step 5, and after step 7:
1. Add scan/internal/langjs/output_library_call_shapes_test.go exactly as D-2 gives it. Make its golden file on
   the unchanged reader with -update, run it green twice, and check the hash and the line count. Commit these
   two files alone, before you touch any product file. Never edit either again, with one exception that review
   pass 1 made: the test gets the line skipUnderRace(t) as its first statement, in a later commit.
2. Write the whole reports of the first test, the lines of the samples, the saved reports of the JavaScript
   samples and the counted words, all outside the repository. Build the base binary. Run the search of D-1.
3. Add TagXSS and TagCode, the rows of D-5 and the test file of D-8, and the lines of the count.
4. Make the reader edits of D-6. Delete jsTemplateEngines and xssLibraryForms.
5. Add the lines of D-7 to the file of other meanings, and keep the file sorted.
6. Run every check of section 6 and record each command with its result.
7. Update the documents as step 7 of section 8 says. The state stands in the root index only.

Do not: edit an existing test, fixture or golden file other than those that criterion 13 names; edit the first
test after step 1, but for the line skipUnderRace(t), or its golden file at all; edit a file
protection_forms*.go; edit the names test; change which call is bound to which module; add a method to Table or
change declare; add a field, a row or a table that the contract does not give; add a field for the status of a
row; repair one of the odd readings of section 10; add a saved field, a report line, a page under docs/ or a
change of a standard; make a paid model call or a judged scan; download anything; open the files of lines that
TestCompareApplications writes; write a path of one computer into a tracked file or into the pull request.

Stop and report to the lead on any halt condition of section 5. In particular: if the first test fails after
your change, or the two files of whole reports differ, or the protection of one XSS record differs, the row or
your edit is wrong. Fix that. Never change the test to make it pass. If a part cannot be moved without a change of behavior,
put its literals back and report it: that part does not move in this slice.

If you start a subagent, give it an explicit model, start its description with the model in brackets, and list
every subagent with its model in your report. Do not use Fable for a subagent. Name
.zazz/standards/design-principles.md as required reading in its brief.

Deliver: commits on the branch, and a draft pull request against the base branch. Its body starts with the
test change alert of .zazz/standards/pr-process.md, for TestNodeModuleCallShapes, which no longer runs under
the race detector. After the alert comes this paragraph, word for word:

  These names credit a protection, and this change does not check them. It moves the names of the output
  libraries and template engines of the JavaScript reader into tables, as they are. Ten of the rows lead to a
  record that says "encoded" or "sanitized": six packages of the protection-form catalog, and four engines of
  Express. Every row is unverified: none was compared with its package, and the reader binds a call to an
  import as before. Moving these names does not make their credits checked. No credit is added and none is
  lost. The owner's rule on crediting, a checked row with a proven origin, applies when a later contract
  checks a row.

Then: the size line of tools/prsize beside the estimate of criterion 19 and the pr-size block that declares
scan/internal/langjs/testdata/output-library-call-shapes.golden.txt as generated, with its command; the existing
files that changed, with what each gains; the invariants of section 2; the search of D-1 with its output on the
base and at the head; the words that left; words and places for each reader before and after; the new lines of
other meanings; the table of cases of D-7 with what passes the names test, stated for the owner, and no claim
that a moved name cannot come back. Say in plain words that each of these lines hides any new use of its word in
its declaration, with the example of xssPathProtection from D-7, and that this is evidence for the analyzer of
contract 27; the result of cmp on the whole reports; the summary line of the equal mode; the result for the
saved reports and the XSS records of the JavaScript samples; the benchmarks; the scan times with the statement
whether the computer was quiet; the new tests listed as new coverage; the open questions with their recommended
answers; the odd readings in their groups, those that can give a wrong Protected today first; the table of
agents with the model of each; and every command of section 6 with its result. Then run pr-review-fix-loop. Do
not merge.
```

## 13. Implementation and review change log

### 2026-12-29 — The review of the contract is taken in

**Source.** The independent review of this contract (Opus), "ready after the listed changes", findings C26-01 to C26-05.
It found no difference of behavior in 1,982 generated projects and 19 programs of its own, and asked for no change of a
row or of an edit of the reader.

**Changed Sections.** [0](#0-capability), [3 and its start gates](#3-scope),
[D-7](#d-7--the-names-test-and-the-name-of-a-package),
[D-9](#d-9--the-proof-that-nothing-moved-and-that-no-credit-changed), criterion 10 of [6](#6-acceptance-criteria),
[8](#8-execution-sequence), [10](#10-open-questions) and [12](#12-agent-implementation-prompt).

**Rationale.** The list of readings that can give a wrong credit was too short, and an equal comparison of two empty
reports would have passed.

**Summary.**

- C26-01: section 10 lists more readings that can give a wrong Protected today, and those that cannot.
- C26-02: a sample folder that is a link is resolved, and a report with no XSS record fails criterion 10.
- C26-03: D-7 says that a line of other meanings hides a new comparison in the same declaration.
- C26-04: the comparison covers both kinds of XSS record.
- C26-05: a direct call of a named import of `marked` gives no credit.

**Verification Impact.** Criterion 10 is stricter. No other criterion changed.

### 2026-12-29 — What the build changed on this page

**Source.** The build of this contract (Opus).

**Changed Sections.** [D-5](#d-5--the-rows), [10](#10-open-questions).

**Rationale.** Two comments of the rows file did not say what the reader does.

**Summary.**

- D-5: the comment of `NodeViewEngine` gave `app.engine('ejs', require('ejs').__express)` as its example. The reader
  does not bind a `require` that is written in the call, and the record is then `unknown`, as the golden file of the
  first test shows. The comment now gives a form that the reader takes, and says so.
- D-5: the comment of `NodeTemplateEngines` says that a record shows the module alone where the binding itself is called.
- 10: it says where each point for the lead is settled.
- No row, no type, no edit of the reader and no other number of this page changed. The build gave the golden file, the
  words, the lines and the result of the search that this page states.

**Verification Impact.** None. The first test and its golden file are the bytes that this page gives.

### 2026-12-29 — Review pass 1 of the pull request

**Source.** [Review pass 1 of #931](https://github.com/zazzcode/zazzles/pull/931#issuecomment-8178976182) (Opus),
P1-Standards-1, P1-Standards-2 and P1-Spec-1. It found no difference of behavior.

**Changed Sections.** [2](#2-invariants), [3](#3-scope), [D-2](#d-2--the-test-that-is-green-on-the-base-first),
[D-5](#d-5--the-rows), [5](#5-agent-implementation-rules), criteria 2, 13 and 14 of [6](#6-acceptance-criteria),
[7](#7-test-strategy), [8](#8-execution-sequence) and [10](#10-open-questions).

**Rationale.** The first test took about a quarter of the time of `langjs` under the race detector. On the slowest runner
seen, the package took 1,047 s of the 1,200 s that CI allows for a package. On a runner that slow, the next slice of
this size would exceed the limit: the reviewer estimates about 1,280 s. Comments of the rows file said less than the reader accepts.

**Summary.**

- P1-Standards-1, **an exception to invariant 7, decided by the lead** under the owner's delegation of 2026-12-29: the
  first test calls `skipUnderRace` first. The reader starts no goroutine, so the race detector finds nothing there, and
  the proof is the comparison of the output, which is the same without it. CI runs the test in the job `test (scan)`, in
  the step without the race detector. `TestNodeModuleCallShapes` of the second slice gets the same line. The helper gives
  both reasons for a skip. Both golden files are the bytes of the commits that added them.
- P1-Standards-2: the comments of `Itself` say which imports the reader accepts. The two comments of `Methods` had the
  same gap, by readings 2 and 4 of section 10, and are corrected too. No row and no reader line changed.
- P1-Spec-1: the item of the readings that can give a wrong Protected is T2-14. T2-13 is an item of the pull request of
  contract 25.
- The size grew by the second slice's test and the helper ([criterion 19](#6-acceptance-criteria)).

**Verification Impact.** The first test runs without `-race` only. If the reader ever starts a goroutine, the line goes.

### 2026-12-29 — Review pass 2 of the pull request

**Source.** [Review pass 2 of #931](https://github.com/zazzcode/zazzles/pull/931#issuecomment-8180192624) (Opus),
P2-Spec-1 and P2-Spec-2. It found no difference of behavior and asked for no change of code.

**Changed Sections.** [1](#1-required-reading), [2](#2-invariants), [3](#3-scope),
[D-9](#d-9--the-proof-that-nothing-moved-and-that-no-credit-changed), [5](#5-agent-implementation-rules), criterion 19 of
[6](#6-acceptance-criteria), [7](#7-test-strategy), [8](#8-execution-sequence), [9](#9-definition-of-done),
[10](#10-open-questions), [12](#12-agent-implementation-prompt) and the entry of pass 1 on this page.

**Rationale.** Pass 1 changed the invariants and the criteria, and other sections still gave the rules from before.

**Summary.**

- P2-Spec-1: sections 9 and 12 put the test change alert first, name every existing file that changes, and allow the one
  line `skipUnderRace(t)` in the first test. The whole page was read again for the same fault. The size as built, the
  number of commits, the list of tests and the halt condition on existing tests now agree with the exception too.
- P2-Spec-2: the entry of pass 1 says on which runner the time limit would be exceeded, with the measured numbers.

**Verification Impact.** None. Only this page and the description of the pull request changed.

### 2026-12-29 — Review pass 3 of the pull request, and one place for each number

**Source.** [Review pass 3 of #931](https://github.com/zazzcode/zazzles/pull/931#issuecomment-8180858541) (Opus),
P3-Spec-1 to P3-Spec-3, and the lead's decision under the repository's
[stop rule](../../../standards/design-principles.md#4-nothing-fragile). The review asked for no change of code.

**Changed Sections.** The header and all sections but 1 and [11](#11-run-log).

**Rationale.** Three passes in a row found text that did not agree with the head or with itself. The cause was one: the
page stated the same number or fact at many places, and an edit reached some of them.

**Summary.**

- P3-Spec-1: the state and the pull request stand in the root index only. Criterion 18 and step 7 of section 8 say so.
- P3-Spec-2: [invariant 4](#2-invariants) has the one exception for `sanitize-html`, and the other places point to it.
- P3-Spec-3: D-1 counts `render` and `compile` right, and D-7 names the module names that stay instead of counting them.
- **Each number now stands at one place,** and the other places point to it or give no number: the literals and the
  search in D-1; the projects, the golden file and the wrong changes in D-2; the rows in D-5, and the rows of each table
  in D-8; the lines of other meanings and the words in D-7; the records of the samples and the packages in D-9; the
  files that change and the size in criteria 13 and 19. The outcome comment of this pass gives a command for each.
  One repetition stays on purpose: the paragraph on credits in section 12 repeats the count of D-5, because criterion 14
  wants that paragraph word for word. A change of the credit rows changes both.

**Verification Impact.** None. No criterion asks for less. Only this page and the description of the pull request
changed.
