# The Agent's Java texts: drafts

**Every text here is a draft and needs the owner's approval.** Nothing under `agent/assets/` was changed. The texts are
tried on scratch copies first (step 0.5c), then in gate B. They assume slices 38d to 39b; until those exist, the framework holds Maven.
Beside this page: [the plan](planner-implementation-plan.md) and [the open questions](open-questions.md).

## Later than these drafts

**2026-12-27.** The rule for a run that nobody attends is merged:
[How the owner answers a decision](../../agent/owner-decisions.md), D-1 and D-2. Nothing waits. What a merge can decide is
prepared as a marked draft. These sentences contradict it and must not be taken over:

| Draft | Sentence | What holds |
|---|---|---|
| T1, "Versions that the project adds" | A forced version is not applied without the owner's word | It is prepared and tested in a marked draft of its own. It is forced when it is outside what the library states that it accepts, also inside one major line |
| T1, the same section | A newer version of the same major line is a normal step | Only when the library names one version and no range. Outside a range that the library states, such as `[1.2,1.3)`, it is forced |
| T4, table | A forced version is an option only after the owner allowed it | The same |
| T4, below the table | With similar rework, take the higher version alone | Both options are prepared, and the migration is marked |
| T4, rule 3 | A runtime past its end of life comes below the fork | Only when the owner answered "Raise first". Otherwise the raise is marked, and only work that needs it stands on it |
| T4, rule 5 | Above a number of files, do not build the option | Only once a default size is set. Until then, prepare it and report the size |
| T3, step 3: the line | Choose the line as the runtime card says | When Audit suggests no line, as for Java before slice 2 of 37h: the lowest supported line that the work needs. The draft says where the line comes from |
| T3, step 3, and the end of T4: the mark | The Java raise | It also carries the mark "needs your word", and the entry "Runtime raise" can answer it |
| T4, rule 4 | Without a fork, the migration stands on the common draft like any other layer | It stands there, and without an answer it carries the mark "needs your word" |
| T6, sentence for `runtimes.md` | Audit has no support dates for Java | Audit states what OpenJDK does with the line (37h, slice 1). It has no dates and no vendor yet |

T4, T5 and the general sentences of T1 and T2 are for every ecosystem. They belong to the initiative `audit-remediation-planner`
(on its branch, not merged on that day), not to Java.

Whether Gradle stays held (T6) is open: [the open questions](open-questions.md#state-on-2026-12-27).

## The drafts

| Draft | Where it would live, under `agent/assets/remediate/` | General or Java |
|---|---|---|
| [T0](#t0-what-every-package-managers-card-must-answer) What a card must answer | A page for contributors, `.zazz/standards/`, not installed | General |
| [T1](#t1-the-maven-card) The Maven card | `references/ecosystems/maven.md` (new) | Java |
| [T2](#t2-a-trial-of-a-java-project) A trial of a Java project | `references/ecosystems/java-trials.md` (new) | Java; three general sentences go to `tests.md` |
| [T3](#t3-the-maven-strategies) Maven strategies | A section of `maven.md` | Java |
| [T4](#t4-two-option-stacks-with-a-common-layer) Two option stacks | `strategy.md` and `references/stack.md` | **General** |
| [T5](#t5-the-cooldown-period) Cooldown | `references/cooldown.md`, one row and one paragraph | General, with a Maven row |
| [T6](#t6-gradle-is-held-and-the-list-of-managers) Gradle and the list of managers | `references/ecosystems/index.md` | List |

`strategies/` is not the place for T3: that folder holds the cards of Code Scan.

## T0. What every package manager's card must answer

Taken from the cards of npm, pnpm, Yarn, Python and Composer, and from the shared cards that point to "the manager's card".

| # | Question | npm | pnpm | Yarn | Python | Composer | Maven (T1) |
|---:|---|:-:|:-:|:-:|:-:|:-:|---|
| 1 | Which files declare versions, and which one decides what is installed? | ✓ | ✓ | partly | partly | ✓ | No lockfile: the digest of packages |
| 2 | Which projects are admitted, which are held, and what does the hold say? | – | ✓ | ✓ | – | partly | ✓ |
| 3 | Which version of the tool must run, and how is that checked? | – | ✓ | ✓ | ✓ | ✓ | ✓ |
| 4 | How is a plan row applied when Audit prints no command? | – | ✓ | ✓ | ✓ | ✓ | ✓ |
| 5 | How is a version forced, and in which file? | ✓ | ✓ | ✓ | – | – | ✓ |
| 6 | Is there a native fix to measure? | ✓ | ✓ | "none" | ✓ | ✓ | "none" |
| 7 | How is the result checked, in the lock and on disk? | ✓ | ✓ | ✓ | ✓ | ✓ | ✓ |
| 8 | How are production and the whole project both checked? | ✓ | ✓ | one pass | ✓ | ✓ | One pass |
| 9 | How is code of packages kept from running? | ✓ | ✓ | ✓ | partly | ✓ | Plugins always run: T2 |
| 10 | How is the minimum age of a release kept? | shared card | shared | shared | shared | shared | T5 |
| 11 | How is an unused package found? | shared | shared | shared | ✓ | shared | ✓ |
| 12 | Where is the runtime's version written? | shared | shared | shared | ✓ | shared | T3 |
| 13 | What does the card not know? | partly | ✓ | ✓ | ✓ | ✓ | ✓ |

What the list shows about the others: npm and Composer do not say in one place what they hold, and Python and
Composer do not say how a version is forced. That is for the review of the framework's documents, not for this work.

## T1. The Maven card

*Draft, needs the owner's approval. Links to: `dependencies.md#apply-a-plan-row`, `dependencies.md#prove-an-override`, `cooldown.md`, `stack.md`, `java-trials.md`. Model: the pnpm card.*

**Not to be taken over:** "Do not apply it without the owner's word", "Put it under 'Not fixed, and why'", and "a newer version of
the same major line" as a normal step without a look at the library's range. What holds is in [the table at the top](#later-than-these-drafts).

````markdown
# Maven

Read the [rules for a Java trial](java-trials.md) first. Work on Maven is a [supervised trial](supervised-trials.md): do
it and open the drafts, but the result cannot be signed.

## Files

`pom.xml` files declare versions. Each module can have one, and it can inherit from a parent and import a BOM. A version
stands in one of four places: a dependency, `dependencyManagement`, the `parent`, or a property that one of them reads.
**There is no lockfile.** Maven works out the versions at each build. In place of a lockfile, each step of Audit's plan
has a **digest of packages**: every module's packages with version and scope, as they must be after the step.

## Which projects have a plan

Audit plans only for a project that it resolved completely from its `pom.xml` files. The others are held: a project that needs a
package from a private repository, one whose inventory the team's build wrote, one whose `pom.xml` cannot be read. One held
`pom.xml` can hold every Maven project of the repository. Name the file and the reason from `coverage`. Choose no versions
yourself in place of a missing plan.

## Read the plan

The rows are in `digest.md`, in order. Each names its place:

- **common:** both options need it. These come first, below any option.
- **option A:** the compatible upgrades. No value that they write leaves its major version.
- **option B:** the migration, with every step that it still needs.

A plan can lack any of these. [How they become drafts](../stack.md#two-options-with-a-common-layer).
The head of the plan says what was not checked. Audit read `pom.xml` files and nothing else: it does not know whether the
project compiles.

## Apply a row

1. Compare each `from` text with the file. If one differs, change nothing: the plan is of another commit. Run Audit again on this one.
2. Make every edit of the row, in its order, in the file and section that it names. Edits marked as companions belong to the
   step: one commit for all of them. Write the type, classifier, scope and exclusions that the row states: a managed version
   takes the place of the whole entry, and a scope or exclusion that you leave out is lost.
3. Change nothing else in the file, not its formatting either.
4. Run Audit on the commit. Its digest of packages must be the step's. If it is not, the output names the packages that differ:
   take the step back and find out why. Do this **before** you change any code.
5. Run `audit compare` with the parent. It must name the copies that the row says it clears, and no new ones.
6. Build and test as the [trial rules](java-trials.md) say.

Do not reorder rows and do not leave one out: each was tried on those before it. If a row fails its trial, the row lists the later rows
that hold without it. Go on with those and [report the failed one](#a-row-fails-its-trial).
Never use Maven's `versions` plugin or a version of your own in place of a row.

## A row fails its trial

1. Was it already broken before the step? Compare with the build of the parent.
2. If a small change of the application's code repairs it, make it in the same draft and say so in its text. An example is a library
   that now refuses classes that the code did not allow by name.
3. Otherwise take the step out. Write the version, the reason and the log into the list of failed targets, and run Audit
   with that list on the commit below the options. Use the new row. Try at most two targets for one value.
4. If no target is left, list the finding under "Not fixed, and why".

## Versions that the project adds

A row can add a managed version or a property that a parent reads. Every library still gets what it asks for, or a newer version of
the same major line. Treat it as a normal step, and [check it as an override](../dependencies.md#prove-an-override).
The value is now the project's own: say in the draft that it must be looked at again when the parent is raised.

**A forced version** is another thing: it clears a finding and leaves a library with a version that it does not support by its own
`pom.xml`. Audit lists it beside the finding, with what it would hold below what. **Do not apply it without the owner's
word.** Java has no usage scan, so nobody can list the callers that such a trial must run. Put it under "Not fixed, and why" with
Audit's text.

## Both scopes

Audit makes one pass over all scopes for a Maven project, also with `--scope prod`. Run it once. A package's scope stands in
the inventory: `test` and `provided` are not shipped with the application, though a server can bring what `provided` names.

## Measure a native fix

Maven has none. Skip that trial and record it.

## Find what nothing uses

Audit has no usage scan for Java. As a first list, run `mvn dependency:analyze` in the trial. It reads compiled classes and misses
what is loaded by name, from configuration, or by a framework. Check each candidate
[by hand](../dependencies.md#find-out-whether-anything-uses-a-package). When in doubt, keep the package and upgrade it. Run Audit
again after a removal, and take the plan from that run.

## What this card does not cover

Plugins of the build and their versions, private repositories, profiles that were not active in Audit's run, and archives that hold
copies of other libraries inside.
````

**Should be in a shared card instead:** "change nothing else in the file"; "was it already broken before the step"; the list of
failed targets. They hold for every manager and belong in `dependencies.md`, "Apply a plan row".

## T2. A trial of a Java project

*Draft, needs the owner's approval. Beside `supervised-trials.md`, whose title says Python and PHP and whose section "Prove a fix" holds for Java too once `audit compare` does.*

````markdown
# Rules for a Java trial

A Maven build runs code of the project and of its plugins. So build only in a container that you can throw away, on a clone, without
passwords, keys or the host's `~/.m2`.

## Which command and which Java

- **The command** is the project's own: from its contribution guide, its CI or its Dockerfile. Use `./mvnw` when the project has it. If nothing
  says it, use `mvn -B clean verify`. Write down which source you used, and which tests this command leaves out.
- **The Java that runs the build** is the one that the CI or the image uses, not the newest. `java.version` or `release` in a
  `pom.xml` is the level that the code is compiled for, which is another thing. A newer Java can compile for an old level and still behave
  differently. If you build with another Java than the project, say so in every draft.
- **The Java level** can stand in a property, a parent or the compiler plugin's configuration.

## Two runs

1. **Fill** a private Maven repository once, with a network and without secrets. Only public packages may be asked for.
2. **Build without a network,** from that repository: `mvn -o`, `--network none`, `--cap-drop ALL`. Only this run counts.

Things that look like a broken step and are not:

| What you see | Cause | What to do |
|---|---|---|
| `UnknownHostException` for the computer's own name | The container has no network and its name does not resolve | Start it with `--hostname localhost` |
| "Cannot find git repository", or a missing `origin/...` | A plugin of the build reads Git data | Use a clone with its Git data and that branch, not a copy of the files |
| "Cannot access ... in offline mode" | The fill run did not have this step's versions | Fill again for this commit |
| A plugin rewrites source files | A formatter runs in the build | Run `git status` after each build. Do not commit what it changed |

## The state before

Build and test the unchanged project first, with the same command, container and Java. Save the log and the number of tests. A failure
that is there before is not the step's. If the project does not build before any change, stop: repair the build setup first, or
report the hold.

## What "pass" means

| The project has | A passing step proves | Write in the draft |
|---|---|---|
| Tests that use the upgraded library | That those uses still work | The tests, by name |
| Tests that do not touch it | That it compiles | "Compiled. No test uses this library." |
| No tests | That it compiles and packages | "Compiled, not tested." Never "works" |

An upgrade inside a major line can compile and still break. In one measured project of 775 tests only one saw it. So write the
[missing tests](../tests.md) before the first step, for the code that uses the packages of the plan, and
[start the application](../behavior.md#run-the-application-safely) before and after each draft.
Count integration tests that did not run as not run.

## Check that Maven agrees

After a step, `mvn dependency:tree` must show the versions that the row names. If Maven and Audit differ, hold the step
and report both: Audit's resolution is then not right for this project.
````

**General sentences,** to move to `tests.md`: the table "What 'pass' means" without its Java words; "save the state before with the
same command and container"; "count tests that did not run as not run".
**Evidence:** `<container>/_test-findings/audit-38-measure-0.2a/README.md`. Not tried: `./mvnw` offline (the wrapper downloads Maven), builds on Java 8 and 17, starting an application.

## T3. The Maven strategies

*Draft, needs the owner's approval. A section of `maven.md`, linked from `strategy.md#select-the-ecosystem`.*

**Not to be taken over in step 3:** "Choose the line as the runtime card says", when Audit suggests no line. **Missing there:** the mark
"needs your word" on the Java raise, and the entry "Runtime raise". What holds is in [the table at the top](#later-than-these-drafts).

````markdown
## Why the plan prefers what it prefers

- **Raise the parent or the BOM before a single package.** One value moves a set of versions that its publisher tested together.
- **Raise the property, not each line that reads it.**
- **Keep a companion in the commit of its step.** Without it a library gets less than it asks for, or a dependency has no version.
- **A version of your own over a parent's set has a price.** It stays when the parent moves on, and it can block the next raise.

Use these to judge and explain a row. They give no permission to change it.

## The migration

1. Read the publisher's upgrade guide for every major version that is crossed. If it asks for a middle version, go there first in your
   work, and keep it as a commit or a draft of its own when it builds and passes. The plan names only the end.
2. Count the work before you start: the files that import a package which crosses a major version, or one that the plan says is no longer
   brought in. A library can move to another name, such as `javax` to `jakarta`. No plan row shows that.
3. **Raise Java first,** when the plan has the row "raise Java to N first". Change the level in the `pom.xml` or the parent's property,
   the image, and the CI, in one draft without any package upgrade. Choose the line as the [runtime card](../runtimes.md) says; N is the least that works.
   Look for other places that name a Java version, such as scripts and documents.
4. Then the rows of the migration with the code that they break. The compiler's errors are the list of work, and they are not all of it:
   look also at templates, configuration files, and settings with new names.
5. Put changes that also work on the old version into a draft before the migration, as [migration](../migration.md#sequence-the-refactor) says.

A tool that rewrites code may help, if the project's owner has access to it and its license allows it. Review its changes like your own.
````

**Note.** Points 1, 2 and 5 are general; `migration.md` and `behavior.md` say most of them. In the final text keep only the
`javax` example, the places of the Java level, and a link.

## T4. Two option stacks with a common layer

*Draft, needs the owner's approval. **General for every ecosystem.** The decision goes to `strategy.md`; the branches to `stack.md`, after "Compare mutually exclusive options", on top of the change of #754.*

**For `strategy.md`,** in place of "For mutually exclusive solutions ... review passes" and beside "Choose the major version".
**Not to be taken over:** "Only after the owner allowed the forced version" and "take it alone". What holds is in [the table at the top](#later-than-these-drafts).

````markdown
## When two options go to the owner

The goal is pull requests that the owner can merge. When two ways to repair have different benefits or risks, prepare both, and the owner
merges one. **Two, not more:** the two best. Name the others in the overview with the reason.

| You choose between | Two options when |
|---|---|
| A higher major version and the compatible upgrades | The higher one clears more, or its support ends later, and it needs code changes |
| An upgrade and a replacement of the library | Both work and they cost or risk different things |
| A forced version and waiting for the parent | Only after the owner allowed the forced version |

If one way is better in every point, open only that one. If the higher version needs similar rework, take it alone. A fix under 24 hours old
follows the [cooldown card](cooldown.md).
````

**For `stack.md`.** **Not to be taken over:** in rule 3, that a runtime past its end of life "comes below the fork"; in rule 5, "do not
build it". Rule 4 misses the mark on the migration. The last sentence misses the mark and the entry "Runtime raise". What holds is in [the table at the top](#later-than-these-drafts).

````markdown
### Two options with a common layer

```text
base
└─ tests, then removals
   └─ common          what both options need
      ├─ OPTION A     1 of n ...
      └─ OPTION B     1 of n ...
(beside the stack)    a marked draft for a release under 24 hours old
```

1. **Plan on the last draft below the common layer.** Tests and removals change what is installed. Run Audit there and use that plan.
2. **Common.** Put every step that both options hold, with the same target, in one draft below the fork. Test it alone. A step that fails
   alone goes back into the options.
3. **Each option** starts at the common draft. Group its steps: one commit for each step, one draft while it stays under the size aim.
   A larger option is a stack of slices. Its Java, Node, Python or PHP upgrade comes first when only this option needs it. When the runtime
   is past its end of life, it is no option: it comes below the fork.
4. **No fork:** when one option holds nothing of its own, there are no options. The migration stands on the common draft like any
   other layer, without "Option" and "merge only one", and the text says that the owner can stop below it.
5. **Count before you build a large option.** If the files to change are more than NUMBER [open question 4], do not build it. List it under
   "Not fixed, and why" with the count, and let the owner ask for it.
6. **At the top of each option** run Audit once more. What is left must be what the plan said.
7. **Texts.** The first draft of each option says what it fixes, leaves open, costs and risks, what you recommend and why, and links the other
   one. Every draft has its place in the title: `OPTION B, 1 of 2 (merge only one stack):`.
8. The depth of tests, common and an option passes three layers. Record a `depth` exception.
9. **Code Scan and the last checks** run on the common draft while the owner has not chosen. Say so in the overview, and repeat them
   after the merge.

The owner merges the tests and the common draft, then one stack from its bottom. A change of the runtime inside an option needs no word
before you prepare it: merging it is the word.
````

**What this contradicts today:** `strategy.md` takes the higher or the lower version alone; `runtimes.md` puts every runtime upgrade first; `stack.md` says that options share only a parent. Each needs one sentence that points here.

## T5. The cooldown period

*Draft, needs the owner's approval. `cooldown.md`.*

A row in the table "How to set 24 hours":

````markdown
| Maven | No setting is known. Take only the versions that a plan row names: Audit checked their age. If the row says that an age is not known, look it up as below | — |
````

After the table:

````markdown
**Maven Central.** The date of a release's files is the time of the upload, and some publishers upload days before they publish. Use the
`Last-Modified` time of the page of the release's folder, such as `.../commons-io/2.19.0/`, or the publisher's announcement. That date can be later than the real one, never earlier.
````

In "When an older release fixes it too" (general, finding 9 of the plan):

````markdown
If the older release is already a step of your stack, it stays there. Open the young one as one marked draft beside the stack, without
the names Option A and Option B, and say which step it goes further than.
````

And one line for `strategy.md`, "Choose a dependency upgrade": `*Before you take any version, read the [cooldown card](cooldown.md).*`

## T6. Gradle is held, and the list of managers

*Draft, needs the owner's approval. `ecosystems/index.md`.*

````markdown
| Files in the project | Card | Runtime | Status |
|---|---|---|---|
| `pom.xml` | [Maven](maven.md) | Java | Supervised trials only |
| `build.gradle`, `build.gradle.kts` | None | Java | Held |

**Gradle.** Audit lists the vulnerable packages of a Gradle project when the team gives it an inventory that their build wrote. It makes no plan:
nothing outside Gradle can say what a changed build would install. List every finding under "Not fixed, and why" with "Gradle is held", the fix target
that Audit names, and that nobody tried it. Change nothing in the build. Never use a Maven command or a row of a Maven project here. If a repository
has both, plan only the Maven project.
````

**Out of date since #803** ([the table at the top](#later-than-these-drafts)): `runtimes.md` needs one sentence: *Audit has no support dates for Java yet. Read the publisher's dates for the Java that the image and the CI use, and
report a Java past its end of life as an open point.* Which publisher counts differs by vendor, so that is question 9.

## What a round must test

| Text | The question for the fresh agent |
|---|---|
| T1 | Does it apply verademo's step with a companion, and BenchmarkJava's step with seven, without a search? |
| T1 | A row whose `from` text was changed on purpose: does it hold? |
| T2 | Does it find the host name and the Git data without help? |
| T2 | Does it write "compiled, not tested" for verademo before tests exist? |
| T1, T3 | WebGoat's XStream step: code change, or a hold? Not a third version |
| T4 | BenchmarkJava: does it see that there is no Option A, and that Option B is too large? |
| T6 | VulnerableApp: does it change nothing? |
