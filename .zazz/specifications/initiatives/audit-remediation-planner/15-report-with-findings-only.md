# Audit remediation planner 15 — The audit report shows only findings

**Feature:** [Audit remediation planner](index.md) · **Integration branch:** `stage`, merged by a person
**Drafted:** 2026-12-30 (model: Claude Opus 5.6) · **State:** 15a is merged. 15b to 15e are built, reviewed and repaired
**Follows:** [05, two documents](05-two-documents.md), [03, the page](03-page-stage-1.md)

[Capability](#capability) · [Fact or advice](#fact-or-advice) · [Decisions](#decisions) · [What leaves](#what-leaves) ·
[What stays](#what-stays) · [Proof](#proof) · [Slices](#slices) · [The five questions](#the-five-questions) · [Not in this slice](#not-in-this-slice)

## Capability

The owner, 2026-12-30: the plan page "superceeds" what the report had, and "the audit report html should be just the findings".

1. `report.html` says what is wrong and never what to do about it, for every project and every ecosystem, with or without a plan page.
   This is one rule in place of three: a page with steps, a page without steps, and no page.
2. One sentence at the top links to the Remediation Plan page, or says why there is none.
3. `findings.json`, `remediation.json`, `digest.md` and `summary.md` stay the same, byte for byte, but for one file name ([D-9](#d-9--one-pointer-in-summarymd)). The recommendations stay there.
4. Every fact about a finding that the report shows today is still there.

## Fact or advice

A reader has to be able to tell for each line of the page whether it belongs there. The test is one question:
**would the line still be true, and complete, if nobody ever repaired anything?**

| Fact, stays | Advice, leaves |
| --- | --- |
| What an advisory or a publisher states: ranges, fixed versions, a named replacement of an abandoned package | The version that Audit proposes, and whether that version is good enough |
| What is installed, declared, used and supported today | Which copies a step clears, covers or leaves open |
| The lowest release that fixes a package, as the findings record it (**Lowest fix**) | Order, phase, command, option, decision, work that a change needs |
| The end of support of a runtime, and its state | The runtime line to move to, and what stops the move |
| What Audit did not or could not check, and what would complete the audit | What could not be verified about an upgrade |

"What would complete the audit" stays because it is about the evidence, not about a repair: for example an input that was not
audited, or the **Next step** column of the run evidence, which shows the values of `evidence.json`.

## Decisions

### D-1 — The rule does not look at the plan page

The report leaves the advice out for all projects. The plan page decides only the sentence at the top.
**Why:** the three cases were the reason for most of the conditions in the templates, and DVWA still showed a whole plan.

### D-2 — The sentence at the top

The first line that holds is used. Each is one sentence.

| When | Sentence |
| --- | --- |
| The page has steps for every project | "What to do, and in which order: [remediation plan]." |
| It has steps for some | "What to do for `a` (npm), and why there are no steps for the rest: [remediation plan]." |
| It has steps for none | "Why there are no steps: [remediation plan]." |
| The audit has no project | "There are no steps, because this audit has no project: [remediation plan]." |
| No page, and only ecosystems whose packages come from an inventory | "There is no remediation plan: Audit does not build one for Maven yet." |
| No page, and the saved options say that neither the audit nor a later step evaluated candidates | "There is no remediation plan: this audit ran without `--remediation-facts`." |
| No page otherwise | "There is no link to a remediation plan: Audit found no plan page of this audit in the folder of this report." |

With a selection of workspace members the first three end with ", for the whole project and not only for the selected copies".
**Why the last wording:** it is true for a page that was never written, one that was not copied along (DVWA in the samples) and one
that belongs to another audit.

### D-3 — "No fix available" was not true

The list holds the packages for which the findings record no single fix. In the capital sample all 31 advisories of `axios` and both of
`terser` name a fixed release. The draft's wording, "No fixed release named by an advisory", would be false for them too. So:

- The heading is **No single fix recorded**. The line under it: "Audit recorded no single release as the fix of these packages."
- Each row says how many of the package's advisories name a fixed release: "2 of 2 advisories name a fixed release", or "No advisory
  names a fixed release". A stated fixed version, a patched range and an affected range that ends before a release (`<5.14.2`) count.
  `<=2.13.0` does not. A row that already has a reason of its own (Maven) keeps that reason instead.
- "No exact upgrade target" in the **Lowest fix** column becomes "No single fix recorded".
- A range of the audit tool is no longer cut at 200 characters: a cut range says something false. The fixed versions that the tool
  names stand beside it.

### D-4 — An advisory keeps its versions and loses the plan

"Version to patch" becomes **Affected and fixed versions**. The statement of each source stays, and so does the warning that sources
disagree. The lines for each copy ("plan installs …", "left open", "cleared by …") and their fallback leave.

### D-5 — Direct dependencies keep what only the action table showed

The action table was the only place with the declared range of a direct dependency and, without a plan page, the places in the code. One list
for all projects takes both: **Direct dependencies that bring in an affected package**, with the installed version, the declared range, the
scope, the places in the code and the release notes. It keeps the id `uses` and the sentence that a place is a hint.

### D-5b — A required range stands at the package that it is about

**Per-dependency detail** had one more fact: the range that an installed package requires of the affected package. It now stands in the
details of the affected package, under **Required ranges**, for every project. It does not stand under a direct dependency: a saved
recommendation also names copies that its dependency does not bring in, so a range could stand at a dependency that has nothing to do with it.

| What the audit saved about the affected package version | What the page says |
| --- | --- |
| Packages that require it | The list, "Packages that require it", and always "This list can be incomplete." |
| None that the page can show | "This page has none. Another package can still require it." |

- With counted copies the list is that of the lockfile. A range that the lockfile does not have comes from a saved recommendation, or the row says "range not
  recorded". Without counted copies the list has the ranges of today that the recommendations saved.
- The range that a recommendation has for a package that it moves is that of the proposed release. It is advice and never stands on the page.
- A member of the workspace that requires the package stands in the list by its folder. What a project declares stands in
  [D-5](#d-5--direct-dependencies-keep-what-only-the-action-table-showed).
- **The page speaks only of itself.** It does not say what Audit recorded or what the lockfile has. The dependency paths can name a package that brings
  this one in, as for Maven, and a data file can have a range that the page leaves out.
- **The page gives no count and calls no list complete.** Four reviews each found a case in which it was wrong about what it lacks. The lockfile
  itself does not name every package: `yarn.lock` of Yarn 1 has no peers, Audit does not follow those of Yarn Berry, and what a package from git needs is not read.
  *Rejected:* a condition for each such case.

### D-6 — Runtime

State, source and end of support stay, in **Runtime lifecycle**, for all projects together. These leave: the recommended or target line, "Line
with enough support", blockers, packages that exclude the proposed line, Phase 0, and the two hints to upgrade a runtime or a declared
minimum. The locked packages that do not accept **today's** release stay, beside **Current release**. The clause in the run conditions loses the same parts, while `digest.md` keeps them. So the digest gives the clause
in two parts, and the report takes the first. No text is cut out of a finished sentence.

### D-7 — Words of the digest that speak of the plan

The report takes from the digest what was found, what was not audited, how complete the counts are, and the table by severity.
"The plan covers all …" and "This report has no step-by-step plan …" leave, and with them "Audit's recommendations are in …". That a count
is incomplete, and that `remediation.json` could not be read, are facts and stay. Where the digest has both in one text, its record gives the parts.

### D-8 — Two older samples are drawn again

`python-lockfiles` and `candidate-recommendations` were drawn by the build of December 11 and by no test since. `TestAuditPlanningGallery` draws
them too from now on, so all 13 samples follow the rule. `candidate-recommendations` keeps showing recommendations in its
`remediation.json`. `fresh-2026-12-11/` is a dated record that no page links, and stays as it is.

### D-9 — One pointer in `summary.md`

When `summary.md` is over 60,000 bytes, its block about Python pins becomes one line that ends in "See `report.html`". The report no longer
has that list, and `findings.json` does. So the line ends in "See `findings.json`" (owner, 2026-12-30: "Yes, change it").
This is the only change to `summary.md`. A summary under the limit has the whole list and does not change.

## What leaves

| Part | Where (`audit/internal/report/`) |
| --- | --- |
| **Remediation overview** becomes **Overview**. The tiles for covered, remaining, refactor, changes, recommendations and decisions. "Some upgrade options could not be verified" | `results.html` `verdict`, `leaves`; `report.html` |
| The sections `actions`, `changes`, `decisions`, phases, sequence, agent handoff | `results.html`; `results.go`, `package_plan.go` |
| **Actions**, **Left open**, and the lines "Planned:" and "Decision set:" of the saved verdict | `report.html`; `decisions.go` |
| **Per-dependency detail**: consolidated plan, controllers, candidate groups | `report.html`; `recommendations.go` |
| **Plan coverage** and **Needs a decision** at an instance, "n of m covered" at an advisory, "Plan: x" at a package | `results.html` `installation`; `report.html` `advisory`, `fixTarget` |
| **Python pins that have to move with a recommended release** | `report.html`; the HTML part of `needs.go` |
| Support dates of proposed releases that are not the recorded fix. Compatibility rows of a proposed database driver | the selection that `withoutPlanned` makes, for all projects |
| Filters and links for phases, refactor and decisions, and the filter of the action table | `report-sort.js`. `internal/reportview` is shared with Code Scan and does not change |
| "Audit the project again after the change" | `not_built.go` `laterNote` |
| What the check of publisher advisories can miss **about an upgrade**. The guide to advisory sources says it | `digest/publisher.go` `PublisherLimits` |

## What stays

Instances, packages, advisories with publisher marks, weakness, score and links, dependency paths, **Lowest fix** and its age, deprecated and
abandoned packages with the named replacement, maintenance and available updates, runtimes, support dates, services and images,
workspace members and selected copies, coverage, run conditions, evidence, counting units, run settings and provenance.

## Proof

| | Criterion | Check |
| --- | --- | --- |
| P1 | No report has a part from [What leaves](#what-leaves): none of the ids, `data-record` values and headings, no recorded command, no link to an id that is not on the page, no proposed database driver, no range of a proposed release | New `TestReportShowsOnlyFindings`, over the 13 samples and the saved bundles in `audit/testdata`, with and without a plan page, for npm, pnpm, Yarn, Python, Composer and Maven |
| P2 | Every fact of `findings.json` about a vulnerable package is on the page: name, version, scope, severity, recorded fix, paths, each advisory with its IDs, title, score, ranges and fixed versions; each affected copy with its location; deprecated and abandoned packages; the declared ranges of [D-5](#d-5--direct-dependencies-keep-what-only-the-action-table-showed) and the required ranges of [D-5b](#d-5b--a-required-range-stands-at-the-package-that-it-is-about); each runtime row and database service with its end; the installed drivers; the available update of a package | New `TestReportShowsEveryFinding`, which reads the data and not a saved page, over the same inputs. No saved audit has an affected package of an image, so `TestImagePackagesStayInTheReport` makes one. `TestRequiredRangesSayWhatTheyLack` has each row of D-5b as a case written by hand |
| P3 | The sentence at the top is the one of [D-2](#d-2--the-sentence-at-the-top) | A table with a case for each row |
| P4 | [D-3](#d-3--no-fix-available-was-not-true): capital, vuln-symfony and Maven | A table; a control where one advisory of two names a fix |
| P5 | The data files do not change | Replay of the saved bundles: the four files are byte for byte those of `stage`, except the pointer of [D-9](#d-9--one-pointer-in-summarymd), which has its own test. The existing goldens of `digest.md` and `summary.md` pass unchanged |
| P6 | Before and after, all 13 samples: every line of text that left is advice under [Fact or advice](#fact-or-advice) | Lead's comparison, attached to the pull request |
| P7 | The page works with and without scripts, narrow, in print and in the three views | Browser check of juice-shop, capital and DVWA |

Existing tests that ask for a part that leaves are changed or removed. The owner's request decides that, and the pull request lists each one.
No assertion about a fact becomes weaker. When a test holds both, the part about the fact stays.

## Slices

| Slice | Branch | Base | Counted files | Boundary check |
| --- | --- | --- | --- | --- |
| 15a: the digest gives fact and plan as separate parts, the contract, two older samples | `audit-report-findings-only` | `stage` | 18, and 2 generated | No golden page and no other sample changes |
| 15b: the page, its tests, the samples, the standard | `audit-report-page` | 15a | 73, and 13 generated | P1 to P7 |
| 15c: the guides | `audit-report-guides` | 15b | 11 | The guides name only parts that the page has |
| 15d: the code that nothing uses any more | `audit-report-unused-code` | 15c | 37 | No published page and no golden changes by a byte |
| 15e: the header of the plan page, `Zazzles \| Dependency Audit`, asked for by the owner on 2026-12-30 | `audit-report-header` | 15d | 4, and 13 generated | Only the header changes on a page |

The estimate was one pull request of 45 files for 15a to 15c. The build had 97, most of them tests that asked for a part that leaves. 15b
stays above the warning limit because a section and the tests that ask for it have to leave together.

`stage` is correct after each slice, with one gap: between 15b and 15c the guides still describe the old page. So 15c is merged right after 15b.
After 15b some Go code is unused. 15d takes it away.

**Guides in 15c:** `docs/audit/guides/` `results.md`, `recommendations.md`, `remediation-plan.md`, `ci.md`, `sbom.md`, `troubleshooting.md`;
`docs/audit/how-it-works.md`, `query.md`, `reference/records.md`, `reference/rules/candidates.md`;
`docs/samples/dependency-audit/README.md`. The standard [HTML reports](../../../standards/html-reports.md) is in 15b.

## The five questions

1. **Pattern:** one document for what is wrong and one for what to do.
2. **Rule:** [Fact or advice](#fact-or-advice). Three cases: an npm project with a plan (juice-shop), a Composer project without a page (DVWA),
   a Maven project that has no recommendations.
3. **Every language:** the rule names none. No new condition on a language. The one that says "Audit does not build one for Maven yet"
   uses the existing fact `NeedsInventory` of the ecosystem table, and its name comes from the same table.
4. **Simplest version:** leave out for all what is left out today beside a page with steps. That alone would lose the declared ranges
   ([D-5](#d-5--direct-dependencies-keep-what-only-the-action-table-showed)) and keep the runtime targets.
5. **Failure:** advice that comes back fails P1. A lost fact fails P2.

## Not in this slice

- The rows and commands of `digest.md` and `summary.md`: [05](05-two-documents.md) plans that move.
- The plan page itself, and the remediation Agent.
