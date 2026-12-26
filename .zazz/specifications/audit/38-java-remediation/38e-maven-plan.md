# Audit 38e — `audit run --remediation-facts` plans the changes of a Maven project, in two parts

[Plan](README.md) · **Branch:** `audit-38e-maven-plan`, on `audit-38d-manifest-change-rows`.
**Size:** about 36 counted files, plus fixtures and two schema mirrors. The guides are their own slice,
[38g](38g-maven-plan-guides.md). **Evaluator change:** a second evaluator, for projects that Audit resolved
itself. The evaluator of the existing ecosystems and its version number stay. No model is called.

## 0. Capability

For a Maven project, `audit run --remediation-facts` writes recommendations and a plan in two parts into
`remediation.json`.

- **The first part stays inside the major line** of every value that it writes, companions included. Its steps
  are made in their order, and a person can stop after any step.
- **The second part crosses a major line.** It is searched when the first part leaves a vulnerable package. It
  is a plan of its own for the project as it is: it begins with the raises that cross a major line and holds
  every step inside the line that is still needed after them. It never replaces the first part.

A step is one change of one value of a `pom.xml`, with the few further changes that it needs to fit. Audit
tried each step: it applied it to the files in memory on top of the steps before it, resolved the project
again, checked every version that moved against every published advisory, and checked that no library is left
with less than it asks for. A change that clears an advisory and does not fit is in neither part. It is shown
apart, with what it would hold below what. Each part is resolved once more as a whole. The head of the plan
says what "fits" means and what it does not. A saved run replays to the same bytes without network.

**Why we need this.** [38a](38a-maven-copies.md) to [38d](38d-manifest-change-rows.md) give copies, facts about
releases and a row for a change. Nothing decides yet. Three earlier forms of the search were measured and
found wanting ([measured](README.md#measured-plans)):

- Without a rule for fit, verademo's plan "cleared 30 of 33" with `spring-boot` pinned at 3.0.0 beside
  `spring-boot-autoconfigure` 4.0.7, whose own POM asks for `spring-boot` 4.0.7.
- With the rule and one plan, the reader got only the plan that begins with a migration: Spring Boot 2.3 to
  4.2 as step 1. The nine small steps that a team can make today were found and thrown away.
- A plan that probably does not start, and a plan that nobody can begin, are both worse than a copy that is
  left with its reason.

**What exists.** The search of this page is built as a prototype outside the repository. It was measured live
on the three samples and on four small projects of the third review on 2026-12-26. Real Maven built the 15
different changed projects, and none of 1,164 packages differs from the look of its part. This page describes
what is built. Where the designer recommends something else, the text says "not built". The slice is the move
into the repository, the records, and one way to ask OSV ([the record of the prototype](PROTOTYPE-CHANGES.md)).

## 1. Required reading

- [Plan](README.md): [the method](README.md#the-method), D-11 to D-39, [measured plans](README.md#measured-plans),
  and [how to build from here](README.md#how-to-build-from-here).
- [38b](38b-maven-trials.md): what the resolver gives a plan, built and to build. [38c](38c-maven-release-facts.md):
  the facts and the one way to ask OSV. [38d](38d-manifest-change-rows.md), section 4: the fields.
- [Planning rules](../../../../docs/audit/reference/rules/planning.md), "Route preference for a left copy", and
  `StepRank` in `audit/internal/facts/vendored_steps.go`: the one order of routes.
- The prototype of this search, outside the repository: the package `mavenplan` with its notes, and
  [what it has to change](PROTOTYPE-CHANGES.md).
- [Tried and dropped](../../../learnings/tried-and-dropped.md), "Repairs and dependency updates".
- Code to trace: the candidate switch in `deriveCopies`, `audit/cli/copy_evidence.go`; `encode` and
  `restoreCandidateInputs` in `audit/cli/candidate_evidence.go`; `ReleaseAgePolicy.Check` in
  `audit/internal/facts/release_age.go` and the places that admit only Node for it; the check of the evaluator
  version in `audit/cli/ingest.go`; `limits` of `ProjectCandidates` in the remediation schema, a closed list;
  `alternatives` in `audit/internal/digest/alternatives.go`.

## 2. Invariants

- **Nothing is predicted.** Every step of a part was accepted in a saved look that held it and every step of
  that part accepted before it.
- **Each part is a whole plan for the project as it is.** It is applied from its own rows alone. The second
  part does not stand on the first, and never replaces it.
- **No step of the first part writes a value to another major line,** a companion included.
- **Every step clears something.** So a part can be stopped after any step.
- **No row changes nothing.** A change without which the project resolves to the same is not in a step.
- **Nothing in a part is known not to fit.** No step adds a misfit (section 4), and the look at the whole part
  has no misfit that the project did not have, or had smaller. A misfit that a step would make larger is a
  misfit that the step adds (D-38).
- **The claim stands at the head of every plan:** what "fits" means, and that the plan does not say that the
  project compiles or runs.
- **Each part was resolved as a whole.** One saved look holds exactly the part's changes and resolved every
  module. It gives what the steps gave. A part without that look has no steps.
- **The counts add up.** Cleared by the first part, cleared only by the second, and left by both are the aims.
- **Unknown is never clear.** A version whose advisories are not known, a look that did not resolve, a look
  that was not taken: none of them clears a copy.
- **No target is older than what is in use,** and no pin takes a version back. Where a raise moves another
  package down, the row names it.
- **Observing and deciding are apart.** The part that decides reads only the record. It holds no rule about
  Maven: no section name, no package, no call of the resolver.
- **The edit can be made from the saved row alone.** A row holds the file, the section, the name, the type and
  the classifier, the profile, both texts, and for an added managed version its scope and exclusions.
- **Privacy** ([D-35](README.md#shared-design-and-decisions)). The search sends public coordinates to Maven
  Central and public names to OSV, and nothing else. A module of the project at its own version is asked of
  neither. A project with a package that Maven Central does not hold gets no search.
- Audit writes no file of the target and runs no Maven.
- **A replay asks what the run asked and gets what the run got.** It resolves nothing, asks no host and reads
  no clock.
- No output of npm, pnpm, Yarn, Python or PHP changes.

## 3. Scope

Paths are under `audit/` unless they start with `docs/`.

| Area | Files | Change |
|---|---|---|
| The search | `internal/mavenplan/` (new): `plan.go`, `planner.go`, `search.go`, `fit.go`, `companion.go`, `state.go`, `record.go`, `result.go`, tests | The prototype as it is: two parts, fit, companions, the forced route, the target rule, the releases of every reader, the aims ([the record](PROTOTYPE-CHANGES.md)) |
| Rows made in files | `internal/mavenplan/apply.go` (new), test | `ApplyEdits`: the rows of a part, made in the files of a project; `End`: the packages of a part's look, to compare with |
| The live side | `internal/mavenplan/live.go`, test | A look at the project after changes, over `Apply` and `Explain` of the resolver; `Graph.Files` decides which modules a look resolves |
| Records | `cli/maven_plan.go` (new), `cli/copy_evidence.go`, test | The Maven case of the candidate switch; the facts of 38c behind the two interfaces; the result written as recommendations, plan and steps of 38d |
| Saved record | `internal/freshness/candidates.go`, `cli/candidate_evidence.go`, `schema/zazzles.audit.candidate-inputs.v1.schema.json` and its mirror, tests | `trials` in the candidate inputs: the record of each project, written, checked, restored |
| Limits | `schema/zazzles.audit.remediation.v1.schema.json` and its mirror; `internal/model/inventory_limits.go`; the place that words the limits of candidates | Three new values in the closed list `limits` of a project's candidates: `trial_time`, `trial_count`, `trial_documents`; one new limit of a Maven project, with its text |
| Release age | `cli/recommendation_release_age.go`, `internal/report/release_age.go`, `cli/enrich.go` | Audit's floor is recorded and shown for a Maven project; the help of `--min-release-age` names Maven |
| Query | `cli/query_release.go` | The answer of 38c names the look that reached the version, when one did |
| Fixtures | `internal/mavenplan/testdata/`, `testdata/maven/plan/` | Records written by hand; the probe run with its plan; the recorded documents and answers that its looks read |

**One page rules where a package goes: this one, for the search.** The search and the function that makes
rows in files are one package, `audit/internal/mavenplan`. The types of a row in `remediation.json` are 38d's,
in `audit/internal/facts`. Where the builder's list of what moves differs, this page is right.

**Out of scope:** the guides (38g); `audit compare`, `--member`, the Agent's reading of the plan; exclusions,
removals and replacements as changes; a shared cache; the Java level that a release needs; a plan for a project
of the level `built`; the file of `--evaluation-trace` for a Maven project, which the saved record replaces; and
any change to the evaluator of the other ecosystems.

## 4. Decisions

### The shape

The prototype's shape stays. Names are the prototype's.

```go
type Policy struct {
    Now        time.Time     // the time of the assessment, from which an age is counted
    MinimumAge time.Duration // the floor of --min-release-age
    Forced     bool          // D-15: are the forced routes tried after each part
    Aims       []Copy        // the copies that the plan is for; nil is every copy that the facts call affected
    Target     string        // D-13: empty is the rule of the plan; "lowest" is the rule of before
}

type Budget struct {
    Trials    int
    Time      time.Duration
    Documents int
}

type Result struct {
    Claim  string // what the plan says, and what it does not
    Inside Part   // the first part: inside the major line
    Across *Part  // the second part: across a major line; nil when there is none
    Counts Counts // the aims by the part that clears them
    // and: the copies whose advisories are not known, every candidate that was tried, the cost, the record
}

type Part struct {
    Changes []Change   // the steps, in the order in which they were accepted
    Forced  []Change   // only with Policy.Forced: changes that clear and are no step
    Open    []OpenCopy // the aims that the part does not clear
    Misfits FitCount   // the edges that do not fit before the plan and with the part
    Look    int        // the look of the record that is the project with the part
}

func Plan(ctx context.Context, registry maven.Registry, files map[string][]byte, project Project,
    facts Facts, policy Policy, budget Budget) (Result, error)
func Replay(ctx context.Context, record *Record) (Result, error)
```

- **A look** is the project as it resolved with a candidate and its companions on top of an earlier look: what
  moved against that look, what could not be read that the first look could, the edges that do not fit, the
  declarations that have no version, and the values of every copy that the search asked about in this look.
- **The record** holds every look, every list of releases, every answer about one version of one package, the
  policy, the budget, and why the search stopped. It holds no text of a `pom.xml` beside the values.
- **A step** (`Change`) is a row with its companions: the copies that it clears, what else it moves, the values
  that it writes to another major line (`crosses_major_line`), the look in which it was accepted and, for a step
  of the first part, what the second part does with it (`in_second_part`).
- **The result** holds both parts in full, the claim, the counts, every candidate that was tried, and what the
  search cost, with the step in which it stopped.

### Words

- A **copy** is a package in a module (38a). A module can hold two versions of one package, for two of its
  artifacts; the copy then has both, and is affected while one of them is.
- The **aims** are the copies that the plan is for. The caller names them in `Policy.Aims`: the affected copies
  of 38a, which the scanner marks, in the scope that was asked for. Only aims are searched for. An aim is **open**
  in a look while the facts say that an advisory affects a version it has there. An aim for whose version the
  facts name no advisory is left with `sources_disagree`, and no trial is run for it.
- A look **clears** an aim when it resolved and the aim is not open in it: the package is gone, or each version
  it has is one that no advisory affects, and that is known.
- A change is **across the line** when the step from the version in use to the new one leaves the major
  version, or its size cannot be told. Otherwise it is **inside the line**. The record of a change across the
  line carries `refactor_required`, so the digest reads "breaking" as the search does.
- A value is **own** for a copy when it is the version of the copy's own package (`Own` of the resolver).
  Otherwise it **leads**: a parent, an import, a package that brings the copy in, or a property of one of them.
- Values are the same value when their file, section, profile, name, type and classifier are equal.
- The **version in use** of a value is the highest version that its artifact has in the modules of the copies
  it leads to; for a parent or an import, which no module holds, it is `InUse` of the resolver.

### Fit: the one rule that makes a plan honest

**An edge fits when the library gets what it asks for** ([D-30](README.md#shared-design-and-decisions)). An edge
is one library that needs another. What it **asks for** is the version in the library's own POM, before the
management of the project replaces it; the resolver gives it on the edge (`Edge.Asked`, built). What it **gets**
is the version in use. The rule has no name of a package, a group or a framework in it.

| The edge | It is |
|---|---|
| Gets the version it asks for, or a higher one inside the same major line | A fit |
| Gets a lower version than it asks for | A misfit, `below`, with its size: patch, minor or major |
| Gets a higher version of another major line, or one whose step cannot be sized | A misfit, `across` |
| The library asks for a package of its own group at its own version, as publishers do for what they release together, and gets another version | A misfit, `apart`, with its size: how far the two are from each other, by a patch, a minor step or a major line |
| Asks by a range, by `LATEST` or `RELEASE`, or by a text with a property left in it | Not judged. Maven itself refuses a version outside a range |

- **It is Maven's own check, made relative.** Maven's Enforcer has the rule `requireUpperBoundDeps`: no package
  in use may be below a version that a library of the tree asks for. Existing projects break it already, because
  the nearest declaration wins and management overrides: the three samples start with 5, 10 and 64 misfits. So
  the rule compares: **a look adds a misfit** when it has one that the look before it did not have on that edge,
  or had smaller. The size is how far what the edge gets is from what it asks for: a patch, a minor step, then
  another major line. `below` and `apart` have their own size; `across` is always the largest. An edge is named
  by its module, the library and the package, without versions.
- **A misfit that a step makes larger is a misfit that the step adds**
  ([D-38](README.md#shared-design-and-decisions)). In verademo `slf4j-log4j12` 1.7.7 asks for `slf4j-api` 1.7.7
  and gets 1.7.30 before the plan: apart by a patch. After a raise of the parent to Spring Boot 4 alone it
  would get 2.0.20: apart by a major line. So the raise alone does not fit, and the package follows as a
  companion. As large as before is not larger.
- **Why `across` and `apart` beside `below`.** A library built against Spring 5 that gets Spring 7 is not below
  anything, and it does not fit. A `logback-classic` 1.2 that asks for `logback-core` at its own version and gets
  1.5 is inside the major line, and the two were released to go together. Where an edge is `apart` and also
  `below`, it is `apart`.

**What "fits" claims, and what it does not** ([D-31](README.md#shared-design-and-decisions)). The claim is one
text, and it stands at the head of every plan, in the record (`claim`) and in every report of it:

> A step fits when, after it, every library still gets each package at the version that its own POM asks for,
> or at a higher one inside the same major line. Where the project did not keep to that before the plan, a step
> does not make it worse. That is read from POMs and from nothing else: the plan does not say that the project
> compiles or runs. It does not see packages of different groups that are released together, and it does not
> see an API that moved to another name. A step that crosses a major line can need changes of the code.

The limits, each with a measured case. None of them got a new kind of misfit, and no family is named:

| Limit | The case | What the plan does about it |
|---|---|---|
| **A family over several groups** | `jackson-module-scala` 2.9.8 beside `jackson-databind` 2.9.8, both declared. The plan raises `jackson-databind` to 2.18.11 with two companions of its own group, clears 2 of 2 and counts no misfit. The Scala module of another group stays at 2.9.8 | The claim says that it does not see this. `apart` reads "its own group", and without that word the same POMs hold pairs by chance |
| **An API that moved to another name** | verademo's sources import `javax.servlet`. After the raise of the parent to Spring Boot 4, nothing in the tree provides that API. No edge shows it | The claim says so. The step is in the second part, it is marked as crossing a major line, and its row lists the 25 packages that change their major line |
| **`across` refuses a fix that many teams make** | Guice 4.2.3 brings a vulnerable Guava and asks for 27.1-jre. The only clear Guava is 33.7.2-jre. The plan clears nothing | The copy names its forced route in full: the managed version of Guava, what it clears, the one misfit, and how far the search looked. That route is what such a team applies ([D-15](README.md#shared-design-and-decisions)) |
| **`apart` reads a convention** | Two Sling packages share a group and, by chance, a version. A pin of one is a forced route | The pin is shown with its reason, never hidden |
| **What no POM states** | An API that changed inside a major line; code of the project that calls a removed method | Nothing. A step that crosses a major line says that it can need changes of the code |

**The old remedy of the stop rule is gone.** It said: if one more form of misfit is found, the plan keeps
raises only. The third review found three such forms, and all three are raises. So the remedy would repair
nothing. What replaces it is the claim: the plan says what it read, and counts the steps that cross a major
line apart.

### What a misfit does

**A step of a part adds no misfit** ([D-31](README.md#shared-design-and-decisions)). This holds for a raise
and for a pin, in both parts.

1. **First the candidate is completed** ([D-32](README.md#shared-design-and-decisions)). The look names what
   would restore the fit, and each such thing is a **companion**: one more change of the same two kinds.

   | The look after the candidate | The companion |
   |---|---|
   | A declaration of the project has no version any more, because the management that gave it is gone | Write the version that the declaration had into the declaration. Only when every module that lost it had the same one |
   | A package is held below what a library now asks for, by a patch or a minor step | Set the package to the version that is asked for |
   | Two packages that go together are apart | **The one at the lower version follows:** it is set to the version of the other. The look does not say which of the two moved, and moving the lower one up lowers nothing |

   - "Set a package to a version" uses the package's own value from the values of the look: the value to raise,
     when it is own for the package; else its first pin.
   - A companion never changes the value of the candidate itself, and never moves a version down. When two
     companions name one value, the later version is written.
   - The candidate is tried again with its companions. A new look can name further companions. There are at
     most three rounds. A round costs one look, however many companions it has.
   - **A round that reads less than the look before it completes nothing.** A companion named a release that
     does not exist, or one that does not resolve. The look before that round is then the candidate's, with
     the misfit that the round was for. So the candidate is refused for its misfit, and not as
     `trial_incomplete`.
2. **Where a companion may go.**
   - **In the first part no companion leaves its major line.** Two packages that are apart by a major line stay
     apart there, and the candidate does not fit.
   - **In the second part a companion `apart` can cross a major line:** in verademo `slf4j-log4j12` goes from
     1.7.7 to 2.0.20 with the parent. That is right because the two are one release in two packages. The one
     that stayed behind is not moved to something that it did not ask for; it follows its own family. The step
     names it among the values that cross a major line.
   - A misfit `below` across a major line and a misfit `across` have no companion in either part: the library
     and the package are two things, and to move one across its major line because of the other is a choice
     that has to be made for itself.
3. **No row of a step changes nothing.** Each change of an accepted step is left out once. When the project
   resolves to the same without it, it is dropped. A candidate that its own companions make needless is dropped
   like any other row, and the first companion is then the change of the step. Measured: in `netty2` a raise
   with nine pins became one pin with six.
4. **A step has at most sixteen companions, counted as it is written,** after the needless rows are gone. The
   bound saves no trial; it keeps a step readable. Eight was the first bound and sat exactly at real families:
   BenchmarkJava's LDAP packages and Netty. A candidate over the bound is completed all the same. It is refused
   with `needs_many_companions`, the copy is left with `fix_needs_many_companions`, and its forced route lists
   every companion.
5. **A candidate that is complete and fits is a step.** The step is the candidate and its companions, one row
   with several changes. It is accepted or refused as one.
6. **A candidate that still has a misfit is refused,** with the reason `does_not_fit` and the edges by name.
7. **A candidate that leaves a declaration without a version and cannot be completed** is refused with the
   reason `declaration_loses_version`, and the declaration by name. That is the reason of the attempt. It
   rarely ends on a copy: a forced route, and "no release is clear", say more and come first.
8. **The forced route.** A candidate that would clear a copy and is no step, because it adds a misfit or
   needs too many companions, is a route for the copy. So fit is judged last: a candidate that harms in
   another way, or clears nothing, is refused for that.
   - A copy keeps the route that adds the fewest misfits; of two releases of one value that add as many, the
     lower one.
   - The route is saved with the copy: its changes, the copies that it cleared, each misfit as "holds `X` at
     `3.0.0` where `Y 4.0.7` asks for `4.0.7`", the look in which it was tried, and how far the search for the
     value looked (below).
   - The copy is **left**, with the reason `fix_does_not_fit` or `fix_needs_many_companions`. It is not counted
     as cleared.
   - **A forced route is named before `no_clear_release`:** a change that would clear the copy can take the
     package away, and that says more than that no release of the copy itself is clear.
9. **The switch** ([D-15](README.md#shared-design-and-decisions), the owner's). `Policy.Forced` is false by
   default, and the above holds. When it is true, the forced routes are tried after the steps of each part,
   each on top of the last, and those that still clear and do no other harm are the part's forced changes.
   They are counted apart, each row names the misfits that it adds, and the look at the whole part covers
   them. Measured on verademo: 4 more after the first part, with the misfits going from 5 to 8; 6 more after
   the second, 31 of 33 cleared, with the misfits going from 5 to 23.

Why complete and not just refuse: without companions the rule refused the raise of Spring in BenchmarkJava for
one package held one patch below, and the raise of verademo's parent stopped at a declaration without a
version. A person solves both by moving the other package too. Why refuse and not just name: the reader of a
plan applies it.

### Harm

A look **harms**, and its candidate is refused, when one of these holds against the look it stood on. The first
four are asked in this order. The next three are asked for each package that moved, one package after the
other, so the reason is that of the first package that meets one. Then the last two:

| Harm | Reason |
|---|---|
| The project did not resolve, or `Apply` refused the change | `trial_failed` |
| The registry could not be read, or the bound on documents was reached | `registry_unreadable` |
| A declaration lost its version, and no companion gave it one | `declaration_loses_version` |
| The look could not read something that the first look could: a limit of phase 1 that is a gap | `trial_incomplete` |
| A copy that was not affected is affected after it, a new one included, in any scope | `brings_affected_package` |
| A version that moved has advisories that are not known | `advisories_unknown` |
| A pin, or a companion that adds a value, takes a version back that another module has higher | `lowers_a_version` |
| A version that the project did not have before is a pre-release where there was none, is too new, or has no known publish time | `brings_ineligible_release` |
| It clears none of the aims it was tried for | `no_change_clears` |
| It adds a misfit that no companion restores | `does_not_fit` |
| It fits only with more companions than a step may have | `needs_many_companions` |

- **New advisories on an aim that stays open are named, not refused**
  ([D-33](README.md#shared-design-and-decisions)). A step can move an open aim to another version that is also
  affected, by other advisories: a raise of verademo's parent to 2.4.11, which an earlier rule for the target
  chose, added 11 advisories to three such copies, and later steps cleared them. Refusing would refuse most
  raises of a parent. So the step's row names each such copy with the advisories that it did not have **at the
  start of the plan**, and so does every copy
  that is still open at the end. The target of a value is the release that leaves the fewest advisories, so
  such a step is taken only where no other release of the value does better.
- **Harm is judged by the facts for every copy of the project,** whatever the aims are and whatever the
  scanner was told to ignore ([D-34](README.md#shared-design-and-decisions)). A change that brings a vulnerable
  `test` package into a run for `prod` is refused.
- **A raise that moves another package down is named,** in what else the step moves. It is not refused: a
  parent can drop or lower a package on purpose.

### Which releases are tried

The releases of a value are the releases that **every package that reads the value has**, above the version in
use, that may follow by their text (`MavenEligible`, 38c). They are split at the line. The resolver names the
readers of a value (38b). Why every reader: in BenchmarkJava one property sets `hibernate-core` and
`hibernate-entitymanager`; the second has no 7.x release, and `5.3.38.Final`, which both have, is the target.

**What the facts rule out, without a trial.** A release needs no trial when the facts alone refuse it:

- for a value that is the version of aims, a release that clears none of them. A value is tried at every
  release that clears **one** of the aims whose version it is; a property that is the version of two packages
  is not held to releases that clear both;
- for another value, a release of its own package that an advisory affects;
- a release whose advisories are not known, one that was published before the version in use, one whose time
  is not known, and one that is too new.

**The target of a value** ([D-13](README.md#shared-design-and-decisions)). Of the releases that clear an aim,
do no harm and fit, the target is the one that leaves **the fewest advisories** on the aims of the project,
then **the fewest misfits**, then is **the lowest**.

**How the search for one value goes.** Not every release is tried.

1. The newest release that the facts allow is tried first.
2. When it clears nothing, the value has no target on this side of the line: what the newest release does not
   clear, a lower one is taken not to clear.
3. When it does harm or does not fit, the usual cause is that it is too new for the project: it asks for the
   next line of a package. So the lowest release is tried next.
4. When the lowest is a target, the newest target lies between the two and is found by halving.
5. When it is not, the search goes down from the newest in steps that double, one, two, four, eight, so that
   a few trials reach back over fifteen releases. It halves between the target that it finds and the lowest
   refused release above it.
6. **Six refusals end the search for the value** on that side of the line: the newest, the lowest, and four
   more.
7. From the newest target the search then goes to the lowest release that leaves no more than it, by halving.
   A release that, by the facts alone, leaves more advisories on the packages whose version the value is, is
   not tried.

- **The assumption.** A later release leaves no more than an earlier one. Where that does not hold, a lower
  release that would do is missed; the one that is named was tried.
- **"Two refusals for the same edges" is gone.** An earlier build gave a value up after two neighbouring
  releases failed alike. The third review showed a project in which the two newest releases ask for the next
  line of an API and two lower ones clear and fit: with the rule, nothing was cleared; with one release taken
  off the list, the same project was cleared. One release more or less must not change the plan.
- **How far the search looked** is saved with every forced route (`looked`): how many releases there are on
  that side of the line, how many the facts rule out, how many were tried, and from which down to which. Those
  that are neither ruled out nor tried were not looked at, and one of them can fit. Measured on verademo:
  `plexus-utils`, 5 of 58 tried, from 4.3.0 down to 3.6.1; 46 ruled out; 7 not looked at.
- **A raise across the line is tried only for a value that leads to an aim that the first part left,** and it
  is judged by every aim that the value leads to. Why: an earlier build judged it by the left aims alone. In
  the project `boot27` it then named a parent that leaves an advisory, with a hard-coded property beside it,
  where one raise of the parent clears all 20.
- **A pin** is searched as its value is: a managed version, and a property that the package's own entry reads,
  are own; a property of an import or of a bringing package leads.

**The two rules for the target, side by side.** `Policy.Target` set to `lowest` keeps the rule of before, for
the owner's decision: the lowest release that clears what the newest clears. Both ran in the same search; only
the rule differs. The rows are the values whose target differs.

| Project | Value | The lowest release that clears | The rule of the plan |
|---|---|---|---|
| verademo | `spring-boot-starter-parent` | 2.4.11, clears 2 | 2.7.17, clears 3 |
| verademo | `springboot.version` | A further step to 2.6.7, with 12 companions | No such step |
| verademo | `jackson-bom.version` | 2.21.7 | 2.18.11 |
| WebGoat | `commons-lang3.version` | 3.18.0 | 3.21.0: the two libraries that ask for 3.20.0 and 3.21.0 get it |
| BenchmarkJava | The LDAP family | 2.1.8, beside `api-ldap-model` 2.1.9 | 2.1.9: one family at one version |
| `netty2` | `netty-buffer` and its companions | 4.1.136.Final, clears 5 | 4.2.17.Final, clears 7 |

- Over the seven projects the rule of the plan costs 311 trials and the other 337.
- With the rule of the plan, verademo's first part has 9 steps with 11 changes where the other has 10 with 24,
  and it leaves 77 advisories where the other leaves 81. BenchmarkJava ends with 43 misfits and not 58.
- **Where the rule gives a target that a person would set otherwise.** Of releases that leave the same, it
  takes the lowest: verademo's parent is 2.7.17 where 2.7.18 exists, and `boot27`'s is 4.1.4 where 4.2.1
  exists. **The designer's recommendation, not built:** of releases that leave the same, take the lowest
  minor line, and in it the newest patch. A patch of the same line is the publisher's own repair, and a person
  asks why the plan stops one short of it. It costs at most one trial for a step.

### The two parts

Each candidate is tried on top of the steps of its part that were accepted before it
([D-16](README.md#shared-design-and-decisions)). A result holds two whole plans
([D-37](README.md#shared-design-and-decisions)).

**The first part: inside the major line.**

1. **Raises inside the line.** The value that leads to the most open aims goes first.
2. **Pins inside the line,** on the project that the raises left, by the location of the aims.

No value that it writes leaves its major line, a companion included. Each step stands on those before it and
clears something. So a person makes the steps in their order and can stop after any step: none needs a later
one, and none needs the second part.

**The second part: across a major line.** It is searched when the first part leaves an aim. It starts again
from the project as it is.

1. **Raises across the line,** of the values that lead to an aim that the first part left.
2. **Raises inside the line,** on top of them.
3. **Pins inside the line.**
4. **Pins across the line.** Almost none fits: a package moved alone across a major line leaves its dependents
   asking for the old one. They end as forced routes.

So the second part holds every step inside the line that is still needed after its raises. A person makes it
as a whole, in its order, on the project as it is.

**Why the second part does not stand on the first.** Measured, by applying the first part and searching again:

| Project | A new search on the project with the first part | The second part, on the project as it is |
|---|---|---|
| verademo | Clears 0 of the 20 that are left; 18 forced routes | 25 of 33 |
| `boot27` | 0 of 15; 15 forced routes | 20 of 20 |
| BenchmarkJava | 8 of 12 | 11 of 15, the same 8 among them |

The properties that the first part writes, `tomcat.version`, `jackson-bom.version` and `logback.version`, hold
packages where the raise of the parent needs them higher. With them in the file the raise does not fit.

**What the two parts say about each other.**

- **Each step of the first part says what the second does with it** (`in_second_part`): `same`, a step of the
  second part writes the same text; `other_text`, a step of the second writes another text to the value, which
  is named; `not_needed`, no step of the second writes the value. The step also names the copies that it
  clears and the second part leaves, when there are any.
- **Both alternatives come from the other part.** A step that writes across the line names the step of the
  first part for its value (`within_line`); a step inside the line names the step of the second
  (`full_coverage`). Where the other part has no step for the value, it is the release on the other side that
  cleared the most when it was tried.
- **A copy that one part leaves** names the step of the other part that clears it.
- **The counts are apart** (`counts`): the aims, cleared by the first part, cleared only by the second, left
  by both. A fourth number is those that the first part clears and the second leaves: a step that fits the
  project as it is can fail to fit it after a step across a line. It is 0 in the seven measured projects.
- **A step that writes a value to another major line names it** (`crosses_major_line`): the value, the package
  whose release is written, and both versions, for the change and for each companion. A package that the step
  brings in has no version before it and crosses nothing. What the step moves across a major line without
  writing it is in what else it moves.

**When there is one part.**

- The first part leaves no aim: no second part is searched.
- The search across the line accepts the steps of the first part again: there is one part. It is the one of
  that search, because it knows the routes across the line for the copies that it leaves. In `guice` that is
  the pin of Guava.
- The budget ends inside the second part: the first part is whole, and no second part is given. What the
  second had so far would say "not needed" of steps that it never reached.

**verademo, measured.** The first part: nine steps with 11 changes clear 13 of 33. The second part: five steps
with 9 changes clear 25. Its first step is the parent from 2.3.1.RELEASE to 4.2.1 with three companions. Of
the first part's steps, four are the same in the second, two get another text there, and three, the added
properties, are not needed.

**A project that has the first part already** ([D-39](README.md#shared-design-and-decisions)). The second part
is a plan for the project as it was when the run was made. After the first part is merged, two things hold:

- **With the saved plan:** take back the steps that the second part does not need, then make the rows of the
  second part. A row whose text is there already changes nothing. The plan says so in its head and on each
  such row: "Not needed there: take it back before the second part." This is built.
- **With a new run and no saved plan:** the search reads the first part's properties as the project's own
  text. The raise of the parent does not fit, and the copies that it would clear are left with it as their
  forced route. The misfit names the package that is held and the library that asks for more. It does not name
  the line of the project that holds the package. A person has to find it.

What the designer adds, **not built**, in two sizes:

1. **Small: a misfit `below` names the value of the project that holds the package,** where the project writes
   one: "`tomcat.version` in `pom.xml` holds `tomcat-embed-core` at 9.0.124 where … asks for 11.0.30". The look
   has that fact already, as the package's own value. A person then sees which line to take back. This
   changes no plan.
2. **Whole: a fourth companion, "take back".** When a raise of a parent or of an import leaves a package held
   below across a major line, and the value that holds it is one that the project wrote over the management of
   that same parent or import, the companion removes the value. The package then gets what the raised parent
   manages. It is the reverse of a pin, it is read off the look like the other three, and it is tried like
   them. With it, a later run finds the migration again, and the second part could stand on the first. It
   needs an edit that removes a property or a managed version, with Maven's cases, and it changes what the
   Agent may do: it removes a line that a person wrote. That is the owner's decision.

**The whole of a part.** The project is resolved once more with every accepted change of the part, every module
this time. It must give what the steps gave: the same copies, the same misfits, and no declaration without a
version that the first look did not have. If it does not, the part has no steps, every aim of it is left with
`plan_not_confirmed`, and the detail names the first module and package that differ. With `Policy.Forced`, the
forced routes are tried before it, and the whole covers them.

**The order that a reader gets is the order of the steps of a part**
([D-36](README.md#shared-design-and-decisions)). Each part carries the mark that it is a chain, and the digest
then keeps that order (38d).

**What is gone.** An earlier build had one plan and compared orders: the usual one, and one that began with a
value that the usual order had left as a forced route; it kept the plan that cleared more. That gave verademo
a plan whose first step was a migration, and it threw the plan away that a team could apply. The order rule,
its list of orders and "the best plan is kept" are gone. Inside a part nothing is compared: every accepted
step leaves fewer open aims.

### The budget

Measured live on 2026-12-26 with the prototype, which asks OSV by version
([the numbers](README.md#measured-plans)). The seven projects ran one after the other with one cache that was
empty at the start, on a computer under load:

| | verademo | WebGoat | BenchmarkJava | `boot27` | `scala` | `guice` | `netty2` |
|---|---:|---:|---:|---:|---:|---:|---:|
| Trials | 166 | 7 | 42 | 41 | 8 | 3 | 44 |
| Documents read from Maven Central | 1,713 | 538 | 386 | 1,158 | 33 | 42 | 292 |
| Seconds, live | 116 | 12 | 27 | 27 | 3 | 3 | 15 |
| Seconds, with the answers saved | 15 | 1.3 | 6.3 | 2.3 | 0.1 | 0.03 | 0.9 |

A saved `plan.md` shows the seconds of the run that wrote it, and says how many answers came from a cache. So
a saved plan of a second run shows the lower number.

- **Three bounds, and the first that is reached ends the search: 400 trials, 300 seconds, 5,000 documents.**
  The measured runs had wider bounds, 600 trials, 600 seconds and 20,000 documents, so that no bound would
  shape a plan. No search came near either set.
- **The time bound is not final.** The product asks OSV by package (38c). The time is measured on the product,
  on verademo and WebGoat, before the number is fixed
  ([D-21, D-25](README.md#shared-design-and-decisions)).
- **Outside the bounds:** the first look, and the look at the whole of each part. One trial of the count is
  kept for each part's look at the whole.
- **When the search ends in the first part,** the steps accepted so far are resolved as a whole and are the
  first part. Every aim that it leaves has `trial_limit`. No second part is searched. The candidates are
  `partial`, and their `limits` hold `trial_time`, `trial_count` or `trial_documents`.
- **When the search ends in the second part,** the first part is whole, with the reasons of its copies, and no
  second part is given. The result says in which step the search stopped, and the candidates carry the limit.
- **With `Policy.Forced`** the forced changes are tried after the steps of each part, inside the same bounds.
- **Two live runs can differ when the time ends the search,** because the network decides how far it got. The
  record says that it stopped, why, and in which step, and the text of the plan says the same where a reader
  sees it. A replay stops at the same answer, so the saved run always gives its own result again.

### The records

The mapping is that of [38d](38d-manifest-change-rows.md), section 4. It is made for each part. From the result
of the search:

- **The plan of the project carries** the claim, the counts, and the two parts: `inside_line` and, when there
  is one, `across_line`. Each part has its steps, its forced changes, the copies that it leaves, the number of
  misfits before the plan and with the part, and the look of the record that is the project with it.
- **The lists that exist today, the plan's actions and its remaining copies, are those of the first part.** So
  every reader that knows nothing of parts sees the plan that can be applied today.
- **A step that raises** is one recommendation with one action. Its controller is the value. Its
  `manifest_changes` are the change and its companions. `covered` lists the aims that the step cleared when it
  was accepted. A value that both parts raise is one recommendation with an action in each part.
- **A step that pins** is the `override` step of each aim that it cleared, with the same list.
- **A change carries what the edit needs:** the type and the classifier where the entry has them, and for an
  added managed version the `scope` and the `exclusions` that `Value.Keep` of the resolver names
  ([D-28](README.md#shared-design-and-decisions)).
- **A row names the text that stands in the file when the row is made.** The rows of a part are made in their
  order. Where an earlier row of the part wrote to the place of a value, a later row for that value has that
  text as its `from`, and states nothing that the entry states already. In verademo `commons-io` is raised from
  2.4 to 2.14.0 in one step, and a later step has it as a companion "from 2.14.0 to 2.19.0". A value that is
  accepted twice in a part is two rows.
- **`crosses_major_line`** of a step names every value that it writes to another major line, with the package
  and both versions. **`in_second_part`** of a step of the first part says what the second part does with it.
  **`look`** is the look in which the step was accepted.
- **`also_moves`** of a step is what its accepted look moved beside the aims it clears, and `adds_advisories`
  names the aims that stay open and got advisories that they did not have at the start
  ([D-27, D-33](README.md#shared-design-and-decisions)). A package that a step takes out of the project is
  "no longer brought in". Audit does not know whether the code needs it.
- **A forced route** is the step `upgrade-blocked` of a left copy, with the target, the changes that would force
  it, its `misfits`, the copies that it cleared (`clears`), its `look`, and how far the search looked
  (`looked`). With `Policy.Forced` it is a forced change of its part, with `misfits`.
- **A copy that one part leaves and the other clears** names the step of the other part.
- **`evaluated`** of a recommendation lists the candidates that were tried for its value: the target, how many
  aims it cleared, and why it was refused.
- **Alternatives** come from the other part, with no new trial
  ([D-18](README.md#shared-design-and-decisions)). `within_line`: for a value that a step writes across the
  line, the step of the first part for it. `full_coverage`: for a value that a step writes inside the line, the
  step of the second part for it. Where the other part has no step for the value, it is the release on the
  other side that cleared the most when it was tried, with why it was refused. There is no `minimum`.
- **The hint that code can change** ([D-18](README.md#shared-design-and-decisions)). The digest gives a row a
  hint today: likely, unlikely or unknown, with the major lines that are crossed. A Maven row gets it from the
  step, not from one package:

  | The step | Hint | What it cites |
  |---|---|---|
  | Writes a value to another major line | Likely | Each entry of `crosses_major_line`: the value, the package whose release is written, both versions. For a parent or a property the package is named there. And the packages that the step moves to another major line without writing them |
  | Writes no value across a line, and moves a package across one | Likely | Those packages. None in the seven measured projects |
  | Stays inside the line with everything it writes and moves | Unlikely | — |
  | A size that cannot be told | Unknown | — |

  The hint has no pointers to release notes: Audit has no repository of a Maven package yet (phase 5). **The
  designer adds, not built:** a companion for a lost version in a step that crosses a major line is cited too.
  The raised parent no longer manages that package, and that is the plainest sign that an API was dropped or
  moved: in verademo it is `javax.servlet:jstl`.
- **A release that is too new** carries its publish time, as a Node step does, and the digest says when the wait
  ends.
- **Reasons of a copy that is left,** and its step:

  | Reason | Step |
  |---|---|
  | `no_clear_release`: no release that may follow is clear | `replace` |
  | `clear_release_has_other_qualifier`: the clear releases are of another kind or are pre-releases; up to three are named | `upgrade-blocked` |
  | `release_published_before_installed`, `release_too_new`, `release_time_unknown` | `upgrade-blocked` |
  | `fix_does_not_fit`: a change clears the copy and does not fit; the forced route is on the step | `upgrade-blocked` |
  | `fix_needs_many_companions`: a change clears the copy with more companions than a step may have; the route lists them all | `upgrade-blocked` |
  | `no_value_in_project_files`: nothing to raise and nothing to add | `upgrade-blocked` |
  | Every candidate was refused. The copy gets the first of these that a candidate met: `declaration_loses_version`, `brings_affected_package`, `brings_ineligible_release`, `advisories_unknown`, `trial_incomplete`, `lowers_a_version`, `trial_failed`, `registry_unreadable`. A candidate's own reason `needs_many_companions` or `does_not_fit` ends on the copy as the two rows above | `upgrade-blocked`; none for the two that mean "Audit does not know" |
  | `no_change_clears`: every look for the copy resolved and left it as it was | `upgrade-blocked` |
  | `sources_disagree`: the scanner marks the copy and the facts name no advisory for its version | None |
  | `trial_limit`, `advisories_unknown`, `registry_unreadable`, `plan_not_confirmed` | None: Audit does not know |

  The reasons are asked in this order: a forced route; then why no release of the copy itself may follow; then
  that the project has no value for it; then what the refused candidates met; then `no_change_clears`. So
  `declaration_loses_version` shows on the refused attempt, in `evaluated`, and ends on a copy only when the
  copy has no forced route and a release of its own that is clear.

- **Where the scanner and the facts disagree** ([D-34](README.md#shared-design-and-decisions)). A copy that the
  scanner marks and for whose version the facts name no advisory is not an aim. It is left with
  `sources_disagree`, so every affected copy of 38a still has one of three ends. A copy that the facts call
  affected and the scanner did not mark, because the advisory is ignored or the scope was not asked for, is not
  an aim and not left. The result counts such copies, the candidates say so in one note, and harm is still judged
  for them.
- **Status, reasons and limits of the project's candidates.** `computed` when every aim was decided. `partial`
  with the reason when one of the reasons of the last row was met. The reasons are an open list. `limits` is a
  closed list of the remediation schema; this slice adds three values to it and names the schema as changed.
- **What was not checked is a limit of the project.** A Maven project whose candidates were evaluated gets the
  limit `target_java_level_not_checked` ([D-24](README.md#shared-design-and-decisions)). When the project has
  the limit of phase 1 for profiles that were not active, the candidates say that a value inside such a profile
  was not looked at.
- **Who gets no plan** ([D-23](README.md#shared-design-and-decisions)):

  | The project | Copies (38a) | Plan | Reason of the candidates |
  |---|---|---|---|
  | `maven`, level `resolved`, `audited` | Yes | Yes | — |
  | `maven`, level `resolved`, failed with its libraries kept | Yes, `partial` | No | `inventory_incomplete`. Also keeps names that Maven Central does not hold away from OSV |
  | `maven`, level `built`: an inventory that the owner's build wrote | Yes | No | `plan_needs_resolved_inventory`: Audit did not resolve the files, so it cannot say where a version is written or try a change against what the build installs |
  | `gradle`, always `built` | Yes | No | The same reason. No `pom.xml` is there to change, and nothing outside Gradle resolves a Gradle build |

- **`--offline`:** the advisories of a package are not asked, so no version is known to be clear. The candidates
  are `partial` with the reason that candidates have for it today, and no trial is run.

### Live and saved

- **Live.** A look applies the changes with `Apply` and resolves each module whose `Graph.Files` of the first
  look hold a changed file, or every module for the whole. `Graph.Files` is the one answer to "which files did
  this resolution read" ([38b](38b-maven-trials.md)). The registry is the run's, so a document is read once.
- **Saved** ([D-19](README.md#shared-design-and-decisions)). The candidate inputs get `trials`: for each
  project, the record of its search, with every answer about releases, times and advisories that the search
  asked for. The record is a chain too: each look holds the changes of one candidate on top of an earlier
  look, what moved, its misfits, the declarations that lost their version, and **the values of every copy that
  was asked about in that look**. So a record grows with the trials and not with their square, and a replay
  finds the values where the search asked for them.
- **Replay** decides from the record alone. An answer that the record does not hold ends the search as the
  budget does when the record says that the search was stopped; otherwise it is the error "not recorded". It is
  never read as an empty answer.
- **The evaluator version** stays as it is. A later change of this search needs a number of its own; that is
  noted for the specification that makes the change.
- **Release age.** The floor of `--min-release-age` is the policy. It is recorded for the project as it is for a
  Node project, with the floor as its source. Maven has no setting to read.

**Points for the session, not verified for this page:**

- how the ID of a recommendation is made today, and whether it can be made from a controller that is a value;
- which field of a Node step carries the publish time of a release that is too new;
- which fields of `ProjectCandidates` the schema requires to be present for a computed project;
- where the limits of candidates are worded for `digest.md` and the reports;
- whether candidates that are `computed` may carry a limit, for a search that ended in the second part;
- how a recommendation holds an action in each of two parts, and whether the schema of a plan can take a
  second plan beside its lists without a new schema version;
- the time of the search on the product, with the lookup of 38c.

## 5. Acceptance criteria

Tests of the search are in `audit/internal/mavenplan`, on records and facts written by hand. Tests of the run are
in `audit/cli`. "The probe plan" is `audit run --remediation-facts` on the probe with the saved registry
documents, those that its looks read included, and the recorded answers of OSV.

1. The probe plan writes candidates for the Maven project. Every affected copy of 38a is covered by a step, or
   is left with a reason of section 4. `remediation.json`, `digest.md`, `dependencies.jsonl`, `summary.md` and
   `report.html` equal the new goldens under `audit/testdata/maven/plan/`, and the digest is balanced.
   `TestMavenPlan`.
2. For the probe plan and for every plan of the tests of criteria 6 and 18: each step of each part has a saved
   look whose changes are it, its companions and the steps of its part accepted before it, which resolved, and
   in which each aim credited to the step is clear. `TestEveryStepWasTried`.
3. For the same plans, and for each part: one saved look holds exactly the part's changes and resolved every
   module; every aim that the part clears is clear in it; no version in it is affected that was not before; it
   has no misfit that the first look did not have or had smaller. A record in which that look differs from what
   the steps gave gives a part without steps and names what differs. `TestPlanIsResolvedAsAWhole`.
4. **Each part's rows give its look.** For each part of the probe plan and of criterion 5: the values made from
   the saved `manifest_changes` entries of the part and nothing else, given to `ApplyEdits` with the files of
   the project as it is, give files that resolve to the look of the part, package for package. One row is a
   managed version whose entry in force has an exclusion and the scope `test`; without `scope` and `exclusions`
   on the row, the test fails. `TestRowAloneRebuildsTheTrial`.
5. On the cases of the resolver, offline, with advisories and publish times written in the test and the release
   lists cut to the releases that the case's edits use. `TestPlanOnMavenCases`, one row each. For every row the
   packages of the plan's last look equal Maven's trees for the named edit. All rows pass in the prototype:

   | Case | Advisory of the test, and releases | The plan |
   |---|---|---|
   | `declared-beats-managed` | `commons-codec` below 1.15 | The declaration to 1.15 |
   | `raise-bringer` | `commons-codec` below 1.9 | `httpclient` from 4.3.6 to 4.5.13 |
   | `managed-bringer` | The same; `httpclient` has 4.3.6 and 4.5.13 | The managed entry of `httpclient` to 4.5.13 |
   | `pin-transitive` | `commons-codec` below 1.15 | A managed version of `commons-codec` 1.15 |
   | `parent-property` | Both Tomcat packages below 9.0.37 | The parent to 2.3.12.RELEASE, one step for both copies |
   | `parent-property` | The same; the parent has 2.3.1.RELEASE only | One added property `tomcat.version` 9.0.37 for both copies |
   | `parent-import-property` | `jackson-databind` below 2.11.4; the parent has 2.3.1.RELEASE only | One added property `jackson-bom.version` 2.11.4 |
   | `import-property` | Both Tomcat packages below 9.0.37 | The import to 2.3.12.RELEASE |
   | `import-property` | Only `tomcat-embed-core` below 9.0.37; the import has 2.3.1.RELEASE only | One step with two changes: a managed version for `tomcat-embed-core`, and as its companion one for `tomcat-embed-websocket`, which would be apart |
   | `two-imports` | `jackson-databind` below 2.11.0; `jackson-bom` has 2.10.5 and 2.11.4 | The first import to 2.11.4 |
   | `root-property` | `commons-codec` below 1.15 | The root's property to 1.15, for the copies of two modules |
   | `modules` | `commons-codec` below 1.15 | Three managed versions of one package: in the root for `a`, `b` and `d`, in `c`, in `e` |

   The case `project-defines-import-property` of 38b joins the table when its fixture exists.
6. The rules, in tables of facts written by hand: `TestRules`, `TestMisfitsOfALook`,
   `TestNewAdvisoriesOnAnOpenAimAreNamed`, `TestAims`, `TestAlternatives` and the tests of targets and routes
   that the prototype has. The demonstrations of the second review are among them, as assertions:
   - **fit, `below` across the line** (`TestZZFamily` of the review): `auto` 4.0 asks for `boot` 4.0. A pin of
     `boot` at 3.0 and a pin of `auto` at 4.0 are not both in the plan. The copy of `boot` is left with
     `fix_does_not_fit`, and its forced route names "holds `boot` at 3.0 where `auto` 4.0 asks for 4.0". With
     `Policy.Forced` they are forced changes, each with its misfit, and no step;
   - fit, `across`: a pin that moves a package to another major line under a library that asks for the old one is
     refused, and is the copy's forced route;
   - fit, `apart`: `core` and `classic` ask for each other at their own version; a pin of `core` alone is not
     accepted alone;
   - fit is relative: a project that starts with a misfit keeps it, and a step that leaves it as it is, or makes
     it smaller, is accepted;
   - a companion for a package held below inside the line: the step has two changes and fits. The same held
     below across the line: no companion, refused;
   - a companion for a lost version: a raise of the parent that takes the managed version of a declaration away
     is one step with the declaration given the version it had. Where two modules had two versions for it, there
     is no companion, and the attempt is refused with `declaration_loses_version` and the declaration's name;
   - a companion for two that are apart: the one at the lower version follows, whichever of the two the edge
     asks from;
   - **a companion round that reads less completes nothing:** the companion names a release that does not
     exist. The candidate is refused with `does_not_fit` for the misfit that the round was for, it is the
     copy's forced route, and no attempt is `trial_incomplete`;
   - companions end: a second package that follows the first, and a third: after three rounds the candidate is
     judged with what is left;
   - **new advisories on an open aim** (`TestZZOpenGetsWorse`): a raise clears `a` and moves `b` from one
     advisory to three. The step is accepted, its `adds_advisories` names `b` with the two new IDs, and the left
     copy `b` names them too;
   - **every reader's releases** (`TestZZDiscontinued`): a property that two packages read, of which one has no
     release above 2.1. The raise to 2.1 is tried and is the step; no release that one reader lacks is tried.
     A value that leads and is own for one open aim: the halving gives nothing, and the lowest clear release of
     that aim is tried;
   - an own value: releases that the facts rule out are never tried;
   - a release that Maven orders above the one in use and that was published before it is never tried;
   - a value that leads, with 64 releases, cleared from the 40th on: the target is the 40th, the 39th was tried;
   - the newest release is one hour old: it is passed over. Six in a row harm: no target;
   - type and classifier: two entries of one package with two classifiers are two values; a pin for one names its
     classifier and moves only that one;
   - a copy with two versions is open while one is affected, and cleared when neither is;
   - aims (`Policy.Aims`): a copy that is no aim is not searched for and not left; a change that brings an
     affected package that is no aim is refused;
   - `sources_disagree`: an affected copy of 38a for whose version the facts name no advisory is left with that
     reason and is no aim;
   - the order of routes: raise inside the line, pin inside it, raise across it; a pin is never below a raise;
   - `also_moves`, and `refactor_required` on a change whose size cannot be told;
   - the look at the whole differs from what the steps gave: no plan, `plan_not_confirmed`, the module named.
7. The budget, `TestBudget`, on a project whose plan has two parts:
   - the count of trials is cut at every number from the least up: one trial is kept for each part's look at
     the whole; a search that ends in the first part gives the steps accepted so far, as a whole, with
     `trial_limit` on the aims that are left; a search that ends in the second part gives the whole first part,
     with the reasons of its copies, and no second part; the result names the step in which it stopped;
   - the bound on documents ends the search with `trial_documents`;
   - a step that moves an open aim to a version with one more advisory names it, and so does the copy;
   - with `Policy.Forced` the forced changes come after the steps of each part;
   - the first look and the look at the whole of each part run after the budget ended;
   - a replay of each of these records gives the same result.
8. Each row of the table of reasons gives its reason and its step. **A copy with a forced route and no clear
   release of its own is left with `fix_does_not_fit`,** not with `no_clear_release`. `TestLeftCopies`.
9. With a registry that fails during a trial, and with OSV failing or its lookup bound spent for a package that
   a trial moves: the candidate is refused with `registry_unreadable` or `advisories_unknown`, the candidates
   are `partial`, and no aim that only such a trial would clear is covered. `TestMavenPlanFailures`.
10. Each row of the table "who gets no plan" gives its copies, no plan and its reason; with `--offline`, no
    trial is run; a Maven project whose candidates were evaluated has the limit
    `target_java_level_not_checked` among the limits of the project. `TestMavenPlanIsNotRun`.
11. **Privacy, for both hosts** ([D-35](README.md#shared-design-and-decisions)), with a registry and facts that
    record what they are asked:
    - OSV, `TestSearchAsksOnlyAboutPublicPackages`, `TestModulesAreNotAskedAbout`: in the plan of a project
      with two modules of which one needs the other, no question to the advisory facts names a module of the
      project, and no question is asked for a project with a package that Maven Central does not hold;
    - Maven Central, `TestSearchReadsOnlyPublicCoordinates`, to write: in the same plan, no path that the
      registry is asked for, in any trial, names a module of the project at its own version; every path is a
      POM, a list of releases or a POM read for its time; and the count of documents is the one that the
      bound is held against.
12. `audit query deps`, `dep`, `residual` and `release` on the saved probe plan equal their goldens.
    `TestMavenPlanQueries`.
13. `audit ingest --raw` on the saved probe plan, in an empty directory with a transport that refuses every
    request, writes files equal byte for byte to the first run. The same holds for a run whose search was
    stopped. `TestMavenPlanReplayIsByteEqual`.
14. **Every answer is saved.** `Replay` of the probe plan's record gives the result of the run. With one answer
    taken out of a record that was not stopped, `Replay` returns the error "not recorded".
    `TestEveryAnswerIsSaved`.
15. The candidate inputs with `trials` validate against the schema. The remediation schema accepts the three new
    limits and refuses another new word. The Agent's copying step takes the file as it does today.
    `TestTrialsValidation`.
16. Two runs of `TestMavenPlan` give equal bytes. Run under `-race`. A replay runs without a registry.
17. The goldens of the existing ecosystems pass without `-update`, and the evaluator version in their saved runs
    is unchanged.
18. **The two parts,** `TestTwoParts`, `TestOneValueInBothParts`:
    - neither part takes anything from the other: a raise inside the line clears one aim, a pin another, a raise
      across the line a third; the first part has the first two steps, the second part has all three, and each
      step of the first says what the second does with it;
    - a pin inside the line stays in the first part when a raise across it clears more;
    - a search across the line that crosses nothing gives one part, and that part knows the routes across the
      line for the copies that it leaves;
    - a companion that crosses a major line makes the step one of the second part, and the step names it in
      `crosses_major_line`; a companion for a package that the step brings in crosses nothing
      (`TestCompanionForANewPackageCrossesNothing`).
19. **A step that would make a misfit larger,** `TestStepThatWidensAMisfit`. A library asks for a package of
    its own release and gets a later patch, before any change; the clear release of another value brings the
    next major line of that package:
    - the library has no release that could follow: the step is refused, the copy is left with
      `fix_does_not_fit`, and its forced route names the edge as apart by a major line, where the first look
      has it as apart by a patch;
    - the library has such a release: the step has it as a companion, and the misfit of the start is gone at
      the end;
    - the clear release brings another patch of the package: the library is a patch away as before, and the
      step is accepted without a companion.
20. **A row names the text that an earlier row wrote,** `TestRowNamesTheTextThatAnEarlierRowWrote`: a package
    that one step raises and a later step raises again as a companion has, in the second row, the first row's
    text as its `from`. The plan applied from its rows gives the last look.
21. **What holds for every plan.** For the probe plan and for every plan that the tests of this page produce
    (in the prototype, `partHolds`):
    - no step of a first part writes a value to another major line, a companion included;
    - cleared by the first part, cleared only by the second and left by both add up to the aims;
    - each part's rows, made in the project as it is, give the part's look;
    - no row changes nothing: the part without any one of its changes resolves to something else.
22. **A raise across the line is judged by all that its value leads to,** `TestRaiseAcrossIsJudgedByAllItsAims`:
    the case of the project `boot27`. Pins inside the line clear some aims of a parent; the raise of the parent
    across the line is tried for the aims that are left and judged by all. The second part is the one raise
    that clears all, and not a lower release with a hard-coded property beside it.
23. **The target of a value,** `TestTargetRule`: of two releases that clear, the one with fewer misfits; of two
    with as many, the one that leaves fewer advisories on what stays open; of those that leave the same, the
    lowest. With `Policy.Target` set to `lowest`, the lowest release that clears.
24. **The search goes on below a misfit,** `TestSearchGoesOnBelowAMisfit`: the two newest releases ask for the
    next line of an API, and two lower ones clear and fit. The plan has the step. With one more release at the
    top it is the same plan. Where no release fits, the forced route is the release that adds the fewest
    misfits, and `looked` says how many releases there are, how many the facts rule out, how many were tried,
    and from which down to which.
25. **The bound on companions,** `TestCompanionBound`: a family whose step has sixteen companions is one
    step; with one companion more, the candidate is refused with `needs_many_companions`, the copy is left with
    `fix_needs_many_companions`, and the route lists every companion. As a forced change it is whole: every
    member follows, and no misfit is added. A step is counted as it is written,
    after the rows that change nothing are dropped (`TestRowThatChangesNothingIsDropped`). A value that is the
    version of several aims is tried at a release that clears one of them (`TestValueOfSeveralAims`).
26. **The claim,** `TestRender` in the prototype and `TestMavenPlan` here: the text of the claim is in the
    record of every plan and at the head of `digest.md` and of the report's plan, also for a plan of one part.
27. **Live, once, recorded in the pull request:** `audit run --remediation-facts` on clones of verademo, WebGoat
    and BenchmarkJava, and on the four small projects of the third review. For each: the aims, the two parts
    with their steps, companions and what each also moves, the counts, the copies left with their reasons and
    forced routes, the misfits at the start and with each part, the trials, the documents, the time of the
    trials and the time of the lookups at OSV. Then each part is applied to a clone **from its saved rows**,
    and real Maven, in the container, writes the dependency tree: its packages and versions equal those of the
    part's look. The prototype passed this check on 2026-12-26, offline with the POMs mirrored: 15 different
    changed projects build, and of 1,164 packages none differs. The slice repeats it with the product.

## 6. Test strategy

- **Three layers, each with its own truth.** The rules are tested on records and facts written by hand: no
  Maven and no registry. That a look is right is the resolver's proof against Maven's trees. That both hold
  together is criterion 5, on the cases, and criterion 27, on the samples with real Maven.
- Criteria 2, 3, 4, 14 and 21 are properties. They run over every plan that the tests produce.
- Criterion 4 is the test that the review asked for: it fails when a row lacks something that the edit needs.
- The probe plan is a golden. Its numbers are not asserted in a second place.
- The rows of criterion 5 are the rows that the prototype runs. Each compares the plan's last look with Maven's
  trees for the edit.
- The two parts are tested on facts written by hand, and on seven real projects in criterion 27. Each rule of
  the last round was changed once in the prototype to see a test fail: 36 changes, and each fails a test.
- Not tested: that an application starts with a plan applied. No sample was built. The rule for fit reads what
  POMs state, and the page says what it does not know.

## 7. Execution sequence

**First failing test:** `TestMavenPlan`. The search exists in the prototype, with its tests green there; the
records of the product do not.

[PROTOTYPE-CHANGES.md](PROTOTYPE-CHANGES.md) records what the prototype has and what it has not. Then:

1. The move of the search into `audit/internal/mavenplan`, with its tests and the fixture of the case
   `import-property`. Criteria 2 to 8, 14 and 18 to 26 pass as they do in the prototype, and the first half of
   criterion 11.
2. The facts of 38c behind the two interfaces: one way to ask OSV.
3. The records, with the rows of 38d as the check: build a digest from a result. Criteria 1, 4 and 8.
4. The wiring in the candidate switch, the aims from the copies of 38a, release age, limits, who gets no plan.
   Record the probe's fixtures. Criteria 9 and 10.
5. The saved record in the candidate inputs. Criteria 13 to 15.
6. The queries.
7. The live check, with the times of the product.

## 8. Halt conditions

- Criterion 27: Maven's tree of a changed project differs from the look of its part.
- A plan of criterion 5 needs a rule in the deciding part that knows a section name, a package or Maven.
- The rule for fit needs a name of a package, a group or a framework to give a row of criterion 6.
- **A review finds one more form in which a step "fits" and is broken.** Do not add a kind of misfit, and do
  not name a family. The answer is the claim: say the limit in the table of "Fit", with the case
  ([the stop rule](README.md#verification-and-review)).
- **A project needs a third part,** or the second part needs a step of the first taken back to be found. Do
  not nest the search. Record the case; it is the question of D-39.
- A sample spends a bound with trials that the rules ask for. Record the numbers and stop: the bound, the search
  or a cache is then the owner's choice.
- A golden file or a saved run of an existing ecosystem would change.

## 9. Definition of done

- [ ] Criteria 1 to 27 pass, and the gates of the [plan](README.md#how-to-build-from-here).
- [ ] The pull request shows `digest.md` and `report.html` of the probe plan, light and dark, the table of
      criterion 5 and the table of criterion 27.
- [ ] The review passes have ended with no finding that needs a change.

## 10. Implementation and review change log

**Review pass 1, 2026-12-25.** The plan became a chain: every trial is the steps accepted so far and one more.
Findings 2 to 8 and 10 to 12 of that pass were settled here; their outcomes are in the history of this page.

**Review pass 2, 2026-12-26.** Two boulders and nine rocks. The reviewer's three demonstrations were run, and
the rule for fit was tried in a copy of the prototype on the three samples before it was written down.

| Finding | Outcome |
|---|---|
| 1, boulder: the plan clears advisories with libraries that contradict each other | Fixed, by one rule. "Fit" defines when an edge fits, relative to the look before. A step adds no misfit; a candidate is first completed with companions; what clears and does not fit is the copy's forced route, shown apart and not counted. The switch of D-15 is `Policy.Forced`, off by default. The route across the line that stops at a declaration without a version is completed, or refused with `declaration_loses_version` and the name. Criteria 3 and 6 |
| 2, boulder: `managed_not_applied` is gone | Fixed. `drops` is gone. A change carries `scope` and `exclusions` from `Value.Keep`, and criterion 4 builds each edit from the saved row alone. The live check applies the plan from the rows |
| 4, rock: type and classifier | Fixed. They are part of a value's identity and of the change (words, records, criterion 6) |
| 5, rock: a module can hold two versions of one package | Fixed. A copy has both and is affected while one is (words, criterion 6); 38a says what the location is |
| 6, rock: a change may make an open copy worse | Decided on purpose: named, not refused, compared with the start of the plan; the best plan prefers fewer. "Harm", `adds_advisories`, criterion 6 |
| 7, rock: a shared property can lose a good target | Fixed. The releases of a value are those that every reader has, and an own aim's lowest clear release is tried before the value is given up. "Which releases are tried", criterion 6 |
| 8, rock: a spent budget can throw pins away | Fixed. "The best plan is kept" defines best; criterion 7 stops inside step 3 |
| 9, rock: two ways to ask OSV | Chosen in 38c: the existing lookup by package. The time bound is not final until that lookup is measured; a spent lookup bound makes the versions of that package unknown, and such a candidate is refused. "The budget", criterion 9 |
| 10, rock: the scanner and the facts disagree | Fixed. `sources_disagree` for the one case, a note and the harm rule for the other. "The records", criterion 6 |
| 11, rock: start conditions, and a project of the level `built` | Fixed. The table "who gets no plan"; the README says how to build from here |
| 12 to 18, pebbles | The measured plans are in the README and their bounds here. A release that is too new carries its publish time. Alternatives are covered from the candidates that were tried. The reader gets the order of the steps. A lost version has its own reason and a companion. A value in a profile that was not active is a stated note. Privacy is an invariant with criterion 11 and a bound on documents. `Graph.Files` is the one function |
| 21, sand: the guides | Their own slice, 38g |
| Test scope | The page was right and now has a word for it: only an aim in the scope that was asked for is searched for. The prototype plans for every copy; that is one of its changes |

**Built and measured, 2026-12-26.** The prototype holds the rule for fit, companions, forced routes and every
other change of pass 2 but one way to ask OSV. It was measured on the three samples, and real Maven confirmed
the three changed projects. The page was brought up to it:

| Point | Outcome |
|---|---|
| 1, 2: the order rule, and the orders that were tried | New: "Another order, where the usual one made a step unfit", with its bound and what happens when the budget ends inside it; `lines` in the result and `orders` on the plan; criterion 18. The designer did not design this rule and judges it right; what it does not find is stated |
| 3: a misfit that a step widens | First built as a name on the row. The designer recommended to make it part of the rule; that is built and measured, and the page describes it as the rule: "Fit", the size of `apart`; "What a misfit does", item 3; criterion 19. `widens` is gone |
| 4: the budget | Measured again: the table of "The budget". The bounds are 400 trials, 300 seconds and 5,000 documents. The time bound waits for a measurement on the product |
| 5: "the one that stayed behind follows" | It is the one at the lower version: the table of companions, criterion 6 |
| 6: a companion round that reads less | Completes nothing; the candidate is refused for its misfit: "What a misfit does", criterion 6 |
| 7: a forced route before `no_clear_release` | "What a misfit does", item 5; the order of reasons under the table; criterion 8 |
| 8: the text that stands in the file | "The records"; criterion 20 |
| 10: the misfits at the start | 5, 10 and 64, with `apart` |
| 11: the aims | `Policy.Aims`: the shape, "Words", criterion 6. `Policy.Scope` of the last revision is gone |
| 12: `declaration_loses_version` | A reason of the attempt; where it can end on a copy is said under the table of reasons |
| 13: the values of a look | "The shape" and "Live and saved" |
| Other differences from the last revision | A raise that moves another package down is named and not refused; only a pin takes no version back. The table of harm is in the built order. The rows of criterion 5 are the built ones |

**Review pass 3, 2026-12-26, and the search in two parts.** 1 boulder, 4 rocks, 7 pebbles. The search was
revised, built and measured before this page was written, and the page describes what is built.

The rows of earlier passes describe the revision of their day. Where one of them names the order rule, a list
of orders, `widens`, "the best plan" or a criterion by its number, this entry replaces it.

| Finding | Outcome |
|---|---|
| 1, boulder: the reader got only the plan that starts with a migration | Fixed, by the shape. A result holds two whole plans, each for the project as it is: "The two parts", with the measurement of why the second does not stand on the first. The order rule, the list of orders and "the best plan is kept" are gone. Criteria 18 and 21 |
| 2, rock: the target of a raise ignored the pins that were set aside | Fixed. A raise across the line is judged by every aim that its value leads to: "Which releases are tried", criterion 22 |
| 3, rock: "two refusals for the same edges" hid fixes | The rule is gone. The search as built is in "Which releases are tried", with "how far the search looked" on every forced route; criterion 24 |
| 4, rock: "the lowest that clears" gave poor targets | The target rule and the table of both rules side by side; criterion 23. Of releases that leave the same it takes the lowest; the designer recommends the newest patch of that line, marked "not built" |
| 5, rock: a step "fits" and is still broken | No kind was added. The claim stands at the head of every plan, the limits are a table in "Fit" with the measured cases, the counts are apart, and the stop rule's old remedy is gone; criterion 26 |
| 6, pebble: `across` refuses good fixes | A row of the table of limits, with the case of Guice and Guava; the forced route is what such a team applies |
| 7, pebble: the bound of eight companions | Sixteen, counted as written, with reasons of their own: "What a misfit does", criterion 25 |
| 8, pebble: a value of several aims | Tried at a release that clears one of them; no row changes nothing: "Which releases are tried", "What a misfit does", criteria 21 and 25 |
| 9, pebble: contradictions | The halt condition names the right criterion; D-32 is in the plan |
| 10, pebble: the move described in three ways | The scope says which page rules, has a file for `ApplyEdits`, and names one path for the search |
| 11, pebble: the code-change hint | "The records": what a Maven row gets, from `crosses_major_line` |
| 12, pebble: privacy for Maven Central | The invariant and criterion 11 cover both hosts |
| Sand | "Two live runs can differ" is also in the text of a plan; "no longer brought in"; a saved plan shows the seconds of its own run; the table of harm says how the checks are asked |
| The open question of the measurement: a project that has the first part | "The two parts", its last block: what is built, and two additions of the designer, "not built"; D-39 |

**Where the page asks for something else than the prototype has:** one way to ask OSV; the three paragraphs
marked "not built" (the newest patch of a line, the value that holds a package, the companion "take back");
the citation of a lost version in the hint for code changes; and the test of criterion 11 for Maven Central.
They are in [PROTOTYPE-CHANGES.md](PROTOTYPE-CHANGES.md).
