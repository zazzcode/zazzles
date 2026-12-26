# Audit 38c — Facts about the releases of a Maven package

[Plan](README.md) · **Branch:** `audit-38c-maven-release-facts`, on `audit-38b-maven-trials`.
**Size:** about 24 counted files, plus fixtures and one schema mirror. **Evaluator change:** none.

## 0. Capability

With `--remediation-facts`, a run saves for every affected package of a Maven project: the releases that Maven
Central lists, every advisory that OSV publishes for the package, and the publish time of each release that the
run asked about. Audit can then say, for any version of that package, which advisories affect it, whether it is a
release that may be proposed, and whether it is old enough. `audit query release <name> <version>` gives that
answer for a Maven package. A saved run gives it again without network.

**Why we need this.** A fix target of phase 1 is the version that one advisory names. Nothing says whether that
version is affected by another advisory, is a release candidate, was published an hour ago, or is a snapshot of
2004 that Maven happens to order above the installed release. The plan of [38e](38e-maven-plan.md) asks these
questions for every version that a trial brings in.

## 1. Required reading

- [Plan](README.md): D-14, D-19, D-20, D-21, and the [rules](README.md#rules-for-the-implementing-session).
- [37b](../37-java/37b-maven-resolver.md), section 4: the registry, and Maven's version scheme.
  [37a](../37-java/37a-ecosystem-table.md), rows 3 to 6: the candidate lookups ask the table and refuse an
  ecosystem they do not know.
- [Candidate rules](../../../../docs/audit/reference/rules/candidates.md): "Every published advisory", "Release
  age", "Registry evidence and replay". [Candidate fields](../../../../docs/audit/reference/candidate-data.md):
  "Saved candidate inputs".
- Code to trace on `stage`: `RegistryCandidateKey`, `RegistryPackage` and `registryPackageEvidence` in
  `audit/internal/freshness/candidate_registries.go`; `attachAdvisories`, `fetchAdvisories` and `reduceAdvisory`
  in `candidate_advisories.go`; `ClassifyOSVRanges` and `PublishedAffected` in `audit/internal/facts`;
  `ReleaseAgePolicy.Check` in `audit/internal/facts/release_age.go`; `encode` and `restoreCandidateInputs` in
  `audit/cli/candidate_evidence.go`; `release` in `audit/cli/query_release.go`.

## 2. Invariants

- **Unknown is never clear.** A version of a package whose advisories were not read, or could not be read, is
  unknown. No function of this slice answers "clear" for it.
- **No release that was published before the installed one may be proposed,** and none whose publish time is
  not known.
- **Every answer is saved, with how it ended.** A release list that is empty, one that could not be read and one
  that was never asked for are three different things in the saved inputs, and so are an advisory answer and a
  publish time. What the search of 38e asks beyond this slice is saved in its own record.
- The hosts are Maven Central (D-5 of phase 1) and OSV, which a run with remediation facts contacts today. OSV
  gets package names, never a file or a path of the project.
- No list of qualifier words, package names or groups enters the code. The order of versions is the library's.
- A saved run of npm, pnpm, Yarn, Python or PHP keeps its bytes, and its candidate inputs still validate.
- The lookups of this slice count against the budget that candidate lookups have today.

## 3. Scope

Paths are under `audit/` unless they start with `docs/`.

| Area | Files | Change |
|---|---|---|
| Version rules | `internal/model/maven_version.go`, test | Is a version a pre-release; may a release be proposed for an installed version. `versionPolicy` in `cli/recommendation_inputs.go` gets `Stable` |
| Registry | `internal/parse/maven/releases.go` (new), `registry.go`, test | `Releases`, `ReleaseDocument`, and the publish time of a document: `Dated` with `Modified`, which the HTTP registry answers from the `Last-Modified` header and the saved registry from saved times |
| Candidate facts | `internal/freshness/candidate_registries.go`, `candidate_advisories.go`, `candidates.go`, tests | The key `maven/repo.maven.apache.org/<name>`; a record from the release list, the times and OSV; the two sources of facts that 38e asks, over the same lookups |
| Advisories of a version | `internal/facts/candidate_advisories.go`, test | One function: the advisory IDs that affect a version of a package, and whether that is known |
| Capture and replay | `cli/candidate_evidence.go`, `cli/maven.go`, `cli/copy_evidence.go`, `cli/enrich.go` | The affected packages of a Maven project are looked up; the saved inputs accept and check a Maven record; the help of `--remediation-facts` names Maven Central |
| Query | `cli/query_release.go`, `cli/query_bundle.go` | The answer for a Maven package |
| Schema | `schema/zazzles.audit.candidate-inputs.v1.schema.json` and its mirror | Only if a field is new; this page plans none |
| Guides | `docs/audit/advisory-sources.md`, `reference/candidate-data.md`, `reference/rules/candidates.md`, `query.md`, `guides/recommendations.md` | What is asked of which host for Maven, and what the query answers |
| Fixtures | `testdata/maven/facts/` | OSV's answers and the release lists for the probe's ten affected packages, recorded once; OSV's answers by version for criterion 4 |

**Out of scope:** recommendations and the plan, what a release depends on (a trial answers that), the deps.dev
API, deprecation and relocation as facts of a release, and which Java a release needs.

## 4. Decisions

- **Three rules about a version** ([D-14](README.md#shared-design-and-decisions)). The first two rest on Maven's
  order, the third on the publish times.
  - The **plain number** of a version is its leading numbers with their separators: `2.3.1` of `2.3.1.RELEASE`,
    `33.8.0` of `33.8.0-jre`, `1.0` of `1.0-rc-1`. The **qualifier** is the rest, without its leading separator,
    in lower case: `release`, `jre`, `rc-1`.
  - A version is a **pre-release** when Maven orders it before its plain number. This is `Stable` of the policy,
    negated.
  - A release **may be proposed** for an installed version when it is no pre-release; and Maven orders it equal
    to its plain number, or its qualifier equals the installed version's; and **it was published at or after
    the installed release.** A release whose publish time, or the installed release's, is not known may not be
    proposed.

  Why the third part: Maven orders `20040902.021138` above `1.6.1` of `dom4j`. It is a snapshot of 2004, clear
  of every advisory and old enough. Maven Central dates its POM 24 November 2005 and that of 1.6.1 10 February
  2006, so the rule keeps it out. Lost, and stated: a release of a newer line that came out before the installed
  patch of an older line may not be proposed either; a later release of that line can. A release that a registry
  dated again would be judged by the new date.

  Why the second part: the flavour stays with its flavour (`-jre` stays `-jre`) without a list. Lost, and
  stated: a package whose installed version has no qualifier and whose clear releases all carry one, such as an
  old `guava`, has no release that may be proposed; the copy is left with a reason that lists those releases
  ([38e](38e-maven-plan.md)). Choosing a flavour for the owner is not Audit's to do.
- **The list of releases** is the `versions` of `maven-metadata.xml`, in the file's order: `Releases` of the
  registry package. A package that the registry does not hold has an empty list. A document whose root is not
  `metadata` is an error, so a page of a proxy does not look like a package without releases.
- **The publish time** of a release is the `Last-Modified` time of its POM
  ([D-20](README.md#shared-design-and-decisions)): `Modified` of the registry, for the path that
  `ReleaseDocument` names. The HTTP registry reads the document with one GET and keeps it, so a later trial of
  that release makes no second request. A missing or unreadable header is "not known", not an error. The saved
  registry of the tests holds the times beside the documents.
- **The advisories** of a package are asked of OSV by package name, with the lookup and the paging that
  candidates use, under the OSV name of the ecosystem table. They are kept reduced to the entries of that
  package, as today.
- **One new function answers for a version:** the IDs of the advisories whose entries affect it, and whether that
  is known. It is known only when the package record says that its advisories were checked and every entry could
  be classified. Why a new function: the reading on `stage` found that the existing check answers "known" for a
  package without entries, and that only one caller reads the flag that says whether the list is complete.
  Callers for Maven use this function only.
- **The record** is the `CandidatePackage` that Python and Composer packages have, under the key above: the
  releases, each with its publish time when it was asked, the advisories, whether they were checked, and the
  reasons. It holds no dependencies of a release. The saved inputs accept the key and check a Maven release by
  Maven's test for a version.
- **Which packages get a record:** every package that has an affected copy in the project (38a): its releases,
  its advisories, and the publish time of the installed version. The record serves `audit query release` and
  the assessment of each copy.
- **Two sources of facts for 38e.** The same lookups stand behind two small interfaces: the releases of a
  package and the publish time of one release; the advisories that affect one version, with whether that is
  known. 38e asks them for whatever its search needs, also for a parent, an import and a package that brings a
  copy in, which have no record here. It saves each answer in the record of its search
  ([D-19](README.md#shared-design-and-decisions)). Why not one saved place: a record here is a statement about a
  package of the project; the record there is the list of questions that one search asked, in the form in which a
  replay asks them again.
- **`audit query release <name> <version>`** for a Maven project gives one line for each affected copy of the
  package: the copy, the result `clears`, `rejected` or `unknown`, and the reason: the first advisory that still
  affects the version, that the release may not be proposed and why, that it is too new, or what was not read.
  It says nothing about whether a change of the files reaches the version; 38e adds that from its trials. The
  refusal that names npm, pnpm and Yarn stays for the ecosystems without copies.
- **`--offline`** keeps its meaning. The advisories of a Maven package are then not asked, with the reason that
  candidates have for it.

**Points for the session, not verified for this page:**

- how `reduceAdvisory` compares the package name of an advisory entry with the name asked for. A Maven name is
  `groupId:artifactId` and its case matters;
- whether `ClassifyOSVRanges` reads every form of OSV's Maven entries: `ECOSYSTEM` ranges with `introduced`,
  `fixed` and `last_affected`, several ranges for several release lines, and a plain list of `versions`.
  Criterion 4 is the test;
- whether `semver.Maven` reads `release`, `final` and `ga` as nothing, as Maven does. 37b checked `ga`. If it
  does not read `release` so, the second half of the proposal rule still admits `2.3.12.RELEASE` for
  `2.3.1.RELEASE`, and the first half admits `2.4.0`. If it does not read `final` so, the row `2.0.Final` for
  `1.9` fails: that is the halt of section 8.

## 5. Acceptance criteria

Tests are in `audit/cli` unless a package is named. "The probe run" is the one of
[37d](../37-java/37d-maven-findings.md), with `--remediation-facts`, the saved registry documents and the
recorded OSV answers behind a stand-in transport.

1. The version rules, `TestMavenReleaseRules` in `internal/model`, one table. The times of the rows are written
   in the test:
   - pre-releases: `1.0-rc-1`, `1.0-M1`, `2.0.0-alpha1`, `1.0-beta-2`, `1.0-SNAPSHOT`;
   - not pre-releases: `1.0`, `2.3.1.RELEASE`, `2.0.Final`, `33.8.0-jre`, `1.0-sp-1`, `20190722`;
   - may be proposed: `2.3.12.RELEASE` and `2.4.0` for `2.3.1.RELEASE`; `33.8.0-jre` for `32.0.0-jre`;
     `2.0.Final` for `1.9`;
   - may not: `33.8.0-android` for `32.0.0-jre`; `33.8.0-jre` for `19.0`; `2.0-rc-1` for `1.9`;
     `12.4.2.jre8` for `12.2.0.jre11`;
   - may not, by the time: `20040902.021138`, published on 24 November 2005, for `1.6.1`, published on
     10 February 2006; a release without a known time; any release for an installed version without a known
     time. A release published on the same day as the installed one may.
2. The registry, `TestRegistryReleases` and `TestRegistryModified` in `internal/parse/maven`, with a
   `http.RoundTripper`: the releases of `maven-metadata.xml` in the file's order; an empty list for 404; an
   error for a document with another root and for any other failure; the `Last-Modified` time of a document,
   read with one request, and the same document then served to a resolution without a second request; "not
   known" for a missing header.
3. The candidate inputs of the probe run hold a record for each of the ten affected packages under its key: the
   releases, the publish time of the installed version, the advisories, and that each part was asked.
   `TestMavenReleaseFacts`.
4. **OSV decides.** For each recorded pair of a package and a version, the IDs that the new function gives from
   the package's advisories equal the IDs that OSV itself returned when it was asked for that package at that
   version. The fixture holds at least 18 pairs over three packages with several release lines, among them one
   with a fourth number such as `2.9.10.8`, one advisory with `last_affected`, and one with a list of versions.
   `TestMavenAffectedEqualsOSV` in `internal/facts`.
5. A package whose OSV lookup failed, one that was not asked because of `--offline`, and one over the lookup
   budget each give "not known" for every version, with the reason. `TestUnknownIsNotClear`.
6. `audit query release` on the saved probe run, for one affected package: its installed version is `rejected`
   with an advisory ID; a version that criterion 4's data shows as clear is `clears`; a pre-release is `rejected`
   as a release that may not be proposed; a version of a package without a record is the usage error of today.
   `TestMavenQueryRelease`.
7. `audit ingest --raw` on the saved probe run, in an empty directory with a transport that refuses every
   request, writes files equal byte for byte to the first run. `TestMavenFactsReplay`.
8. **How an answer ended is saved.** A record written from a release list that is empty, one from a list that
   could not be read, one whose advisories failed and one whose installed version has no publish time are four
   different records, and each reads back as what it was. The two sources of facts answer a package that has no
   record through the same lookups, and say "not known" where a lookup failed. `TestFactsKeepHowTheyEnded`.
9. Saved inputs with a record under a key of an ecosystem that the table does not know, and a Maven record with a
   release text that is no version, are refused with the key named. `TestMavenFactsValidation`.
10. The goldens of the existing ecosystems pass without `-update`, and their saved inputs validate.
11. The guides of section 3 name what is asked of Maven Central and of OSV for a Maven project, and the
    documentation tests pass.

## 6. Test strategy

- Criterion 4 has no expected value written by a person. OSV's own answer by version is the expected value of
  Audit's reading of OSV's answer by package. The pairs are recorded once, with public package names only.
- Criterion 1 tests our three rules. The order under them is the library's, which 37b checked against Maven. The
  two dates of the `dom4j` row are what Maven Central sent on 2026-12-25.
- The probe run is the fixture of criteria 3, 6 and 7.
- Not tested: publish times against a second source. Step 0 compared one; this page relies on it and says so.

## 7. Execution sequence

**First failing test:** `TestMavenAffectedEqualsOSV`, for one package.

1. Record the fixtures: OSV by package and by version, the release lists.
2. The function of criterion 4, on the existing range readers and Maven's policy.
3. The version rules.
4. The registry: releases and times. The scratch build has these two (`releases.go`); the session moves them in.
5. The key, the record, the capture, the two sources of facts. Criteria 3, 5, 8 and 9.
6. Replay, then the query.
7. The guides.

## 8. Halt conditions

- Criterion 4 fails and the repair would change a range reader that npm, Python or PHP results pass through.
  Record the pairs that differ and stop.
- `semver.Maven` gives another order than a row of criterion 1 needs, other than the point about `release`.
- The candidate client cannot hold a package record that did not come through its own JSON reader, without a
  change to how it caches or bounds lookups for the existing ecosystems.
- Maven Central sends no `Last-Modified` time for a POM.

## 9. Definition of done

- [ ] Criteria 1 to 11 pass, and the gates of the [plan](README.md#rules-for-the-implementing-session).
- [ ] The pull request shows the candidate record of one probe package and the table of criterion 4.
- [ ] The review passes have ended with no finding that needs a change.

## 10. Implementation and review change log

**Scratch build, 2026-12-25.** `Releases`, `ReleaseDocument`, `Dated` with `Modified` and the saved times exist
outside the repository. Section 4 describes them as built: a package that is not held has an empty list, a
document with another root is an error, and the time is read with a GET whose document stays in memory.

**Review pass 1, 2026-12-25.**

| Finding | Outcome |
|---|---|
| 2, boulder: an old date-numbered release is recommended as the fix | Fixed. A release may be proposed only when it was published at or after the installed one, and when both times are known (section 4, invariant 2, criterion 1). The two dates of the reviewer's `dom4j` example were read from Maven Central and are the test row |
| 11, rock: the release lists of parents, BOMs and bringing packages are not named as saved | Fixed, mostly in 38e: the record of a search holds every answer it asked for, among them the release lists of parents, imports and bringing packages. This page says which facts it saves itself, for the affected packages, and that the two sources of facts serve any package (section 4, criterion 8) |
