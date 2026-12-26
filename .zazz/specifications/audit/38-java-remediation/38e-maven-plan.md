# Audit 38e — `audit run --remediation-facts` plans the changes of a Maven project

[Plan](README.md) · **Branch:** `audit-38e-maven-plan`, on `audit-38d-manifest-change-rows`.
**Size:** about 36 counted files, plus fixtures and two schema mirrors. The guides are their own slice,
[38g](38g-maven-plan-guides.md). **Evaluator change:** a second evaluator, for projects that Audit resolved
itself. The evaluator of the existing ecosystems and its version number stay. No model is called.

## 0. Capability

For a Maven project, `audit run --remediation-facts` writes recommendations and one plan into `remediation.json`.
The plan is a chain of steps. A step is one change of one value of a `pom.xml`, with the few further changes that
it needs to fit. Audit tried each step: it applied it to the files in memory on top of the steps before it,
resolved the project again, checked every version that moved against every published advisory, and checked that
no library is left with less than it asks for. A change that clears an advisory and does not fit is not in the
plan. It is shown apart, with what it would hold below what. The whole plan is resolved once more. A saved run
replays to the same bytes without network.

**Why we need this.** [38a](38a-maven-copies.md) to [38d](38d-manifest-change-rows.md) give copies, facts about
releases and a row for a change. Nothing decides yet. A first search without a rule for fit was run on the three
samples ([measured](README.md#measured-plans)). On verademo it "cleared 30 of 33" with `spring-boot` pinned at
3.0.0 beside `spring-boot-autoconfigure` 4.0.7, whose own POM asks for `spring-boot` 4.0.7, under a parent of
2.5.5 and with Spring Framework at 7.0.9. A plan that probably does not start is worse than a copy that is left
with its reason.

**What exists.** The search of this page is built as a prototype outside the repository, and it was measured on
the three samples on 2026-12-26: verademo 25 of 33 by 5 steps that fit, WebGoat 3 of 3, BenchmarkJava 11 of 15.
Real Maven gave the same tree as the resolver for each changed project. This page describes what is built.
The slice is the move into the
repository, the records, and one way to ask OSV ([the record of the prototype](PROTOTYPE-CHANGES.md)).

## 1. Required reading

- [Plan](README.md): [the method](README.md#the-method), D-11 to D-38, [measured plans](README.md#measured-plans),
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

- **Nothing is predicted.** Every step of the plan was accepted in a saved look that held it and every step
  accepted before it.
- **Nothing in the plan is known not to fit.** No step adds a misfit (section 4), and the look at the whole has
  no misfit that the project did not have, or had smaller, before the plan. A misfit that the project had and that a step would make larger is a
  misfit that the step adds (D-38).
- **The plan was resolved as a whole.** One saved look holds exactly the plan's changes and resolved every
  module. It gives what the steps gave. A plan without that look is not written.
- **Unknown is never clear.** A version whose advisories are not known, a look that did not resolve, a look
  that was not taken: none of them clears a copy.
- **No target is older than what is in use,** and no pin takes a version back. Where a raise moves another
  package down, the row names it.
- **Observing and deciding are apart.** The part that decides reads only the record. It holds no rule about
  Maven: no section name, no package, no call of the resolver.
- **The edit can be made from the saved row alone.** A row holds the file, the section, the name, the type and
  the classifier, the profile, both texts, and for an added managed version its scope and exclusions.
- **Privacy** ([D-35](README.md#shared-design-and-decisions)). The search asks OSV about packages that Maven
  Central holds, by name. A module of the project is never asked about. A project with a package that Maven
  Central does not hold gets no search.
- Audit writes no file of the target and runs no Maven.
- **A replay asks what the run asked and gets what the run got.** It resolves nothing, asks no host and reads
  no clock.
- No output of npm, pnpm, Yarn, Python or PHP changes.

## 3. Scope

Paths are under `audit/` unless they start with `docs/`.

| Area | Files | Change |
|---|---|---|
| The search | `internal/mavenplan/` (new): `plan.go`, `planner.go`, `search.go`, `fit.go`, `companion.go`, `order.go`, `state.go`, `record.go`, `result.go`, tests | The prototype as it is: fit, companions, the forced route, another order, the releases of every reader, the best plan, the aims ([the record](PROTOTYPE-CHANGES.md)) |
| The live side | `internal/mavenplan/live.go`, test | A look at the project after changes, over `Apply` and `Explain` of the resolver; `Graph.Files` decides which modules a look resolves |
| Records | `cli/maven_plan.go` (new), `cli/copy_evidence.go`, test | The Maven case of the candidate switch; the facts of 38c behind the two interfaces; the result written as recommendations, plan and steps of 38d |
| Saved record | `internal/freshness/candidates.go`, `cli/candidate_evidence.go`, `schema/zazzles.audit.candidate-inputs.v1.schema.json` and its mirror, tests | `trials` in the candidate inputs: the record of each project, written, checked, restored |
| Limits | `schema/zazzles.audit.remediation.v1.schema.json` and its mirror; `internal/model/inventory_limits.go`; the place that words the limits of candidates | Three new values in the closed list `limits` of a project's candidates: `trial_time`, `trial_count`, `trial_documents`; one new limit of a Maven project, with its text |
| Release age | `cli/recommendation_release_age.go`, `internal/report/release_age.go`, `cli/enrich.go` | Audit's floor is recorded and shown for a Maven project; the help of `--min-release-age` names Maven |
| Query | `cli/query_release.go` | The answer of 38c names the look that reached the version, when one did |
| Fixtures | `internal/mavenplan/testdata/`, `testdata/maven/plan/` | Records written by hand; the probe run with its plan; the recorded documents and answers that its looks read |

**Out of scope:** the guides (38g); `audit compare`, `--member`, the Agent's reading of the plan; exclusions,
removals and replacements as changes; a shared cache; the Java level that a release needs; a plan for a project
of the level `built`; the file of `--evaluation-trace` for a Maven project, which the saved record replaces; and
any change to the evaluator of the other ecosystems.

## 4. Decisions

### The shape

The prototype's shape stays. Names are the prototype's.

```go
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
    Forced     bool          // D-15: are changes that do not fit a second part of the plan
    Aims       []Copy        // the copies that the plan is for; nil is every copy that the facts call affected
}

type Budget struct {
    Trials    int
    Time      time.Duration
    Documents int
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
- **The result** lists the steps in the order in which they were accepted, each with the copies it clears, what
  else it moves and its companions; the copies that stay open, each with its reason and, where one exists, its
  forced route; the number of misfits before the plan and after it; the orders that the search tried (`lines`);
  every candidate that was tried; and what the search cost, with the step in which it stopped.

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
- **Why `across` and `apart` beside `below`.** A library built against Spring 5 that gets Spring 7 is not below
  anything, and it does not fit. A `logback-classic` 1.2 that asks for `logback-core` at its own version and gets
  1.5 is inside the major line, and the two were released to go together. Where an edge is `apart` and also
  `below`, it is `apart`.
- **What the rule does not know.** It reads what POMs state. A library that states nothing, an API that changed
  inside a major line, and code of the project that calls a removed method are outside it. A step across the
  line stays marked as one that can need changes to the code.
- **`apart` reads a convention, and can hold back a change that was fine.** Publishers write "my own group, my
  own version" for what they release together. Two packages that share a group and, by chance, a version look
  the same. Measured on verademo: two pins of Sling packages are forced routes for it. That is the cautious
  side: such a pin is shown with its reason, never hidden.

**A misfit that a step makes larger is a misfit that the step adds**
([D-38](README.md#shared-design-and-decisions)). This follows from the size, and it holds for every kind.

- **The case.** In verademo `slf4j-log4j12` 1.7.7 asks for `slf4j-api` 1.7.7 and gets 1.7.30 before the plan:
  apart by a patch, a misfit of the start. After the raise of the parent alone it would get 2.0.20: apart by a
  major line, a logging binding of the old line beside the new API. That is larger, so the raise alone does not
  fit. The step is completed: `slf4j-log4j12` follows to 2.0.20, as a companion.
- **As large as before is not larger.** A library that was a patch away and is a patch away after the step,
  at another version, is no new misfit.
- **What it replaced.** In a first build `apart` had one size, and a step that widened such an edge was only
  named on its row. The designer recommended this rule instead; it was built and measured. The three samples
  clear as many packages as before; verademo's plan has the same nine changes in five steps and not six, and
  the changed `pom.xml` is byte for byte the same.

### What a misfit does

**A step of the plan adds no misfit** ([D-31](README.md#shared-design-and-decisions)). This holds for a raise
and for a pin, inside the line and across it.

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
     most three rounds, and a round that would bring the companions above eight is not made.
   - **A round that reads less than the look before it completes nothing.** A companion named a release that
     does not exist, or one that does not resolve. The look before that round is then the candidate's, with
     the misfit that the round was for. So the candidate is refused for its misfit, and not as
     `trial_incomplete`.
2. **A candidate that is complete and fits is a step.** The step is the candidate and its companions, one row
   with several changes. It is accepted or refused as one.
3. **A candidate that still has a misfit is refused,** with the reason `does_not_fit` and the edges by name. A
   misfit `below` across a major line and a misfit `across` have no companion: the library and the package are
   two things, and to move one of them across its major line because of the other is a choice that has to be
   made for itself. **For `apart` that does not hold, and its companion can cross a major line:** in verademo
   `slf4j-log4j12` goes from 1.7.7 to 2.0.20. That is right because the two are one release in two packages.
   The one that stayed behind is not moved to something that it did not ask for; it follows its own family,
   to the version at which it asks for exactly what is there. The row marks such a companion as a major
   version, like any change across the line (38d). The text of the prototype does not mark it yet.
4. **A candidate that leaves a declaration without a version and cannot be completed** is refused with the
   reason `declaration_loses_version`, and the declaration by name. That is the reason of the attempt. It
   rarely ends on a copy: a forced route, and "no release is clear", say more and come first.
5. **The forced route.** When a copy stays open and a candidate that would clear it was refused only because it
   does not fit, the first such candidate is the copy's forced route. So fit is judged last: a candidate that
   harms in another way, or clears nothing, is refused for that. The route is saved with the copy: the change,
   its companions, and each misfit as "holds `X` at `3.0.0` where `Y 4.0.7` asks for `4.0.7`". The copy is
   **left**, with the reason `fix_does_not_fit`. It is not counted as cleared. **A forced route is named before
   `no_clear_release`:** a change that would clear the copy can take the package away, and that says more than
   that no release of the copy itself is clear.
6. **The switch** ([D-15](README.md#shared-design-and-decisions), the owner's). `Policy.Forced` is false by
   default, and the above holds. When it is true, the forced routes are tried after the plan, each on top of the
   last, and those that still clear and do no other harm become a second part of the result. They are counted
   apart, each row names the misfits that it adds, and the look at the whole covers them. One rule serves both
   answers: a change with a misfit is forced, and forced changes are kept apart; the switch only says whether
   "apart" is "listed with the copy" or "a second part". Measured on verademo: the second part clears 5 more by
   4 forced steps, and the misfits go from 5 to 20.

Why complete and not just refuse: without companions the rule refused the raise of Spring in BenchmarkJava for
one package held one patch below, and the raise of verademo's parent stopped at a declaration without a
version. A person solves both by moving the other package too. Why refuse and not just name: the reader of a
plan applies it.

### Harm

A look **harms**, and its candidate is refused, when one of these holds against the look it stood on. They are
asked in this order, and the first that holds is the reason:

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

- **New advisories on an aim that stays open are named, not refused**
  ([D-33](README.md#shared-design-and-decisions)). A step can move an open aim to another version that is also
  affected, by other advisories: a raise of verademo's parent inside the line adds 11 advisories to three such
  copies, and later steps clear them. Refusing would refuse most raises of a parent. So the step's row names
  each such copy with the advisories that it did not have **at the start of the plan**, and so does every copy
  that is still open at the end. The best plan (below) prefers fewer of them.
- **Harm is judged by the facts for every copy of the project,** whatever the aims are and whatever the
  scanner was told to ignore ([D-34](README.md#shared-design-and-decisions)). A change that brings a vulnerable
  `test` package into a run for `prod` is refused.
- **A raise that moves another package down is named,** in what else the step moves. It is not refused: a
  parent can drop or lower a package on purpose.

### Which releases are tried

The releases of a value are the releases that **every package that reads the value has**, above the version in
use, that may follow by their text (`MavenEligible`, 38c). They are split at the line. The resolver names the
readers of a value (38b). Why every reader: in BenchmarkJava one property sets `hibernate-core` and
`hibernate-entitymanager`; the second has no 7.x release, so six trials failed and `5.3.38.Final`, which both
have, was never tried.

A release is **usable** when no advisory affects the release itself, that is known, it was published at or after
the version in use, both times are known, and it is old enough. That is asked when a release is about to be
tried; a release that is not usable is passed over.

- **A value that is own for every aim it leads to.** From the lowest release up, the first that is usable and
  clear for all of these aims is tried. If it is refused, the next such release is tried, at most six on one
  side of the line.
- **Any other value.** The upper end is the newest usable release. If its look harms, the search goes down, in
  steps that double, at most six trials. What the upper end clears is the aim of the search. The list below it
  is halved: a release whose look clears the whole aim moves the upper end down, any other moves the lower end
  up. The release where the two meet is the target.
- **A value that is both.** When the halving gives no target and the value is own for one of its open aims, the
  lowest usable release that is clear for that aim is tried before the value is given up.
- **A value that does not fit is given up early.** When two releases in a row are refused for misfits on the
  same edges, the value is given up on that side of the line. Measured on verademo: 156 of 179 candidates were
  refused for fit, and 88 of them were the third or a later refusal in a row of one value on the same edges.
- **A pin** is searched as its value is: a managed version, and a property that the package's own entry reads,
  are own; a property of an import or of a bringing package leads.

Halving assumes that a later release keeps what an earlier one cleared. Where that does not hold, a lower release
that would do is missed; the one that is named was tried. At most `6 + log2(n) + 1` trials run for `n` releases
on one side of the line, each with up to three more for its companions.

### The order of the plan

Each candidate is tried on top of the steps that were accepted before it
([D-16](README.md#shared-design-and-decisions)).

**The usual order:**

1. **Raises inside the line.** The value that leads to the most open aims goes first.
2. **Pins inside the line,** on the project that the raises left, by the location of the aims.
3. **Raises across the line, for the aims that are still open.** The search goes back to the project that step
   1 left, searches those values on the other side of the line, and then searches the pins inside the line again
   on that project.
4. **Pins across the line.** Almost none fits: a package moved alone across a major line leaves its dependents
   asking for the old one. They end as forced routes.

**Another order, where the usual one made a step unfit** ([D-37](README.md#shared-design-and-decisions)). In the
usual order a raise across the line stands on the small steps before it, and a small step can make the large
one unfit. Measured on verademo: a small step raised `slf4j-log4j12` to 1.7.34 and, as its companion, set
`slf4j.version`. The raise of the parent to Spring Boot 4 then did not fit, because its logging libraries ask
for `slf4j-api` 2.0. Eleven copies were left with that raise as their forced route. So:

1. The usual order runs first and gives a whole plan.
2. For a value that this plan leaves as a forced route, the search goes back to the project as it is, searches
   that value first, and runs the usual order on top of it.
3. A value that has no target on the project as it is gets no order of its own: the steps of the plan did not
   make it unfit.
4. The better plan is kept, by the one definition below. The usual order stays when another is no better.
5. At most three values get an order of their own: those whose forced route would clear the most aims first.
   The orders share the budget of the search.
6. When the budget ends inside another order, the best plan so far stays whole, with the reasons of its copies.
   No copy gets `trial_limit` for it, and the forced part is not run. The result says in which step, and in
   the order of which value, the search stopped. When the budget ends inside the usual order, no other order
   is tried.

- **Nothing is accepted or refused otherwise than in the usual order.** Every step of every order fits and does
  no harm. The rule only changes where a search begins.
- **The result names the orders that were tried** (`lines`): for each, the value that went first, its target or
  that it had none on the project as it is, how many aims the order left, how many new advisories on them, and
  which order was kept. Measured on verademo: the usual order left 21; with the parent first, at 4.2.1, the plan
  leaves 8 and is kept; two more values had no target on the project as it is.
- **What it changes for the reader.** Inside one order, a raise across the line is still only for the aims that
  nothing inside the line cleared. Between orders that does not hold: the plan that is kept can begin with a
  raise across a major line, and that raise can clear aims that pins inside the line would have cleared.
  verademo's plan begins with the parent from 2.3.1.RELEASE to 4.2.1, which clears 21 and moves 25 copies
  across a major line; the usual order cleared 12 by nine small steps. Both are honest. The reader is told
  both: the head of the plan names the orders with their numbers (38d).
- **What it does not find.** Each order has one value that goes first. A plan that needs two values before the
  small steps is not found. The bound of three is a bound of cost, not of meaning.
- **Rejected: every value that leads, across the line, first, always.** It would take the large step also
  where the small ones do the same, and it would need a second plan to compare with in every project. The rule
  that is built acts only where a step was refused for fit, on evidence.

**The whole.** The project is resolved once more with every accepted change, every module this time. It must
give what the steps gave: the same copies, the same misfits, and no declaration without a version that the
first look did not have. If it does not, no plan is written, every aim is left with `plan_not_confirmed`, and
the detail names the first module and package that differ. With `Policy.Forced`, the forced routes are tried
before it, and the whole covers them.

**The best plan is kept** ([D-25](README.md#shared-design-and-decisions)). After each accepted step the search
marks the plan when it is better than the marked one: fewer open aims; then fewer advisories that open aims did
not have at the start; then the later one. When the search stops for any reason, the marked plan is the result.
So a stop inside step 3, where the pins of step 2 were set aside, gives the plan of step 2 back. Two orders are
compared by the same definition, without "the later one": another order must be better to be kept.

**The order that a reader gets is the order of the steps** ([D-36](README.md#shared-design-and-decisions)). The
plan carries the mark that it is a chain, and the digest then keeps that order (38d). Each step was tried on the
ones before it, so a person and the Agent make the changes in that order.

### The budget

Measured on 2026-12-26 with the prototype, which asks OSV by version, with nothing kept from an earlier run
([the numbers](README.md#measured-plans)):

| | verademo | WebGoat | BenchmarkJava |
|---|---:|---:|---:|
| Trials | 244 | 4 | 19 |
| Documents read from Maven Central | 1,815 | 531 | 430 |
| Seconds | 120 | 16 | 23 |

The times were taken while the computer was under load. They are no measure of the search alone: an earlier
run of verademo with 257 trials took 150 s. With the usual order only, verademo took 179 trials, 1,382
documents and 116 s.

- **Three bounds, and the first that is reached ends the search: 400 trials, 300 seconds, 5,000 documents.**
  These are the bounds of the measured runs. No search reached one.
- **The time bound is not final.** verademo used 120 s of 300 s in this run, under load, with the prototype's
  own client for OSV. The product asks OSV by package (38c). The time is measured on the product, on verademo and WebGoat,
  before the number is fixed ([D-21, D-25](README.md#shared-design-and-decisions)).
- **Two looks are outside the bounds:** the first look, and the look at the whole. One trial of the count is
  kept for the whole.
- **When the usual order is spent,** the best plan that was reached is resolved as a whole and is the plan.
  Every aim that it leaves open has `trial_limit`. The candidates are `partial`, and their `limits` hold
  `trial_time`, `trial_count` or `trial_documents`.
- **When another order is spent,** the plan that is there stays whole, as "another order" says. The candidates
  carry the limit, and the copies keep their own reasons.
- **Two live runs can differ when the time ends the search,** because the network decides how far it got. The
  record says that it stopped, why, and in which step. A replay stops at the same answer, so the saved run
  always gives its own result again.

### The records

The mapping is that of [38d](38d-manifest-change-rows.md), section 4. From the result of the search:

- **A step that raises** is one recommendation with one action. Its controller is the value. Its
  `manifest_changes` are the change and its companions. `covered` lists the aims that the step cleared when it
  was accepted.
- **A step that pins** is the `override` step of each aim that it cleared, with the same list.
- **A change carries what the edit needs:** the type and the classifier where the entry has them, and for an
  added managed version the `scope` and the `exclusions` that `Value.Keep` of the resolver names
  ([D-28](README.md#shared-design-and-decisions)).
- **A row names the text that stands in the file when the row is made.** The rows are made in their order.
  Where an earlier row of the plan wrote to the place of a value, a later row for that value has that text as
  its `from`, and states nothing that the entry states already. In verademo `commons-io` is raised from 2.4 to
  2.14.0 in step 2, and step 5 has it as a companion "from 2.14.0 to 2.19.0". A value that the search accepted
  twice, inside the line and then across it, is one row, unless a row between the two wrote to its place.
- **`also_moves`** of a step is what its accepted look moved beside the aims it clears, and `adds_advisories`
  names the aims that stay open and got advisories that they did not have at the start
  ([D-27, D-33](README.md#shared-design-and-decisions)).
- **`orders`** of the plan are the `lines` of the result: the orders that the search tried
  ([D-37](README.md#shared-design-and-decisions)). The field is absent when only the usual order ran.
- **The misfits of the project** before the plan and after it are two counts on the plan.
- **A forced route** is the step `upgrade-blocked` of a left copy, with the target, the changes that would force
  it, and `misfits`. With `Policy.Forced` it is an `override` step with `misfits`, in the plan's second part.
- **`evaluated`** of a recommendation lists the candidates that were tried for its value: the target, how many
  aims it cleared, and why it was refused.
- **Alternatives** come from the candidates that were tried, with no new trial
  ([D-18](README.md#shared-design-and-decisions)). `within_line`: for a value that the plan raises across the
  line, the target that it had inside the line and what that covered. `full_coverage`: for a value that the plan
  raises inside the line and that still leads to open aims, the release across the line that was tried, with
  what it would clear and, when it was refused, why. There is no `minimum`: the target is the lowest release
  that clears, so the row already names it.
- **A release that is too new** carries its publish time, as a Node step does, and the digest says when the wait
  ends.
- **Reasons of a copy that is left,** and its step:

  | Reason | Step |
  |---|---|
  | `no_clear_release`: no release that may follow is clear | `replace` |
  | `clear_release_has_other_qualifier`: the clear releases are of another kind or are pre-releases; up to three are named | `upgrade-blocked` |
  | `release_published_before_installed`, `release_too_new`, `release_time_unknown` | `upgrade-blocked` |
  | `fix_does_not_fit`: a change clears the copy and does not fit; the forced route is on the step | `upgrade-blocked` |
  | `no_value_in_project_files`: nothing to raise and nothing to add | `upgrade-blocked` |
  | Every candidate was refused. The copy gets the first of these that a candidate met: `declaration_loses_version`, `brings_affected_package`, `brings_ineligible_release`, `advisories_unknown`, `trial_incomplete`, `lowers_a_version`, `trial_failed`, `registry_unreadable` | `upgrade-blocked`; none for the two that mean "Audit does not know" |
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
- whether candidates that are `computed` may carry a limit, for a search whose other order was cut short;
- the time of the search on the product, with the lookup of 38c.

## 5. Acceptance criteria

Tests of the search are in `audit/internal/mavenplan`, on records and facts written by hand. Tests of the run are
in `audit/cli`. "The probe plan" is `audit run --remediation-facts` on the probe with the saved registry
documents, those that its looks read included, and the recorded answers of OSV.

1. The probe plan writes candidates for the Maven project. Every affected copy of 38a is covered by a step, or
   is left with a reason of section 4. `remediation.json`, `digest.md`, `dependencies.jsonl`, `summary.md` and
   `report.html` equal the new goldens under `audit/testdata/maven/plan/`, and the digest is balanced.
   `TestMavenPlan`.
2. For the probe plan and for every table of criterion 6: each step of the plan has a saved look whose changes
   are it, its companions and the steps accepted before it, which resolved, and in which each aim credited to
   the step is clear. `TestEveryStepWasTried`.
3. For the same plans: one saved look holds exactly the plan's changes and resolved every module; every aim that
   the plan clears is clear in it; no version in it is affected that was not before; it has no misfit that the
   first look did not have or had smaller. A record in which that look differs from what the steps gave writes
   no plan and names what differs. `TestPlanIsResolvedAsAWhole`.
4. **The row alone rebuilds the trial.** For every change of every step of the probe plan and of criterion 5:
   a value made from the saved `manifest_changes` entry and nothing else, given to `Apply` with the files before
   the step, gives files that resolve to the look of the step. One row is a managed version whose entry in force
   has an exclusion and the scope `test`; without `scope` and `exclusions` on the row, the test fails.
   `TestRowAloneRebuildsTheTrial`.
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
   that the prototype has. The reviewer's three demonstrations are among them, as assertions:
   - **fit, `below` across the line** (`TestZZFamily` of the review): `auto` 4.0 asks for `boot` 4.0. A pin of
     `boot` at 3.0 and a pin of `auto` at 4.0 are not both in the plan. The copy of `boot` is left with
     `fix_does_not_fit`, and its forced route names "holds `boot` at 3.0 where `auto` 4.0 asks for 4.0". With
     `Policy.Forced` both are in the second part, each with its misfit, and none in the first;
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
   - an own value: releases that an advisory affects are never tried; the target is the lowest usable, clear
     release;
   - two releases in a row of one value are refused for the same edges: no third is tried;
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
7. The budget, `TestBudget`:
   - the count ends during step 1: the steps accepted so far are resolved as a whole and are the plan; the open
     aims have `trial_limit`; the limits hold `trial_count`;
   - **the time ends inside step 3,** after the search went back to the raised project and before the pins were
     found again: the plan is the one of step 2, with its pins;
   - the bound on documents ends the search with `trial_documents`;
   - of two plans with as many open aims, the one with fewer new advisories on open aims is kept;
   - the first look and the look at the whole run after the budget ended;
   - a replay of each of these records gives the same result.
8. Each row of the table of reasons gives its reason and its step. **A copy with a forced route and no clear
   release of its own is left with `fix_does_not_fit`,** not with `no_clear_release`. `TestLeftCopies`.
9. With a registry that fails during a trial, and with OSV failing or its lookup bound spent for a package that
   a trial moves: the candidate is refused with `registry_unreadable` or `advisories_unknown`, the candidates
   are `partial`, and no aim that only such a trial would clear is covered. `TestMavenPlanFailures`.
10. Each row of the table "who gets no plan" gives its copies, no plan and its reason; with `--offline`, no
    trial is run; a Maven project whose candidates were evaluated has the limit
    `target_java_level_not_checked` among the limits of the project. `TestMavenPlanIsNotRun`.
11. **Privacy,** `TestSearchAsksOnlyAboutPublicPackages`: in the plan of a project with two modules of which one
    needs the other, no question to the advisory facts names a module of the project, and no question is asked
    for a project with a package that Maven Central does not hold.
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
18. **The order,** `TestOrder`:
    - a small step makes a large one unfit: the usual order leaves two aims; with the large value first, both
      are cleared and the small one is left with what would clear it; that plan is kept, and `lines` names both
      orders;
    - the usual order stays where the other is no better: three small steps against one large one, and two
      against two;
    - a value that does not fit the project as it is gets no order of its own, and its line has no target;
    - the budget ends inside the other order: the plan of the usual order stays whole, with the reasons of its
      copies and no `trial_limit`, and the result says in which step and order the search stopped;
    - five large values, each made unfit by the same small step: three get an order of their own.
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
21. **Live, once, recorded in the pull request:** `audit run --remediation-facts` on clones of verademo, WebGoat
    and BenchmarkJava. For each: the aims, the steps with their companions and what each also moves, the copies
    left with their reasons and forced routes, the misfits at the start and at the end, the trials, the
    documents, the time of the trials and the time of the lookups at OSV. Then each plan is applied to the clone
    **from the saved rows**, and real Maven, in the container, writes the dependency tree: its packages and
    versions equal those of the look at the whole. The prototype passed this check on 2026-12-26, offline with
    the POMs mirrored: 573 dependencies of four changed projects at the same place, version and scope. The
    slice repeats it with the product.

## 6. Test strategy

- **Three layers, each with its own truth.** The rules are tested on records and facts written by hand: no
  Maven and no registry. That a look is right is the resolver's proof against Maven's trees. That both hold
  together is criterion 5, on the cases, and criterion 21, on the samples with real Maven.
- Criteria 2, 3, 4 and 14 are properties. They run over every plan that the tests produce.
- Criterion 4 is the test that the review asked for: it fails when a row lacks something that the edit needs.
- The probe plan is a golden. Its numbers are not asserted in a second place.
- The rows of criterion 5 are the rows that the prototype runs. Each compares the plan's last look with Maven's
  trees for the edit.
- The order is tested on facts written by hand, where a small step and a large one are made to collide. The one
  real collision is verademo's, in criterion 21.
- Not tested: that an application starts with a plan applied. No sample was built. The rule for fit reads what
  POMs state, and the page says what it does not know.

## 7. Execution sequence

**First failing test:** `TestMavenPlan`. The search exists in the prototype, with its tests green there; the
records of the product do not.

[PROTOTYPE-CHANGES.md](PROTOTYPE-CHANGES.md) records what the prototype has and what it has not. Then:

1. The move of the search into `audit/internal/mavenplan`, with its tests and the fixture of the case
   `import-property`. Criteria 2 to 8, 11, 14 and 18 to 20 pass as they do in the prototype.
2. The facts of 38c behind the two interfaces: one way to ask OSV.
3. The records, with the rows of 38d as the check: build a digest from a result. Criteria 1, 4 and 8.
4. The wiring in the candidate switch, the aims from the copies of 38a, release age, limits, who gets no plan.
   Record the probe's fixtures. Criteria 9 and 10.
5. The saved record in the candidate inputs. Criteria 13 to 15.
6. The queries.
7. The live check, with the times of the product.

## 8. Halt conditions

- Criterion 18: Maven's tree of a changed sample differs from the look at the whole.
- A plan of criterion 5 needs a rule in the deciding part that knows a section name, a package or Maven.
- The rule for fit needs a name of a package, a group or a framework to give a row of criterion 6.
- **A third review pass finds one more form in which a plan does not fit.** Do not add a fourth kind of misfit.
  The approach changes then: the plan keeps raises only, and every pin is a forced route
  ([the stop rule](README.md#verification-and-review)). The widened misfit was not such a form: it was a hole in
  the comparison of one kind, and its repair removed a field and added no kind.
- **A sample needs two values before the small steps,** or an order inside an order. Do not nest the order
  rule. Record the case and stop.
- A sample spends a bound with trials that the rules ask for. Record the numbers and stop: the bound, the search
  or a cache is then the owner's choice.
- A golden file or a saved run of an existing ecosystem would change.

## 9. Definition of done

- [ ] Criteria 1 to 21 pass, and the gates of the [plan](README.md#how-to-build-from-here).
- [ ] The pull request shows `digest.md` and `report.html` of the probe plan, light and dark, the table of
      criterion 5 and the table of criterion 21.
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

**Where the page asks for something else than the prototype has:** one way to ask OSV, and nothing else. It is
in [PROTOTYPE-CHANGES.md](PROTOTYPE-CHANGES.md).
