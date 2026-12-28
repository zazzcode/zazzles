# Open questions and what is not verified

**Draft · 2026-12-26.** In order of urgency. "Finding n" is in [the plan](planner-implementation-plan.md#findings).

## State on 2026-12-27

The table [below](#questions-for-the-owner) is of 2026-12-26. "Decisions" is
[How the owner answers a decision](../../agent/owner-decisions.md). "The series" is the initiative
`audit-remediation-planner`, on its branch and not merged on that day.
"Question N of the series" is in the second version of `.zazz/proposals/remediation-plan-for-the-owner.md`, on that branch, under
"Questions for the owner". The first version, which comes with #734, has other numbers.

| # | State |
|---:|---|
| 1 | **Answered: yes, as recommended.** The note at the top of the proposal (#734) records it. The level that a project states is built, in [37h](../37-java/37h-java-runtime-support.md), slice 1. The level that a step needs and the row "raise Java first" are the planner's: 38k |
| 2 | **Answered, not as recommended.** Decisions, D-1: a forced version is one outside the library's own range, and it is prepared in a marked draft |
| 3 | Open. Question 3 of the series |
| 4 | **Answered, not as recommended.** D-1: prepared, with its size, until a default size is set. The size is open |
| 5 | **Answered, as recommended, with a mark.** D-1 and D-2: prepared as a draft marked "needs your word"; the merge is the word |
| 6 | **Answered; until slice 2 of 37h not as recommended.** Where Audit suggests no line: the lowest supported line that the work needs. Where it does, from slice 2 of 37h on: the newest long-term line (37h, D-6) |
| 7 | First half **answered, as recommended: one draft** (D-1). Second half open: the cooldown card still names Option A and Option B |
| 8 | Open, for gate A |
| 9 | **Answered, not as recommended:** it was taken up, in 37h, D-3 to D-5: the vendor of the build, and OpenJDK where no vendor is known. Slice 1 has OpenJDK only |
| 10 | Open. Question 9 of the series |
| 11 | **Answered, not as recommended: no gate.** D-2: nothing waits |
| 12, 13 | Defaults of the series' proposal, unless the owner says otherwise |
| 14 | Open. It is now about the texts of the series |

**Open for the owner, and not asked below.** Nothing here decides them.

| Point | What holds until it is answered |
|---|---|
| The default size of a migration | The merged rule: a migration of any size is prepared, marked, and its size reported. For BenchmarkJava that is 2,748 files that import `javax.servlet` |
| Gradle: T6 holds it, and criterion 5 of the decisions asks for passes with Gradle | Both stand, and they disagree. Audit makes no plan for Gradle, and T6 is a draft that is not installed. The criterion is part of the merged specification |
| Which pages of 38a to 38e hold: those on `stage`, or those of draft #704 | The pages on `stage` are the merged ones. The plan was written for those of #704. Settle this before 38a starts |
| Is the plan a tracked file? (D-3) | Only that it is a draft pull request of its own |
| An early pull request for a maintained Java build (question 1 of the series) | Nothing is decided, and no slice of the plan builds it |

## Questions for the owner

| # | Question | Recommendation | What changes with each answer | Blocks |
|---:|---|---|---|---|
| 1 | **Decision 17.** Is the smallest part of the Java level in scope: the level that a project states, the level that a step needs, and a row "raise Java first"? | **Yes.** It is measured now: both migrations bring packages that need Java 17, and no step of either first part needs more than Java 8 | **Yes:** slice 38k, 22 files. **No:** every migration is a reported hold, and Option B of verademo is not built | 38d's fields, 38k |
| 2 | **Decision 16, with its meaning.** May the Agent apply a forced version without your word? And what is one: (a) a version that leaves a library with one it does not support, or (b) every version that the project sets over a parent's or a library's choice? | **Only by your word, and (a).** | **(a):** the Tomcat, Jackson and Logback steps of verademo's Option A are normal steps. **(b):** three of its five steps wait for you. **Without your word:** the framework's rule for overrides holds as it is | 38d, T1 |
| 3 | When the first part lies wholly inside the migration, as for BenchmarkJava, is it right that there are **no options:** one stack, with the migration on top, and you merge up to where you want? | **Yes.** | **Yes:** four shapes of a plan. **No:** an empty "Option A: stop here" is shown beside Option B, on the page only | 40a, T4 |
| 4 | Is Option B prepared when it is **very large**? BenchmarkJava has 2,748 files that import `javax.servlet` | **No:** a reported hold with the count, and you can ask for it. Proposed limit: 200 files, four drafts of 50. The number is a guess until step 0.2b | **Always prepare:** the Agent can spend days on a stack that nobody merges. **Another number:** one word in T4 | T4 |
| 5 | The Java raise inside Option B: does it need your word **before** the Agent prepares it, as the accepted page says, or is merging it your word, as the runtime card says? | **Merging is the word.** Otherwise an unattended run cannot build Option B | **Before:** Option B stops at the common layer until you answer. The page's text changes either way | 40b, T4 |
| 6 | To which Java? The least that works (17), or the newest line with long support? | **As for the other runtimes:** the newest supported long-term line, and the least only for a recorded reason | **17:** less change now, another raise sooner. **Newest:** more can break in the same draft | T3 |
| 7 | **Decision 19.** An older release fixes the weakness, and one under 24 hours old fixes it too and closes nothing more: one draft or two? And if the younger closes more, may it stand beside the stack without the names Option A and B? | **One draft.** And **yes** to the second | **Two:** a marked draft more for each such package. **No to the second:** the older step must leave its stack | 38l, T5 |
| 8 | Which rule for fit, and does rule 10 leave gate A? | Decide the first at the checkpoint, with both rules measured. **Yes** to the second: it is for the second delivery | **Rule 10 stays in gate A:** phase 0 grows by its rule and three projects | Gate A |
| 9 | Which publisher's dates say that a Java is past its end of life? They differ by vendor | Not in this plan. Until then the Agent reports what it finds | It decides whether a Java raise stands below the fork or in an option | T6, later work |
| 10 | Page: does stage 1 give a recommendation? | **Yes, by a fixed rule,** marked "if its trial holds" | **No:** the accepted page loses its box at stage 1 | 40b |
| 11 | Page: is the page a gate? | Only for a forced version and a hold, given question 5 | **Always:** nothing is opened before you approve the page | 40c |
| 12 | Page: is "Beside the stack: none" shown when there is no young fix? | **Yes,** as accepted | One line | 40b |
| 13 | Page: which ecosystem first? | npm beside the verademo plan by hand: npm has real plans today | — | 40b |
| 14 | Do the general texts (T4, parts of T1, T2 and T5) wait for the review of the framework's documents? | **No for drafts, yes for the merge** | **Wait:** round 0.5c runs without T4 | 39c |

Decision 18 is answered by the measurement: 13 of 14, far above the proposed half. The target rule stays. No answer is needed.
Decisions 6 and 9 of the proposal are taken as recommended; they are needed for 38n and 39b.

## Not verified

| Claim in the plan or the texts | How to check it |
|---|---|
| The common layer builds and passes when it stands alone. Checked is only that Audit's resolver gives the same packages, for three projects | Step 0.2b |
| A new search on the common layer finds the same two options. Checked on verademo only, with live data of one day | Corpus, step 0.5 |
| Option B of any sample compiles after its code changes, and how large they are | Step 0.2b, then gate B |
| Every size in counted files | A trial diff before each specification |
| The bounds of 100 MB for archives and 8 MB for a saved search | Corpus |
| That the highest class level in an archive marks no step wrongly. A few archives hold a few newer classes | Count marked steps that build all the same, step 0.5b |
| Other packages publish `.module` as often as those of the samples | Corpus |
| A `runtime-prerequisite` row can exist without a support schedule | Read the digest and the schema for 38d |
| The reduced advisory in the candidate inputs keeps the severity | Read `reduceAdvisory` for 40b |
| Maven has no setting for a minimum age. A search found none; its own reference was not read | Maven's settings reference |
| Dependabot and the `versions` plugin do not plan against a resolved graph. Not read | Step 0.1 |
| OpenRewrite's terms, and whether a recipe for Spring Boot 4 exists. The page was read through a summary | Read the license and the recipe list, if anybody wants to use it |
| WebGoat's XStream failure can be repaired by allowing the class by name | Round 0.5c |
| `./mvnw` in a container without a network; builds on Java 8 or 17. Only an image with Java 25 is on the machine | A trial; another image needs the owner's word |
| verademo starts in a container without a network. It needs a database | Round 0.5c |
| The usage scan of the other ecosystems, and whether it has a place for Java | Not read for this plan |

## Measured for this plan

All in `<container>/_test-findings/audit-38-plan-measurements/`. The project files came from the measurement's copies and the saved plans. Only public package names went to
Maven Central and OSV. No Maven or Gradle ran.

| File | Shows |
|---|---|
| `common-layer.txt`, `compose.go.txt` | The common steps alone, and both options on top, for three projects |
| `verademo-with-common-plan.md` | A live search on verademo with the common steps: 150 trials, 1,702 documents, 113 seconds |
| `java-levels-of-plans.txt`, `lvl.py` | The highest class level of every package that the two plans write or move |
| `archive-sizes.txt`, `sizes.py` | Their size, and how many publish a level beside the POM |
| `class-levels-of-m2.txt`, `cls.py` | Levels inside the 965 archives of the first measurement's repository |
| `insp2.py` | Prints the steps of the saved plans |
