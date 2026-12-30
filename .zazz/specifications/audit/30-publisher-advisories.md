# Dependency Audit 30: Check every installed package against its publisher's own advisories

**Issue:** #523
**Feature:** Dependency Audit (`audit/`), [series index](README.md)
**Integration branch:** `stage`
**Delivery topology:** one stack of seven draft pull requests ([slices](#8-slices))
**Drafted:** 2026-12-23
**Evaluator change:** none. The same saved inputs give the same recommendations. New saved input
(the publisher file) is what changes a target.

## 1. Outcome

Publishers announce an advisory in their own GitHub repository before the databases list it. With
`--publisher-advisories`, Audit reads the published advisories of the repository behind every
installed public package, direct and transitive, for npm, pnpm, Yarn, Python and PHP. An advisory
that covers the installed version becomes a finding from the source `publisher`. Audit does not
recommend a version that such an advisory covers. Every package that could not be checked is
named with its reason, so a clean result says what it rests on.

## 2. Measured before drafting (2026-12-23)

| Question | Result |
|---|---|
| Does the endpoint need a token? | No. Without one GitHub allows 60 requests an hour, with one 5,000 |
| What does it return? | 430 published advisories from 15 public repositories, all with a package entry. `symfony/symfony` needs a second page. A renamed repository answers 301 to `api.github.com/repositories/<id>/…`, a missing one 404 |
| Is the ecosystem named? | Yes: `npm`, `pip`, `composer`, and also `go` and `other`. Letter case of names varies (`Werkzeug`) |
| How are ranges written? | By hand. `>=1.26.0, <2.8.1`; `<=2.0.5,>2`; `> 1.1.1 < 2.0.0`; `7.0.0 < 7.29.0; 8.0.0 < 8.9.0`; `>1.0.0,<1.44.7  \|\| >2.0.0,<2.15.3`; `≤ 3.4.1`; `18.0.0,18.0.1`; `12.5.21`; `>=1.13.0` with the fix `>=1.20.0`; and `>= 16.0.0 < 16.3.?`, which nobody can read. A comma also separates alternatives: `>= 13.3, >= 14, >=15, >=16`; `>=13.0.0 < 15.5.15, >= 16.0 < 16.2.3`; `<=12.3.5, <=13.5.9, <=14.2.25`. Also seen: `10.x`, `2.16.*`, `15.0.0 - 15.4.4`, `=<`, `=>`, `≥`, `and`, a `v` before the version, and fixes such as `16.3.?` and `>= 5.28.4 < 6.0.0` |
| Does the range always reach the fix? | No. `<= 1.7.9` with the fix 1.8.2 (axios), `< 4.0.9` with the fix 4.0.10 (marked) |
| Does a package's address always name the publishing repository? | No. In the `vuln-symfony` fixture 70 of 131 packages are `symfony/*` and point to read-only split repositories. All 100 recorded advisories of `symfony/symfony` name such components |
| Can a range be too broad? | Yes. GHSA-vvj3-c3rp-c85p has the PHPUnit entries `<= 8.5.51` to `<= 12.5.7`, one per release line. 9.6.39 lies in three of them and is fixed since 9.6.33 |
| Where is an npm repository address? | `registry.npmjs.org/<name>/latest` holds it in about 7 KB. The lockfiles do not hold it |

## 3. Source and lookups

**Who is looked up.** The installed copies come from the saved lockfiles, with the same readers
that fill the SBOM (`inventory` in `audit/internal/sbom/cyclonedx.go`) and the copy graphs, which
say whether a copy comes from a public registry (`facts.Node.Public`). For npm, pnpm and Yarn the
configured registry must be public too (`PublicRegistryFor`), for Python the public PyPI defaults.
Today the first is captured after `normalize()` and the second only with `--remediation-facts`;
with the flag both are captured in every run, before the lookups. A package that is not proven
public is never looked up and is listed as `not_public`. A project whose audit gave no records
(failed, no lockfile, unsupported) is not looked up; it is listed as `project_not_audited`. A Python
project in which only some requirement lines could not be audited is looked up for its other packages
and listed as `inventory_incomplete`. The requirements files of a project count
together: when one names another index, or has an include or an option that Audit could not read, no
package of the project's requirements files is proven public, because a compiled or included file does not repeat the index.
Neither is a pinned package when another line that names it installs it from a source repository, a
URL or a path. With `--scope prod`, development requirements files are not read and prove nothing.

**From package to repository**, one address per package name:

| Ecosystem | Address | Request |
|---|---|---|
| PHP | `source.url`, then `support.source`, in the saved `composer.lock` | None |
| Python | `project_urls` of the PyPI document (`CandidatePackage.Repository` reads it today) | Existing registry client and cache |
| npm, pnpm, Yarn | `repository` of the full npm document that the run holds, else the source link of the newest version on `api.deps.dev`, else `registry.npmjs.org/<name>/latest` | None, two or three requests per package name, cached for 7 days |

The npm request holds only the package name and goes to a registry Audit already asks. The requests to deps.dev hold the name and the newest version that deps.dev itself named, never the installed one (owner decision, 2026-12-29). Only an
address on `github.com` with exactly an owner and a repository of `[A-Za-z0-9_.-]`, neither `.`
nor `..`, is used. For npm the forms `https`, `git+https`, `git`, `git+ssh`, `ssh` and
`github:owner/repo` and `owner/repo` are read. Packages of one repository share one lookup. A repository speaks only
for packages mapped to it: its advisory about another package is ignored. An entry that names no
package is matched as a near miss (section 5, principle 7) for each package mapped to it, and an
advisory without entries is `undecided` for each.

**Split repositories.** A small table in the code maps a vendor's split packages to the repository
that publishes: `symfony/*` to `symfony/symfony`, `illuminate/*` to `laravel/framework`, `twig/*`
to `twigphp/Twig`. Such a package is checked with its own repository **and** that one, and is
`checked` only when both answered. So `checked` means "asked at the address the package states and,
when no advisory there names it, where its known advisories were published". The saved file lists the
repositories asked for each package, and the report's limits say this.

**A list that does not name the package** is no proof by itself: a read-only copy, or a project that
publishes on its own site, answers with an empty list. Of `symfony/http-foundation`, `illuminate/database`
and `django/django` each list is empty, although GitHub's database has 15, 5 and more than 90 reviewed
advisories for the packages. A list with advisories for other packages only is no better:
`symfony/ux-live-component` is named neither by its own repository nor by `symfony/symfony`, but by
`symfony/ux`. For a package whose repositories all answered and that no advisory in them names, Audit asks
GitHub's Advisory Database where the known advisories for it were published: `GET
https://api.github.com/advisories` with `affects=` and up to 100 public package names of one ecosystem, up
to 10 pages. Because GitHub refuses a long address (414), the names of one question take at most 4,000
characters. GitHub ignores case but not separators: `jaraco-context` finds nothing, `jaraco.context` does.
So a Python name with `-` is also asked with `_` and with `.`. The answer names the repository in
`repository_advisory_url`; only an address on `api.github.com` with a safe name is used.

| Answer | Result |
|---|---|
| It names repositories that were not asked | They are asked too. The package is `checked` when all answered and one of them names it |
| Advisories, but still no list names the package | `published_elsewhere`: not checked |
| No advisory | `checked`: nothing speaks for another place |
| No answer | The state of that failure |

So the main repository is found from data. The table of split vendors stays for the first advisory of a
component, which the database does not know yet. A repository that a reviewed advisory names may speak for
the package, although the package does not state it. GitHub reviewed that advisory, not later ones, so a
wrong later one can give a false finding. Findings come from the repository's own list, and the saved file
names the repository. The answer for each package is cached like a repository's; the saved
file holds its result as the package's repositories and state, not the time of that answer. Direct packages
are finished before the others. This sends public package names to GitHub, which until now received
repository names only.

These cases still read as `checked`, and the report's limits say so:

- A component of a vendor outside the table, for which no advisory is known yet.
- A package that at least one list names, while its publisher announces others in a second place, for example
  when most of the database's advisories for it name no repository.
- A Python name that mixes separators, such as `backports.ssl_match_hostname`, when no list names it.

**The advisory request** is `GET https://api.github.com/repos/OWNER/REPO/security-advisories`
with `state=published&per_page=100` and up to 10 pages. It holds the public repository name and
nothing about the user or the project. Up to 8 run at a time, direct dependencies first. A
redirect is followed at most twice and only on `api.github.com`. Bodies stop at 16 MiB. A server
error or timeout is retried twice. A failed later page, or more than 10 pages, makes the repository
`failed`. The check ends after 3 minutes; the rest is `failed` with `time_limit`.

**Rate limit.** A host that answers 403 or 429 with no requests remaining or with `Retry-After` is not
asked again, and Audit first finishes everything the other hosts can still answer. When every limit
came as a 429 with a time that ends within the 3 minutes, Audit waits once and then asks only for the
packages that a limit left open. Otherwise these packages are `rate_limited`. Audit does not wait for
the next hour. A limit of deps.dev leaves no package open, because npm is asked instead. Answers are kept in
the shared cache for 24 hours, so a later run continues where this one stopped. The cache holds all
advisories of a repository, never only those for this project. `--max-age`, `--no-cache` and
`--cache-dir` apply as for the other sources; the closed source lists of the cache and the run
record get `publisher`, `repository` and `deps_dev`. Every answer carries the time it was fetched.

**Token.** A project with more than about 60 repositories cannot be checked without one, so there
is an optional variable, `ZAZZLES_AUDIT_GITHUB_TOKEN`. It is handled as `NVD_API_KEY` is: read
from the environment, sent only as a header to `api.github.com`, never a flag, never printed,
cached or saved, removed from the package managers' environment, and an answer that contains it is
rejected. Audit does not pick up `GITHUB_TOKEN` or `GH_TOKEN`, because those often reach private
repositories. The guide asks for a token without any permission. Without a token the check runs
and says how far it came.

**Offline.** `--offline` uses fresh cached answers and sends nothing. The rest is `offline`.

## 4. States

One state for the run and one for each package. No state but `checked` reads as clean.

| Run state | Meaning |
|---|---|
| `done` | Every installed package of every project was checked, and every advisory for them could be read |
| `partial` | Some were checked. What was not checked or not decided is listed |
| `rate_limited` | The limit stopped the check; the counts say how far it came |
| `failed` | Nothing could be checked although the network was allowed |
| `nothing_to_ask` | Every project was audited, at least in part, and no installed package is proven public. This is no failure. The packages are listed as `not_public` |
| `offline` | `--offline`, and at least one package had no saved answer |
| `not_requested` | The flag was not given. The object is then absent, as in every older bundle, and reads as "not checked" |

When several apply, the order is `offline`, `rate_limited`, `nothing_to_ask`, `failed`, `partial`,
`done`; `failed` only when no package was checked.

| Package reason | Meaning |
|---|---|
| `no_repository`, `not_on_github` | No usable address, or one elsewhere |
| `published_elsewhere` | GitHub's database has advisories for it, but no list that was asked names it |
| `not_public` | A private or unproven source; no request was made |
| `repository_not_found` | 404: missing, private or renamed away |
| `no_access` | 401, 403 or 451 without a used-up limit |
| `rate_limited`, `offline`, `failed` | As above; `failed` carries a short cause |
| `project_not_audited` | On a project, without a package name; see section 3 |
| `inventory_incomplete` | On a project: its lockfile or requirements have entries that are no registry package, could not be read or were not audited |

An advisory that cannot be decided for an installed version is `undecided`: listed with package,
version, ID, severity, link and the original text. It is no finding and not clean. Section 5 says
what it means for copies and targets.

## 5. Matching

Implemented in one place, `audit/internal/publisher`, as a pure function of the saved answers.
Publishers write ranges by hand, so no list of written rules is complete. The contract therefore
fixes one result, the principles, and a reviewed table of cases.

**One result.** For one advisory and one package the matcher returns the whole version line as
ordered parts, each `affected`, `undecided` or `clear`, and the fixes the publisher names. Findings,
copies, targets, the fix of a record and `compare` read this result and nothing else.

**Principles**

1. **Clear needs a reason.** A version is `clear` only when it is outside every alternative of the
   range and in no gap, or when a named fix clears it. Any other version inside an alternative is
   `affected`. What the text does not settle is `undecided`.
2. **A fix clears** the rest of its minor version; between two fixes of one minor version nothing
   is settled. It clears the rest of its major version when it is the highest fix there and an
   alternative with an upper bound ends at it or below it in that major version; without one, that
   rest is `undecided`. In an alternative without an upper bound, the highest fix of its own entry
   clears everything after it. A fix at or below an alternative's lower bound never clears that
   alternative. A fix does not settle the rest of a minor or major version in which the alternative
   itself ends later: up to that end it is `undecided`. When the lower bound lies in the fix's own
   major version, the range speaks for that line, and only the fixes of its own entry count. A
   version that is both the end of a range and its fix is `undecided`.
3. **A gap** is `undecided`: the versions past an alternative's upper bound, or past an exactly
   listed version, and below the entry's lowest fix at or above that bound. When a later
   alternative of the entry starts before that fix, there is no gap.
4. **Alternatives.** `;` and `||` separate them. A comma, a space or `and` joins one lower and one
   upper bound; when two bounds have the same direction or the joined interval would be empty, a
   new alternative starts.
5. **A placeholder** such as `16.3.?` makes the versions of that line `undecided`. What follows the
   line is decided as after a fix in it. It is never named as a fix. An exactly listed version
   stays `affected`. A short version such as `15` or `<= 1.5` means that version; the rest of its
   line is `undecided`.
6. **Unreadable text** makes the whole line `undecided`, except from the advisory's highest fix on
   when every fix is readable, and only in a major version for which the same entry names a fix. A
   fix text with other words in it names no fix, and from its version on nothing is settled; words
   such as "none" mean that there is no fix. Text or lists far beyond what publishers write are not
   read, so that they cannot slow a run.
7. **Names.** The entry's name must equal the package's, normalized as Audit does, or do so after
   removing a trailing `/`, an `owner/` prefix and a `.js` suffix. A field that lists several names,
   separated by a comma, `;`, `&` or `and`, names each of them, and the entry's range is for all of
   them. With as many ranges as names, or with ranges that overlap, a range can be for one name only,
   so which range is for which name stays open. A version past every range and past the fix that follows
   each one is `clear` (added 2026-12-30). The others stay undecided.
   A word next to other words is a near miss. The ecosystem must be equal, `other` or empty. Case is ignored only for a near miss. Unless both are exact, `affected`
   becomes `undecided`, and such an entry counts only when the advisory has no exact one for the
   package. All fixes used are fixes of this package.
8. **Order.** Versions are ordered as Audit orders the ecosystem, without build or local labels. An
   installed version that cannot be ordered (`dev-main`) is `undecided` for each advisory of the
   package.

**Table.** `audit/internal/publisher/testdata/cases.txt` lists advisory, installed version, result
and named fix. It holds the recorded forms of section 2, every case of the design reviews, and
constructed ones, such as the entries `<2.0.3` and `>=2.0.5, <=2.0.7` with 2.0.6 affected. A changed
rule shows as a changed row. The form of a range that the table does not have is no reason for a
rule in this contract.

**The named fix** for an installed version is the lowest fix above it in its major version, else the
lowest above it, that is `clear` for this advisory. Without one the finding has no fix.

**Text.** The affected parts are written in the ecosystem's syntax as the advisory's `affected`, and
the publisher's text is kept beside it. The existing matcher must agree for the installed version,
else the result is `undecided`. This happens for npm prereleases, which `npm.MatchRange` mostly
leaves out of ranges.

**Undecided parts** make a copy `unknown` with `advisory_range_unknown`, and a release in one is not
a target. Only an advisory whose whole line is `undecided` stays out of target selection, because it
would block every version; the report says so.

## 6. Data

| File | Change |
|---|---|
| `raw/publisher-advisories.json` | New. The packages with their address and state, and for each repository the time, the state and the reduced entries for installed names and those that name no package: ID, CVE, severity, CVSS, CWE, title, link, publication date, ranges and fixes as written, all without control characters and local paths. A line break is saved as `;`. Text that is too long is never cut: a range or fix is saved as unreadable, and a list of names as an entry that names no package. Bound in `raw/run.json` by path and SHA-256 (`publisher_advisories`) |
| `findings.json` | Optional top-level `publisher_advisories`: state, time span, counts of repositories and packages, `not_checked[]`, `undecided[]`. Advisory: `source: "publisher"`, `publisher_only`, `publisher` (repository, original range, publication date). `totals.publisher_only` by severity and `totals.publisher_not_compared` |
| `dependencies.jsonl`, `remediation.json`, copies | No new field. They carry the advisory ID as for any other finding |
| `evidence.json` | Only when the object is present: one source row `publisher` for each project and scope, and the existing disagreement `advisory_absent_from_source` with `publisher` as the claiming source |

- The findings are derived inside `normalize()` from the raw file, so `ingest --raw` replays them
  offline and compares them byte for byte, as it does the audit tool's records.
- **Merge**, per package **and version**. When the audit tool reports that version with one of the
  advisory's IDs (GHSA or CVE), nothing is added. Otherwise the advisory joins the version's record,
  or a new record with scope, directness and paths from the lockfile graph. When the tool reports
  the same ID for another version or project, the publisher's advisory takes over the tool's ID
  list, so that `id`, totals and queries see one advisory. In the copy assessment
  (`assessCopy` in `audit/internal/facts/copies.go`) a publisher's range can make a copy affected but
  never takes part in `advisory_conflict`: two sources with different ranges are a union.
- **`publisher_only`** is written by the marshaller, like `id`, and has three values: `true` when OSV
  answered that it does not have the ID, `false` when OSV has it, and absent when OSV was not
  asked or did not answer ("not compared"). For a cached
  answer the saved OSV details decide between the first two. NVD does not count, because it lists a CVE without
  saying which package version is affected. The advisory is in all ordinary totals once and counts
  for `--fail-on`. `medium` is stored as `moderate`.
- **Fix of the record.** The named fixes of a package's publisher are folded into
  `Library.Fix` as `fillFixes` does it: with the library itself as `package`, the highest needed fix
  wins, and the source is `publisher`. This repeats until the target is `clear` for every saved
  publisher advisory of that package, also those that do not cover the installed version, but not
  those whose whole line is `undecided`, which section 5 keeps out of target selection, and not those that leave
  the installed version and every later one `undecided` (added 2026-12-30). When no
  named fix achieves that, the record has no target. An ID is in `unresolved` exactly when the final
  target, or the installed version without one, is `affected` or `undecided` for its advisory.
  An advisory that only the audit tool reports, without a named fix, stays there until enrichment,
  because a later source can name a higher one.
  An advisory whose whole line, or whose line from the installed version on, is `undecided` is not in it; it stands in
  `publisher_advisories.undecided[]` only.
  When the tool's fix is an upgrade of a parent package, the target stays and the ID is added to
  `unresolved`; the parent's target is checked against the parent's own advisories. The rule runs in
  `normalize()` and again after `fillFixes`, whose original stays in `tool_fix`. The
  final target is then held against the last affected versions of the other advisories. `audit enrich` on a
  folder with only `findings.json` applies it with the advisories in the records.
- **NVD guard.** The rule that takes no fix from NVD text for Composer looks at the project's
  ecosystem, no longer at the advisory's source, so that it holds for publisher advisories too.
- **Evidence.** The detector's rows and claims leave out advisories from the publisher.
- **Queries.** `audit query advisories --source publisher` filters. `audit query evidence` lists
  the source row.
- **Compare.** On a side where the package is installed, an advisory from the publisher counts as
  absent only when that side checked the package and the version is `clear`. Otherwise the row is
  inconclusive with `publisher_check_incomplete`. Where the package is not installed, the existing
  rules decide: a removed package is cleared, and a newly installed one is new.
- **Commands.** `audit run` and external `audit ingest` accept the flag. `ingest --raw` and `audit
  enrich` keep the saved check and refuse the flag. The saved file itself records that it was asked;
  the run options in `findings.json` do not change.
- **Schemas** stay at their versions with optional fields; an older bundle validates and replays
  with the bytes it has. An older Audit rejects a bundle that has the new fields, as is usual.

## 7. Targets

`candidateEvidence.Releases` (`audit/cli/candidate_evidence.go`) gives the evaluator the published
advisories of a package. The parts that are not `clear` join that list as intervals. A release is
rejected when any source covers it, so a publisher's wider range also counts for an
advisory the databases list. The same function serves the Node targets and the Python and PHP
plans. If no release is free, the existing reason `affected_release` says so. (Changed 2026-12-30: affected and
undecided parts join the list apart, see
[14, D-1](../initiatives/audit-remediation-planner/14-fixed-releases-that-do-not-fit.md#d-1--what-counts-as-no-release-with-a-fix).) A package that an
upgrade would newly bring in has not been checked with its publisher; the report states this limit.

The Python plan reads the saved pass again (`otherCandidateGraphsOnRuntime` in
`audit/cli/recommendation_inputs.go`) and would not see a package that only the publisher reports.
It gets the publisher's records there, with the fix as `fix_versions` and the affected intervals.
OSV-style intervals have no exclusive lower bound, so `>2` also rejects 2 itself, which is harmless.

## 8. Slices

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary checks |
|---|---|---|---:|---|---|
| 1 Contract | `audit-publisher-advisories` | `stage` | 3 | None | docguard |
| 2 Read ranges and match | `audit-publisher-match` | slice 1 | 8 | Design review | Recorded entries of section 2; no network code; no caller yet |
| 3 Fetch, map, save | `audit-publisher-fetch` | slice 2 | 30 | Matching | Every state; an entry without a package name; no request for a private package; token never saved |
| 4 Findings, totals, fix, evidence, queries, compare | `audit-publisher-findings` | slice 3 | 40 | Saved answers | A1, A2, A4, A5, A9, A11; old bundles keep their bytes |
| 4b Empty lists and lists of names | `audit-publisher-elsewhere` | slice 4 | 14 | Findings | A6 for empty lists; no request with a name that is not public |
| 5 Targets and plan | `audit-publisher-targets` | slice 4b | 12 | Findings | A3 in all ecosystems |
| 6 Report text and guides | `audit-publisher-report` | slice 5 | 25 | Targets | Verdict, run conditions, actions, marks, limits |

Slice 3 owns the change of the run manifest: it saves the answers and writes nothing to
`findings.json`. Slice 4 owns the findings and evidence schemas. Until slice 6 the flag's help
text says that the check is not finished: after slice 3 answers are only
saved, after slice 4 a covered release can still be an evaluated target, and after slice 5 the
report shows the findings without the mark and the list of unchecked packages. Slice 6 removes that text.

The report text of slice 6, in `report.html`, `digest.md` and `summary.md`: the verdict always gets its own
line, which without the check says "not checked"; run conditions
name repositories, packages not checked and the time; actions, affected packages and advisories
carry the mark and the link; advisories without a fix are left open; coverage and limits list the
packages not checked with their reasons. When the check is absent or not complete, "No known advisories
found", "The plan covers all …" and "No affected copy is in the selection" say so in the same paragraph,
or once in the last of them.

## 9. Acceptance

All with recorded answers and no live network.

- [ ] A1: `urllib3` 2.8.0, `undici` 8.12.4 and `egulias/email-validator` 4.0.4 give high
  `publisher_only` findings; 2.8.1, 8.14.1 and 4.0.5 give none (`TestPublisherFindings`).
- [ ] A2: PHPUnit 9.6.39 gives none and 9.6.32 one with the fix 9.6.33; axios 0.36.0 gives none from
  the advisory fixed in 0.31.1 and 1.15.1; axios 1.8.1 and marked 4.0.9 are `undecided`;
  next 16.5.2 and undici 8.14.1 have nothing undecided; `lodash.merge` gets nothing from `lodash`
  (`TestMatchRecorded`).
- [ ] A3: A release that a publisher's advisory covers is neither recommended nor shown as the fix,
  with and without `--remediation-facts`. One exception: the audit tool's own upgrade of a parent
  package stays, with the advisories it leaves open in `unresolved` (section 6). A Python
  plan names `urllib3` 2.8.1; marked 4.0.8 gets 4.0.10; next 15.3.0 gets 15.5.31 from the advisories that name it, never a
  placeholder, and not 15.5.31 when a saved advisory has only the fix `15.5.?`
  (`TestPublisherTargets`, `TestPublisherFix`).
- [ ] A4: The advisory is in the report, `findings.json`, the plan and `audit query advisories`,
  marked, and is counted once, also with two versions and two projects, and the copies of
  both versions are `affected` (`TestPublisherCounts`).
- [ ] A5: An older bundle reads as not checked, validates and replays with the bytes it has
  (`TestPublisherAbsent`).
- [ ] A6: A package without a readable source is listed, and no text calls the result clean without
  that note. `symfony/http-foundation` is checked with `symfony/symfony` (`TestPublisherMap`). A package
  that no list names is checked where its known advisories were published, or is
  `published_elsewhere` (`TestOrigins`, `TestOriginsOfUnnamed`, `TestOriginQuestions`). The three text outputs say so
  (`TestPublisherReport`, `TestPublisherSection`).
- [ ] A7: No request is made for a package that is not public. The token appears in no file, no
  output and no request but those to `api.github.com` (`TestPublisherPrivacy`).
- [ ] A8: Rate limit, offline, 404, 403, redirect, second page and broken answer each give their
  state, and none reads as clean (`TestPublisherStates`).
- [ ] A9: `ingest --raw` replays the findings offline; a changed raw file is refused
  (`TestPublisherReplay`).
- [ ] A10: Every range form of section 2 is read as described or is `undecided`; none is silently
  empty (`TestReadRange`).
- [ ] A11: `audit compare` does not call a publisher's advisory cleared without a check after; a
  removed package is cleared and a newly installed one is new (`TestComparePublisher`).

**Out of scope:** repositories outside GitHub, private packages, other advisory pages of a
publisher, packages that an upgrade newly brings in, and the remediation skill.

## 10. Choices

Settled for this stack; Q5 is a separate issue.

| Question | Built | Why, and what is next |
|---|---|---|
| Q1: Should the check run by default? | Only with `--publisher-advisories`, because the issue calls it optional and it adds requests to GitHub and, for Node, one per package to the npm registry | It stays optional, as #523 says. The installed skill will use the flag. A run without it says "not checked" |
| Q2: Which token variable? | A separate `ZAZZLES_AUDIT_GITHUB_TOKEN` | Keep it separate |
| Q3: Where do npm addresses come from? | At first the npm registry, one request per name. Since 2026-12-29 deps.dev first and npm as the fallback, by the owner's decision ([#965](https://github.com/zazzcode/zazzles/issues/965)) | npm stopped a project with 1,317 packages at its limit; deps.dev did not. Audit uses its stable API and asks for the newest version, because an installed version can name a project that the package has left. The request for many packages is an alpha version and is not used |
| Q4: Should an unfinished check fail the run? | No. The exit code stays as it is; the state says what is missing | Keep it. A rate limit is no fault of the project |
| Q5: What if every release is covered? One medium axios advisory (`>=1.16.0`, no fix) leaves none of its releases free | No target, as the issue asks. The report names the advisory that blocks | Name the release that leaves the least open, marked as still covered, in a later change |

## 11. For the remediation skill

The issue asks for the skill change in its own pull request, which is not part of this stack. The
skill reads `publisher_advisories.state`, `.not_checked[]` and
`.undecided[]`, `advisories[].source`, `.publisher_only` and `.publisher`, and
`totals.publisher_only`. An absent object means not checked. An absent `publisher_only` on an advisory
from the publisher means not compared with OSV.
