# Java upgrade planner: implementation plan

**Draft for the lead and the owner · 2026-12-26 · nothing here is approved and nothing is built.**
Written by a planner agent (Opus). The lead has read the first half (the one page, the findings, the research, the
shape, phase 0 and the table of slices) and not checked the measurements again. The owner has not approved it.
A merge of this page keeps it as a record and approves nothing.

[Later than this draft](#later-than-this-draft-what-holds-instead-2026-12-27) ·
[One page](#one-page) · [Findings](#findings) · [Research](#research) · [The shape](#the-shape-that-the-record-gets) ·
[Phase 0](#phase-0-outside-the-repository) · [Slices](#the-slices) · [Java-only pieces](#where-a-java-only-piece-is-needed) ·
[Order](#order-of-work) · [Risks](#risks-and-what-the-plan-does-not-do)

## Later than this draft: what holds instead (2026-12-27)

**This page is a record and an input. Do not build from it.** The text below this section is of 2026-12-26. Only a few
places in it were corrected or point here. Where it differs from this section, this section holds. Where this section differs from a merged specification, the
specification holds. The slice table below has no branches, bases or boundary checks. A session writes them, with the
specification of its slice, before it builds.

### Who owns which slice

The owner made the plan for every ecosystem an initiative of its own, `audit-remediation-planner`
(`.zazz/specifications/initiatives/audit-remediation-planner/`, on the branch `audit-remediation-planner`, not merged on
2026-12-27). It generates the plan. The search for Java is one input of it.
The numbers in the second column are those of its proposed outline, which is not approved.

| Slice below | Owner now |
|---|---|
| 38a, 38b, 38c, 38e, 38i, 38k, 38n, 39a | Java, this directory |
| 38d | Java: the row that changes a value in a `pom.xml`, and the digest of packages. The series (01): the place of a row, the layers and the counts |
| 38j | The series (01): which steps are common. Java: the three looks that check it |
| 38h, 38l, 38g, 39b | Java for what only Maven needs. What every ecosystem shows or reads is the series' |
| 38m | The series (07), as an input for every planner |
| 40a | The series (01) |
| 40b, 40c | The series (03 to 05). The plan's own pull request is 06 |
| 39c | Java: T1, T2, T3 and T6. The series (08): T4 and T5. Gate B is part of its rounds (09) |

### What was decided or built since

| Point | What holds | What it replaces below |
|---|---|---|
| Forced versions (decision 16) | [How the owner answers a decision](../../agent/owner-decisions.md), D-1. A version is forced when it is outside what the library states that it accepts. A library that names one version and no range is taken to accept that major line. Without an answer, a forced version is prepared and tested in a marked draft of its own, never below work that does not need it | Finding 2; the row "16" under "Waits for the owner"; the forced route in 38d |
| Runtime raise | The same page. Without an answer the raise is a draft marked "needs your word". Work that needs it stands on it with the same mark, and nothing else does. When Audit suggests no line, it goes to the lowest supported line that the work needs | Finding 6; in 40a, the runtime below the common layer |
| Migration | The same page. Without an answer both options are prepared, and the migration is marked. No default size is set yet, so a large one is prepared and its size reported | The row "Option B when it is very large"; "Large Option B" in 40a |
| An unattended run | Nothing waits (D-2). What a merge can decide is prepared as a marked draft | Every "held" or "waits for the owner" that a merge can decide |
| A younger release that fixes nothing more (decision 19) | The older is taken and the younger named | Nothing: 38l as written |
| The Java level (decision 17) | In scope. [37h](../37-java/37h-java-runtime-support.md) slice 1 is merged (#803): Audit reads the Java line, also from the compiler plugin, and states what OpenJDK does with it. The vendor of the build and the Java in an image are slices 2 and 3, specified and not built | Finding 7. 38k uses that reading (`audit/internal/parse/maven/javalevel.go`) and adds only the level of the packages that a step brings in |
| The age of a fix target | [37g](../37-java/37g-maven-fix-target-age.md) is merged (#759). `fix.too_new` is a list | "Waits for #759" in 38c. 38c and 38l read that form |
| 38b | `Explain` and `Apply` are on `stage`; they came with 37b (#706) | Nothing: 38b below is the three additions |
| 38f | Merged (#719): the Agent's `coverage` reads a Maven run, without recommendations | 38f has no row below. 39b builds on it |
| The plan's pull request | A draft of its own that lists each held decision with the line that answers it (D-3) | 40a, 40b, 39c |
| References | Every statement that rests on a publisher's page links it | 38h, 40b |
| A maintained Java build below the fork, as for verademo | Proposed, not decided | The table of shapes has no row for it |
| Shared code | A conditional on the language needs its reason in the contract of the slice ([rule](../../../standards/spec-hygiene.md#justifying-a-language-specific-conditional-in-zazzles)) | "Where a Java-only piece is needed" is a start, not that contract |

"Of #704" below means the pages on the branch `audit-38-plan` (draft #704, not merged on 2026-12-27).
The pages of the same names in this directory are older and differ. Which of them hold is open for the owner. Settle it
before 38a starts. This and the other open points, with what holds until they are answered, are in
[the open questions](open-questions.md#state-on-2026-12-27).

Beside it: [the Agent's Java texts](agent-java-texts-draft.md) and [the open questions](open-questions.md).

"The proposal" is `.zazz/proposals/audit-java-remediation-plan.md`, which comes with #734. This page does not
repeat it; it says what changes and in which order to build. `<container>` is the directory that holds the bare Git
directory. Numbers marked **[m]** were measured for this plan; scripts and output are in `<container>/_test-findings/audit-38-plan-measurements/`.

## One page

**Goal.** For a Maven project, Audit writes a plan that the remediation Agent applies without searching, and a page
on which the owner decides. The end is a repaired application, shown to work, in pull requests that the owner can merge.

**Why we need this.** verademo has 33 vulnerable packages. Today the report names them and stops. The prototype finds
nine small steps and one migration, but a team gets neither, and the prototype cannot say which steps both ways share.

**Critical path**

1. Owner: decisions 17 and 16, and what counts as a "forced version" (finding 2).
2. Prototype: fit rule 8, the two times of a release, rule 6, rule 13, the common layer, the digest of packages.
3. Corpus: at least ten new projects, with real Maven.
4. First round with a fresh agent on the three samples, with a record written by hand.
5. Gate A with one independent review. **Owner checkpoint: does the search move?**
6. 38a, 38b, 38c (these can be built beside steps 2 to 5).
7. 38d and 38h: the record, the digest, the reports. 39a: the comparison.
8. 38e, 38j, 38i: the search, the common layer, the wiring. Then 38k and 38l: Java level, young fixes.
9. 40a and 40b: the owner's page from Audit's data. 39b: the Agent reads the plan.
10. Gate B on a scratch build that holds the draft texts. **Owner approves each text.** Merge 39c.

**Decided:** planning in Go code, no model in it; two option stacks from one base with the common upgrades below the
fork (15); grouped pull requests under 50 counted files (13); tests first; the owner's page for every ecosystem, in two stages.

**Waited for the owner on 2026-12-26.** All four are answered or replaced since:
[what holds instead](#later-than-this-draft-what-holds-instead-2026-12-27). The plan is written for the recommended answer. These places change if the answer is another:

| Decision | Written for | Changes with the other answer |
|---|---|---|
| 17: the Java level | Yes | 38k drops out. Every step that the level would have marked is held as "needs a newer Java, not checked". Option B of verademo is then a reported hold. In the texts, T3 "Raise Java" goes |
| 16: forced versions | Only by the owner's word | 38d: the forced route becomes a row in the override set. Text T1 "Forced versions" goes back to the general card |
| 19: young release that closes nothing more | One draft | 38l only: a second marked draft in the outline. Text T5 |
| Option B when it is very large | A reported hold with the size | 40a: Option B always gets units. Text T4, one sentence |

**What the measurement changed** (`<container>/_test-findings/audit-38-measure-0.2a/README.md`)

- 13 of 14 first-part steps build and pass. The first part's target rule stays, and decision 18 has no further use.
- The one failure, XStream 1.4.21, compiles and fails a test with `ForbiddenClass`. None of the planner's signs
  would have told it: no major line, no newer Java, no class that is gone. So the API comparison (improvement 3) is not built.
- Nine of the 13 passes are verademo, which has no tests. "Pass" means "packages" there. Tests first is confirmed as the order.
- The second parts were not tried. Step 0.2b below does that before the record is fixed.

## Findings

Places where the proposal contradicts itself, the measurement, 37g or the framework. The first five matter most.

| # | Finding | Evidence | What this plan does |
|---:|---|---|---|
| 1 | **Two option stacks are not the general shape.** BenchmarkJava's first part is wholly inside its second: all steps are common, and Option A is empty. `boot27` has the opposite: nothing is common. WebGoat has no second part | [m] `common-layer.txt`: common / only A / only B is 4 / 5 / 1 for verademo, 2 / 0 / 2 for BenchmarkJava, 0 / 3 / 1 for `boot27` | Four shapes, not one ([below](#the-shape-that-the-record-gets)). With an empty A there are no options: the migration stands on the common layer, and the owner merges it or stops below it |
| 2 | **"Forced version" has two meanings.** The planner: a change that clears and does not fit. The proposal's text table: "a managed version over a library's own choice" and "never pin a package against its framework's set without the owner's word". By the second meaning, three of the five steps of verademo's Option A and one of BenchmarkJava's two common steps need the owner's word | Proposal, "The texts that are missing"; plan rows `logback.version`, `jackson-bom.version`, `tomcat.version`, `api-ldap-client-api` | One meaning: **forced = it adds a misfit.** A version that is added and fits is a normal step, with the checks of an override and no owner's word. Needs the owner (question 2) |
| 3 | **One time cannot serve both rules about release dates.** 37g shows that the POM's time is the upload. But its folder time cannot replace it everywhere: Central wrote old folder pages again in October 2023, so the rule "not published before the installed release" (D-14) would let old releases through | `37g-maven-fix-target-age.md`, section 2; D-14 and D-20 in the #704 pages; `CentralFacts.Published` in the prototype | **Order** keeps the POM's time. **Age** uses 37g's two times. D-20 is corrected, D-14 is not. The prototype has an age check, contrary to the handoff, and it reads the wrong time |
| 4 | **Rule 10 is in gate A, and the proposal also says that the first delivery does not need it.** Improvement 4 says that it needs rule 10, too | Proposal, "How it will be proven" and end of "The workflow". [m] A new search on verademo with only the common steps finds the same Option A (5 steps) and Option B (1 step): `verademo-with-common-plan.md` | Rule 10 moves to slice 38n, with that gate line. A failed target is planned again **on the base of the fork**, where nothing blocks the migration |
| 5 | **The framework decides a major line alone; the owner wants two options.** `strategy.md` says "similar rework: take the higher; more rework: take the lower". Decision 15 says: prepare both, the owner merges one | `strategy.md`, "Choose the major version before you build the stack" | General text for the owner (T4): the strategy card compares; where benefits or risks differ, both are opened |
| 6 | The Java raise "needs your word" on the accepted page. The runtime card says to implement and test it without waiting, and the draft is the gate | `runtimes.md`, "Decide and carry out the upgrade"; the page, section 1 | The draft is prepared; merging it is the word. The page says "your word = merging it" |
| 7 | "The resolver reads the project's Java level" is only partly true. It reads three properties. BenchmarkJava writes `<release>${java.target}</release>` in the compiler plugin, so no level is found. The level reaches the inventory only when a profile depends on it | `javaLevelOf` in `audit/internal/parse/maven/profile.go`; `BenchmarkJava-test/pom.xml` lines 958 and 1255 | 38k reads the compiler plugin's configuration too and saves the level for every module |
| 8 | A stack of tests, common, Java raise and migration is four layers deep. The default is three | `stack.md`, "Size review units"; `maxDepth` in `agent/internal/intake/stack_size.go` | A recorded `depth` exception, as the card allows. No change of the limit in this plan |
| 9 | The cooldown card opens its own "Option A" and "Option B" with nothing stacked on either. In a Java stack the older release is a step with other steps on it | `cooldown.md`, "When an older release fixes it too" | The older one stays a step. The younger one is a marked draft beside the stack, without the word "Option". General text (T5) |
| 10 | The integration commit leaves out all options, so Code Scan would run on the common layer only | `stack.md`, "Integrate the drafts" | Text T4: run it on the common layer and say so. Repeat after the merge |
| 11 | Spring's own guide says: first the latest 3.5, then 4.0. The plan goes from 2.3 to 4.2 in one step | [Migration guide](https://github.com/spring-projects/spring-boot/wiki/Spring-Boot-4.0-Migration-Guide) | The plan names the end. The Agent may use a middle version inside its slices (T3). No new search rule |
| 12 | OpenRewrite's Spring recipes now need an account: "compiled binaries are available only to Moderne customers", by its documentation as read on 2026-12-26 | [Recipe page](https://docs.openrewrite.org/running-recipes/popular-recipe-guides/migrate-to-spring-3), read through a summary | No plan or text depends on a recipe. An owner who has access can allow one |

## Research

### Why build and not reuse

| Tool | Read on 2026-12-26 | Result |
|---|---|---|
| `osv-scanner fix` | [Its page](https://google.github.io/osv-scanner/experimental/guided-remediation/) marks it experimental. For Maven it has one strategy, `override`: direct versions and added managed versions. It reads deps.dev, or the registry with an option. It has JSON output, runs no build, and writes in place | Still no plan of parents and properties, and no check of the whole. The proposal stands |
| Renovate | [Its Maven page](https://docs.renovatebot.com/modules/manager/maven/) lists parents and imports. It says nothing about the resolved graph | Not settled by its page; general knowledge says no |
| Dependabot, Maven's `versions` plugin | Not read | Not verified. **To do in 0.1:** read both pages; if one plans a set of changes against a resolved graph without a build, stop and tell the owner |
| `requireUpperBoundDeps` | [Its page](https://maven.apache.org/enforcer/enforcer-rules/requireUpperBoundDeps.html): the resolved version must be at least the highest one asked for. By default it ignores `test` and `provided` | Confirms `below`. It knows nothing like `across` or `apart` |
| `dependency:analyze` | [Its page](https://maven.apache.org/plugins/maven-dependency-plugin/analyze-mojo.html): runs `test-compile`, works on compiled classes, "with limitations" | A hint only. Text T1 uses it so |
| `jdeps` | [Its page](https://docs.oracle.com/en/java/javase/25/docs/specs/man/jdeps.html): compiled classes, package and class level, `--missing-deps` | Works on classes and not on methods. The compiler already names the line. Not used |

### Improvement 1: the Java level. Build it (38k)

| Question of the proposal | Answer |
|---|---|
| Can the number be read without the whole archive? | Central answers requests for a part of a file: six of six packages asked. But the highest level needs every class, and that is most of the archive |
| What does it cost? | [m] verademo: 43 packages, 25 MB for the first part; 53 packages, 27 MB for the second. BenchmarkJava: 19 and 5 MB; 48 and 29 MB. `archive-sizes.txt`. Bound: 100 MB for a plan; over it the level is "not known" |
| Is there a small file beside the POM? | Yes, for packages built with Gradle: `.module`, with `org.gradle.jvm.version`. [m] It gave a level for 25 of 53 and 11 of 48 packages in the two second parts. So: read it first, the archive only where it is missing |
| Is the highest number right? | [m] Of 900 archives with classes, 857 have one level and 43 have several; in 11 the highest level holds fewer than half of the classes. `class-levels-of-m2.txt` has the 900 and the 11; the 857 and the 43 were counted over the same archives and are not in the file. The highest is the careful choice and only marks a step |
| Does it tell something true? | [m] Yes. Both second parts bring packages of level 17: 24 packages in verademo (Spring, Spring Boot, Tomcat, Jackson), 9 in BenchmarkJava (Spring). No package of either first part is above 8. `java-levels-of-plans.txt`. Spring Boot's page also says [at least Java 17](https://docs.spring.io/spring-boot/system-requirements.html) |
| Does the record have a row for it? | Yes. The class `runtime-prerequisite` exists, and an action with a `prerequisite` becomes `dependent` in the Agent's intake (`layered` in `recommendations.go`). **To check in 38d:** that a runtime row can exist without a support schedule |

This removes two "not verified" marks from the accepted page: the Java level, and the common steps standing alone.

### Improvement 2: which later steps hold when one fails. Build it, inside a layer only (38j)

The proposal's "one trial for each later step" is per failed step. For verademo's nine steps that is 36 trials on top of
166. Asked only inside a layer it is 6 + 10 = 16. The common layer against both options is answered by the layers
themselves. Steps that write the same value (`commons-io` in steps 2 and 6) stay two commits in one pull request.
To measure in 0.4: the number for the largest plan of the corpus. If it is over a quarter of the search, ask only for the next three steps.

### Improvement 3: the API comparison. Do not build

One failure was measured, and it would not have told it. Reopened only if step 0.5b shows failures to compile inside a
major line, in at least one of ten steps of the corpus. How the usage scan of the other ecosystems works was not read for this plan.

### Improvement 4: a failed target as an input. Build it after the first plan works (38m)

| Question | Recommendation |
|---|---|
| Where does the list live? | A file that is given to the run and saved with it. The Agent commits it in the target repository with the stack, so it outlives a session and the owner sees it |
| One version, or all above it? | One version |
| Can an entry hide the only repair for ever? | No. It names one version, so a newer release is tried. No expiry is needed |
| How does the age reach the search today? | In `Policy`. The list goes the same way |

### What only a measurement can answer

| Question | How | Changes the plan when |
|---|---|---|
| How large is Option B? | Step 0.2b | verademo's rework is far above 50 files: its slices are planned before 40a |
| Does rule 8 beat "name every misfit, refuse only the plan's own contradictions"? | Step 0.5, both on the corpus | It does not: the simpler rule is taken, and `origin.go` is not built |
| How long does a search take with the product's way to ask OSV? | 38c, on verademo and WebGoat | Over 300 seconds: the bound or a cache is the owner's choice |
| How many extra requests does the right age cost? | Step 0.3b. verademo asked for 192 packages and read 38 release lists | See rule 17 below |
| How often does one broken `pom.xml` hold a whole repository? | Count in the corpus | In more than two of ten: the binding rule of the intake needs a finer form before 39b |

## The shape that the record gets

**Why we need this.** The accepted page shows "4 steps, the same in both options". The prototype has no such list. The
handoff to the Agent, the page and the counts all need it, and each would otherwise work it out in its own way.

**The rule.** A step is **common** when both parts hold it with the same edits, companions included. The common steps
are applied first, on the base. The rest of each part follows on top.

- Then three whole looks are made: common alone, common + A, common + B. The last two must equal the looks of the two
  parts, package for package. If one does not, or a common step clears nothing alone, that step leaves the common layer and the check runs again.
- Each step gets the digest of the look **in this order**. The digests of the parts' own order are wrong below a fork.
- **[m]** On verademo, BenchmarkJava and `boot27` both options equal their part: 0 packages differ. verademo's four common steps move four packages and clear four.

| Common | Only first part | Only second part | Shape | The owner decides |
|---|---|---|---|---|
| Some or none | Some | Some | **Fork:** two option stacks | Which stack |
| Some | None | Some | **One stack with a migration on top** (BenchmarkJava) | How far up to merge |
| — | Some | No second part | **One stack** (WebGoat) | Nothing |
| None | None | Some | **A migration alone** | Whether to merge it |

**What this replaces.** The record says for each row where it stands: `common`, `option_a` or `option_b`. Then these
fields of the #704 pages are not needed: `in_second_part` with its three fates, "take back" instructions, and
`cleared_by_step_of_other_part`. Review 4, finding 4 (companions without a fate) has no place to occur: nobody goes from
one option to the other; the other stack starts at the fork. That is fewer rules for the same result.

**IDs.** A row's ID carries its place. A value that both options write with other targets, such as the parent, is two rows.
**Counts.** Common, only A, only B, left by all. No number adds A and B. verademo: 4, 9, 21, and 8 left by both.
**Old readers.** The lists that exist today hold common + A in order: the plan that a team can apply today.

## Phase 0, outside the repository

| Step | Work | Produces | Gate |
|---|---|---|---|
| 0.1 | Tool check | The table above; two pages are left to read | None of them gives the contract |
| 0.1b | Research of the improvements | **Done here**, but for the measured rows | — |
| 0.2a | First-part steps, built and tested | **Done:** 13 of 14 | — |
| **0.2b** new | The second parts of verademo and BenchmarkJava on a copy, with the Java level at 17, compiled. The common steps alone, built | Errors by file, and the files that they touch | None; it gives the size of Option B. Uses the image that is there |
| 0.3a | In the prototype: rule 8 and, beside it, the simpler rule; rule 6 (a step that moves a package across a line says so); rule 13 | Tests that fail without each rule | Review 4's five Spring Boot projects get their migration |
| 0.3b | Rule 17: order by the POM's time, age by 37g's two times, unknown age marked and not refused, the young releases listed | Tests with set times; the count of extra requests | No target and no moved package is younger than the floor |
| 0.3c | The common layer, the digest, "which later steps hold" | The three lists for every plan | Both options equal their part in every plan of the corpus |
| 0.2 | At least ten new projects by the proposal's rule; Maven's tree of each | The search written down, commits, trees | Each shape of the proposal's table has a project |
| 0.5 | Gate A on the whole corpus, both fit rules | One table of plans | Gate A, without the review |
| 0.5b | Build and test every first-part step of the corpus | Three counts for each project | Decides improvement 3 |
| 0.5c | One round with a fresh agent on the three samples: record by hand in the form of 38d, draft card installed, scripts for digest and comparison | Findings, each with its track | No step needed a search of the agent's own, or 38d changes |
| 0.6 | One independent review with projects of its own | Its report | **Owner checkpoint** |

**Changes to gate A:** add "layers: both options equal their part"; add "age"; move "the way from the first part to the second" to 38n.
**Kept:** the stop rule of the fit rule. One more flaw in fit, and fit only names.

## The slices

Sizes are estimates in counted files, tests included, fixtures apart; none comes from a trial diff. The limits are `warn_files_per_pr` and `max_files_per_pr` in `.zazz/settings.yaml`.

| Slice | Content | Size | Needs | Waits for |
|---|---|---:|---|---|
| 38a | Copies from the inventory | 30 | — | Nothing |
| 38b | Three additions to the resolver | 5 | — | Nothing |
| 38c | Advisories of any version; the two times | 20 | #759 | Nothing: #759 is merged |
| 38d | The record of a plan and the digest | 34 | 38a | Step 0.5c; decision 16 |
| 38h | Reports and queries of a plan | 24 | 38d | — |
| 38e | The search | 24 | 38b, 38c | **Gate A** |
| 38j | The common layer and the digests | 10 | 38e | Gate A |
| 38i | Wiring and the saved record | 24 | 38d, 38j | — |
| 38k | The Java level and its row | 22 | 38i | Decision 17 |
| 38l | Young fixes in a plan | 14 | 38i | Decision 19 |
| 38g | Guides | 14 | 38i to 38l | — |
| 38m | A failed target as an input | 14 | 38i | After the first round of gate B |
| 38n | Take back a value that blocks a raise | 12 | 38i | Decision 6; second delivery |
| 39a | `audit compare` for two Maven runs | 20 | 38a | Nothing |
| 39b | The Agent reads the plan | 16 | 38i, 39a | Decision 9 |
| 39c | The Agent's Java texts | 12 | 39b, 38k, 40a; 38m, or T1 without the list of failed targets | **Gate B**, owner's approval of each |
| 40a | The outline: rows to pull requests | 14 | 38d | Large Option B |
| 40b | The owner's page, stage 1 | 26 | 40a, 38h | Page questions 6 to 8 |
| 40c | The owner's page, stage 2 | 24 | 40b, 39b | Page question 1 |
| | **All** | **359** | | |

The proposal has about 190 files. The difference: the page and its outline (64), the improvements, the common layer, rule 10 and rule 17 (72, mostly not counted there), and the rest from splits and corrections.

### 38a · Copies of a Maven or Gradle project

- **Why:** the plan, the digest and the comparison count copies, and a Maven project has none.
- **Scope:** as `38a-maven-copies.md` of #704. **Not:** recommendations, comparison.
- **Touches:** `parse/maveninv/graph.go` (new), `cli/copy_evidence.go`, digest and query wiring, guides.
- **Evidence:** `TestMavenCopies`, `TestTwoVersionsInOneModule`. Goldens of the other ecosystems keep their bytes.
- **Five questions:** answered in the #704 plan; the review found the page ready. Shared concept, no new rule.

### 38b · What the plan needs from the resolver

- **Why:** the raise of verademo's parent ends at `javax.servlet:jstl`, which loses its version, unless the plan can write it.
- **Scope:** `Graph.Unversioned`, the edit that writes a version, `Value.Readers`. **Not:** the edit that takes a value back; it goes with its only user, 38n.
- **Evidence:** `TestLostVersions` against the saved result of real Maven; `TestReadersOfAValue`.
- **Five questions:** none needed: it reads and never judges.

### 38c · Facts about any release

- **Why:** a target is checked today against the advisories of the installed version only.
- **Scope:** as the #704 page, with these changes: two functions in place of `Published`. **Order:** the POM's time, for "not published before the one in use". **Age:** the list's time, then the folder page, as `ageOf` in `parse/maveninv/age.go`. The page's D-20 is rewritten.
- **Not:** the plan. **Touches:** `freshness/candidate_*.go`, `facts/candidate_advisories.go`, `cli/maven_facts.go` (new), capture, replay, query.
- **Evidence:** `TestMavenAffectedEqualsOSV`, with OSV's own answers. New `TestTwoTimesOfARelease`: `dom4j` `20040902.021138` stays refused when its folder page is of October 2023; a release whose POM is five days old and whose folder is an hour old is too young. Each fails if one time serves both rules. The time of a whole search on verademo and WebGoat is recorded.
- **Five questions:** 1. A date is used for something it does not say. 2. Each rule names its fact: order, age, unknown. 3. The policy is shared; reading the time is Maven's part, because Central's list has no time for a release. 4. One time for both; lost: either the old snapshot or the hour-old release. 5. An unknown age is marked on the step; an unknown order refuses the release. Both are in the record.

### 38d · The record of a plan, and the digest

- **Why:** a property and a parent are no packages, Maven has no command, and nothing in the record can say "common".
- **Scope:** the row (`manifest_changes`, `also_moves`, `crosses_major_line`, `misfits`, `looked`), as in #704. New: the place of a row; the three layers with counts, claim, misfits and look; the digest of packages and the list of what differs from the parent state; the advisory IDs that a row clears; the alternatives of a parent, one for each major line; reserved fields for the Java level, for the steps that hold without it, for publish times and for targets passed over.
- **Left out of the #704 form:** `in_second_part`, `cleared_by_step_of_other_part`.
- **Touches:** `facts/recommendation_types.go`, two schemas and mirrors, `digest/` (place, order, records, markdown), a plan written by hand.
- **Evidence:** the plan by hand has a fork, one value with two targets and one value written twice. `TestRowsKeepThePlansOrder`, `TestCountsOfLayers`, `TestRowTextIsComplete`, `TestRowsDoNotAskForTheEcosystem` (the same plan under an invented ecosystem name gives the same rows). No golden of another ecosystem changes. A script applies the rows of the three samples from the record alone; Maven's trees from `out-two-parts` are the expected result.
- **The digest of packages:** SHA-256 over the sorted lines "module, name, version, scope". It does not see type, classifier or plugin versions. The claim says so.
- **Five questions:** 1. A repair is a set of edits in an order, with alternatives. 2. A row carries the whole edit; cases: a property, a parent, a managed version in three files. 3. Yes; nothing asks for Maven. A second ecosystem can fill the same fields. 4. Two separate plans; lost: what is common, which the page made by hand. 5. A digest that differs names the packages; an unbalanced count writes no digest file.
- **Risk of size:** 34 is near the limit with goldens. If it passes 50, the alternatives go to 38h.

### 38h · Reports and queries of a plan

- **Why:** without it the plan is readable only as JSON.
- **Scope:** `report.html`, `summary.md`, `audit query deps`, `dep`, `residual`. Common first, then A, then B, marked. A forced route is printed once. **Not:** the owner's page.
- **Evidence:** goldens of the plan by hand; a query test for each command; screenshots, light and dark.
- **Five questions:** none needed: it prints fields.

### 38e · The search

- **Why:** it decides what to change; everything before it only carries.
- **Scope:** `audit/internal/mavenplan` as gate A left it, with its tests. It imports the resolver, `mavenorder` and `model`. **Not:** records, command line, common layer.
- **Evidence:** the rule tests; the mutation list; the replay of every saved plan; a test that no package, group or framework name is in the code. Real Maven: the changed projects of the corpus, as saved trees.
- **Five questions:** the proposal answers them. One change: the fit rule is the one that won on the corpus, and the specification shows both results.
- **Halt:** a rule needs a name; a review finds another flaw in fit.

### 38j · The common layer and the digests

- **Why:** see [the shape](#the-shape-that-the-record-gets).
- **Scope:** `layers.go` in `mavenplan`: split, three looks, one look for each step in the new order, later steps that hold without a failed one. The looks count against the budget; two are kept for the options.
- **Not:** pull requests; that is 40a.
- **Evidence:** the four shapes as small projects. A common step that clears nothing alone leaves the layer. A step with the same target and another companion is not common. Real Maven builds common alone, common + A and common + B of verademo, BenchmarkJava and `boot27`.
- **Five questions:** 1. Two plans for one base share work. 2. Same edits, tried first; cases: verademo, BenchmarkJava, `boot27`. 3. The split compares rows and is general. The check needs a resolver, so today only Maven has it. 4. Compare targets and do not try; lost: a step that only works on top of another. 5. If an option does not equal its part, the layer shrinks, at worst to nothing, and the record names the step.

### 38i · Wiring and the saved record

- **Why:** nothing connects the search with a run.
- **Scope:** `cli/maven_plan.go` (new), the candidate switch, the saved search with a bound on its size, limits, replay. A project that is not fully resolved, and Gradle, get copies and no plan, with the reason.
- **Evidence:** `TestMavenPlan`; replay gives equal bytes without network; a test of request paths shows that no module of the project is asked for. verademo's saved search is 1.3 MB [m]; the bound is 8 MB, and what is dropped is named.
- **Five questions:** none needed: no new rule.

### 38k · The Java level

- **Why:** verademo's migration brings 24 packages that Java 8 cannot load. Without a row, the Agent learns it from a failed build.
- **Scope:** the level of each module in the inventory: the three properties, then the compiler plugin's `release`, `target`, `source`. The level of each package that a step writes or moves: `.module`, else the archive. A step whose packages rise above the project's level stands behind a row `runtime-prerequisite` "raise Java to N first", first in its option.
- **Not:** a support schedule; the Java of the build or the server; the choice of a higher level than needed.
- **Touches:** `parse/maven/profile.go`, `inventory`, `parse/maven/archive.go` (new), the plan, digest text, guides.
- **Evidence:** verademo's Option B gets the row with 17, and no step of A or common gets one. WebGoat (25): none. BenchmarkJava's level is read as 8. A package without classes is "unknown". Classes under `META-INF/versions` and `module-info` do not count.
- **Five questions:** 1. A target needs a newer runtime than the project states. 2. Compare the highest level after the step with the declared one; cases as above. 3. Yes: Node, Python and PHP have the row from published metadata; Java's metadata is in the class files, so the reader is a Language Adapter. 4. The publisher's documents by hand; lost: every package without a guide. 5. An archive that cannot be read is "not known" on the row, never "fits".

### 38l · Young fixes in a plan

- **Why:** the only fix for a weakness that attackers use can be hours old. The plan must neither take it silently nor lose it.
- **Scope:** rule 17. A young release is no step. The plan lists it in "Fixes too new to install", with publish time, end of the period, what it closes, what only it closes, and the older step if there is one. The outline puts a marked unit beside the stack when no older release clears, or when only the young one closes something more.
- **Times for moved packages:** a target brings in packages whose lists were not read. Ask only for the steps that are accepted, not for each trial; if one is young, the step is searched again without that release.
- **Evidence:** the registry stub sets the times. Three cases: only the young one clears; the older one clears and the young one closes more; it closes nothing more. The reason "attackers already use this" appears only with an entry of the known-exploited list. A property test over the corpus.
- **Five questions:** 1. The best release is too new. 2. Pass over, name, offer apart; cases as above. 3. The policy and the list are shared with npm, pnpm and Yarn. 4. Refuse all young ones; lost: the zero-day fix. 5. An unknown age stands on the step.

### 38m · A failed target as an input

- **Why:** when a target fails its trial, the Agent must not search for a version itself. Often the answer is short: in WebGoat, XStream 1.4.21 is the only release that clears, so its failure leaves a code change or a hold.
- **Scope:** `--failed-targets FILE`; one more reason to pass over a release; saved with the run. Planned on the base of the fork. At most two tries for one value.
- **Evidence:** a reported target gives the next one; every clearing release reported leaves the copy open with that reason; replay is equal.
- **Five questions:** 1. A target is right on paper and fails in the build. 2. Pass over exactly that version. 3. Yes; the option is general, and Maven is the first reader. 4. The Agent picks the next version; lost: a plan that replays. 5. The head counts the targets passed over.

### 38n · Take back a value that blocks a raise (rule 10)

- **Why:** after Option A is merged, a new run finds 0 of 20 on verademo (`out-two-parts/README.md`).
- **When:** the second delivery: a later run on a project with Option A, or a project that wrote such a property itself. Not for the first stack.
- **Evidence:** review 4's three one-property projects; the first part made, then a new run that finds the migration, on three projects.
- **Five questions:** 1. The project's own value holds back a set that a parent manages. 2. Try the raise once more without the values that override it; cases: `tomcat.version`, `jackson-bom.version`, `logback.version`. 3. Only where one value manages many packages; today Maven. 4. Name the value and change nothing; lost: the migration. That is the fallback if the owner says no to decision 6. 5. The row names each line that it removes.

### 38g · Guides

- **Scope:** how a Maven plan is made and read; what is asked of which host, archives included; every reason. `TestEveryMavenReasonIsDocumented`. No five questions: text only.

### 39a · `audit compare` for two Maven runs

- **Why:** `matcherFor` in `audit/internal/compare/decide.go` decides nothing for Maven, so no step can be shown to clear anything.
- **Scope:** Maven's order and ranges in the comparison, by copy. **Not:** Gradle's own comparison beyond the same order.
- **Evidence:** the runs before and after each of the 14 first-part steps name exactly the copies of the step. An advisory whose range cannot be read is `unverified`, never fixed.
- **Five questions:** 1 to 3. One rule, "the new version is outside the saved range", with Maven's order as its adapter, as the others have theirs. 4. "No longer listed"; lost: a failed lookup would count as a fix. 5. As `unverified` with a reason.

### 39b · The Agent reads a Maven plan

- **Scope:** `maven` joins the list in `recommendations.go`. The closed table of limits: "holds planning" or "is a statement". A project whose runtime Audit does not assess is no gap. The rows with their place reach the Agent. `stack_size.go` needs no change.
- **Evidence:** `coverage --require-recommendations` ends with 0 on the three samples and with 2 on a project with a private package. A test fails when the resolver gets a limit that the table does not name. Answers for the other ecosystems keep their bytes.
- **Five questions:** 1. A statement about every plan is read as a gap of this one. 2. Each kind of limit has one of two marks. 3. Yes, one table for all. 4. Any limit holds, as today; lost: every Maven plan. 5. A kind without a mark holds planning.

### 39c · The texts

[The drafts](agent-java-texts-draft.md). Tried in the rounds, then gate B, then the owner. No five questions: they are the general rules in words; the drafts say which sentences are general.

### 40a · The outline: from rows to pull requests

- **Why:** the grouping on the accepted page was made by hand. The Agent and the page need the same one.
- **Scope:** a general function: rows with places in, units out. Tests; removals where rows exist; runtime when it concerns all work; common; Option A; Option B with the Java raise as its first unit; marked units beside the stack. Each unit: title, parent, rows, counted files that are known, what is not known. No size of a code change at stage 1.
- **Not:** opening pull requests; slicing code changes, which is the Agent's work.
- **Large Option B:** Audit does not read imports, so stage 1 cannot see it. The Agent counts first and reports the hold (T4). verademo has 7 files that import `javax.servlet`, BenchmarkJava has 2,748 with 13,729 imports [counted in the samples].
- **Evidence:** the four shapes; an npm plan with a runtime row and a major row gives one stack without a fork; verademo gives the accepted page's units: tests, common, A 1 of 1, B 1 of 2, B 2 of 2.
- **Five questions:** 1. A plan becomes reviewable units. 2. Group by place, split by the size aim. 3. Yes. 4. One unit for each step; lost: the owner's rule 13. 5. A row without a unit fails a balance check, and no page is written.

### 40b · The owner's page, stage 1

- **Why:** nothing shows the whole repair before the pull requests exist.
- **Scope:** Go code draws one HTML file from the bundle, no script, no network, pictures as SVG. Header "Zazzles · Dependency Audit · Remediation Plan". Every ecosystem.
- **Touches:** `audit/internal/report/plan_page*.go` (new), template, styles shared with `report.html`, a command, a guide.
- **Golden reference.** The accepted page cannot be reproduced from Audit's data alone: the imports, the JSP pages and the Java files were counted by hand. So:

  | Check | Input | Must hold |
  |---|---|---|
  | The accepted page | The verademo plan as a record, and the hand-made facts as a small notes record, the form of stage 2 | The same sections in the same order, the same numbers, colors and labels. A list of the page's facts is taken from the accepted file once and compared |
  | Stage 1 | The same without the notes | The hand-made facts are gone or say "not known at this stage"; nothing else changes |

  Three texts of the accepted page then change on purpose: the Java level and the common steps are no longer "not verified", and the word for the Java raise (finding 6).
- **From the record:** severity and the known-exploited mark come from `findings.json`, joined by advisory ID. For advisories that are new after an option, the severity comes from 38c's lookup. **To check:** that the reduced advisory keeps it.
- **The recommendation at stage 1** is a fixed rule, not a judgment: fewer known-exploited advisories left, then fewer critical packages, then fewer packages; "if its trial holds". It gives B for verademo, as the page does.
- **Evidence:** the two goldens; one npm sample with nothing to decide; BenchmarkJava without an Option A; screenshots, light, dark and narrow; every number on the page is a field of the record.
- **Five questions:** 1. A plan needs one view for the person who decides. 2. Draw the outline and the decisions; cases: fork, one stack, npm. 3. Yes; no place asks for Java. 4. A section in `report.html` only; lost: the picture that the owner accepted. 5. A missing field prints "not known"; a page without its record is not written.

### 40c · The owner's page, stage 2

- **Scope:** the notes record that the Agent writes: base builds or not, tests run, size and result of each unit, links, its recommendation with the reason. The page is drawn again; the older version is kept.
- **Evidence:** a round on verademo ends with a page on which no hand-made text is left. A note that contradicts the record is refused.
- **Five questions:** 1. Trials change the plan. 2. Notes add, they never replace a number of Audit. 3. Yes. 4. The Agent writes HTML; lost: two equal runs give two pages. 5. A unit without a note says "not tried".

## Where a Java-only piece is needed

| Piece | Why the shared code cannot do it |
|---|---|
| The resolver, `Apply`, `Explain` | Maven has no lockfile; the version is written in four places of a POM |
| The search by trial | The engine for Node reasons with ranges; Maven's libraries state one version |
| Fit | The other managers check ranges themselves. Maven installs what a library did not ask for |
| Order by the POM's time, age by list and folder | npm's registry sends a time for each release; Central does not |
| The Java level from class files | Node, Python and PHP state it in metadata that Audit reads |
| Maven's order in the comparison | Each ecosystem has its own order of versions |

Shared, and not to be built for Maven alone: the row, the places, the counts, the outline, the page, the failed targets, the limits table.

## Order of work

| Lane | First | Then | Then |
|---|---|---|---|
| **Search** | 0.2b, 0.3a to 0.3c | 0.2, 0.5, 0.5b, 0.6 | 38e, 38j, 38i, 38k, 38l |
| **Base** | 38a, then 39a | 38b, 38c | — |
| **Record and page** | The record by hand for 0.5c | 38d, 38h | 40a, 40b, 40c |
| **Agent** | Draft texts, round 0.5c | Rounds with the prototype | 39b, gate B, 39c |

38a, 38b, 38c and 39a do not wait for phase 0. 38d waits for the round 0.5c only. 40a and 40b can be built on the plan by
hand before the search has moved, and then show npm first. One specification for each slice is written just before it is built.

**State of `stage` between merges:** after 38a copies are shown; after 39a two runs can be compared; after 38d and 38h
nothing new is written; after 38i a Maven run has a plan and the Agent still holds; after 39c the Agent acts.

| Owner checkpoint | Shows | Asks |
|---|---|---|
| 1. Now | This plan | Questions 1 to 4 of [the list](open-questions.md) |
| 2. After 0.2b | The size of both migrations | When is Option B "very large" |
| 3. End of phase 0 | Plans of the corpus, gate A, the review, the round | Does the search move; which fit rule |
| 4. After 40b | The generated page beside the accepted one | Is it the page |
| 5. Gate B | The rounds, one migration to its end | Approve each text |

## Risks and what the plan does not do

| Risk | Sign | Answer |
|---|---|---|
| A fifth kind of flaw in the search | Review 0.6 | The stop rule. 38a to 38d, 39a, 40a and 40b keep their value without the search |
| 38d fixes a form that the Agent cannot use | Round 0.5c | It runs first |
| The common layer hides a failure: a common step breaks the build and blocks both options | A trial of the common layer | The step is taken out, planned again on the base, and both options are made again |
| Three samples cannot fail | 0.2a: only WebGoat has tests that count | Gate B has two projects of the corpus with tests |
| The page is slower than the plan | — | 40b runs on the plan by hand and on npm |
| Archives cost too much | 27 to 29 MB for a large second part [m] | `.module` first, a bound, "not known" |

**Not in this plan:** a promise that a step compiles or runs; plans for Gradle or for projects with private packages; a
support schedule for Java, package age and support dates; a usage scan; the API comparison; more than two options; any merge.
