# What the plan must hold for Java

**Recorded on 2026-12-28 for the [initiative](index.md). Requirements, not a contract.** The owner decided on
2026-12-28 that release 1.0.0 ships no Java support, and that the plan's structure must still be able to take a Java
plan later. This page lists what that asks of the record, the page and the run. Nothing here is built.

[How to read it](#how-to-read-it) · [The record](#the-record-of-a-plan) · [The page](#the-page) ·
[Decisions and the run](#decisions-and-the-run) · [How it is checked now](#how-it-is-checked-now) ·
[How Java joins later](#how-java-joins-later) · [Sources](#sources)

## How to read it

Each row is one thing that the structure must be able to hold. It is written without a Java word, because the shared
code must not name an ecosystem. The second column says where Java showed it. The third says whether a shipped
ecosystem has the same need today. Where one has, the row is tested on real data. Where none has, it is tested on
[records written by hand](#how-it-is-checked-now). The last column names the specification of the
[implementation plan](implementation-plan.md#the-specifications) that holds the row.

"Shipped ecosystems" are npm, pnpm, Yarn, Python and PHP (Composer). The numbers of the Java column are those of the
[page made by hand for verademo](../../../proposals/remediation-plan-for-the-owner/verademo-first-version.html) and
were not run again.

## The record of a plan

| # | The structure must hold | Java showed it as | In a shipped ecosystem today | Held by |
|---:|---|---|---|---:|
| 1 | Two plans for one project that write different versions into the same value. A step's place is `common`, `option_a` or `option_b`, and the result can be two stacks from one base | verademo: 4 common steps, 5 only in A, 1 only in B | Possible. Saved pnpm and Yarn samples hold a step for which a later line is saved as an alternative that covers more. To be measured | 01, 06, 07 |
| 2 | A step that is one or more edits of values in files, with no command. Each edit has the file, the value, the text now or "not there", and the text after. The edits of a step are applied together, and two steps are the same only when all their edits are | A property or a managed version in a `pom.xml`; a new property; a parent's version together with a property | pnpm, for which no command is printed; a range in a `package.json`; an override that is added | 01 |
| 3 | A step that names one value and moves many packages. What it moves is stated when it was worked out, and "not known before the package manager runs" otherwise | "Its largest step moves 35 packages. None crosses a major line" | Audit forecasts the named package only | 01, 03 |
| 4 | What must be installed after a step, in a form that its planner gives. A lockfile is one form | No lockfile: a digest of the packages that the project resolves to | The lockfile check | 01, 02, 04 |
| 5 | A runtime with two facts: its line, and who publishes the build that runs. A runtime unit stands directly below the steps that need it. A unit can change the build and keep the line | Java 8 from the package of Ubuntu 20.04, past its maintenance while OpenJDK maintains line 8 | The line, for Node.js, Python and PHP. No row has a publisher: "the publisher of the build is not read" | 01, 03, 04 |
| 6 | The runtime that a target needs: a measured value, or "not verified" | The Java level that a release was built for | `basis` and `prerequisite` on a plan action | 01, 04 |
| 7 | Every count names its unit, and a repository can hold several projects that each have a plan | Packages; one plan for each module | Affected copies for npm, pnpm and Yarn; packages for PHP and Python; workspace members | 01, 02 |
| 8 | A project without an ordered plan. The record says why | Gradle; a package that Maven Central does not hold | Python with flat requirements | 01, 02, 03 |

**Row 3 on the page.** One value of a framework's parent can take many packages across a major version. The card of the
page counts them beside the major upgrade itself: "25 packages move across a version line as part of a step."

## The page

| # | The structure must hold | Java showed it as | In a shipped ecosystem today | Held by |
|---:|---|---|---|---:|
| 9 | What each part clears: after the common steps, after A, after B | "13 of 33 cleared", "25 of 33 cleared" | In no record: one plan is judged with all its steps together, and an alternative carries its own count. To be measured | 07 |
| 10 | The age of a release has three results: a young release is named, none is, or the age is not known. The page says which minimum was applied | The time on Maven Central is the upload time, so the age can be unknown | No minimum age is applied to Python and Composer | 03 |
| 11 | Libraries that get another version than they ask for: one label, the ecosystem's own fact under it, no sum across ecosystems | A misfit: 5 libraries | An unmet peer in npm, a conflict in Composer | 03 |
| 12 | Advisories that a step brings and the project does not have today | "It brings 8 advisories" | The candidate rules refuse such a release. Whether the saved record keeps them is not verified | 03, 07 |
| 13 | Whether the end of Option A leads to Option B: checked by making the plan again, or "not checked" | "A does not lead to B": a new search cleared 0 of 20 | Not measured | 03, 07 |
| 14 | "What was checked", in the words of the planner that made the plan | Each part applied and resolved again; real Maven gave the same versions | Each engine's own checks | 03 |
| 15 | Sizes in the project's own code: at stage 1 "not known at this stage", at stage 2 from the Agent's notes | 14 imports in 7 files, 10 pages, no test file, counted by hand | Audit's usage scan reads npm, pnpm and Yarn projects only | 09 |
| 16 | References by rule: the address of a release in its registry as a table of data, a support page only where the saved data names a source | Linked by hand | New for every ecosystem | 03 |

## Decisions and the run

| # | The structure must hold | Java showed it as | In a shipped ecosystem today | Held by |
|---:|---|---|---|---:|
| 17 | A forced version is shown in full, counted apart and decided by one entry of the owner's preferences. Each names the libraries that ask for the package, what each states that it accepts, and whether the version is outside it. What counts as accepted follows [D-1](../../agent/owner-decisions.md#what-a-library-accepts): an exact version is a range of one where the package manager reads it so, and the major line counts only for a preferred version without a range | "For 6 of the 8 packages that stay open a forced version would clear them" | An override is a row of today's plan, and the Agent applies it | 08 |
| 18 | A decision that a merge cannot answer is prepared as a marked pull request, with only the dependent work on it | The raise of the Java line | The raise of Node.js or PHP | 08, 12 |
| 19 | A migration above the default size, without an answer, is reported and not prepared | The move to a new major line of a framework | A step across a line with `refactor_required` | 08, 12 |
| 20 | A target that failed its trial is an input of the next plan, for every planner | The search by trial | Not built for any engine | 11 |

## How it is checked now

- **A small set of records written by hand, not one copy of the mockup.** Specification 1 has test fixtures with
  other names and other shapes than verademo's, so that the check is not made for the one sample it came from. The
  shared function must give the units and the order of each. No fixture names a build tool in a field that the shared
  code reads. The table goes from each row to the case that shows it, so that a row without a case is seen.

  | Row | The case that shows it | In record |
  |---:|---|---|
  | 1 | Both options write another version into the same value, once with common steps beside it and once without | F1, F2 |
  | 2 | One step adds a value that is not there. One step has two edits that are applied together | F1 |
  | 3 | One step names one value and moves many packages, which are listed. For another step it is not known what it moves | F2 |
  | 4 | What must be installed after a step is a digest, and no lockfile | F2 |
  | 5 | A runtime unit that raises the line stands below the option that needs it. Another unit changes the publisher of the build and keeps the line | F1, M2 |
  | 6 | The runtime that one step needs is measured. That of another step is "not verified" | F1 |
  | 7 | A repository with two projects whose counts have different units | M1 |
  | 8 | No ordered plan, with its reason | N |

  The records: **F1**, a fork with common steps. **F2**, a fork without a common step. **M1**, a migration on top of
  common steps. **M2**, a migration alone, which also shows the shape without Option A. **N**, no ordered plan.
- **Each specification names its rows.** Its acceptance criteria list the rows above that it holds, and a test for
  each. A row with real data in a shipped ecosystem is tested on that data, and not only by hand.
- **No ecosystem name in a condition of the shared code.** A reviewer checks it on every pull request of the series.
  An exception needs the [justification in the contract](../../../standards/spec-hygiene.md#justifying-a-language-specific-conditional-in-zazzles).
- **The page of a fork is drawn from a record written by hand.** The
  [measurement](../../../evaluation/audit-remediation-planner-step-0.md) found no fork made of ordinary steps in a shipped
  project while Option B is today's plan. Three of seven projects have forced versions that only Option A holds, and these
  do not count ([decision F](implementation-plan.md#what-a-e-and-f-do-together)). So specification 03 draws the fork from record F1, and the same code will draw it for a
  real project once Option A is evaluated (specification 07). Rows 9, 12 and 13 in their form with two options say
  "not known" until then.

## How Java joins later

The Java work needs no specification of this series. It supplies:

1. Plan A and plan B of a project as rows of the record, each row with its place.
2. Its answers to the questions that differ by ecosystem: whether a version leaves its line, which file and value a
   step edits, what must be installed after it, where the runtime is declared and who publishes its build, and the
   address of a release in its registry.
3. Its own checks, in its own words, for "what was checked".

If Java then needs a field, a place or a shape that the record does not have, this page was incomplete. The repair is
a change of the shared rule for every ecosystem, and not a Java case beside it.

Where the Java work stands, and what is built, is on the
[Java initiative's page](../java-dependency-audit/index.md).

## Sources

- The [proposal for the owner's page](../../../proposals/remediation-plan-for-the-owner.md), its sections "The two
  options, defined once", "What each ecosystem has today" and "What differs by ecosystem, and where it lives".
- The review of that proposal of 2026-12-27, its list of what the mockup shows and no other ecosystem can generate as
  it is. The review is kept with the session's notes and is not tracked; its rows are carried into the tables above.
- The specification [`agent/owner-decisions.md`](../../agent/owner-decisions.md), for rows 17 to 19.
- **Measured since:** rows 1 and 9 for the shipped ecosystems, in the
  [results of step 0](../../../evaluation/audit-remediation-planner-step-0.md). **Not verified:** rows 12 and 13.
