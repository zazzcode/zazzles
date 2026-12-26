# Audit 38e — `audit run --remediation-facts` plans the changes of a Maven project

[Plan](README.md) · **Branch:** `audit-38e-maven-plan`, on `audit-38d-manifest-change-rows`.
**Size:** about 42 counted files, plus fixtures and one schema mirror. **Evaluator change:** a second evaluator,
for projects that can be resolved again. The evaluator of the existing ecosystems and its version number stay.
No model is called.

## 0. Capability

For a Maven project, `audit run --remediation-facts` writes recommendations and one plan into `remediation.json`.
Each recommendation is a change of one value of a `pom.xml` that Audit tried: it applied the change to the files
in memory, resolved the project again, and checked every version that moved against every published advisory.
The plan takes, for each affected copy, the smallest change that clears it, and was resolved once more as a
whole. The digest, the reports and the queries show it through the rows of [38d](38d-manifest-change-rows.md).
A saved run replays to the same bytes without network.

**Why we need this.** [38a](38a-maven-copies.md) to [38d](38d-manifest-change-rows.md) give copies, trials, facts
about releases and a row for a change. Nothing decides yet. A team still reads 33 vulnerable packages and has to
find the lines to change itself.

## 1. Required reading

- [Plan](README.md): [the method](README.md#the-method), D-11 to D-25, the shared contracts, and the
  [rules](README.md#rules-for-the-implementing-session).
- [38b](38b-maven-trials.md), section 4: `Explain`, `Apply`, `Reads`, and the cases.
  [38c](38c-maven-release-facts.md), section 4: the two version rules, the advisories of a version, the publish
  time. [38d](38d-manifest-change-rows.md), section 4: the field and how a Maven plan uses the records.
- [Planning rules](../../../../docs/audit/reference/rules/planning.md), "Route preference for a left copy", and
  `StepRank` in `audit/internal/facts/vendored_steps.go`: the one order of routes.
- [Results of step 0](../../../evaluation/audit-java-step-0.md#trials): what a trial costs.
- [Tried and dropped](../../../learnings/tried-and-dropped.md), "Repairs and dependency updates": the guard for
  each case of a printed command, and `osv-scanner fix`.
- Code to trace on `stage`: the candidate switch in `deriveCopies`, `audit/cli/copy_evidence.go`;
  `otherCandidateGraphsOnRuntime` in `audit/cli/recommendation_inputs.go`, the place where an ecosystem gets its
  own evaluation today; `encode` and `restoreCandidateInputs` in `audit/cli/candidate_evidence.go`;
  `ReleaseAgePolicy.Check` in `audit/internal/facts/release_age.go` and the places that admit only Node for it,
  `attachReleaseAge` and `releaseAgePolicy` in `audit/cli/recommendation_release_age.go` and
  `audit/internal/report/release_age.go`; and the check of the evaluator version in `audit/cli/ingest.go`.

## 2. Invariants

- **Nothing is predicted.** Every action of the plan and every `override` step has a recorded trial with exactly
  its change, in which each copy that it is credited with is clear.
- **The plan was resolved as a whole.** One recorded trial holds exactly the plan's changes. Every copy that the
  plan counts as cleared is clear in it, and no copy that was clear before is affected in it.
- **Unknown is never clear.** A version whose advisories are not known, a trial that did not resolve, a trial
  that was not run: none of them clears a copy.
- **The evaluator holds no rule about Maven.** It asks a build for the values of a copy and for the outcome of
  changes. `audit/internal/trial` does not import `audit/internal/parse/maven`.
- Audit writes no file of the target and runs no Maven.
- A replay resolves nothing and asks no host. It decides again from what the run observed.
- The result is the same for the same inputs. No map order and no clock reach the output, except the saved
  assessment time that the age check uses today.
- No output of npm, pnpm, Yarn, Python or PHP changes.

## 3. Scope

Paths are under `audit/` unless they start with `docs/`.

| Area | Files | Change |
|---|---|---|
| Evaluator | `internal/trial/` (new): `trial.go`, `search.go`, `plan.go`, `records.go`, tests | The types, the search for a target, the choice and the check of the whole, the records |
| The Maven build | `cli/maven_build.go` (new), test | `trial.Build` over `Explain`, `Apply` and `Resolve` of 38b, with the run's registry; and the same interface over saved observations |
| Wiring | `cli/maven_plan.go` (new), `cli/copy_evidence.go`, test | The Maven case of the candidate switch; the facts of 38c behind `trial.Facts`; the lookups for packages that a trial moves |
| Saved observations | `internal/freshness/candidates.go`, `cli/candidate_evidence.go`, `schema/zazzles.audit.candidate-inputs.v1.schema.json` and its mirror, tests | `trials` in the candidate inputs: written, checked, restored |
| Release age | `cli/recommendation_release_age.go`, `internal/report/release_age.go`, `cli/enrich.go` | Audit's floor is recorded and shown for a Maven project; the help of `--min-release-age` names Maven |
| Query | `cli/query_release.go` | The answer of 38c names the trial that reached the version, when one did |
| Limits | The place that words the limits of candidates for the reports | The texts of section 4 |
| Guides | `docs/audit/README.md`, `how-it-works.md`, `advisory-sources.md`, `query.md`, `guides/recommendations.md`, `guides/results.md`, `guides/saved-audits.md`, `reference/candidate-data.md`, `reference/rules/candidates.md`, `reference/rules/planning.md`, `reference/rules/reasons.md`, `reference/rules/ecosystems.md`, `docs/contributing.md` | How a Maven plan is made, what a row means, what is saved, what is not checked |
| Fixtures | `internal/trial/testdata/`, `testdata/maven/plan/` | Tables of trials written by hand; the probe run with its plan; the recorded documents and answers that its trials read |

**Out of scope:** `audit compare`, `--member`, the Agent, exclusions, removals and replacements as changes, a
shared cache, the Java level that a release needs, Gradle, the file of `--evaluation-trace` for a Maven project
(the saved trials say more), and any change to the evaluator of the other ecosystems.

## 4. Decisions

### The shape

```go
package trial

// Build is a project that Audit can resolve again.
type Build interface {
    Values() map[string]Origin                   // by copy location: the value to raise, the values to add
    Try(changes []facts.ManifestChange) Outcome  // the project after these changes
}

type Outcome struct {
    Status string   // "resolved", "failed", "unread", "limit" or "not_recorded"
    Reason string
    Moved  []Move   // each copy whose version or presence differs from the project before any change
    Gaps   []string // what this resolution could not read and the first one could
}

type Move struct{ Location, Name, From, To string } // From is empty for a new package, To for one that is gone

// Facts answers about releases. The facts of 38c are behind it.
type Facts interface {
    Releases(name string) (versions []string, reason string)
    Affected(name, version string) (ids []string, known bool)
    MayPropose(installed, version string) bool
    Age(name, version string) (eligibility, reason string)
    Compare(a, b string) int
    ChangeSize(from, to string) string
}

func Plan(project model.Project, copies facts.ProjectCopies, build Build, facts Facts) facts.ProjectCandidates
```

`Origin` and its values are those of [38b](38b-maven-trials.md), copied into this package's own types by the
Maven build. `Plan` is a pure function of its four arguments.

### Words

- A trial **clears** a copy when the trial resolved and the module then holds no affected version of the
  package: the package is gone, or its version is one that no advisory affects, and that is known.
- A trial **harms** when it did not resolve; or a copy that was not affected before is affected after it, a new
  one included; or a version that moved has advisories that are not known, is too new, or has no known publish
  time; or the trial has a gap that the first resolution had not. A gap is a limit of phase 1 that
  [37e](../37-java/37e-maven-presentation.md) words as a gap and not as a note.
- A change is **breaking** when its change size is `major`, as the digest reads it.

### Four rules

**Rule 1. A candidate is something that was observed.** For a value and a release, the candidate is the outcome
of `Try` with that one change. It clears what the outcome shows as cleared. A trial that harms is no candidate.

**Rule 2. The target of a value is a release that clears, whose predecessor does not**
([D-13](README.md#shared-design-and-decisions)).

- The releases of a value are those of its `Artifact` that Maven orders above the value's text and that may be
  proposed for it ([38c](38c-maven-release-facts.md)). For a value that is the copy's own version, the releases
  that an advisory affects, or whose advisories are not known, are left out before any trial.
- The search runs twice: over the releases that are not breaking, then, when copies are still open, over all.
- In each run, the newest release is tried first. What it clears is the aim. If it clears nothing or harms, the
  value has no target in that run, with the reason of that trial.
- Then the list is halved: a release that clears the whole aim moves the upper end down, any other moves the
  lower end up, until the two meet. The result clears the aim, and the release just below it was tried and does
  not, or is the installed one. That is what `minimum_known` says.

Why halving and not a model: it needs no knowledge of what a release changes. It assumes that a later release
keeps what an earlier one cleared. Where that does not hold, a lower release that would do is missed; the one
that is named was still tried. Lost, and stated: a value whose newest release harms gets no target, also when an
older one would do.

**Rule 3. A pin gets the lowest clear release of the package.** For the open copies of one package that read the
same file, the target is the lowest release that may be proposed, lies above each of their versions, and that no
advisory affects; first among those that are not breaking, then among all. The pins of 38b are tried in their
order, each with one trial. The first that clears the copy is its pin. A pin whose trial clears more copies,
because a property moves a family or a root reaches several modules, serves them all.

**Rule 4. Choose by the route order that exists, then resolve the whole**
([D-15, D-16](README.md#shared-design-and-decisions)). Copies are taken in the order of their locations.

1. Every raise that is not breaking and clears a copy is in the plan.
2. A copy that these do not clear takes its pin, when the pin is not breaking.
3. A copy that is still open takes the breaking raise of its value. The value then has that target. A pin whose
   copies the raises of the plan now clear is taken out.
4. A copy that is still open takes its breaking pin.
5. Any other copy is left, with the reason.
6. `Try` with all changes of the plan. If the outcome is the one that the single trials promise, the plan
   stands. If a copy that a change was chosen for is not clear, the copy is left with the reason
   `not_cleared_together`, a change that then clears no copy is taken out, and the whole is tried again. If the
   outcome harms, the changes are added one at a time in the order of steps 1 to 4, and the first whose addition
   harms is taken out with its copies. This ends: each round removes a change.

A copy whose value is the project's own version of the package has no pin, so it goes from step 1 to step 3.

### The records

The mapping is that of [38d](38d-manifest-change-rows.md), section 4. In addition:

- **One recommendation for each value that was tried,** also when it has no target: the status
  `none-available` and the reason of its last trial. `evaluated` lists the trials: the target, what it covered,
  and why it was held. `covered` lists the copies that the target's own trial clears, `remaining` the other
  copies of the value. A breaking target that the plan did not take is an alternative of the recommendation.
- **One assessment for each affected copy** with the result `published-fix`: the lowest release of its package
  that may be proposed and is clear, whether or not a change of the files reaches it.
- **The plan** lists the chosen recommendations and their actions, the copies they cover, every other affected
  copy as remaining with its reason and at most one next step, and each recommendation that was not chosen with
  its reason.
- **Reasons of a copy that is left,** and its step:

  | Reason | Step |
  |---|---|
  | `no_clear_release`: no release that may be proposed is clear | `replace` |
  | `clear_release_has_other_qualifier`: the clear releases carry a qualifier that the installed version has not; the step's reason names up to three | `upgrade-blocked` |
  | `release_too_new`, `release_age_unknown`: the words that the age check has today | `upgrade-blocked` |
  | `no_value_in_project_files`: nothing to raise and nothing to add | `upgrade-blocked` |
  | `trial_failed`, `brings_affected_package`, `trial_incomplete`: every trial for the copy harmed; the first reason in this order | `upgrade-blocked` |
  | `not_cleared_together` | `upgrade-blocked` |
  | `trial_limit`, `advisories_unknown`, `registry_unreadable`, `trial_not_recorded` | None: Audit does not know |

- **Status and limits of the project's candidates.** `computed` when every affected copy was decided. `partial`
  with the reason when one of the four reasons of the last row was met. The limits always hold
  `java_level_not_checked` when the plan proposes a release
  ([D-24](README.md#shared-design-and-decisions)), and `managed_not_applied` when an affected copy is of a package
  that the inventory's limit of that name concerns.
- **A project that is not `audited`** gets no recommendations: the candidates are `partial` with the reason
  `inventory_incomplete`, and the digest shows its copies without a plan
  ([D-23](README.md#shared-design-and-decisions)).
- **`--offline`:** the advisories of a package are not asked, so no version is known to be clear. The candidates
  are `partial` with the reason that candidates have for it today, and no trial is run.

### The Maven build, live and saved

- **Live.** `Values` calls `Explain` for each module and joins the origins with the copy locations of 38a. `Try`
  applies the changes with `Apply`, resolves again each module whose `Reads` hold a changed file, and compares
  with the inventory. `Apply` refusing a change is the status `failed`. A registry error is `unread`. The
  registry is the run's, so a document is read once. For each version that moved, the build asks for the
  package's facts (38c) and keeps the publish time of its POM.
- **The budget** ([D-25](README.md#shared-design-and-decisions)) is the build's: after 200 trials or 120 seconds,
  `Try` answers `limit`. A set of changes that was tried before is answered from memory and costs nothing.
- **Saved.** The candidate inputs get `trials`: for each project, the values of each copy and every outcome with
  its changes, in the order of the calls. Nothing else of a trial is saved
  ([D-19](README.md#shared-design-and-decisions)).

  ```json
  "trials": [{
    "dir": ".", "ecosystem": "maven",
    "values": [{"location": "app:org.yaml:snakeyaml",
                "raise": {"manifest": "pom.xml", "section": "properties", "name": "snakeyaml.version",
                          "text": "1.33", "line": 14, "artifact": "org.yaml:snakeyaml", "own": true},
                "pins": []}],
    "outcomes": [{"changes": [{"manifest": "pom.xml", "section": "properties", "name": "snakeyaml.version",
                               "from": "1.33", "to": "2.0"}],
                  "status": "resolved",
                  "moved": [{"location": "app:org.yaml:snakeyaml", "name": "org.yaml:snakeyaml",
                             "from": "1.33", "to": "2.0"}],
                  "gaps": []}]
  }]
  ```

- **Replay.** The saved build answers `Try` by the set of changes. A set that is not saved is `limit` when the
  saved outcomes end with one, else `not_recorded`. Why: the evaluator asks the same questions in the same
  order, so a run that stopped at its budget replays to the same stop. A later evaluator that asks another
  question gets `not_recorded` and says so; the check of the evaluator version in `audit ingest` refuses such a
  replay first, unless `--reevaluate` is given, as today.
- **The evaluator version** stays as it is. Maven's output is new, and a new number would make every saved run
  of the other ecosystems refuse a plain replay. A later change of this evaluator needs a number of its own;
  that is noted for the specification that makes the change.
- **Release age.** The floor of `--min-release-age` is the policy. It is recorded for the project as it is for a
  Node project, with the floor as its source. Maven has no setting to read.
- **`audit query release`** adds, to the answer of 38c, the changes of the first saved trial in which the copy
  has that version, or that no trial reached it.

**Points for the session, not verified for this page:**

- how the ID of a recommendation is made today, and whether it can be made from a controller that is a value;
- which fields of `ProjectCandidates` the schema requires to be present for a computed project;
- where the limits of candidates are worded for `digest.md` and the reports;
- the number of trials and the time of a real plan. No plan was computed for this page.

## 5. Acceptance criteria

Tests of the evaluator are in `audit/internal/trial`, on tables of values, releases and outcomes written by hand.
Tests of the run are in `audit/cli`. "The probe plan" is `audit run --remediation-facts` on the probe with the
saved registry documents, those that its trials read included, and the recorded answers of OSV.

1. The probe plan writes candidates for the Maven project. Every affected copy of 38a is covered by a chosen
   recommendation, has an `override` step, or is left with a reason of section 4. `remediation.json`,
   `digest.md`, `dependencies.jsonl`, `summary.md` and `report.html` equal the new goldens under
   `audit/testdata/maven/plan/`, and the digest is balanced. `TestMavenPlan`.
2. For the probe plan and for every table of criterion 5: each action of the plan and each `override` step has a
   saved outcome with exactly its change and the status `resolved`, in which each copy credited to it is clear.
   `TestEveryRowWasTried`.
3. For the same plans: one saved outcome holds exactly the plan's changes; every copy that the plan covers or
   that a step clears is clear in it; no version in it is affected that was not before.
   `TestPlanIsResolvedAsAWhole`.
4. On the cases of 38b, offline, with advisories written in the test and the release lists cut to the releases
   that the case's edits use. `TestPlanOnCases`, one row each; what moved is Maven's tree for the named edit:

   | Case | Advisory of the test, and releases | The plan |
   |---|---|---|
   | `declared-beats-managed` | `commons-codec` below 1.15 | The declaration to 1.15. No pin is tried |
   | `raise-bringer` | `commons-codec` below 1.9; `httpclient` 4.3.6 and 4.5.13 | `httpclient` to 4.5.13. No pin in the plan |
   | `parent-property` | Both Tomcat packages below 9.0.37; the parent has 2.3.1.RELEASE and 2.3.12.RELEASE | The parent to 2.3.12.RELEASE, one row for both copies |
   | `parent-property` | The same; the parent has 2.3.1.RELEASE only | One added property `tomcat.version` 9.0.37 for both copies. No managed version |
   | `import-property` | The same; the import has 2.3.1.RELEASE only | Two managed versions, one for each package. No property is tried |
   | `two-imports` | `jackson-databind` below 2.11.0; `jackson-bom` has 2.10.5 and 2.11.4 | The first import to 2.11.4. No value names the second import |
   | `modules` | `commons-codec` below 1.15; `httpclient` has 4.5.13 and 4.5.14 | The raise of `httpclient` is tried and clears nothing. Three managed versions: in the root for `a`, `b` and `d`, in `c`, in `e`. The whole plan's outcome equals Maven's trees for `after-plan` |

5. The rules, `TestRules`, one table:
   - an own value: releases that an advisory affects are never tried; the target is the lowest clear release
     that may be proposed; one trial;
   - a leading value with 64 releases, cleared from the 40th on: the target is the 40th, the 39th was tried, and
     at most eight trials ran in that search;
   - the newest release harms: no target, with that trial's reason;
   - a copy with all four routes takes the raise that is not breaking; without it the pin that is not breaking;
     without that the breaking raise; without that the breaking pin;
   - one change that clears five copies is one action; a pin whose copies a chosen raise clears is not in the
     plan;
   - a trial that brings an affected package, one whose moved version has unknown advisories, one whose moved
     version is too new, one without a publish time, and one with a new gap: none is proposed, and each has its
     reason on the recommendation or the copy;
   - two changes that each clear alone and do not together: the later one is out, its copy is left with
     `not_cleared_together`, and criterion 3 holds for what remains;
   - the 201st trial is refused: the copies that were not decided have `trial_limit`, and the candidates are
     `partial`.
6. Each row of the table of reasons gives its reason and its step. `TestLeftCopies`.
7. With a registry that fails during a trial, and with OSV failing for a package that a trial moves: the
   candidates are `partial` with `registry_unreadable` or `advisories_unknown`, and no copy that such a trial
   concerns is covered. `TestMavenPlanFailures`.
8. A Maven project that failed with its libraries kept has copies and no recommendations, with the reason
   `inventory_incomplete`. With `--offline`, no trial is run. `TestMavenPlanIsNotRun`.
9. `audit query deps`, `dep`, `residual` and `release` on the saved probe plan equal their goldens.
   `TestMavenPlanQueries`.
10. `audit ingest --raw` on the saved probe plan, in an empty directory with a transport that refuses every
    request, writes files equal byte for byte to the first run. The same holds for a run that was stopped by a
    budget of three trials. `TestMavenPlanReplayIsByteEqual`.
11. The candidate inputs with `trials` validate against the schema; an unknown field, an outcome without
    changes and a status outside the five are refused with the place named. The Agent's copying step takes the
    file as it does today; no code changes there. `TestTrialsValidation`.
12. Two runs of `TestMavenPlan` give equal bytes. Run under `-race`. `go list -deps ./audit/internal/trial` does
    not name `audit/internal/parse/maven`.
13. The goldens of the existing ecosystems pass without `-update`, and the evaluator version in their saved runs
    is unchanged.
14. The guides of section 3 say how a Maven plan is made and read, and the documentation tests pass.
15. **Live, once, recorded in the pull request:** `audit run --remediation-facts` on copies of verademo, WebGoat
    and BenchmarkJava. For each: the affected copies, the rows of the plan, the copies left with their reasons,
    the number of trials, the documents read and the time. Then the plan's changes are applied to the copy with
    `Apply`, and real Maven, in the container, writes the dependency tree of the changed copy: its packages and
    versions equal those of the plan's last trial.

## 6. Test strategy

- **Three layers, each with its own truth.** The rules are tested on tables written by hand, where a trial is a
  row: no Maven and no registry. That a trial is right was proved in 38b against Maven's trees. That both hold
  together is criterion 4, on the cases, and criterion 15, on the samples with real Maven.
- Criteria 2 and 3 are properties. They run over every plan that the tests produce, so a new rule that breaks
  one fails without a case of its own.
- The probe plan is a golden. It shows the whole path once; its numbers are not asserted in a second place.
- The advisories of criterion 4 are written in the test. Why: real advisories change, and the cases test the
  choice, not the data.
- Not tested: that the smallest change is the best one for the owner. The record lists what was tried, so a
  reader can choose another.

## 7. Execution sequence

**First failing test:** `TestRules`, the row of the own value.

1. The types, the fake build of the tests, and rule 2 for an own value.
2. Halving, the two runs, and the reasons of a value without a target.
3. Rule 3, the pins.
4. Rule 4: the choice, then the check of the whole. Criteria 2, 3, 5 and 6.
5. The records, with the rows of 38d as the check: build a digest from the tables.
6. The live Maven build. Criterion 4.
7. The wiring in the candidate switch, release age, failures. Record the probe's fixtures. Criteria 1, 7 and 8.
8. The saved observations and the saved build. Criteria 10 and 11.
9. The queries, then the guides.
10. The live check.

## 8. Halt conditions

- Criterion 15: Maven's tree of a changed sample differs from the plan's last trial.
- A plan of criterion 4 needs a rule in `audit/internal/trial` that knows a section name, a package or Maven.
- The digest is not balanced for a plan that meets criteria 2 and 3, and the cause is not in this slice's
  records.
- A sample passes the budget of D-25 with trials that the search of rule 2 asks for. Record the numbers and
  stop: the budget, the search or a cache is then the owner's choice.
- A third review pass finds one more form in which a plan is wrong. Do not repair the form
  ([the stop rule](README.md#verification-and-review)).
- A golden file or a saved run of an existing ecosystem would change.

## 9. Definition of done

- [ ] Criteria 1 to 15 pass, and the gates of the [plan](README.md#rules-for-the-implementing-session).
- [ ] The pull request shows `digest.md` and `report.html` of the probe plan, light and dark, the table of
      criterion 4 and the table of criterion 15.
- [ ] The review passes have ended with no finding that needs a change.

## 10. Implementation and review change log

No changes recorded.
