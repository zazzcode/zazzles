# Dependency Audit 25: Check every installed package against its publisher's own advisories

**Issue:** #523
**Feature:** Dependency Audit (`audit/`), [series index](README.md)
**Integration branch:** `stage`
**Delivery topology:** one stack of six draft pull requests ([slices](#8-slices))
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
| How are ranges written? | By hand. `>=1.26.0, <2.8.1`; `<=2.0.5,>2`; `> 1.1.1 < 2.0.0`; `7.0.0 < 7.29.0; 8.0.0 < 8.9.0`; `>1.0.0,<1.44.7  \|\| >2.0.0,<2.15.3`; `≤ 3.4.1`; `18.0.0,18.0.1`; `12.5.21`; `>=1.13.0` with the fix `>=1.20.0`; and `>= 16.0.0 < 16.3.?`, which nobody can read |
| Can a range be too broad? | Yes. GHSA-vvj3-c3rp-c85p has the PHPUnit entries `<= 8.5.51` to `<= 12.5.7`, one per release line. 9.6.39 lies in three of them and is fixed since 9.6.33 |
| Where is an npm repository address? | `registry.npmjs.org/<name>/latest` holds it in about 7 KB. The lockfiles do not hold it |

## 3. Source and lookups

**Who is looked up.** The installed copies come from the saved lockfiles, with the same readers
that fill the SBOM (`inventory` in `audit/internal/sbom/cyclonedx.go`) and the copy graphs, which
say whether a copy comes from a public registry (`facts.Node.Public`). For npm, pnpm and Yarn the
configured registry must be public too (`PublicRegistryFor`), for Python the public PyPI defaults.
A package that is not proven public is never looked up and is listed as `not_public`.

**From package to repository**, one address per package name:

| Ecosystem | Address | Request |
|---|---|---|
| PHP | `source.url`, then `support.source`, in the saved `composer.lock` | None |
| Python | `project_urls` of the PyPI document (`CandidatePackage.Repository` reads it today) | Existing registry client and cache |
| npm, pnpm, Yarn | `repository` in `registry.npmjs.org/<name>/latest` | One small request per package name, cached for 7 days |

The npm request holds only the package name and goes to a registry Audit already asks. Only an
address on `github.com` is used. Packages of one repository share one lookup. A repository speaks
only for packages whose own metadata names it: its advisory about another package is ignored.

**The advisory request** is `GET https://api.github.com/repos/OWNER/REPO/security-advisories`
with `state=published&per_page=100` and up to 10 pages. It holds the public repository name and
nothing about the user or the project. Up to 8 run at a time, direct dependencies first. A
redirect is followed at most twice and only on `api.github.com`. Bodies stop at 16 MiB. The
retries are those of `enrich.Client`. The check ends after 3 minutes; the rest is `failed` with
`time_limit`.

**Rate limit.** At the first answer that says the limit is used up, no further request starts.
The packages left are `rate_limited`. Audit does not wait for the next hour. Answers are kept in
the shared cache for 24 hours, so a later run continues where this one stopped. Every reduced
answer carries the time it was fetched.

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
| `done` | Every installed package was checked |
| `partial` | Some were checked; the others are listed with their reasons |
| `rate_limited` | The limit stopped the check; the counts say how far it came |
| `failed` | Nothing could be checked although the network was allowed |
| `offline` | `--offline`, and at least one package had no saved answer |
| `not_requested` | The flag was not given. Also how every older bundle reads: "not checked" |

| Package reason | Meaning |
|---|---|
| `no_repository`, `not_on_github` | No usable address, or one elsewhere |
| `not_public` | A private or unproven source; no request was made |
| `repository_not_found` | 404: missing, private or renamed away |
| `no_access` | 401, 403 or 451 without a used-up limit |
| `rate_limited`, `offline`, `failed` | As above; `failed` carries a short cause |
| `inventory_incomplete` | The lockfile could not be read in full (on the project, no package name) |

An advisory whose range cannot be read is `undecided`: listed with package, ID, link and the
original text, counted neither as a finding nor as clean, and kept out of target selection,
because it would block every version.

## 5. Matching

Implemented in one place, `audit/internal/publisher`, as a pure function of the saved answers.

1. **Name.** The entry's ecosystem and name must equal the package's, normalized as Audit does
   (PEP 503 for Python, lower case for Composer). An entry with the right name and the ecosystem
   `other` is `undecided`.
2. **Read the range.** `;` and `||` separate alternatives. A comma or space joins bounds. A bare
   version before `<` or `<=` is a lower bound. Only bare versions are a list of exact ones. A
   bound with fewer than three parts is completed for npm. Anything else is unreadable.
3. **Read the fixes** in the same way: a list of versions, each with an optional `>=`.
4. **Take the fixed releases out.** A range that contains one of the advisory's own fixed versions
   `F` is broader than the publisher means. The part from `F` to the end of its release line is
   not affected. The line is the major version when that major has one fix over all entries of the
   advisory, and the minor version when it has several, or when the major is 0. Two fixes in one
   minor line take nothing out. In a range without an upper bound, everything from the highest fix
   on is not affected.
5. **Decide** with the version order Audit has for the ecosystem. What is left is the affected
   range: it is written in the ecosystem's own syntax as the advisory's `affected`, and the
   publisher's text is kept beside it.
6. **The fixed version** is the lowest fix above the installed version in its line, else the lowest
   above it, and never one that this advisory still covers. Without one the finding has no fix.

Step 4 can only make the range smaller where the publisher names a fix, and rule "minor when
several" keeps `15.1.3` affected when both `15.0.5` and `15.1.9` are fixes.

## 6. Data

| File | Change |
|---|---|
| `raw/publisher-advisories.json` | New. The packages with their address and state, and for each repository the time, the state and the reduced entries for installed names: ID, CVE, severity, CVSS, CWE, title, link, publication date, ranges and fixes as written. Bound in `raw/run.json` by path and SHA-256 (`publisher_advisories`) |
| `findings.json` | Optional top-level `publisher_advisories`: state, time span, counts of repositories and packages, `not_checked[]`, `undecided[]`. Advisory: `source: "publisher"`, `publisher_only`, `publisher` (repository, original range, publication date). `totals.publisher_only`: advisories by severity |
| `dependencies.jsonl`, `remediation.json`, copies | No new field. They carry the advisory ID as for any other finding |
| `evidence.json` | One source row `publisher` for each project and scope, and the existing disagreement `advisory_absent_from_source` with `publisher` as the claiming source |

- The findings are derived inside `normalize()` from the raw file, so `ingest --raw` replays them
  offline and compares them byte for byte, as it does the audit tool's records.
- **Merge.** When the audit tool already reports the package with one of the advisory's IDs (GHSA
  or CVE), nothing is added and nothing counted. Otherwise the advisory joins the package's
  record, or a new record with scope, directness and paths from the lockfile graph.
- `publisher_only` is written by the marshaller, like `id`: the source is `publisher` and OSV did
  not return the ID. The advisory stays in all ordinary totals once and counts for `--fail-on`;
  `totals.publisher_only` says how many of them are in this class. NVD does not end the class,
  because it lists a CVE without saying which package version is affected.
- **Queries.** `audit query advisories --source publisher` filters. `audit query evidence` lists
  the source row.
- **Compare.** An advisory from the publisher counts as cleared only when the after side checked
  that package. Otherwise it is inconclusive with `publisher_check_incomplete`.
- **`audit enrich`** keeps the saved publisher check and does not repeat it.
- **Schemas** stay at their versions with optional fields; an older bundle validates and replays
  with the bytes it has. An older Audit rejects a bundle that has the new fields, as is usual.

## 7. Targets

`candidateEvidence.Releases` (`audit/cli/candidate_evidence.go`) gives the evaluator the published
advisories of a package. The saved publisher advisories join that list as affected intervals. A
release is rejected when any source covers it, so a publisher's wider range also counts for an
advisory the databases list. The same function serves the Node targets and the Python and PHP
plans. If no release is free, the existing reason `affected_release` says so. A package that an
upgrade would newly bring in has not been checked with its publisher; the report states this limit.

## 8. Slices

| Slice | Branch | Base | Est. counted | Boundary checks |
|---|---|---|---:|---|
| 1 Contract | `audit-publisher-advisories` | `stage` | 3 | docguard |
| 2 Read ranges and match | `audit-publisher-match` | slice 1 | 8 | The recorded entries of section 2, no network code |
| 3 Fetch, map, save, replay | `audit-publisher-fetch` | slice 2 | 28 | Every state; no request for a private package; token never saved; replay without network |
| 4 Findings, totals, evidence, queries, compare | `audit-publisher-findings` | slice 3 | 38 | Issue acceptance for findings and counts; old bundles keep their bytes |
| 5 Targets and plan | `audit-publisher-targets` | slice 4 | 10 | A covered release is not recommended, in all ecosystems |
| 6 Report text and guides | `audit-publisher-report` | slice 5, with `audit-report-open-findings` merged in | 25 | Verdict, run conditions, actions, marks, limits |

After slices 1 to 3 have merged, `stage` can fetch and save the answers and states the result in
`findings.json`, and the flag's help says that findings follow. Slice 4 owns the change of the
findings and evidence schemas; slice 3 owns that of the run manifest.

The report text of slice 6: the verdict gets its own line for `publisher only`; run conditions
name repositories, packages not checked and the time; actions, affected packages and advisories
carry the mark and the link; advisories without a fix are left open; coverage and limits list the
packages not checked with their reasons.

## 9. Acceptance

All with recorded answers and no live network.

- [ ] A1: `urllib3` 2.8.0, `undici` 8.12.4 and `egulias/email-validator` 4.0.4 give high
  `publisher_only` findings; 2.8.1, 8.14.1 and 4.0.5 give none.
- [ ] A2: PHPUnit 9.6.39 gives none; 9.6.32 gives one with the fix 9.6.33.
- [ ] A3: A release that a publisher's advisory covers is not recommended.
- [ ] A4: The advisory is in the report, `findings.json`, the plan and `audit query advisories`,
  marked, and is counted once. An ID the audit tool reports is not added again.
- [ ] A5: An older bundle reads as not checked, validates and replays with the bytes it has.
- [ ] A6: A package without a readable source is listed, and no text calls the result clean
  without that note.
- [ ] A7: No request is made for a package that is not public. The token appears in no file, no
  output and no request but those to `api.github.com`.
- [ ] A8: Rate limit, offline, 404, 403, redirect, second page and broken answer each give their
  state, and none reads as clean.
- [ ] A9: `ingest --raw` replays the findings offline; a changed raw file is refused.
- [ ] A10: Every range form of section 2 is read as described or is `undecided`.
- [ ] A11: `audit compare` does not call a publisher's advisory cleared without a check after.

## 10. Questions for the owner

What is built does not depend on the answers.

| Question | Built now | Recommendation |
|---|---|---|
| Q1: Should the check run by default? | Only with `--publisher-advisories`, because the issue calls it optional and it adds requests to GitHub and, for Node, one per package to the npm registry | Switch it on by default after the live check, since a project that does not ask still gets "no known advisories" |
| Q2: Which token variable? | A separate `ZAZZLES_AUDIT_GITHUB_TOKEN` | Keep it separate |
| Q3: Where do npm addresses come from? | The npm registry, one request per name | Keep it. deps.dev answers many packages in one request, but it is a new receiver of package names and versions and that call is an alpha version |

## 11. For the remediation skill

The skill changes elsewhere. It reads `publisher_advisories.state`, `.not_checked[]` and
`.undecided[]`, `advisories[].source`, `.publisher_only` and `.publisher`, and
`totals.publisher_only`. An absent object means not checked.
