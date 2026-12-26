# Audit 37g — The age of a Java fix target

[Plan](README.md) · **Branch:** `audit-java-fix-target-age`, on `stage`.
**Size:** 48 counted files, fixtures and three schema mirrors. **Evaluator change:** none. No model is called.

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
3. **Every language?** The policy, its words and its list in the digest are the shared ones. Maven's own part is reading the time
   (section 2): npm's registry sends a time for each release, Maven Central has none in its list. Python and Composer keep
   no floor; that is not changed here.
4. **The simplest version?** One time for each package, that of its list. It would leave out which release is young when the list
   changed in the last day, so that the older fix could not be chosen.
5. **How does it fail, and who sees it?** A time that cannot be read is "not known" and stands in the report. A folder page that Central
   writes again makes a release look too young for one day; the report still names it, with both times.

## 4. Decisions

- **Two facts, one rule.** Each is a time at or after the publication. (a) The list's time: every release in the list was
  published before it, so when it is older than the minimum, no release of the package is young and nothing else is asked. It
  comes with the document that the run reads anyway. (b) The time of a release's folder page, read only when (a) is younger or not known.
  Why not `lastUpdated`: it says the same, two of 53 packages lack it, and it needs a second reader.
- **Which releases are asked.** The target; when it is too young, the next target without it; and so on. **Bound:** ten
  releases for a package. At the bound the next target's time is "not known", and the report says that. A package without a recent change costs no request.
- **A read that fails** gives "not known" and ends the questions about that package. It does not fail the project: the findings are complete without it.
  The registry client tries a transient failure four times, so a failure costs 14 seconds of waiting for a package whose list changed in the last day.
- **The choice.** `publishedFix` is asked again without each release that is too young, until its target is old enough, is of unknown
  age, or is none. The first young target is kept as `fix.too_new`. An older release that clears only a part of the
  advisories becomes the target with the rest unresolved: the framework's Option A beside its Option B.
- **An unknown age** keeps the target and marks it `release_age_unknown`. Why not take it away: a registry hiccup would then
  remove the fixes of a report.
- **The minimum** is `--min-release-age`, 24 hours by default, also without `--remediation-facts`, because the target of a Java project does not
  need them. `0` turns the check off: no time is read and the report says nothing about age, as for npm. Maven and Gradle have no setting for a minimum age that the author knows of;
  this was not checked against their documentation.
- **What is saved.** The inventory gets `releases_at`, the saved assessment time of the run, and in `releases[]` the list's `changed` and
  `published[]` with the times that were asked. The run record gets `min_release_age` when a project of the run has an inventory. Age is measured
  against `releases_at`, because `audit ingest --raw` gives the bundle a new `generated_at`.
  An inventory without `releases_at` is of an earlier build: no age was asked, and its reports keep their bytes.
- **The run's own minimum decides,** also after `audit enrich` with another one: the times were read for it.
- **A supplied inventory needs no field.** The release lists come from the run and not from the supplied file, so the times do too, for Gradle as for Maven.
- **Findings.** `fix.too_new` has `target`, `change`, `published`, `installable_at` and `clears`; `fix.age_reason` is `release_age_unknown`.
  A target without either was old enough when `options.min_release_age` is above zero.
- **Reports.** One text for the page and the digest. The digest has the list "Fixes too new to install" and one of fix targets of
  unknown age; `summary.md` prints the digest's conditions. A new limit counts the packages whose only clearing release is too young.
- **The "later release"** that the page can name for advisories that stay open is no target. Its age is not asked. When the
  list of its package changed too recently to tell, the page says that its age was not checked.
- **SBOM and `audit compare`** do not change. The SBOM holds no fix. A comparison already reports two runs with another `min_release_age`.

## 5. Scope

| Area | Files under `audit/` | Change |
|---|---|---|
| Time | `internal/parse/maven/releases.go` | The paths of the list and of a release's folder; the comment that called the POM's time the time of the release |
| Policy | `internal/facts/release_age.go`, `cli/runtime_notes.go`, `cli/recommendation_report.go` | `InstallableAt` moves to the policy, for both callers |
| Inventory | `internal/inventory/inventory.go`, its schema and mirror | The three fields |
| Choice | `internal/parse/maveninv/age.go` (new), `maveninv.go` | The loop, for the capture and for the replay |
| Run | `cli/maven.go`, `cli/run.go`, `cli/run_record.go`, `cli/enrich.go`, `internal/model/run_record.go` | The capture and the saved minimum |
| Findings | `internal/model/findings.go`, `fix_age.go` (new), `inventory_limits.go`, `internal/report/json.go`, the schemas of the findings and the run, and mirrors | The fields, their words, the limit |
| Reports | `internal/report/not_built.go`, `report.html`, `internal/digest/source.go`, `header.go`, `cli/digest_output.go`, `cli/runtime_notes.go` | The texts |
| Guides | `docs/audit/`: `rules.md`, `reference/rules/candidates.md`, `reference/rules/ecosystems.md`, `reference/manifest.md`, `reference/commands.md`, `findings-schema.md`, `guides/recommendations.md`, `how-it-works.md` | What a reader needs |

**Golden files.** The saved minimum and the times change the evidence, so these are written again, and nothing else in them changes
than the digest of the inventory, the times, and the line "24h0m0s" where the page said "Unrecorded":

- `audit/testdata/maven/golden/`: `probe.digest.md`, `probe.summary.md`, `probe.report.html`, `supplied.report.html`;
- the saved runs that the Agent's tests read, `agent/internal/intake/testdata/maven-{probe,parents,projects}-run/`.

**Out of scope:** the age of packages that a target brings in; a floor for Python and Composer; the planner; the plan
[38c](../38-java-remediation/38c-maven-release-facts.md), whose decision D-20 takes the POM's time for the age of a release: section 2 shows that it
does not hold, and the planner needs the rule of this page; every text under `agent/assets/`.

## 6. Acceptance criteria

Tests are in `audit/cli` unless a package is named. Times come from a stub of the registry; the clock of the run is the tests' fixed one.

| # | Criterion | Proof |
|---|---|---|
| 1 | The lowest clearing release is young and a higher one is old: the older one is the target, and the young one is named with its three facts in `findings.json`, the page, the digest and the summary | `TestMavenFixTooYoung`; `TestAgedFix` in `internal/parse/maveninv` |
| 2 | Only a young release clears: no target; the page, the digest, the summary and a limit say so and name it. No text says that no release clears | the same two |
| 3 | An older release clears a part: it is the target, the rest is unresolved, and the text says what only the young one clears | `TestAgedFix`, `TestMavenFixTooYoung` |
| 4 | An unknown time marks the target, also when the read fails; the project stays `audited` | `TestMavenFixTooYoung`, `TestAgedFix` |
| 5 | A list older than the minimum: no request for a release | `TestMavenOldListAsksNoTime` |
| 6 | At most ten times are read for a package, and the report then says "not known" | `TestReadTimesBound` in `internal/parse/maveninv` |
| 7 | A replay, and a replay of the replay, give equal findings and reports without network | `TestMavenFixAgeReplay` |
| 8 | `--min-release-age` applies without remediation facts and is recorded; `0` reads no time and says nothing | `TestMavenMinReleaseAge` |
| 9 | A Gradle project with a supplied inventory follows the same rule | `TestGradleFixTooYoung` |
| 10 | An inventory without `releases_at` gives the findings that it gave before | the golden and replay tests, unchanged |
| 11 | The saved inventory refuses times that are not in one form, not sorted, or of a release that is not listed | `TestReleaseTimes` in `internal/inventory` |

| 12 | The reason beside a package does not say that no release clears what the young one clears, and the text about it stays short | `TestFixReasonBesideYoungRelease` in `internal/report`, `TestTooNewRowIsBounded` in `internal/model` |

## 7. Halt conditions

- A third special case is needed to say how old a release is.
- A golden file of another ecosystem changes.
