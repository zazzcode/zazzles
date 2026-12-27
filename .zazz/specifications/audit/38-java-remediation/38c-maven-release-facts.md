# Audit 38c — The advisories of any version of a Maven package

[Plan](README.md) · **Branch:** `audit-38c-maven-release-facts`, on `audit-38b-resolver-for-plans`.
**Size:** about 16 counted files, plus fixtures. **Evaluator change:** none.

## 0. Capability

With `--remediation-facts`, a run saves for every affected package of a Maven project every advisory that OSV
publishes for the package, beside the release list that phase 1 saves already. Audit can then say, for any
version of that package, which advisories affect it, and whether that is known. `audit query release <name>
<version>` gives that answer for a Maven package. The same lookups stand behind the two small sources of facts
that the plan of [38e](38e-maven-plan.md) asks. A saved run gives every answer again without network.

**Why we need this.** A fix target of phase 1 is checked against the advisories of the installed version only;
its own guide says that a target can have advisories of its own. The plan asks about every version that a trial
brings in.

### What is built

Read on the branch `audit-37d-maven-findings` on 2026-12-26. The first version of this page asked for these; none
is work of this slice.

| Built | Where |
|---|---|
| The release list of a package from `maven-metadata.xml`, in the file's order. A package that the registry does not hold has none; a document with another root is an error | `Releases` in `audit/internal/parse/maven/releases.go` |
| The publish time of a release: the `Last-Modified` time of its POM, read with one GET whose document stays in memory. A missing time is "not known" | `ReleaseDocument`, `Modified` of the HTTP registry and of the saved times, the same file |
| Is a version a pre-release; may a release follow an installed version by its text | `MavenPreRelease` and `MavenEligible` in `audit/internal/model/maven_release.go` |
| The release lists of the affected packages are read for the fix target and saved in the inventory, so a replay gives the same targets | `audit/cli/maven.go`, the inventory's `releases` |
| Maven's order of versions, without a library | `audit/internal/mavenorder` |

**The rule "may follow", as built** ([D-14](README.md#shared-design-and-decisions)). A release may take the place
of an installed version by its text when it is a version, is no pre-release, both are numbered by date or neither
is, and Maven orders it equal to its plain number or it carries the installed version's qualifier. A run of six
or more digits in a qualifier is a build date and no flavour. So `33.8.0-jre` follows `32.0.0-jre` and
`33.8.0-android` does not; Jetty's `9.4.42.v20210604` follows `9.4.29.v20200521`; `20040902.021138` does not
follow `1.6.1`. The first version of this page had a narrower rule that refused the Jetty release and needed a
publish time for the dated one. The built rule is the rule.

## 1. Required reading

- [Plan](README.md): D-14, D-19, D-20, D-21, D-35.
- [Maven fix targets](../../../../docs/audit/reference/rules/ecosystems.md) on the branch of 37d: the three
  steps, and the limit that says what a target was not checked against.
- [Candidate rules](../../../../docs/audit/reference/rules/candidates.md): "Every published advisory", "Release
  age", "Registry evidence and replay".
- Code to trace: `RegistryCandidateKey`, `RegistryPackage` and `registryPackageEvidence` in
  `audit/internal/freshness/candidate_registries.go`; `attachAdvisories`, `fetchAdvisories` and `reduceAdvisory`
  in `candidate_advisories.go`, with the bounds in `NewCandidateClient`; `ClassifyOSVRanges` and
  `PublishedAffected` in `audit/internal/facts`; `ReleaseAgePolicy.Check` in `audit/internal/facts/release_age.go`;
  `encode` and `restoreCandidateInputs` in `audit/cli/candidate_evidence.go`; `release` in
  `audit/cli/query_release.go`.
- The prototype's second client for OSV, `osvfacts`, outside the repository: it asks by name and version. It is
  read to understand the measured times, and it is not moved into Audit.

## 2. Invariants

- **Unknown is never clear.** A version of a package whose advisories were not read, or could not be read, is
  unknown. No function of this slice answers "clear" for it.
- **One way to ask OSV.** Audit asks OSV for the advisories of a package by its name, with the lookup that
  candidates have, and matches the ranges itself. Nothing in the product asks by version.
- **Privacy** ([D-35](README.md#shared-design-and-decisions)). OSV gets the names of packages that Maven Central
  holds, and nothing else: no version, no file, no path, and never the name of a module of the project or of a
  package that Maven Central does not hold. Maven Central gets what the audit of phase 1 sends, for the packages
  of this slice: the list of releases of each affected package, and the POM of a release for its time.
- **How an answer ended is saved.** A lookup that failed, one that was not made, and one that found nothing are
  three different things in the saved inputs.
- No list of qualifier words, package names or groups enters the code.
- A saved run of npm, pnpm, Yarn, Python or PHP keeps its bytes, and its candidate inputs still validate.
- The lookups of this slice count against the bounds that candidate lookups have today.

## 3. Scope

Paths are under `audit/` unless they start with `docs/`.

| Area | Files | Change |
|---|---|---|
| Candidate facts | `internal/freshness/candidate_registries.go`, `candidate_advisories.go`, `candidates.go`, tests | The key `maven/repo.maven.apache.org/<name>`; a record with the advisories of the package |
| Advisories of a version | `internal/facts/candidate_advisories.go`, test | One function: the advisory IDs that affect a version of a package, and whether that is known |
| The two sources of facts | `cli/maven_facts.go` (new), test | Releases and publish times over the registry; advisories over the candidate client |
| Capture and replay | `cli/candidate_evidence.go`, `cli/maven.go`, `cli/copy_evidence.go`, `cli/enrich.go` | The affected packages of a Maven project are looked up; the saved inputs accept and check a Maven record; the help of `--remediation-facts` names Maven Central |
| Query | `cli/query_release.go`, `cli/query_bundle.go` | The answer for a Maven package |
| Fixtures | `testdata/maven/facts/` | OSV's answers by package for the probe's ten affected packages, recorded once; OSV's answers by version for criterion 3 |

**Out of scope:** recommendations and the plan; what a release depends on, which a trial answers; the deps.dev
API; relocation as a fact of a release, which is phase 5; which Java a release needs; and a mark for deprecated
releases. Maven Central has no such mark, so the rule of npm that a deprecated release is never named has
nothing to read here.

## 4. Decisions

- **One way to ask OSV: by package, with the lookup that exists**
  ([D-21](README.md#shared-design-and-decisions)). The answer holds every advisory of the package with its
  ranges, and Audit says for each version whether it is inside one, in Maven's order. Why this one: it is one
  request for a package however many versions a search looks at, its answers are saved in a form that replays,
  and it is the client that the other ecosystems use. **Rejected:** the prototype's `osvfacts`, a second client
  that sends each name with each version in batches. It is faster for a search that touches many packages once,
  and it would be a second way to do one thing, with its own bounds, cache and saved form.
- **`osvfacts` has one use left: the test.** OSV's own answer for a package at a version is the expected value
  of Audit's reading of OSV's answer for the package (criterion 3). The pairs are recorded once with it.
- **The time of this lookup is not known and must be measured.** The plans of the samples were measured with
  `osvfacts`. The record of verademo's search in two parts holds answers for 192 packages; by package that is
  as many requests, each with all advisories of the package. That search took 116 s live, on a busy computer,
  and 15 s with the answers saved, so most of its time is the asking. The lookup is measured on the product, on
  verademo and WebGoat, before the time bound of a search is fixed
  ([D-25](README.md#shared-design-and-decisions)), and the numbers go into the pull request (criterion 10).
- **What a spent bound does.** The candidate client allows 2,000 lookups and 64 MiB of advisories in a run. A
  package that is asked for after a bound is spent has no answer: every version of it is "not known", with the
  reason that candidates have for it. In a search, a trial that moves such a package is refused with
  `advisories_unknown` (38e). Nothing is read as clear.
- **One new function answers for a version:** the IDs of the advisories whose entries affect it, and whether that
  is known. It is known only when the package record says that its advisories were checked and every entry could
  be classified. Why a new function: the reading on `stage` found that the existing check answers "known" for a
  package without entries. Callers for Maven use this function only.
- **The record** is the `CandidatePackage` that Python and Composer packages have, under the key above: the
  advisories, whether they were checked, and the reasons. The release list of the package stays where phase 1
  saves it. The saved inputs accept the key.
- **Which packages get a record:** every package that has an affected copy in the project (38a) and that Maven
  Central holds. A module of the project and a package that is missing are never asked about.
- **Two sources of facts for 38e.** The same lookups stand behind two small interfaces: the releases of a
  package and the publish time of one release; the advisories that affect one version, with whether that is
  known. 38e asks them for whatever its search needs, also for a parent, an import and a package that brings a
  copy in, and saves each answer in the record of its search
  ([D-19](README.md#shared-design-and-decisions)).
- **A release that was published before the version in use** is never a target. The rule "may follow" keeps
  dated numbers out by their text; this one keeps out a higher number that is older, which a second line of a
  package can have. It needs both publish times, and it is asked when a release is about to be tried (38e).
- **`audit query release <name> <version>`** for a Maven project gives one line for each affected copy of the
  package: the copy, the result `clears`, `rejected` or `unknown`, and the reason: the first advisory that still
  affects the version, that the release may not follow, or what was not read. 38e adds whether a look reached the
  version.
- **`--offline`** keeps its meaning. The advisories of a Maven package are then not asked, with the reason that
  candidates have for it.

**Points for the session, not verified for this page:**

- how `reduceAdvisory` compares the package name of an advisory entry with the name asked for. A Maven name is
  `groupId:artifactId` and its case matters;
- whether `ClassifyOSVRanges` reads every form of OSV's Maven entries: `ECOSYSTEM` ranges with `introduced`,
  `fixed` and `last_affected`, several ranges for several release lines, and a plain list of `versions`;
- how OSV's records that share an alias, and withdrawn records, are told apart by the lookup by package. The
  prototype's client asks a second time for that.

## 5. Acceptance criteria

Tests are in `audit/cli` unless a package is named. "The probe run" is the one of
[37d](../37-java/37d-maven-findings.md), with `--remediation-facts`, the saved registry documents and the
recorded OSV answers behind a stand-in transport.

1. The candidate inputs of the probe run hold a record for each of the ten affected packages under its key: the
   advisories, and that they were checked. `TestMavenReleaseFacts`.
2. Exactly one request goes to OSV for each of these packages, by name, and none names a version, a module of
   the project or a package that Maven Central does not hold. `TestOneWayToAskOSV`, with a transport that
   records.
3. **OSV decides.** For each recorded pair of a package and a version, the IDs that the new function gives from
   the package's advisories equal the IDs that OSV itself returned when it was asked for that package at that
   version. The fixture holds at least 18 pairs over three packages with several release lines, among them one
   with a fourth number such as `2.9.10.8`, one advisory with `last_affected`, one with a list of versions, and
   one record that was withdrawn. `TestMavenAffectedEqualsOSV` in `internal/facts`.
4. A package whose OSV lookup failed, one that was not asked because of `--offline`, and one that was asked
   after the lookup bound was spent each give "not known" for every version, with the reason.
   `TestUnknownIsNotClear`.
5. The two sources of facts, `TestMavenFacts`: the releases and the publish time of a package through the
   registry of the run; the advisories of a version through the candidate client; a package without a saved
   record is looked up once and then answered from memory; a failed lookup is "not known".
6. `audit query release` on the saved probe run, for one affected package: its installed version is `rejected`
   with an advisory ID; a version that criterion 3's data shows as clear is `clears`; a pre-release is `rejected`
   as a release that may not follow; a version of a package without a record is the usage error of today.
   `TestMavenQueryRelease`.
7. `audit ingest --raw` on the saved probe run, in an empty directory with a transport that refuses every
   request, writes files equal byte for byte to the first run. `TestMavenFactsReplay`.
8. Saved inputs with a record under a key of an ecosystem that the table does not know are refused with the key
   named. `TestMavenFactsValidation`.
9. The goldens of the existing ecosystems pass without `-update`, and their saved inputs validate.
10. **Live, once, recorded in the pull request:** for verademo and WebGoat, the time and the number of requests
    of the lookup by package for the packages in the saved records of their plans, and the size of
    the answers. The result goes to the owner with D-25.

## 6. Test strategy

- Criterion 3 has no expected value written by a person. OSV's own answer by version is the expected value of
  Audit's reading of OSV's answer by package.
- Criterion 2 is the test of the privacy invariant and of "one way".
- The probe run is the fixture of criteria 1, 6 and 7.
- Not tested: publish times against a second source.

## 7. Execution sequence

**First failing test:** `TestMavenAffectedEqualsOSV`, for one package.

1. Record the fixtures: OSV by package, and by version with the prototype's client.
2. The function of criterion 3, on the existing range readers and Maven's policy.
3. The key, the record, the capture. Criteria 1, 2, 4 and 8.
4. The two sources of facts. Criterion 5.
5. Replay, then the query.
6. The measurement of criterion 10.

## 8. Halt conditions

- Criterion 3 fails and the repair would change a range reader that npm, Python or PHP results pass through.
  Record the pairs that differ and stop.
- The lookup by package cannot tell a withdrawn record or an alias as criterion 3 needs. Then the one way has a
  hole: say which pairs, and stop.
- The measurement of criterion 10 shows that a search of verademo cannot end inside any bound that a person
  would wait for. The owner then chooses between a longer bound, a cache and the second client.
- The candidate client cannot hold a package record that did not come through its own JSON reader, without a
  change to how it caches or bounds lookups for the existing ecosystems.

## 9. Definition of done

- [ ] Criteria 1 to 10 pass, and the gates of the [plan](README.md#how-to-build-from-here).
- [ ] The pull request shows the candidate record of one probe package, the table of criterion 3 and the
      measurement of criterion 10.
- [ ] The review passes have ended with no finding that needs a change.

## 10. Implementation and review change log

**Scratch build, 2026-12-25, and its move into the branches of phase 1.** The release list, the publish time
and the rule "may follow" are built; "What is built" names them.

**Review pass 1, 2026-12-25.** A release that was published before the installed one is never a target
(finding 2). Every answer is saved (finding 11).

**Review pass 2, 2026-12-26.**

| Finding | Outcome |
|---|---|
| 3, rock: part of this page is built, and its flavour rule differs from the built one | Fixed. "What is built" lists the built parts and states the built rule once, with the two releases on which the first rule was wrong. The slice is what is left: the advisories of any version, the two sources of facts, the query |
| 9, rock: two ways to ask OSV | Chosen: the existing lookup by package (section 4, invariant 2, criterion 2). `osvfacts` only records the expected values of criterion 3. What a spent bound does is stated, and the time is measured before D-25 is fixed (criterion 10) |
| 17, pebble: privacy | A rule with a criterion: only names of packages that Maven Central holds go to OSV, never a module of the project (invariant 3, criterion 2) |
| 19, sand: stale names | Out. The page names the resolver's own order of versions |
| From the parity table of the review: deprecated releases | Stated in the scope, with the reason: Maven Central has no such mark |

**Built and measured, 2026-12-26.** Nothing of this slice was built: the prototype still asks OSV by version
with its own client, and "one way to ask OSV" is the one change of pass 2 that is open. The numbers of the
measurement to make are those of the built search's records (section 4, criterion 10).

**Review pass 3, 2026-12-26.**

| Finding | Outcome |
|---|---|
| 12, pebble: privacy covers OSV only | The invariant names what Maven Central gets from this slice; D-35 has the rule for both hosts |
| The numbers | Those of the search in two parts: section 4 |
