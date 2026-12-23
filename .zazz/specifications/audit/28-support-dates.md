# Dependency Audit 28: Show until when a version line gets security fixes

**Issue:** #499
**Feature:** Dependency Audit (`audit/`), [series index](README.md)
**Integration branch:** `stage`
**Delivery topology:** one stack of five draft pull requests ([slices](#8-slices))
**Drafted:** 2026-12-23
**Evaluator change:** none. No recommended version, order, count or exit code changes.

## 1. Outcome

For every direct dependency, Audit says until when the installed version line gets security fixes,
and the same for each version it proposes: the fix, the target and every alternative. When no date
is known it says "unknown". It warns when a line has ended or ends within twelve months. When the
target is on an older line, it also names the newest release that the release age allows, if the run
read the package's list of releases.

The owner decided (2026-12-23): Audit only **shows** the date; the publisher's own date wins where
two sources differ; "unknown" never reads as supported.

## 2. Source, measured 2026-12-23

[endoflife.date](https://endoflife.date/docs/api/v1/) lists release lines and their end dates. Its
data is under the MIT licence, which asks for the copyright notice in copies. One public document
(`/api/v1/products/full`, 3.1 MB) holds all 490 products with their package URLs.

| Question | Result |
|---|---|
| How many products name an npm, PyPI or Packagist package? | 56, with 31 npm, 5 PyPI and 21 Composer package URLs and 601 lines. Express, React, Next.js, Django, Laravel and Twig are there. Flask, SQLAlchemy, Doctrine and Mongoose are not |
| Is a similar name safe? | No. The product `mongodb` is the server, not the npm driver. It has no npm package URL |
| Does every line have an end date? | No. 66 lines are listed as supported without a date, such as React 15 to 19. 52 are ended without a date |
| What does the date mean? | The last day of the last free support phase. The site calls a line ended from the day after |
| Is it always the publisher's date? | No. It has no date for Express 4, for which [Express states December 2027](https://expressjs.com/en/support/). It names no Composer package for Symfony. Next.js 15, Django, Laravel, Angular and Symfony agree. For Next.js 16 its 2027-10-22 is not stated by the publisher, whose page gives only a release date and "two years" |
| Do a product's line numbers always fit the package it names? | No. `@fortawesome/fontawesome-svg-core` 1.2 is Font Awesome 5, but the source's line `1` is Font Awesome 1, which has ended. Compared with the registries, no other package was found with a different numbering |

## 3. A snapshot in the binary, no request

| | Snapshot built into Audit | Request during the run |
|---|---|---|
| Data leaves the machine | Nothing | Which packages a project uses, unless the whole list is read |
| Offline, replay, tests | The same everywhere | Needs a cache, states and saved answers |
| Age | As old as the last refresh | Hours |
| Precedent | [Runtime schedules](19a-schedule-provenance.md) work this way | Advisories |

Support dates change a few times a year and are published long before they take effect, so Audit
uses a snapshot. It is refreshed together with the runtime schedules. There is no flag, no cache
and no network state. Its retrieval date is the oldest day on which one of its sources was read, so
refreshing only one source does not make it look new. More than 90 days after that date, at the
assessment time, the snapshot is `stale`, and the output says so. A package or line that is missing
from it is `unknown`.

**Files**, in a new package `audit/internal/support`:

- `support-dates.json`: the generated snapshot that is built in, with the schema
  `zazzles.audit.support-dates/v1`.
- `testdata/sources/endoflife.json`: the 56 products reduced to name, package URLs, the name of
  the `eol` phase, and per line name, `isEol`, `eolFrom` and the name of the latest release.
- `testdata/sources/publishers.json`: what publishers state themselves (section 4).
- `testdata/sources/sources.json`: address, version, digest, licence and retrieval date of each.
- `LICENSE-endoflife.date`: the MIT notice.

A test generates the snapshot from these files and compares it byte for byte. A maintainer downloads
the full document by hand, and an opt-in test reduces it. The refresh also lists each line whose latest
release is not in the package's registry. A person checks whether the numbering differs, and the
generator leaves out such lines by a reviewed list with a reason (first entry: lines 1 to 5 for
`@fortawesome/fontawesome-svg-core`). The [contributor guide](../../../docs/contributing.md) gets the
steps. No test uses the network.

## 4. Which date counts

**"Security fixes" means the last phase that is free for everyone**, the source's `eol` phase. Its
name differs by product ("Security Support", "Maintenance LTS", "Critical Support"). The generator
accepts only the names listed in its code, so a new name is read by a person first. The end of active
support (`eoas`) is not used, because security fixes continue. Paid support (`eoes`) is not used and
never extends a line; the documentation says so.

**The publisher wins.** `publishers.json` holds, per publisher, the page address, the day it was read, a
short note of what the page states, and the lines with their dates as stated. A month stays a month. Its
date replaces the other source's date for that line. When the publisher says that a line has ended,
without a date, a later date of the other source is dropped. Any other line that the publisher does not
date keeps the date of endoflife.date, and that is then its named source. Only a stated date counts: Audit does not calculate one from a policy such as "two years". Read for the first snapshot: Next.js,
Express, Django, Laravel, Angular and Symfony.

**Which package.** Only the exact package URL that a source states, compared after the ecosystem's name
normalization. A publisher record can state further packages, with the evidence: Symfony's
`composer.json` declares the components it `replace`s at `self.version`, so they share its lines. The
same holds for `illuminate/*` in `laravel/framework`. The lists differ by line, so a package gets only
the lines whose `composer.json` declares it: `symfony/amazon-mailer` gets 4.4 and not 5.4. All others
stay unknown, also when the name is close (`react-dom`). An npm alias is looked up by the real package
name. A git, URL or path dependency is not a registry release and is `unknown`, also when the lockfile
gives it a name and a version. The same holds for a copy whose public registry source is not proven,
because a private package can have the same name. The proof is the one that the candidates use. A
requirements file, `poetry.lock` or `pdm.lock` often names no index. There the proof is that neither the
pip, uv and PDM settings nor the index settings in `pyproject.toml`, also one in a folder above the project
or above the audited folder, name another index. Both are saved today
only with `--remediation-facts`, so the run reads both and saves one answer per project with the snapshot
(section 6). For a requirements file this can be stricter than the candidates are: it then says "unknown".
Index lines in a requirements file are read from its saved copy. A `pyproject.toml`
that exists but cannot be read is no proof.

**Which line.** A line matches when its numbers are the first numbers of the version. The longest match
wins, so `3.2.1` belongs to `3.2` and not to `3`, and `2.10` never matches `2.1`. A prerelease is
`unknown`, except on a line that has ended. A version without a listed line is `unknown`, also when a
neighbouring line is listed.

## 5. Status

The status is computed for the assessment time in UTC, which is saved with the snapshot (section 6). It is
not computed for `generated_at`, because `ingest --raw` sets that to the time of the replay.

`until` is the last day with security fixes. The runtime schedules record the first day without them, so
the texts must not treat the two dates alike.

| Status | Meaning |
|---|---|
| `supported` | A stated end more than twelve months away |
| `ending` | A stated end within twelve months. For an end that is only a month, from twelve months before its first day until the month is over |
| `ended` | The last day has passed, or the source says "ended" without a date |
| `unknown` | Everything else, always with a reason |

| Reason of `unknown` | Meaning |
|---|---|
| `no_policy` | No source names this package |
| `line_not_listed` | The package is known, the version's line is not |
| `no_end_date` | The source lists the line as supported and states no end. This is not `supported`, because nobody has said until when |
| `prerelease` | A prerelease of a line that has not ended |
| `not_a_release` | A git, URL, path or workspace dependency, or a version that cannot be read |
| `source_not_public` | The copy does not provably come from the public registry |
| `not_pinned` | The dependency is declared, but the saved files name no installed version |

An unknown date is never guessed from a recent release, a missing deprecation notice or a
neighbouring line.

## 6. Data

**One support object**, the same everywhere:

```json
{"status": "ending", "line": "15", "until": "2027-01-31",
 "source": "https://nextjs.org/support-policy", "checked": "2026-12-23"}
```

`until` is the last day (`YYYY-MM-DD`) or month (`YYYY-MM`) with security fixes. `reason` is present for
`unknown`. `line`, `until`, `source` and `checked` are absent when there is none.

| File | Change |
|---|---|
| `raw/run.json` | Optional `support_dates`: `assessed_at`, `sha256`, the whole snapshot inline, as `runtime_schedules` does, and `public_defaults`: the directories of the Python projects whose settings and `pyproject.toml` lead only to the public index |
| `findings.json` | Optional `projects[].support`: `as_of`, `snapshot` (its ID), `retrieved`, `stale` and `packages[]`, or `reason` (`no_lockfile`, `lockfile_not_readable`) without rows |
| `dependencies.jsonl` | A `dependency` record gets `support` with `installed` and `target`; each alternative gets its own `support` |

- **`packages[]`** has one row for each direct dependency and installed version: `name`, `version`,
  `scope`, `support`, `proposed[]`, and `newest` or `newest_reason`. Unknown rows are listed too, also for a declared
  dependency without a readable release (`not_a_release`, `not_pinned`), which the existing inventories
  leave out. Where the saved files do not say which packages are direct, as in a plain requirements file
  or `Pipfile.lock`, or a Python lockfile in a run without `--remediation-facts`, which does not save
  `pyproject.toml`, every installed package is listed and marked `directness_unknown`. A project
  without a readable lockfile or requirements file has the `reason` instead of rows: `no_lockfile` when there
  is none, `lockfile_not_readable` when it was not saved or its format is not supported, such as a pnpm
  lockfile before 9.0. When only some inputs of a Python project could be read, their rows are listed and
  the `reason` is present too, so that the gap is visible.
- **`proposed[]`** lists the versions Audit proposes for that package, each with its `support` and a
  `role`: `fix` (the record's own fix), `recommended` or `alternative` (from `remediation.json`). A
  `fix` is listed under the package that it names, which for npm can be the direct parent of the
  affected package, and never under the affected package. With several installed versions of that
  parent it is listed under those below the fix. This is where Python and PHP targets are,
  since those projects have no records in `dependencies.jsonl`.
- **`newest`** has `version`, `published`, `support` and `affected`. It is the highest version that is
  stable, not deprecated, yanked or without files, and old enough for the project's release age. It is
  written when it is higher than the recommended target and on another line; without a recommended
  target the `fix` counts, else the installed version. It is on another line when the source's line of
  the target does not match it, also when its own line is not listed yet (Django 5.3 beside line 5.2).
  Without a listed line of the target, the major version decides, below 1.0 the minor version.
  - The data comes only from the saved candidate inputs. Nothing is requested for it, because a further
    lookup would change what the candidates are judged on. So it needs `--remediation-facts`, and most
    direct dependencies without a finding have none.
  - `newest_reason` says why there is no answer: `not_captured`, `list_incomplete` or
    `no_eligible_release`. `list_incomplete` also counts when a higher stable release cannot be judged,
    because its publish time (Node projects with a release age) or its yanked status is unknown. The next
    lower release is then not called the newest. When the target is on the newest line, both fields are absent.
  - Audit has no release age for Python and PHP and does not save publish times for them. There
    `published` is absent, and the reports say that the age was not checked.
  - `affected` says whether a known advisory covers it, and is absent when that was not checked.
  - It is information, not advice. The newest line can end before the target's line: Django 6.1 ends in
    December 2027, 5.2 in April 2028.
- **Replay.** `run` and `ingest` of external files save the snapshot of the binary and the assessment
  time. `ingest --raw`, `audit enrich` and `audit report` use the saved snapshot and the saved time,
  never those of the binary or the clock. The digest is checked. The release age of `newest` uses
  `candidate_assessed_at`, as the candidates do. The support fields are derived again at publishing, so
  the comparison of a replay with its evidence leaves them out, as it does for `release_age_policy`. A
  bundle without a snapshot gets no support fields and reads as "not recorded". `audit enrich` without
  `raw/` changes fixes and drops the remediation, but has no snapshot, so it removes the support fields.
- **Schemas** stay at their versions with optional fields.
- **Limits.** Support objects do not count toward the 4 KB of a record, as workspace member lists do not.
  Otherwise they would push out references, or stop the whole digest when a record no longer fits. Their
  number (at most five in a record) and the length of each field are bounded by the schema.

## 7. Reports

Written in the last slice. `summary.md` and `report.html` have a "Support dates" section, apart from the
findings and also in a project without findings. It lists each package with an ended or ending line, a
proposed version, or a newer line: the end for the installed and each proposed version and the newest release, or "end unknown" with
the reason. A fix that Audit does not recommend is called "Fix target", not "Proposed". It counts the other packages, the unknown ones apart,
and the requirement lines that Audit could not check. `digest.md`, which the remediating agent reads
first, has one short list before the action tables: the warnings, and the names of the listed packages with an unknown end. It is the
first part to collapse when the digest is over its limit.
Warnings come first in every list. The short form of `digest.md` and `summary.md` keeps the counts of the warnings, of the unknown
ends and of the projects without readable inputs, and the day and age of the dates.

All three name the oldest day on which a date was read, say when the snapshot is stale, and name the day for which the status was
computed, because `audit enrich` can propose a version months later. A row with `directness_unknown` is
not called a direct dependency. Next to the newest release they say when its line ends before the line of the proposed or installed version,
when a known advisory covers it, and when its age or advisories were not checked. The address of the source stays in `findings.json`.

New columns and flags in the action tables of `digest.md` are not part of this work ([#567](https://github.com/zazzcode/zazzles/issues/567)).

## 8. Slices

| Slice | Branch | Base | Est. counted | Prerequisites | Boundary checks |
|---|---|---|---:|---|---|
| 1 Contract | `audit-support-dates` | `stage` | 3 | None | docguard |
| 2 Snapshot and lookup | `audit-support-snapshot` | slice 1 | 12 | Design review | A2, A3, A4, A7; no caller yet |
| 3 Save and list | `audit-support-findings` | slice 2 | 18 | Lookup | A1 for installed and proposed, A5, A6, A8 |
| 4 Records in `dependencies.jsonl` | `audit-support-records` | slice 3 | 10 | Saved snapshot | A1, A5 for records |
| 5 Reports | `audit-support-report` | slice 4 | 20 | Records | A9, A10 |

Slice 2 owns the snapshot schema, slice 3 the findings and run schemas, slice 4 the record schema.
After slices 3 and 4 the data is in the files and the reports do not mention it yet.

## 9. Acceptance

- [ ] A1: At 2026-12-23, `next` 13 is `ended` (2024-12-21), 15.5.31 is `ending` (2027-01-31, source
  nextjs.org) and 16.4.6 is `ending` (2027-10-22), each with source and date (`TestSupportNext`,
  `TestSupportRecords`, `TestSupportRecordAlternative`).
- [ ] A2: Before, on and after an end day, an end month and the twelve-month limit the status is as in
  section 5, in UTC (`TestStatus`).
- [ ] A3: `mongodb` and `react-dom` on npm are `no_policy`. `symfony/http-foundation` 5.4 ends 2029-02
  and `symfony/polyfill-mbstring` is `no_policy`. React 18 is `no_end_date`. Express 4 ends 2027-12
  from expressjs.com. `@fortawesome/fontawesome-svg-core` 1.2 is `line_not_listed`, not `ended`. A git
  copy of `express` is `not_a_release` and one from a private registry `source_not_public`. No unknown
  result has a date or the word "supported" as status (`TestLookup`).
- [ ] A4: The generated snapshot equals the committed one. A changed source file, an unlisted phase
  name, a duplicate package or a malformed date fails (`TestSnapshotGenerated`, `TestGenerateRejects`).
- [ ] A5: Recommendations, targets, order, counts, requests, candidate inputs and exit code are the same
  with and without the snapshot. A record at the size limit keeps its references
  (`TestSupportChangesNoTarget`, `TestSupportKeepsReferences`).
- [ ] A6: A replay after an end day has passed, and with another snapshot in the binary, gives the same
  support objects, though `generated_at` is new. A changed saved snapshot is refused. An older bundle
  gets no support fields, and `audit enrich` without `raw/` removes them. Without `--remediation-facts`,
  `Django==5.2` in a requirements file has its date in the run and in the replay, and is
  `source_not_public` when the pip settings name another index. So is `django` in a `pdm.lock` without file
  addresses when `pyproject.toml` names a private `[[tool.pdm.source]]` or cannot be read (`TestSupportReplay`,
  `TestSupportPython`).
- [ ] A7: The package makes no request and has no import that could (`TestNoNetwork`).
- [ ] A8: `newest` skips a release that is too new, deprecated, yanked or a prerelease, and names 16.x
  beside a 15.x target. At 2026-12-23T12:00Z it names 8.0.0, published on 2026-12-21, beside `mongodb` 2.2
  with the default release age of one day, and a 7.x with one of seven days. It names a release whose line is not listed yet, is absent when the target is on the newest line,
  and gives each `newest_reason`. An npm release without a publish time gives `list_incomplete`. For Python and PHP it has no `published` (`TestSupportNewest`).
- [ ] A9: The digest and both reports show the dates, the warning, "unknown", a stale snapshot, the
  day of the status, a project with `lockfile_not_readable`, a row with unknown directness, a newest release that ends before the target and one
  whose age or advisories were not checked; an older bundle says "not recorded" (`TestSupportReport`, `TestSupportTexts`, `TestSupportTextsGaps`, `TestSupportCollapsed`,
  `TestSupportNoWarning`, `TestSummarySupport`).
- [ ] A10: A page in `docs/audit/reference/rules/`, linked from `docs/audit/rules.md`, says in plain words
  what Audit shows, where the date comes from and what an unknown date means, with a short example. It is
  in slice 5, where users first see the dates in a report.

**Out of scope:** changing a recommendation because of a date, transitive dependencies, a request for
current dates during a run, paid support, runtimes (they have their own schedules), and the remediation
skill.

## 10. Question for the owner

What is built does not depend on the answer.

| Question | Built now | Recommendation |
|---|---|---|
| Q1: Should packages that no source names, such as `react-dom` or `@angular/common`, get the dates of their main package? | No, they are "unknown" | Add them later one publisher at a time, only with the publisher's own statement that they share its versions |

## 11. For the remediation skill

`projects[].support.packages[]` in `findings.json` for all ecosystems: `support`, `proposed[]` and
`newest`. For npm, pnpm and Yarn also `support` and `alternatives[].support` in `dependencies.jsonl`.
An absent object means that the bundle did not record support dates, not that a line is supported.
