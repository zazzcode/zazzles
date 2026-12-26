# Audit 38e — `audit run --remediation-facts` plans the changes of a Maven project

[Plan](README.md) · **Branch:** `audit-38e-maven-plan`, on `audit-38d-manifest-change-rows`.
**Size:** about 44 counted files, plus fixtures and two schema mirrors. **Evaluator change:** a second evaluator,
for projects that can be resolved again. The evaluator of the existing ecosystems and its version number stay.
No model is called.

## 0. Capability

For a Maven project, `audit run --remediation-facts` writes recommendations and one plan into `remediation.json`.
Each recommendation is a change of one value of a `pom.xml` that Audit tried: it applied the change to the files
in memory, resolved the project again, and checked every version that moved against every published advisory.
The plan is built in order: first the values to raise, then, on the project as the raises leave it, the versions
to pin. Then the whole plan is resolved once more. Each row says what else its change moves. The digest, the
reports and the queries show it through the rows of [38d](38d-manifest-change-rows.md). A saved run replays to
the same bytes without network.

**Why we need this.** [38a](38a-maven-copies.md) to [38d](38d-manifest-change-rows.md) give copies, trials, facts
about releases and a row for a change. Nothing decides yet. A team still reads 33 vulnerable packages and has to
find the lines to change itself.

## 1. Required reading

- [Plan](README.md): [the method](README.md#the-method), D-11 to D-28, the shared contracts, and the
  [rules](README.md#rules-for-the-implementing-session).
- [38b](38b-maven-trials.md), section 4: `Explain`, `Apply`, `Reads`, `Current`, and the cases.
  [38c](38c-maven-release-facts.md), section 4: the three version rules, the advisories of a version, the publish
  time, the three parts of a record. [38d](38d-manifest-change-rows.md), section 4: the fields and how a Maven
  plan uses the records.
- [Planning rules](../../../../docs/audit/reference/rules/planning.md), "Route preference for a left copy", and
  `StepRank` in `audit/internal/facts/vendored_steps.go`: the one order of routes.
- `<container>/_test-findings/audit-38-cases/out-timing/verademo.txt`: what a trial costs, measured.
- [Tried and dropped](../../../learnings/tried-and-dropped.md), "Repairs and dependency updates": the guard for
  each case of a printed command, and `osv-scanner fix`.
- Code to trace on `stage`: the candidate switch in `deriveCopies`, `audit/cli/copy_evidence.go`;
  `otherCandidateGraphsOnRuntime` in `audit/cli/recommendation_inputs.go`, the place where an ecosystem gets its
  own evaluation today; `encode` and `restoreCandidateInputs` in `audit/cli/candidate_evidence.go`;
  `ReleaseAgePolicy.Check` in `audit/internal/facts/release_age.go` and the places that admit only Node for it,
  `attachReleaseAge` and `releaseAgePolicy` in `audit/cli/recommendation_release_age.go` and
  `audit/internal/report/release_age.go`; the check of the evaluator version in `audit/cli/ingest.go`; and
  `limits` of `ProjectCandidates` in the remediation schema, a closed list.

## 2. Invariants

- **Nothing is predicted.** Every change of the plan was accepted in a saved trial that held it and every change
  accepted before it.
- **The plan was resolved as a whole.** One saved trial holds exactly the plan's changes and resolved every
  module. It gives what the steps gave: every copy that the plan counts as cleared is clear in it, and no copy
  that was clear before is affected in it. A plan without that trial is not written.
- **Unknown is never clear.** A version whose advisories are not known, a trial that did not resolve, a trial
  that was not run: none of them clears a copy.
- **No target is older than what is in use.** A release that was published before the one in use is never tried.
- **Observing and deciding are apart.** The part that decides asks through one observer and reads only its
  record. It holds no rule about Maven: no section name, no package, no call of the resolver.
- Audit writes no file of the target and runs no Maven.
- **A replay asks what the run asked and gets what the run got.** Every answer is in the record: each look at
  the project, each list of releases, each publish time, each advisory answer, and why the search stopped. A
  replay resolves nothing, asks no host and reads no clock.
- The result is the same for the same record. No map order reaches the output.
- No output of npm, pnpm, Yarn, Python or PHP changes.

## 3. Scope

Paths are under `audit/` unless they start with `docs/`.

| Area | Files | Change |
|---|---|---|
| The search | `internal/mavenplan/` (new): `plan.go`, `planner.go`, `search.go`, `state.go`, `record.go`, `result.go`, tests | The types, the two searches, the order of the plan and the check of the whole, the record of every answer, the result |
| The live side | `internal/mavenplan/live.go`, test | A look at the project after changes, over `Apply` and `Resolve` of 38b; the values of the open copies, over `Explain` |
| Records | `cli/maven_plan.go` (new), `cli/copy_evidence.go`, test | The Maven case of the candidate switch; the facts of 38c behind the two interfaces; the result written as recommendations, plan and steps of 38d |
| Saved record | `internal/freshness/candidates.go`, `cli/candidate_evidence.go`, `schema/zazzles.audit.candidate-inputs.v1.schema.json` and its mirror, tests | `trials` in the candidate inputs: the record of each project, written, checked, restored |
| Limits | `schema/zazzles.audit.remediation.v1.schema.json` and its mirror; `internal/model/coverage_limits.go`; the place that words the limits of candidates for the reports | Two new values in the closed list `limits` of a project's candidates, `trial_time` and `trial_count`; one new limit of a Maven project, with its text |
| Release age | `cli/recommendation_release_age.go`, `internal/report/release_age.go`, `cli/enrich.go` | Audit's floor is recorded and shown for a Maven project; the help of `--min-release-age` names Maven |
| Query | `cli/query_release.go` | The answer of 38c names the trial that reached the version, when one did |
| Guides | `docs/audit/README.md`, `how-it-works.md`, `advisory-sources.md`, `query.md`, `guides/recommendations.md`, `guides/results.md`, `guides/saved-audits.md`, `reference/candidate-data.md`, `reference/rules/candidates.md`, `reference/rules/planning.md`, `reference/rules/reasons.md`, `reference/rules/ecosystems.md`, `docs/contributing.md` | How a Maven plan is made, what a row means, what is saved, what is not checked |
| Fixtures | `internal/mavenplan/testdata/`, `testdata/maven/plan/` | Records written by hand; the probe run with its plan; the recorded documents and answers that its trials read |

**Out of scope:** `audit compare`, `--member`, the Agent, exclusions, removals and replacements as changes, a
shared cache, the Java level that a release needs, Gradle, the file of `--evaluation-trace` for a Maven project
(the saved record says more), and any change to the evaluator of the other ecosystems.

## 4. Decisions

### The shape

A scratch build of this search exists as the package `mavenplan`. The page describes its shape, and section 10
lists where the page asks for something else.

```go
// ReleaseFacts and AdvisoryFacts are the two sources of what the files do not say. 38c is behind them.
type ReleaseFacts interface {
    Releases(ctx context.Context, name string) ([]string, error)
    Published(ctx context.Context, name, version string) (at time.Time, known bool, err error)
}

type AdvisoryFacts interface {
    Affecting(ctx context.Context, name, version string) (ids []string, known bool, err error)
}

type Policy struct {
    Now        time.Time     // the time of the assessment, from which an age is counted
    MinimumAge time.Duration // the floor of --min-release-age
}

type Budget struct {
    Trials int
    Time   time.Duration
}

// Plan searches for the changes of a project. Replay decides again from what a Plan asked.
func Plan(ctx context.Context, registry maven.Registry, files map[string][]byte, project Project,
    facts Facts, policy Policy, budget Budget) (Result, error)
func Replay(ctx context.Context, record *Record) (Result, error)
```

- **A look** is the project as it resolved after some changes: what moved against the project as it is, what
  could not be read that the first look could, and, when the search went on from there, the values of its open
  copies (`Explain` of 38b, with `Current`).
- **The record** holds every look, every list of releases, every answer about one version of one package (its
  advisories, its publish time), the policy, the budget, and why the search stopped. It holds no text of a
  `pom.xml` beside the values that could be changed.
- **The result** lists the changes in the order in which they were accepted, each with the copies it clears and
  what else it moves; the copies that stay open, each with its reason; the copies whose advisories are not
  known; every candidate that was tried; and what the search cost.

### Words

- A copy is **open** in a look when it is an affected copy of 38a in the requested scope and an advisory affects
  the version that the look gives it. The search starts with the copies that are open in the first look.
- A trial **clears** a copy when the trial resolved and the copy is not open in it: the package is gone, or its
  version is one that no advisory affects, and that is known.
- A trial **harms**, and its candidate is refused, when one of these holds against the project it was tried on:

  | Harm | Reason |
  |---|---|
  | The project did not resolve, or `Apply` refused the change | `trial_failed` |
  | The registry could not be read | `registry_unreadable` |
  | The look could not read something that the first look could: a limit of phase 1 that [37e](../37-java/37e-maven-presentation.md) words as a gap | `trial_incomplete` |
  | A copy that was not open is open after it, a new one included | `brings_affected_package` |
  | A version that moved has advisories that are not known | `advisories_unknown` |
  | A version that the project did not have before is a pre-release where there was none, is too new, or has no known publish time | `brings_ineligible_release` |
  | A pin takes a version back below what the project has | `lowers_a_version` |
  | It clears none of the copies it was tried for | `no_change_clears` |

- A change is **across the line** when the step from the version in use to the new one leaves the major version,
  or its size cannot be told. Otherwise it is **inside the line**. The record of such a change carries
  `refactor_required`, so the digest, which reads "breaking" from the change size `major` or from that flag,
  gives the same answer for a size that cannot be told.
- A value is **own** for a copy when it is the version of the copy's own package (`Own` of 38b). Otherwise it
  **leads**: a parent, an import, a package that brings the copy in, or a property that one of them reads.
- Values are the same value when their file, section, profile and name are equal. Two modules can see one such
  place with another `Artifact`; the first copy by location says which.
- The **version in use** of a value is the highest version that its artifact has in the modules of the copies it
  leads to; for a parent or an import, which no module holds, it is `Current` of 38b.

### Four rules

**Rule 1. A candidate is something that was observed.** A trial is the changes that were accepted so far and
one more. It clears what its look shows as cleared. A trial that harms is refused, with the reason.

**Rule 2. Which releases are tried.** The releases of a value are those of its artifact above the version in
use that may follow by their text: no pre-release, and the same flavour (38c). They are split at the line. A
release is **fit** to be tried when no advisory affects the release itself, that is known, it was published at or
after the version in use, both times are known, and it is old enough. Fitness is asked when a release is about
to be tried; a release that is not fit is passed over and the search takes its neighbour. So a release that came
out an hour ago is passed over, not a reason to give up on the value.

- **A value that is own for every copy it leads to.** The advisories say which releases cannot be the fix. From
  the lowest release up, the first that is fit and clear for all of these copies is tried. If its trial is
  refused, the next such release is tried, at most six in a run. The first that is accepted is the target.
- **Any other value.** Nothing says in advance what a release of a parent brings, so the search asks by trials.
  1. The upper end is the newest fit release. If its trial harms, the search goes down, in steps that double, at
     most six trials. If the trial resolves and clears nothing, the value has no target on this side of the
     line.
  2. The aim is the open copies that the upper end clears.
  3. The list below the upper end is halved. A release whose trial clears the whole aim moves the upper end
     down; any other moves the lower end up. The release where the two meet is the target.

Why two searches: for an own value the facts decide before any trial, and halving would only repeat them. For a
value that leads, halving needs no knowledge of what a release changes. It assumes that a later release keeps
what an earlier one cleared; where that does not hold, a lower release that would do is missed, and the one that
is named was still tried. For a list of `n` releases at most `6 + log2(n) + 1` trials run on one side of the
line: 15 for 250.

**Rule 3. A pin is searched as its value is.** A managed version, and a property that the package's own entry
reads, are own. A property that an import or a bringing package reads leads, and its target is found among the
releases of its artifact. The pins of a copy are tried in the order of 38b. A pin serves every open copy that its
trial clears, as a property does for a family and a root for several modules.

**Rule 4. The plan is built in order, each step on top of the ones before it**
([D-15, D-16](README.md#shared-design-and-decisions)).

1. **Raises inside the line.** Of the values that the open copies can raise, the one that leads to the most
   open copies goes first. It is searched on the project with the changes accepted so far. A target is accepted,
   and the project moves on. This repeats until every such value was searched once. A value whose copies an
   earlier raise cleared no longer leads to an open copy and is not searched.
2. **Pins inside the line,** on the project that the raises left. The open copies are taken in the order of
   their locations, each copy's pins in their order.
3. **Raises across the line, for the copies that are still open.** The search goes back to the project that the
   raises of step 1 left, and searches the values of those copies on the other side of the line. The pins inside
   the line are then searched again, on the project with those raises. Where step 3 accepted nothing, that
   repeats known answers and costs nothing. Why the pins are searched again: a pin must be computed on the
   project that the raises leave, or it could hold a version below what a raise gives.
4. **Pins across the line,** for the copies that are still open.
5. **The whole.** The project is resolved once more with every accepted change, every module this time. A trial
   of a step resolves only the modules that read a changed file. The whole must give what the steps gave. If it
   does not, no plan is written: every copy that was open at the start is left with `plan_not_confirmed`.
6. Every copy that is still open is left, with its reason.

This is the route order that exists: a raise inside the line, a pin inside it, a raise across it, a pin across
it. A copy whose value is own has no pin, so it goes from step 1 to step 3. A value that was raised in step 1
and again in step 3 is one row with the last target.

### The budget

A trial costs between 0.03 s and 2.6 s ([measured on verademo](README.md#the-cases-real-maven-decides)): a
change that reads at most a few new documents took 0.03 s to 0.16 s, a raise of the parent 1.0 s to 2.6 s with
33 to 101 new documents, and a look that was taken before costs nothing. The time that OSV takes for the
packages that move is not in these numbers.

- **Two bounds for the search, and the first that is reached ends it: 150 seconds and 400 trials.** The time is
  the bound for a project with a large parent: a search of the parent with its 304 releases needs at most 15
  trials on one side of the line, about 40 s at the slowest measured trial, so both sides fit twice. The count
  is the bound for a project with many small values: 400 trials of a tenth of a second are 40 s. The two do not
  measure the same thing, and neither is derived from the other.
- **Two looks are outside the budget:** the first look at the project, and the look at the whole plan. One
  trial of the count is kept for the whole. So the check of rule 4, step 5, always runs; it ends only by the
  bounds of one resolution (37b).
- **When the search is spent,** the changes that were accepted stay, the whole is resolved, and the plan holds
  them. Every copy that is still open is left with `trial_limit`. The candidates are `partial` and their `limits`
  hold `trial_time` or `trial_count`.
- The record says why the search stopped. A replay stops at the first answer that the record does not hold, so
  it stops where the run stopped.

### The records

The mapping is that of [38d](38d-manifest-change-rows.md), section 4. From the result of the search:

- **A raise** is one recommendation with one action. Its controller is the value. `covered` lists the copies
  that the raise cleared when it was accepted, on top of the changes before it.
- **A pin** is the `override` step of each copy that it cleared.
- **`also_moves`** of a change is what its accepted trial moved, against the project before it, beside the
  copies it clears: the number of packages that moved, that are new and that are gone, and by name the copies
  that cross a major version, that end lower, or whose scope is another one
  ([D-27](README.md#shared-design-and-decisions)).
- **`drops`** of a pin that adds a managed version says what the entry that it replaces also sets, `scope` or
  `exclusions` ([D-28](README.md#shared-design-and-decisions)). It is read off the limit `managed_not_applied`
  of phase 1, which names each managed entry whose scope or exclusions the resolver did not apply.
- **`evaluated`** of a recommendation lists the candidates that were tried for its value: the target, how many
  copies it cleared, and why it was refused. A value that was searched and has no target is a recommendation with
  the status `none-available` and the reason of its last candidate.
- **One assessment for each affected copy** with the result `published-fix`: the lowest release of its package
  that may follow, is fit and is clear, whether or not a change of the files reaches it.
- **Reasons of a copy that is left,** and its step:

  | Reason | Step |
  |---|---|
  | `no_clear_release`: no release that may follow is clear | `replace` |
  | `clear_release_has_other_qualifier`: the clear releases carry another qualifier or are pre-releases; the step's reason names up to three | `upgrade-blocked` |
  | `release_published_before_installed`, `release_too_new`, `release_time_unknown` | `upgrade-blocked` |
  | `no_value_in_project_files`: nothing to raise and nothing to add | `upgrade-blocked` |
  | `no_change_clears`: every trial for the copy resolved and left it as it was, as for a package that is present only with a classifier | `upgrade-blocked` |
  | `trial_failed`, `brings_affected_package`, `brings_ineligible_release`, `lowers_a_version`, `trial_incomplete`: every candidate for the copy was refused; the reason of the first | `upgrade-blocked` |
  | `trial_limit`, `advisories_unknown`, `registry_unreadable`, `plan_not_confirmed` | None: Audit does not know |

- **Status, reasons and limits of the project's candidates.** `computed` when every affected copy was decided.
  `partial` with the reason when one of the reasons of the last row was met. The reasons are an open list.
  `limits` is a closed list of the remediation schema; this slice adds two values to it, `trial_time` and
  `trial_count`, beside `projection_time` and `projection_lookups`, and names the schema as changed.
- **What was not checked is a limit of the project,** not of its candidates. A Maven project whose candidates
  were evaluated gets the limit `target_java_level_not_checked`, worded "the Java level that a proposed release
  needs was not checked" ([D-24](README.md#shared-design-and-decisions)), where 37d words the limits of a Maven
  project. The limit `managed_not_applied` of phase 1 is already there and is not repeated on the candidates.
- **A project that is not `audited`** gets no recommendations: the candidates are `partial` with the reason
  `inventory_incomplete`, and the digest shows its copies without a plan
  ([D-23](README.md#shared-design-and-decisions)).
- **`--offline`:** the advisories of a package are not asked, so no version is known to be clear. The candidates
  are `partial` with the reason that candidates have for it today, and no trial is run.

### Live and saved

- **Live.** A look applies the changes with `Apply` and resolves each module whose `Reads` hold a changed file,
  or every module for the whole. The registry is the run's, so a document is read once. The values of a look are
  `Explain` on the changed files, joined with the copy locations of 38a.
- **Saved** ([D-19](README.md#shared-design-and-decisions)). The candidate inputs get `trials`: for each
  project, the record of its search. The answers about releases, times and advisories that the search asked for
  are in that record, also for a parent, an import and a package that only a trial brought in; 38c's own record
  serves `audit query release` and is not read by a replay of the plan.
- **Replay** decides from the record alone. An answer that the record does not hold ends the search as the
  budget does when the record says that the search was stopped; otherwise it is the error "not recorded", and
  the candidates say `trial_not_recorded`. It is never read as an empty answer. The check of the evaluator
  version in `audit ingest` refuses a replay by another evaluator first, unless `--reevaluate` is given, as
  today.
- **The evaluator version** stays as it is. Maven's output is new, and a new number would make every saved run
  of the other ecosystems refuse a plain replay. A later change of this search needs a number of its own; that
  is noted for the specification that makes the change.
- **Release age.** The floor of `--min-release-age` is the policy. It is recorded for the project as it is for a
  Node project, with the floor as its source. Maven has no setting to read. With a floor of zero, the age of a
  version that a trial brings in is not asked.
- **`audit query release`** adds, to the answer of 38c, the changes of the first saved look in which the copy
  has that version, or that no look reached it.

**Points for the session, not verified for this page:**

- how the ID of a recommendation is made today, and whether it can be made from a controller that is a value;
- which fields of `ProjectCandidates` the schema requires to be present for a computed project;
- where the limits of candidates are worded for `digest.md` and the reports;
- the time that OSV takes for the packages of a trial, and so the whole time of a real plan. No plan was
  computed for this page.

## 5. Acceptance criteria

Tests of the search are in `audit/internal/mavenplan`, on records and facts written by hand. Tests of the run are
in `audit/cli`. "The probe plan" is `audit run --remediation-facts` on the probe with the saved registry
documents, those that its trials read included, and the recorded answers of OSV.

1. The probe plan writes candidates for the Maven project. Every affected copy of 38a is covered by a
   recommendation of the plan, has an `override` step, or is left with a reason of section 4.
   `remediation.json`, `digest.md`, `dependencies.jsonl`, `summary.md` and `report.html` equal the new goldens
   under `audit/testdata/maven/plan/`, and the digest is balanced. `TestMavenPlan`.
2. For the probe plan and for every table of criterion 5: each change of the plan has a saved look whose changes
   are it and the changes accepted before it, which resolved, and in which each copy credited to the change is
   clear. `TestEveryRowWasTried`.
3. For the same plans: one saved look holds exactly the plan's changes and resolved every module; every copy
   that the plan covers or that a step clears is clear in it; no version in it is affected that was not before.
   A record in which that look differs from what the steps gave writes no plan. `TestPlanIsResolvedAsAWhole`.
4. On the cases of 38b, offline, with advisories and publish times written in the test and the release lists cut
   to the releases that the case's edits use. `TestPlanOnCases`, one row each; what moved is Maven's tree for
   the named edit:

   | Case | Advisory of the test, and releases | The plan |
   |---|---|---|
   | `declared-beats-managed` | `commons-codec` below 1.15 | The declaration to 1.15. No pin is tried |
   | `raise-bringer` | `commons-codec` below 1.9; `httpclient` 4.3.6 and 4.5.13 | `httpclient` to 4.5.13. No pin in the plan |
   | `managed-bringer` | `commons-codec` below 1.9; `httpclient` 4.3.6 and 4.5.13; `fluent-hc` 4.5.13 and 4.5.14 | The managed entry of `httpclient` to 4.5.13. No trial raises `fluent-hc` |
   | `parent-property` | Both Tomcat packages below 9.0.37; the parent has 2.3.1.RELEASE and 2.3.12.RELEASE | The parent to 2.3.12.RELEASE, one row for both copies |
   | `parent-property` | The same; the parent has 2.3.1.RELEASE only | One added property `tomcat.version` 9.0.37 for both copies. No managed version |
   | `parent-import-property` | `jackson-databind` below 2.11.4; the parent has 2.3.1.RELEASE only; `jackson-bom` has 2.11.0 and 2.11.4 | One added property `jackson-bom.version` 2.11.4. Its target comes from the releases of the BOM. No managed version |
   | `project-defines-import-property` | The same advisory; the parent has 2.3.1.RELEASE and 2.3.12.RELEASE | The project's property `jackson-bom.version` to 2.11.4. No trial raises the parent for that copy |
   | `import-property` | Both Tomcat packages below 9.0.37; the import has 2.3.1.RELEASE only | Two managed versions, one for each package. No property is tried |
   | `two-imports` | `jackson-databind` below 2.11.0; `jackson-bom` has 2.10.5 and 2.11.4 | The first import to 2.11.4. No value names the second import |
   | `modules` | `commons-codec` below 1.15; `httpclient` has 4.5.13 and 4.5.14 | The raise of `httpclient` is tried and clears nothing. Three managed versions of one package: in the root for `a`, `b` and `d`, in `c`, in `e`. The look at the whole equals Maven's trees for `after-plan`, and the digest has one member with three changes |

5. The rules, `TestRules`, one table:
   - an own value: releases that an advisory affects are never tried; the target is the lowest fit, clear
     release; one trial. When that trial is refused, the next such release is tried and is the target;
   - a release that Maven orders above the one in use and that was published before it is never tried, also
     when it is the only clear one; the copy is then left, and the reason names
     `release_published_before_installed`;
   - a value that leads, with 64 releases, cleared from the 40th on: the target is the 40th, the 39th was tried,
     and at most eight trials ran in that search;
   - the newest release of such a value is one hour old: it is passed over, and the search gives the same target
     as without it. The two newest harm: the search goes down and finds the upper end. Six in a row harm: no
     target, with the reason of the newest;
   - the version in use: a value whose text is `${x}` or a range starts above the version that its artifact has,
     not above its text;
   - two modules that read one property are one value with one target; a value whose copies an earlier raise
     cleared is not searched;
   - the order: a copy with all four routes takes the raise inside the line; without it the pin inside the
     line; without that the raise across the line; without that the pin across it;
   - a pin is never below a raise: a table in which a raise moves a package to 2.4 and the lowest clear release
     of that package is 2.2. No pin holds the package at 2.2; where the copy is still open after the raise, its
     pin is above 2.4, and a pin that would take a version back is refused with `lowers_a_version`;
   - after a raise across the line is accepted, the plan holds only the pins that were found on the project with
     that raise;
   - a pin that leads, such as the property of an import, gets its target from the releases of its artifact;
   - one change that clears five copies is one change of the plan;
   - a trial that brings an affected package, one whose moved version has unknown advisories, one that brings a
     version that is too new, one that brings a version without a publish time, one that brings a pre-release,
     and one with a new gap: each is refused with its reason, and the reason is on the candidate;
   - a change across the line whose size cannot be told carries `refactor_required`;
   - `also_moves`: a raise whose trial moves 35 other packages, two of them across a major version, one to a
     lower version and one to another scope, says 35 and names the four;
   - a managed version for a package that the limit `managed_not_applied` names with `exclusions` carries
     `drops` with that word;
   - the look at the whole differs from what the steps gave: no plan, and every copy that was open is left with
     `plan_not_confirmed`.
6. The budget, `TestBudget`:
   - the count ends during step 1: the changes accepted so far are resolved as a whole and are the plan, the
     copies that are still open have `trial_limit`, the candidates are `partial` and their limits hold
     `trial_count`;
   - the time ends, with a context that the test ends: the same, with `trial_time`;
   - the first look and the look at the whole run after the budget ended; a look that was taken before is
     answered after it ended;
   - a replay of each of these records gives the same result.
7. Each row of the table of reasons gives its reason and its step. `TestLeftCopies`.
8. With a registry that fails during a trial, and with OSV failing for a package that a trial moves: the
   candidate is refused with `registry_unreadable` or `advisories_unknown`, the candidates are `partial`, and no
   copy that only such a trial would clear is covered. `TestMavenPlanFailures`.
9. A Maven project that failed with its libraries kept has copies and no recommendations, with the reason
   `inventory_incomplete`. With `--offline`, no trial is run. A Maven project whose candidates were evaluated has
   the limit `target_java_level_not_checked` among the limits of the project, and not among those of its
   candidates. `TestMavenPlanIsNotRun`.
10. `audit query deps`, `dep`, `residual` and `release` on the saved probe plan equal their goldens.
    `TestMavenPlanQueries`.
11. `audit ingest --raw` on the saved probe plan, in an empty directory with a transport that refuses every
    request, writes files equal byte for byte to the first run. The same holds for a run whose search was
    stopped after three trials. `TestMavenPlanReplayIsByteEqual`.
12. **Every answer is saved.** The record of the probe plan holds the list of releases of each artifact whose
    releases the search asked for, among them an import or a parent, and the advisories of a package that only a
    trial brought in. `Replay` of the record gives the result of the run. With one answer taken out of a record
    that was not stopped, `Replay` returns the error "not recorded" and decides nothing as if the answer were
    empty. `TestEveryAnswerIsSaved`.
13. The candidate inputs with `trials` validate against the schema; an unknown field and a look that fails
    without a reason are refused with the place named. The remediation schema accepts `trial_time` and
    `trial_count` and refuses another new word in `limits`. The Agent's copying step takes the file as it does
    today; no code changes there. `TestTrialsValidation`.
14. Two runs of `TestMavenPlan` give equal bytes. Run under `-race`. The files of the package that decide, all
    but the live side, call nothing of `audit/internal/parse/maven` beyond its types and name no section.
    Checked by review, and by criterion 12: a replay runs without a registry.
15. The goldens of the existing ecosystems pass without `-update`, and the evaluator version in their saved runs
    is unchanged.
16. The guides of section 3 say how a Maven plan is made and read, and the documentation tests pass.
17. **Live, once, recorded in the pull request:** `audit run --remediation-facts` on copies of verademo, WebGoat
    and BenchmarkJava. For each: the affected copies, the rows of the plan with what each also moves, the copies
    left with their reasons, the number of trials, the documents read, the time of the trials and the time of
    the lookups at OSV. Then the plan's changes are applied to the copy with `Apply`, and real Maven, in the
    container, writes the dependency tree of the changed copy: its packages and versions equal those of the
    look at the whole.

## 6. Test strategy

- **Three layers, each with its own truth.** The rules are tested on records and facts written by hand, where a
  look is a row: no Maven and no registry. That a look is right was proved in 38b against Maven's trees. That
  both hold together is criterion 4, on the cases, and criterion 17, on the samples with real Maven.
- Criteria 2, 3 and 12 are properties. They run over every plan that the tests produce, so a new rule that
  breaks one fails without a case of its own.
- The probe plan is a golden. It shows the whole path once; its numbers are not asserted in a second place.
- The advisories and the times of criterion 4 are written in the test. Why: real advisories change, and the
  cases test the choice, not the data.
- Not tested: that the smallest change is the best one for the owner. The record lists what was tried and what
  each change moves, so a reader can choose another.

## 7. Execution sequence

**First failing test:** `TestRules`, the first row of the own value.

1. The types, the record and the observer, with facts written by hand, and the search for an own value.
2. The search for a value that leads: the upper end, the aim, halving, the reasons of a refused candidate.
3. Rule 3, the pins.
4. Rule 4 in its order, then the look at the whole. Criteria 2, 3 and 5.
5. The budget. Criterion 6.
6. The live side. Criterion 4.
7. The records, with the rows of 38d as the check: build a digest from a result. Criterion 7.
8. The wiring in the candidate switch, release age, limits, failures. Record the probe's fixtures. Criteria 1, 8
   and 9.
9. The saved record in the candidate inputs. Criteria 11 to 13.
10. The queries, then the guides.
11. The live check.

Where the scratch build is taken over, steps 1 to 6 exist. The session checks them against this page, moves
`Current` into `Explain` (section 10), and goes on with step 7.

## 8. Halt conditions

- Criterion 17: Maven's tree of a changed sample differs from the look at the whole.
- A plan of criterion 4 needs a rule in the deciding part that knows a section name, a package or Maven.
- The digest is not balanced for a plan that meets criteria 2 and 3, and the cause is not in this slice's
  records.
- A sample spends the budget with trials that rule 2 asks for. Record the numbers and stop: the budget, the
  search or a cache is then the owner's choice.
- A third review pass finds one more form in which a plan is wrong. Do not repair the form
  ([the stop rule](README.md#verification-and-review)).
- A golden file or a saved run of an existing ecosystem would change.

## 9. Definition of done

- [ ] Criteria 1 to 17 pass, and the gates of the [plan](README.md#rules-for-the-implementing-session).
- [ ] The pull request shows `digest.md` and `report.html` of the probe plan, light and dark, the table of
      criterion 4 and the table of criterion 17.
- [ ] The review passes have ended with no finding that needs a change.

## 10. Implementation and review change log

**Review pass 1, 2026-12-25.** The reviewer's one simplification is taken, and further than it was asked: the
plan is built in order, and every trial is the changes accepted so far plus one. The rule that chose every
change on the project as it is, the step that took a pin out again, and the repair of a combined plan are gone.
A scratch build of the search in this shape exists (`mavenplan`); sections 2 to 5 describe it.

| Finding | Outcome |
|---|---|
| 2, boulder: an old date-numbered release is recommended as the fix | Fixed. A release that was published before the version in use is not fit and is never tried (rule 2, invariant 4, criterion 5). 38c has the rule and the measured dates |
| 3, rock: pins are chosen before the raises and kept on top of them | Fixed. Pins are searched on the project that the raises left, and again after a raise across the line. A pin that would take a version back is refused (rule 4, the table of harms, criterion 5) |
| 4, rock: two rules for an own value | Fixed. One search for a value that is own for all its copies, the lowest fit and clear release with its trial; one for any other value, by halving (rule 2) |
| 5, rock: one bad newest release removes every target | Fixed. A release that is not fit, as one that is too new, is passed over. Where the newest fit release harms in its trial, the search goes down, at most six trials (rule 2, criterion 5) |
| 6, rock: what a spent budget does is not specified; 120 s does not allow 200 trials | Fixed. The section "The budget" gives two bounds, each with the kind of project it is for and the measurement behind it, and says what a spent search does. The look at the whole is outside the budget, so no reserve can run out; the reason of the stop is saved, so a replay stops where the run stopped (criterion 6) |
| 7, rock: one package pinned in several files has no place in the records | Fixed with 38d. The row `modules` of criterion 4 asserts one member with three changes |
| 8, rock: what else a change moves is not shown | Fixed. `also_moves` is read off the accepted trial (the records, criterion 5), and the live check records it for the samples |
| 10, rock: two new limit values in a closed list | Fixed. The closed list gets `trial_time` and `trial_count`, and the schema is named in the scope. What was not checked, the Java level, is a limit of the project; `managed_not_applied` is not repeated |
| 11, rock: the release lists of parents, BOMs and bringing packages are not saved | Fixed. The record of the search holds every answer it asked for (invariant 7, criterion 12) |
| 12, pebble: a pin drops the managed scope and exclusions | Fixed as a statement: the change carries `drops`, read off the limit of phase 1, and the row prints it. Audit's trial cannot see the effect |

From the scratch build of 38b, all in the page now: the version in use as the lower end of a search; a saved
value holds its `profile`; values are the same by file, section, profile and name; a pin that leads gets its
target from its artifact's releases; a managed version cannot move a package that is present only with a
classifier, and the copy is then left with `no_change_clears`.

**Where the page asks for something else than the scratch build has,** for the builder to follow:

- **`Current` belongs to `Explain`.** The build finds the version that a value stands for in the plan package,
  with a small reader of POM files of its own. 38b gives it as `Value.Current`, from the one reader that phase 1
  has. The plan package then reads no file.
- **The numbers of the budget** are this page's: 150 seconds and 400 trials.
- **Two words in the closed list of limits,** `trial_time` and `trial_count`, for the two ways in which the
  build's search can stop.
- **A size that cannot be told** makes a change across the line in the build. The record must then carry
  `refactor_required`, or the digest would read the same change as inside the line.
- **`drops` in the records** is one or both of the words `scope` and `exclusions` on the change of a pin. The
  build names module and package in a text; the record has them already.
- **The package** may stay one, with its live side beside the part that decides, as the build has it. The first
  draft asked for a package that does not import the resolver. What must hold is the invariant: the part that
  decides reads only the record. `Replay` is the proof.

**Decided, and the same as the build:** the route order of `facts.StepRank` with one return to the raised
project; no halving for an own value; no repair of a whole plan that does not confirm; every open copy gets
`trial_limit` when the search is spent.
