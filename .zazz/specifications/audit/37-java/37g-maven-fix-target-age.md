# Audit 37g — The age of a Java fix target

[Plan](README.md) · **Branch:** `audit-java-fix-target-age`, on `stage`.
**Size:** 54 counted files, fixtures and three schema mirrors. **Evaluator change:** none. No model is called.

## 0. Capability

The fix target of a Maven or Gradle project is never a release younger than the minimum release age without a word.
The report takes the older release that also clears. It names the young one with its publish time, the time from which
it can be installed, and what it clears. Where only a young release clears, the report says so and names it.
Where the age is not known, it says that.

**Why we need this.** Today the target is the lowest release of the list that clears, from versions alone. A Java report
can name a release that is an hour old, without a word. npm, pnpm and Yarn have had a floor of 24 hours since
[Audit 12](../12-npm-release-age-settings.md). A release of the last hours can be harmful and nobody has noticed yet. But the
fix for a weakness that attackers already use can be that release, so it is named and never dropped
([the framework's rule](../../../../agent/assets/remediate/references/cooldown.md)).

## 1. Required reading

- [Plan](README.md): D-5 (the one host) and D-7 (what a saved run holds). [37c](37c-saved-inventory.md), section 4.
- [Release age](../../../../docs/audit/reference/rules/candidates.md#release-age) and
  [Maven fix targets](../../../../docs/audit/reference/rules/ecosystems.md#maven-fix-targets).
- `ReleaseAgePolicy.Check` in `audit/internal/facts/release_age.go`; `publishedFix` in
  `audit/internal/parse/maveninv/maveninv.go`; `runInventory` in `audit/cli/maven.go`.

## 2. What Maven Central says about time

Measured on 2026-12-26 against `repo.maven.apache.org`, with public coordinates only.

| Time | Finding |
|---|---|
| `Last-Modified` of a release's POM | **Not the publish time.** It is the time of the upload, and many publishers stage a release and vote on it for days. `activemq-client` 6.4.1: POM of 20 December, listed on 25 December. In 324 releases of 33 packages, 81 POMs were 1 to 60 days older than the release's folder. Among them the last ten in the lists of Tomcat, Log4j, Struts, Commons IO, Commons Lang, CXF and ActiveMQ. Read as an age, it calls a release that is an hour old "five days old" |
| `Last-Modified` of the release's folder page, such as `.../6.4.1/` | **At or after the publish time.** There for 324 of 324, never before the POM. For a release that is not staged it is mostly minutes, and up to about two hours, after the POM. Central wrote the pages of many old releases again in October 2023, so an old release can look younger than it is, never older |
| `lastUpdated` in `maven-metadata.xml` | At or after the newest POM in 51 of 53 packages. The other two, `dom4j` and `commons-httpclient`, have none |
| `Last-Modified` of `maven-metadata.xml` | There for 53 of 53. In every package whose list changed since 2024 it is `lastUpdated` or up to 24 seconds later. Older lists differ: `mysql-connector-java` four days earlier, `opensaml` eight years later, and `dom4j` has a POM five months younger than its list, of 2006. No folder was written more than 24 hours after the list, apart from the pages of October 2023 |

## 3. The five questions

1. **Which pattern?** A tool recommends a release that is too new to be trusted.
2. **Which rule, and three cases?** The target is chosen among the releases that are not too young; the young one that would have been
   the target is named beside it. Cases: an older release clears too; only the young one clears; the time is not known.
3. **Every language?** The policy, its words and its list in the digest are the shared ones. Two things are Java's own. One is reading the time
   (section 2): npm's registry sends a time for each release, Maven Central has none in its list. The other is a rule: a release of
   unknown age stays the target and is marked, while npm, pnpm and Yarn do not accept it. The owner decided on 2026-12-27 to keep this difference (section 8).
   Python and Composer keep no floor; that is not changed here.
4. **The simplest version?** One time for each package, that of its list. It would leave out which release is young when the list
   changed in the last day, so that the older fix could not be chosen.
5. **How does it fail, and who sees it?** A time that cannot be read is "not known" and stands in the report. A folder page that Central
   writes again makes a release look too young for as long as the minimum; the report still names it, with both times.

## 4. Decisions

- **Two facts about time.** Each is a time at or after the publication. (a) The list's time: every release in the list was
  published before it, so when it is older than the minimum, no release of the package is young and nothing else is asked. It
  comes with the document that the run reads anyway. (b) The time of a release's folder page, read only when (a) is younger or not known.
  Why not `lastUpdated`: it says the same, two of 53 packages lack it, and it needs a second reader.
- **The choice, one rule: a release that is too young does not change the answer among the others.** Every answer of `publishedFix`
  rests on a few releases, and without any other release it is the same: on the target, or, without one, on the lowest release that clears each
  deciding advisory. While the answer rests on a release that is too young, that release is taken out and the question is asked again. Why not the target alone: a young
  release can make a second advisory decide that no older release clears together with the first, and so take away an old target.
- **What is kept.** `fix.too_new` lists each release that was taken out and clears an advisory that none before it in the list clears. "Clears" is here the test by which
  the answer rests on a release: the advisory names a fixed version for the installed one, and no range of it holds the release. So the first release that is taken out is always listed.
  `fix.unresolved` asks for more: when another range that holds the installed version ends in a last affected version, the whole record does not confirm the fix, and the advisory stays
  unresolved also for a target outside its ranges. The texts then do not say that the target leaves it open. Two releases can each clear
  another advisory, so one entry would lose the second. An older release that clears only a part of the
  advisories becomes the target with the rest unresolved: the framework's Option A beside its Option B.
- **Which releases are asked.** Those that the answer rests on, one after the other. **Bound:** ten
  releases for a package, over all its installed versions. At the bound the next time is "not known", and the report says that. A package without a recent change costs no request.
- **A read that fails** does not fail the project: the findings are complete without it. The time is "not known", and the run asks for no other release after it.
  One read has 30 seconds, with every retry and every wait that the server asks for. So a registry that does not answer costs a run 30 seconds. One that answers slowly costs at most
  30 seconds for each release asked. The reads of the required documents do not change.
- **"No target" while an age is unknown.** A release of unknown age stays in the question. When no release clears all deciding advisories and that rests on a release
  of unknown age, there is no target and `age_reason` says so: were that release too young, an older one could be the target. Without `age_reason`, "no target" holds whatever the other releases are.
- **An unknown age** keeps the target and marks it `release_age_unknown`. Why not take it away: a registry hiccup would then
  remove the fixes of a report.
- **The minimum** is `--min-release-age`, 24 hours by default, also without `--remediation-facts`, because the target of a Java project does not
  need them. `0` turns the check off: no time is read and the report says nothing about age, as for npm. Maven and Gradle have no setting for a minimum age that the author knows of;
  this was not checked against their documentation.
- **What is saved.** The inventory gets `releases_at`, the saved assessment time of the run, and in `releases[]` the list's `changed` and
  `published[]` with the times that were asked. The run record gets `min_release_age` when the run has a Maven or Gradle project, whatever its outcome. Age is measured
  against `releases_at`, because `audit ingest --raw` gives the bundle a new `generated_at`.
  An inventory without `releases_at` is of an earlier build: no age was asked, and its reports keep their bytes.
- **The run's own minimum decides,** also after `audit enrich` with another one: the times were read for it.
- **A supplied inventory needs no field.** The release lists come from the run and not from the supplied file, so the times do too, for Gradle as for Maven.
- **Findings.** Each entry of `fix.too_new` has `target`, `change`, `published`, `installable_at` and `clears`; `fix.age_reason` is `release_age_unknown`.
  A target without either was old enough when `options.min_release_age` is above zero.
- **Reports.** One text for the page and the digest. The digest has the list "Fixes too new to install" and one of fix targets of
  unknown age; `summary.md` prints the digest's conditions, which state the minimum in the words of the npm projects. The texts give the size of both steps, so that a reader can choose
  to wait a day for the smaller one. A new limit counts the packages without a target for which a young release clears at least one advisory.
- **What no release clears** is said from the saved release list and the ranges of the advisories, never from `fix.too_new`: that list does not hold every
  young release, and it says nothing of the old ones. So the page says "no later stable release clears all such advisories", or "cleared by no later stable
  release" of one advisory, only when no listed release does, young or old, and with the same words as without a young release. Without `raw/` there is no list. Beside a
  young release the page then says only how many open advisories name a fixed version.
- **The "later release"** that the page can name for advisories that stay open is no target. Its age is not asked. The page
  says what the saved times tell: nothing for one that is old enough, that it is too young, or that its age is not known.
- **`audit compare`** reads the minimum where it decides: for a project with an inventory as that project's release-age policy, from the options of the run itself, and for the
  recommendations as `min_release_age`, as before. So an `enrich` step without a minimum is no change of the policy of a Java project. A project without a
  vulnerable package saves no time, and one that failed early saves no inventory. The minimum of the run holds for both all the same: else a project that was repaired would show a changed policy. Why not save
  `releases_at` for it: that changes the saved inventory of every clean run. Releases without `releases_at` are of an earlier build, and such a project has no minimum.
- **The SBOM** holds no fix and does not change.

## 5. Scope

| Area | Files under `audit/` | Change |
|---|---|---|
| Time | `internal/parse/maven/releases.go` | The paths of the list and of a release's folder; the comment that called the POM's time the time of the release |
| Policy | `internal/facts/release_age.go`, `cli/runtime_notes.go`, `cli/recommendation_report.go` | `InstallableAt` moves to the policy, for both callers |
| Inventory | `internal/inventory/inventory.go`, its schema and mirror | The three fields |
| Choice | `internal/parse/maveninv/age.go` (new), `maveninv.go` | The loop, for the capture and for the replay |
| Run | `cli/maven.go`, `cli/run.go`, `cli/run_record.go`, `cli/enrich.go`, `internal/model/run_record.go` | The capture and the saved minimum |
| Findings | `internal/model/findings.go`, `fix_age.go` (new), `inventory_limits.go`, `internal/report/json.go`, the schemas of the findings and the run, and mirrors | The fields, their words, the limit |
| Reports | `internal/report/not_built.go`, `report.html`, `internal/digest/source.go`, `header.go`, `cli/digest_output.go`, `cli/runtime_notes.go`, `internal/model/release_age.go` | The texts |
| Comparison | `cli/compare.go` | The minimum of a Java project |
| Guides | `docs/audit/`: `rules.md`, `reference/rules/candidates.md`, `reference/rules/reasons.md`, `reference/rules/ecosystems.md`, `reference/manifest.md`, `reference/commands.md`, `reference/compare.md`, `findings-schema.md`, `guides/recommendations.md`, `how-it-works.md` | What a reader needs |

**Golden files.** The saved minimum and the times change the evidence, so these are written again, and nothing else in them changes
than the digest of the inventory, the times, the line "24h0m0s" where the page said "Unrecorded", and the release-age condition of the project:

- `audit/testdata/maven/golden/`: the digest, the summary and the page of `probe` and of `supplied`;
- the saved runs that the Agent's tests read, `agent/internal/intake/testdata/maven-{probe,parents,projects}-run/`.

**Out of scope:** the age of packages that a target brings in; a floor for Python and Composer; the planner; the plan
[38c](../38-java-remediation/38c-maven-release-facts.md), whose decision D-20 takes the POM's time for the age of a release: section 2 shows that it
does not hold, and the planner needs the rule of this page; every text under `agent/assets/`.

## 6. Acceptance criteria

Tests are in `audit/cli` unless a package is named. Times come from a stub of the registry; the clock of the run is the tests' fixed one.

| # | Criterion | Proof |
|---|---|---|
| 1 | The lowest clearing release is young and a higher one is old: the older one is the target, and the young one is named with its three facts in `findings.json`, the page, the digest and the summary | `TestMavenFixTooYoung`; `TestAgedFix` in `internal/parse/maveninv` |
| 2 | Only a young release clears: no target; the page, the digest, the summary and a limit say so and name it. No text says that no release clears. This holds too when the records of one advisory end in a fixed and in a last affected version | the same two, `TestAgedFixOfTwoRecords`, `TestMavenYoungReleaseOfTwoRecords` |
| 3 | An older release clears a part: it is the target, the rest is unresolved, and the text says what only the young one clears | `TestAgedFix`, `TestMavenFixTooYoung` |
| 4 | An unknown time marks the target, also when the read fails; the project stays `audited` | `TestMavenFixTooYoung`, `TestAgedFix` |
| 5 | A list older than the minimum: no request for a release | `TestMavenOldListAsksNoTime` |
| 6 | At most ten times are read for a package, and the report then says "not known" | `TestReadTimesBound`, `TestReadTimesOfTwoVersions` in `internal/parse/maveninv` |
| 7 | A replay, and a replay of the replay, give equal findings and reports without network | `TestMavenFixAgeReplay` |
| 8 | `--min-release-age` applies without remediation facts and is recorded; `0` reads no time and says nothing | `TestMavenMinReleaseAge` |
| 9 | A Gradle project with a supplied inventory follows the same rule | `TestGradleFixTooYoung` |
| 10 | An inventory without `releases_at` gives the findings that it gave before | the golden and replay tests, unchanged |
| 11 | The saved inventory refuses times that are not in one form, not sorted, or of a release that is not listed | `TestReleaseTimes` in `internal/inventory` |
| 12 | The reason beside a package says that no release clears only when no listed release does, young or old, and never "clears" of a release inside the ranges, on random ranges, releases and ages. "The other advisories" are none that the text before speaks of. The text stays short | `TestFixTextIsTrue`, `TestFixReasonBesideYoungRelease` in `internal/report`, `TestTooNewRowsAreBounded` in `internal/model`, `TestMavenYoungReleaseBesideConflict`, `TestMavenNextReleaseAge` |
| 13 | A release that is too young does not change the answer among the others, on random ranges that overlap and end in both ways; one that would be the target is named; the times that were read are enough to give it again | `TestYoungReleasesChangeNothing` in `internal/parse/maveninv`, `TestMavenYoungReleaseTakesNoTarget` |
| 14 | An `enrich` step changes no target of a Java project. A comparison reports no change of its minimum after such a step, when all its packages were repaired, or when one of the runs failed before it saved an inventory | `TestMavenMinimumAfterEnrich`, `TestMavenMinimumOfCleanProject`, `TestMavenMinimumOfFailedProject` |
| 15 | After the first failed read, no other release is asked. A registry that does not answer, or asks to wait an hour, costs a run 30 seconds and one request | `TestMavenFailedTimeEndsTheQuestions`, `TestMavenFolderTimeout` |

## 7. Halt conditions

- A third special case is needed to say how old a release is.
- A golden file of another ecosystem changes.

## 8. Where shared code decides or branches for Java alone

This change adds these branches to code that every ecosystem shares. "Java" is a Maven or Gradle project. Each row says why the shared
code makes the choice and what stays the same. A row with an end is temporary. Files that serve Java alone, such as `cli/maven.go` and the package
`maveninv`, are no shared code and are not listed. Nor are lists that only register a word, such as the new limit in `inventory_limits.go`.

| Kind | Place | What it does for Java | Why here, and what stays the same | Ends with |
|---|---|---|---|---|
| **Decides, by a rule of its own. [Owner's decision of 2026-12-27](https://github.com/zazzcode/zazzles/pull/759#issuecomment-8128742473): keep it, marked** | `maveninv.agedFix`, beside `eligibilityAt` in `internal/facts/recommendation_routes.go` | A release of unknown age stays the fix target, with `age_reason` `release_age_unknown`. For npm, pnpm and Yarn it is not accepted as a target. A reader meets it in `findings.json`, `report.html`, `digest.md` and `summary.md` | A registry that does not answer would else remove the fixes of a report (section 4). The check of the age, `ReleaseAgePolicy.Check`, is the shared one and says "unknown" for both. Evidence: `TestAgedFix`, `TestMavenFixTooYoung` | Revisit when one failed read no longer ends the reading of release times for a run, or when the owner sets one rule for an unknown age for every ecosystem |
| Records an option | `recordOrigin` in `cli/run_record.go`, `AdvisoryOptions.valid` in `internal/model/run_record.go` | A run with a Maven or Gradle project, also one that failed, records `min_release_age` without remediation facts. The check of a saved run accepts that for every ecosystem | The minimum decides Java's fix targets, which need no remediation facts. The options are written once for the run, so in a mixed repository the page shows the minimum though no npm candidates were asked for. A run without such a project, or with one that was not requested, records what it did | — |
| Chooses whose minimum counts | `loadManifestSide` and `applyManifestOptions` in `cli/compare.go` | The minimum of a Maven or Gradle project comes from the options of the run and not from the last `enrich` step. The row `min_release_age` of the recommendations is written only with remediation facts, as before | The times were read for the minimum of the run. An npm project has its policy in `release_age_policy`, from its own files; Java has no such file. The row and its reason are the shared ones | — |
| Routes to a reader | `digestNotes` in `cli/runtime_notes.go`, by `ReaderFix` | "Fixes too new to install" is filled from `fix.too_new`. "Fix targets of unknown age" exists only here | npm's rows come from the plan, and Java has none. The heading, the bound of five rows and the words "was published … and can be installed from …" are the same | [Audit 38](../38-java-remediation/README.md): with a plan, Java has two sources for the first list, and one of them has to go |
| Routes to a reader | `inventorySource` in `cli/digest_output.go`, `newHeader` in `internal/digest/header.go`, by `MinReleaseAge` above zero | The release-age condition of the project comes from the run's minimum. The states of the ages go to the page | No file of a Java project declares a minimum that Audit reads. The text comes from the same function, `ReleaseAgeCondition` | — |
| Adds text | `fixReason` in `internal/report/not_built.go`, by `ReaderFix` | The reason beside a package does not repeat what the text about the young release says, and says what is known about the age of the later release | The function was Java's before: only here does the reader of the scanner's output choose the target. The page of another ecosystem does not change | — |
| Adds a fact | `Fix.TooNew` and `Fix.AgeReason` in `internal/model/findings.go`, with `fix_age.go`, the cell and the list in `report.html`, and `safeLibrary` in `internal/report/json.go` | Only a Java project gets the two fields. Their readers ask for the field and not for the ecosystem. One of them, `besideText` in `fix_age.go`, also reads the ranges as Maven does, with `MavenMatchRange` | npm says the same in `next_steps[].reason` of a copy, and a Java project has no copies yet. The reasons and the times mean the same | — |
