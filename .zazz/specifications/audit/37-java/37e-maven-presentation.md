# Audit 37e — Reports and guides say what Audit does for Maven, and what it does not yet

[Plan](README.md) · **Branch:** `audit-37e-maven-presentation`, on [`audit-37f-supplied-inventory`](37f-supplied-inventory.md).
**Size:** about 60 counted files, above the warning at 50 and below the cap. **Evaluator change:** none.

## 0. Capability

A reader of `report.html`, `summary.md` or `digest.md` of a Maven or Gradle project sees where the packages come from:
resolved by Audit from `pom.xml`, or from an inventory that the build wrote. When Audit could not get a package, or cannot read
the build files, the reader learns that the build can write an inventory and which option takes it. The line stands where a lockfile's name stands
for other ecosystems. Each limit is worded, and a clean result names what was not checked. A package without a fix target has
the reason beside it. A failed project shows its whole reason. No report gives a wrong reason for a part that Audit does not
have for such a project, or names a flag that adds nothing for it. The reports count the fix targets that leave advisories open. The guides name Maven and Gradle.

**Why we need this.** After 37d and 37f a report of such a project said `copies not computed (no companion)`, "Request candidate
evaluation with `--remediation-facts`", "could not be read from a lockfile" and "no installed package is proven public". None of
these is the reason. The header had no word for the source, a clean result dropped the limits, "No exact upgrade target" gave no
reason, and a long reason of a failed project was cut at 300 characters.

## 1. Required reading

- [Plan](README.md) and its [rules](README.md#rules-for-the-implementing-session).
- [37d](37d-maven-findings.md) and [37f](37f-supplied-inventory.md), section 4: the limits and their texts. [37a](37a-ecosystem-table.md), section 3:
  the places that say nothing.
- [Audit HTML reports](../20-html-report/README.md) and
  [Audit reports say what is open](../26-report-open-findings.md): the wording rules that this slice keeps.
- The standards that [`index.yaml`](../../../standards/index.yaml) matches for `docs/` and for report text.
- Code to trace: the header line of a project in `audit/internal/digest/markdown.go`, where `lockfile` and its
  digest are printed; `NotChecked` in `audit/internal/model/coverage_limits.go`; and `projectState` in
  `audit/internal/digest/build.go`, which gives a project without copies its state and reason.

## 2. Invariants

- No number, status or finding changes. This slice changes words.
- Every report of npm, pnpm, Yarn, Python and PHP keeps its bytes.
- No new value enters a closed list of reasons or states.
- The saved data stays: a reason or state in `findings.json` keeps its value, and only its words in a report differ.
- A text for Maven names what the reader can do today. Where they can do nothing, it says that the part is not
  built yet, without a date.

## 3. Scope

Paths are under `audit/` unless they start with `docs/`.

| Area | Files | Change |
|---|---|---|
| Where the packages come from | `internal/digest/source.go`, `header.go`, `input.go`, `markdown.go`, `sections.go`, `cli/digest_output.go`, `internal/report/report.html`, `decisions.go` | The source line in the run conditions of all three files and in the project's block of the page |
| What the reader can do | `internal/model/ecosystems.go`, `internal/digest/source.go`, `outcome.go`, `internal/parse/mavenproject/resolve.go` | Two cells of the ecosystem table: the option that takes an inventory, and what Audit does not read without one. The sentence with the option |
| Scope of the build | `internal/parse/maveninv/maveninv.go`, `internal/report/advisories.go` | The word `provided` or `system` beside the scope of a package |
| Limits | `internal/model/inventory_limits.go`, `coverage_limits.go` | One table of the kinds, with the words of the limit and the words of the gap. `NotChecked` reads it |
| Wrong reasons | `internal/model/support_text.go`, `internal/digest/support.go`, `publisher.go`, `outcome.go`, `cli/publisher_advisories.go`, `internal/report/results.html`, `not_built.go`, `publisher.go`, `runtimes.go`, `evidence.go`, `markup.go` | The texts for support dates, publishers, archives, lifecycle, copies and recommendations say "not yet" for these ecosystems |
| Fix reasons and failures | `internal/report/html.go`, `advisories.go`, `summary.go`, `internal/digest/outcome.go` | Why a package has no fix target; the whole reason of a failed project |
| Queries | `internal/digest/copystate.go`, `cli/query_bundle.go`, `query_copies.go`, `query_release.go`, `query_views.go` | `audit query summary` names the projects that its totals leave out. The queries for copies give the true reason |
| Guides | `docs/audit/guides/recommendations.md`, `maintenance.md`, `ci.md`, `results.md`, `query.md`, `findings-schema.md`, `advisory-sources.md`, `reference/commands.md`, `compare.md`, `records.md`, `reference/rules/ecosystems.md`, `evidence.md`, `guides/troubleshooting.md`, `docs/README.md`, the root `README.md` | What holds for Maven and Gradle, what each limit means and what the reader can do |
| Goldens | `testdata/maven/golden/` | Digest, summary and report of the probe run and of a run with a supplied inventory |

**Out of scope:** building any part that the texts name as missing, a new plan state, a published sample under
`docs/samples/`, mockups, and the Agent.

## 4. Decisions

- **A report states a conclusion about a Java project only when one function computed it from that project's saved facts. The report prints it
  and decides nothing.** Why: three reviews found a wrong form of one sentence, and each time the report code had worded a conclusion that nothing computed.
  - For a package: `FactsOf` in `audit/internal/parse/maveninv`. It counts the open advisories by case and gives at most one later release.
  - For a project: `StateOf` in `audit/internal/digest`. It gives the status, whether a package was saved, and what kept packages from Audit.
    The reports and `audit query` word it, and the way out follows from it.
- **At most one later release is named: the newest one of the lowest major line whose newest one is outside every range of the listed advisories.** The
  releases are in the saved list, may follow the installed version and are above the target (above the installed version without one). The listed
  advisories are those that OSV gave for the installed version. The lines are read from the lowest upward. When no line has such a release, the page names none and says why.
  - Why not the lowest release outside every range: it can lie in a gap of its line, as `spring-core` 6.0.0 does before 6.1.0 to 6.1.21.
  - Why not the lowest release from which on the line is outside: it is the oldest one that the old advisories allow, and newer advisories sit there. In 13 runs
    a known advisory held it for 15 of 85 packages, and the newest release of the same line for 1 of 85. Both rules name a release for the same packages.
  - Why not the newest release of the whole list: it skips lines that still get fixes. For `tomcat-embed-core` 8.5.50 that is the 11 line, where the newest release of the 9 line is outside too.
  - Why every advisory: a release tested only against the unresolved ones could bring back what the target cleared.
  - Why no release with the fewest open: in the reviewed runs 57 packages have a named release and 31 have none. For those another version would not
    help: 15 have no later stable release, 6 have only releases of another kind outside, 6 have a range without an end, and for 4 every later release is affected.
- **The page claims only what was compared.** The sentence speaks of the advisories listed for the installed version. One note above the table, and one above the list
  of packages without a fix, says that a later version can have advisories of its own, which the audit did not ask for, and to audit again. Asking OSV about the
  named release is the work of the plan (Audit 38).
- **Without `raw/`** there is no release list, so the page names no release and says why.
- **No new state.** Such a project keeps the state and the reason that it has in the data. The reports word it as "not built yet
  for Maven". Why: `no companion` speaks of a file that such a project never gets, and a new state would change saved data.
- **The table decides who gets these words:** a row of the [ecosystem table](37a-ecosystem-table.md) with an inventory, or with the
  cell that says what Audit does not read without one (`jvm`, shown as Gradle). `NeedsInventory` answers both. No text asks for a name.
- **The source line is decided by the evidence, not by the ecosystem's name:** the saved inventory and its level.
  `resolved` names the first module's file and counts the other modules; an inventory with a supplied file names that file and
  its digest; another level is named by its word. Without `raw/`, the line has the digest of the inventory only.
- **One table of limit kinds.** Its order is the order of importance: `packages_without_version`,
  `registry_declarations_not_read`, `profiles_not_active`, `registry_profiles_not_judged`, `java_level_unknown`,
  `profile_conditions_not_read`, `modules_not_read`, `files_not_read`, `registry_not_asked_for_own_name`, `repositories_not_contacted`,
  `components_not_maven`, `supplied`. A row has the words of its gap, or says why it is none: `registry_documents_not_read`,
  `relocated`, `provided`, `paths_unknown`, `fixes_not_provided`, `fixes_not_named`, `targets_not_audited`, `java_level`,
  `scope_from_mark`. `scope_not_split` is a gap of a development audit only, and `declarations_not_read` fails the project.
- **An option is named only where it does something.** The rule for publishers, archives, lifecycle, recommendations, the order of a plan and
  the unit "affected copy": when no other project of the run than those that need an inventory has an audit tool in the table, the text gives
  the state of Audit. When another one has, the option stays and a sentence for these ecosystems follows. A run without such a
  project keeps its bytes, also a Python run, which has the same legend. Excluded projects do not count. One function, `InventoryEcosystems`,
  decides this for every text.
- **The way out is decided by what the run saved, not by the ecosystem alone.** A row of the table that has no inventory but an option for one
  (`jvm`): always. A project with a saved inventory of Audit's own: when Maven Central does not hold a package of it (`missing`; the run cannot tell a wrong name from a private package, so the text says first to check the name and the version), or when it has the limit
  `repositories_not_contacted`. A failed project without an inventory: when its reason has the resolver's sentence on documents that
  Maven Central does not hold, which `mavenproject.NamesNotHeld` recognizes. The run saves no class for that case. Without `raw/` only the
  table and that sentence decide.
- **A declaration that could not be read is corrected in its file.** The class is the saved limit `declarations_not_read`. The run does not
  save whether the cause is a misspelt element, a missing version or an unset property, and the report does not guess it from the words.
  So one sentence holds for all: correct the file, and use an inventory only when the build sets the value on its command line, in `settings.xml` or in `.mvn/maven.config`.
- **What an unresolved advisory still names** comes from its saved ranges: no end, a last affected version, which the page gives, a fixed version for a
  later range of versions only, ranges that leave the target out, or no range that can be read.
- **The counts say "not shown to be cleared by the target".** A target can lie outside every range of an advisory that stays unresolved, when the
  record lists versions that its ranges do not hold. 37d decides that, and these words hold either way.
- **The mark `provided`** comes from the saved inventory when a report is written, so a replay shows the same mark. `findings.json` has no new field.
  Without `raw/` the page says that it marks no scope.
- **A kind of limit without words** gives a text that names it as such. The test helper that runs `audit` fails when a run writes that text.
- **A whole reason.** The bound for these projects is 2,000 characters and not 300. Why: the reason names up to five packages, and the
  reader needs each name to supply what is missing.
- **No mockup round.** Why: no element is new; a line of text stands where another stands for a lockfile.

## 5. Acceptance criteria

1. The three files of the probe run and of a run with a supplied inventory say where the packages come from, with the same
   words. `TestMavenReportsNameTheSource` in `audit/cli`.
2. Each kind of limit that the code writes has words, and is a gap or says why it is none. A new kind without a row fails.
   `TestMavenLimitTexts` and `TestInventoryLimitKindsAreWorded` in `audit/internal/model`; `TestCleanMavenReportsNameTheGaps`.
3. No file gives a wrong reason or names a flag that does nothing, without a flag and when every such flag is set.
   `TestMavenReportsGiveNoWrongReason`; `TestOptionsThatDoNothing` in `audit/internal/digest`; `TestRecommendationAdvice` in `audit/internal/report`; `TestPublishersOfInventoryNotAsked`
   and `TestInventoryProjectBesideOthers` in `audit/internal/digest`.
4. `audit query copy`, `why` and `release` exit 3 with `copies_not_computed` and say that Audit does not count copies for the ecosystem yet.
   `deps` and `residual` print no line for such a project and exit 0, and a note on stderr says why, also beside the lines of other projects.
   In a mixed run `copy` and `why` give `copies_not_computed` for a package that only such an inventory names. `TestQueryNamesTheProjectsWithoutCopies`. `audit query summary` names each project that its totals
   leave out, also one that failed or was not read. No query sends the reader to packages that the run did not save. `audit compare` of two runs in which a package has another version, once higher and once lower, calls no record cleared, left
   or new. `TestMavenQueryAndCompareDecideNothing`.
5. A project of a made-up ecosystem that has an inventory gets the source line with its own name.
   `TestSourceLineComesFromTheEvidence` in `audit/internal/digest`.
6. The goldens of the existing ecosystems pass without `-update`. New goldens are only under `audit/testdata/maven/`.
   `TestMavenReportsGolden`.
7. Each guide of section 3 names Maven and Gradle, and the documentation tests pass.
8. The pull request shows `report.html` of the probe run, light and dark, as the review of a report change asks.
9. A package without a fix target has the reason in the table and in the list. The reason tells the cases of its advisories apart: `TestFactsOf` in
   `audit/internal/parse/maveninv`. `TestFixReason` in `audit/internal/report` checks the printing. `TestMavenReportsSayWhyThereIsNoFix`.
10. The reason of a failed project is whole in the three files: a `pom.xml` that is no XML, packages that Maven Central does not hold,
    a parent that it does not hold, and no version in a range. `TestMavenReportsShowTheWholeReason`.
11. A project for which the run saved that a package or a parent is not on Maven Central, or that a repository was not contacted, and a
    Gradle project without an inventory, name the option with their directory. A project with a declaration that could not be read says to
    correct the file. A failed project is not called resolved, nor its
    copies "not built yet". `TestFailedInventoryProject` in `audit/internal/digest`; `TestUnsupportedProjectsUnchanged`.
12. The three files count the fix targets and what they leave open, and the page says beside each target why.
    `TestFixTargetsLeaveAdvisoriesOpen`; `TestFixReason`.
13. A vulnerable package that the server supplies has the word of the build beside its scope, also after a replay. The run
    conditions name the file with the names behind the limits, and the page has no backtick.
    `TestMavenReportsNameTheScopeAndTheTargets`; `TestProvided` in `audit/internal/parse/maveninv`. Without `raw/` the page says that it
    has no marks. `TestReportWithoutRawFiles`.
14. The reports of a run with only a Gradle project without an inventory name no option that does nothing, no lockfile and no plan.
    `TestUnreadGradleReports`.
15. Over every project of saved runs with each shape of ranges and releases, of projects that failed, of a run with several projects, of one with every option and of a page without `raw/`:
    a release that a page names is the newest one of its major line in the saved list that may follow the installed version. It is above the target and outside every range of
    the advisories of its row, and no lower major line above the target has such a newest release. A page that names none gives the true reason. The note on what was
    compared stands once above the packages of a project. No text points to packages that were not saved or are not vulnerable, names an option that does nothing or has a limit without words.
    `TestJavaReportsKeepTheirProperties` in `audit/cli`; `TestStateOf` in `audit/internal/digest`.

## 6. Test strategy

- The probe run of 37d and the Gradle inventory of 37f are the fixtures. Their reports are new goldens.
- Criterion 5 keeps the rule general: it fails when the line is tied to the name `maven`.
- Not tested: the guides' prose beyond the documentation tests.

## 7. Execution sequence

**First failing test:** `TestMavenReportsNameTheSource`.

1. The source line, in the digest, then the summary, then the report.
2. The coverage texts.
3. The wrong reasons.
4. Queries and comparison.
5. The goldens, made once for `testdata/maven/` only.
6. The guides.

## 8. Halt conditions

- A report of an existing ecosystem would change.
- A wrong reason can only be avoided with a new value in a closed list.
- A guide would have to describe behavior that 37d and 37f did not build.

## 9. Definition of done

- [ ] Criteria 1 to 15 pass, and the gates of the [plan](README.md#rules-for-the-implementing-session).
- [ ] The review passes have ended with no finding that needs a change.

## 10. Implementation and review change log

- **2026-12-26, with the build.** The code had moved on since this page was written, so the page follows it. The base is 37f, so Gradle
  and the level `built` are covered. The kinds of limits are those of today; `modules_not_read` and the kinds of 37f are new in the list.
  The reason `no companion` replaced `unsupported: ecosystem` in 37d, and no reader understands it, so it is worded; the saved
  value stays. Wrong reasons are corrected where a report words them and not by leaving the project out, because that would
  change `findings.json`. Criteria 9 and 10 are new: fix reasons and whole failure reasons, from the reviews and from reading the
  reports of four samples. `rules.md` already named Maven and did not change.
- **2026-12-26, merge of 37f.** The table has the kind `files_not_read`: a parent or a module that Audit could not read, for example because of a link.
- **2026-12-26, review pass 1: 5 rocks, 6 pebbles, 5 sand.** Fixed:
  - Rock 1: the texts on publishers, archives and lifecycle name no option for these projects, in every run. The test asserted the wrong text.
  - Rock 2: a Gradle directory without an inventory says that Audit does not read Gradle build files, and names `--java-inventory`. The saved
    reason stays.
  - Rock 3: a missing package or parent and a repository that was not contacted name the same way out, also in the troubleshooting guide.
  - Rock 4: the reports count the targets that leave advisories open, and the page gives the reason beside each.
  - Rock 5: the mark `provided`, and the place of the names behind the limits.
  - Pebble 6: no order of a plan, no empty "Actions" and another unit where nothing is counted.
  - Pebble 7: the note on publishers, the candidate coverage, the two zero counts and the word on `missing_input`.
  - Pebble 8: the kind of a release is explained beside the package. A successor is not named: the run knows one only from the limit `relocated`,
    and `log4j:log4j` has none.
  - Pebbles 9 to 11: two sentences of the rules page; a kind without words is visible and fails the tests; the queries give the reason.
  - Sand 12, 13, 14 and 16: code on the page, the source of a failed project, the console and the page that pointed to itself.
  - Sand 15, the raw `null` in the run evidence, stays: the Python reports have it too, and they keep their bytes.
- **2026-12-26, review pass 2: 2 rocks, 6 pebbles, 5 sand.** Fixed, except pebble 5 and sand 10 and 12:
  - Rock 1: "names no fixed version for this version" was said of advisories that name a fix for a later line. The reasons and the limit
    `fixes_not_named` tell the cases apart, and the page gives the first fixed version of the later lines. No count changed.
  - Rock 2: a project that Audit reads only from an inventory gets the words of an inventory project in every text and query, also
    without the inventory. A run with only a Gradle project has a test of its whole reports.
  - Pebble 3: the way out stands only where a build can supply what is missing. A declaration that could not be read has another sentence.
  - Pebble 4: the reason names the kind of a release in its first sentence, and the case of a plain number and `-jre`.
  - Pebble 5: the words hold either way. The cause is in 37d: `rangesDescribe` in `audit/internal/parse/osvscanner/ranges.go` gives an advisory no
    tool range when its record lists a version outside its ranges (`9.0.0.M1` before `9.0.0-M11`), and `settleLastAffected` then never settles it.
  - Pebble 6: the queries for copies name the projects that are not in the answer of a mixed run.
  - Pebble 7: a page without `raw/` says that it marks no scope, and its line of limits has no backtick.
  - Pebble 8: excluded projects count in no condition. The comparison of saved runs found one more place, the candidate coverage of an excluded
    project with `--remediation-facts`; it keeps the saved words. `TestCoverageOfExcludedProjects`.
  - Sand 9, 11 and 13: the format of the inventory, "each vulnerable package", and Gradle in the sentences of a mixed run.
  - Sand 10 and 12 stay: two codes of the data, and `lombok`, whose scope `provided` is the build's own word.
- **2026-12-26, review pass 3: 1 rock, 4 pebbles, 5 sand.** It found the third wrong form of the sentence on unresolved advisories, so the approach changed
  and the words were not repaired: the first two decisions of section 4 are new, and criterion 15 checks properties and not strings.
  - Rock 1: the page listed the first fixed version of each advisory and said that a move to such a version can clear them. 36 of 61 listed versions left
    some open. The list and the promise are gone; `FactsOf` gives one tested release or none.
  - Pebble 2: a last affected version and a range without an end are two cases, and the page gives the version.
  - Pebbles 3 and 4, sand 6: `StateOf` decides what the queries, the totals and the line on names behind the limits say of a project that failed or was not read.
  - Pebble 5: the reader checks the name and the version first, then lets the build write an inventory.
  - Sand 7 and 8: the sentence on kinds stands only where the kind is the cause; the two files that also set a property are named.
  - Sand 9: the note that a fix is a fix target names only an ecosystem with a vulnerable package in the run. `TestFixTargetNoteNeedsRecords`.
  - Sand 10: `copy` and `why` give the plain `unknown_id` for a name that no saved Java inventory holds.
- **2026-12-26, after pass 3: the named release leaves the gaps.** The first form of the rule named the lowest release outside every range, and the second the first release of the
  clean end of the whole list. The third form named the lowest release that begins the clean end of its own major line. Each form named a release for the same 57 packages of the reviewed runs.
- **2026-12-26, review pass 4: 1 rock, 2 pebbles, 3 sand.**
  - Rock 1: the page said that no known advisory holds the named release, but only the advisories of the installed version were compared. The sentence now claims
    that and no more, the note says what was not asked, and the rule names the newest release of the line and not the lowest.
  - Pebble 2: a later range of an advisory is no longer called a line, on the page, in the limit `fixes_not_named` and in the guide.
  - Sand 4: the notes stand once above the table and once above the list, not in each row.
  - Sand 6: the queries for copies say when no vulnerable package was found.
  - Sand 5 stays: the property test uses the product's own rule for which release may follow. The test now recomputes the reason for "no release" and reads every project of a run.
