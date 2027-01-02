# Audit remediation planner 13 — One set of versions for pinned Python packages

**Worktree / branch:** `audit-remediation-planner` · a branch for each slice, see [the slices](#files-and-size) · **Base:** the last merged slice of the
[implementation plan](implementation-plan.md)
**Feature:** [Audit remediation planner](index.md) · **Integration branch:** `stage`, merged by a person
**Drafted:** 2026-12-29 (model: Claude Opus 5.6) · **State:** 13-1 built on 2026-12-30 and repaired after three reviews; 13-2 built on 2026-12-30 and repaired after three reviews; 13-3 built on 2027-01-01, decided by the lead and not yet seen by the owner; 13-4 built on 2026-12-30 and repaired after two reviews; 13-5 built on 2026-12-30 and repaired after two reviews. The owner accepted the idea on 2026-12-29 and
put the work right after the two runtime slices 03f-1 and 03f-4. So it stands before 03c, and its numbers are measured on that base
**Follows:** [03d](03d-audit-data.md), [03f](03f-runtime-sources.md)

[Test](#what-the-test-showed) · [Decisions](#decisions) · [Tests that change](#existing-tests-and-saved-outputs-that-change) ·
[Acceptance](#acceptance) · [For the owner](#decisions-for-the-owner) · [Not verified](#not-verified)

## Capability

A Python project with a flat `requirements.txt` gets a plan. Audit looks for one complete set of versions that fixes the vulnerabilities and
fits together. The set is one planned pull request. If there is no such set, the plan says so and names what stands in the way.

Today such a project has "No ordered plan": the file does not say which package brought in which, and a move gives a range and no release
([03d, D-4](03d-audit-data.md#d-4--no-ordered-plan-for-pinned-python-packages)). With a set, nobody needs to know which package brought in which.

| In | Not in |
|---|---|
| Flat requirements files, with their includes and constraints files | [Other forms](#d-6--other-forms) |
| The set for the Python version that the project has | Whether to raise that version ([03f](03f-runtime-sources.md)) |
| [One evaluation](#d-7--one-evaluation-for-the-steps-and-the-counts) for the steps and the counts of every Python plan, also with a lockfile | |
| Steps, one planned pull request, the words of the page | Which advisories exist, and which release fixes them. The evaluator stays as it is |
| | Installing anything. The Agent installs and tests the set later |

Nothing here calls a model, needs an account or costs money.

## What the test showed

On 2026-12-29, with copies of the three sample files, the fixes that Audit named that day, and each project's Python and Linux. pip 26.2.2 ran on
Python 3.15 as `pip install --dry-run --ignore-installed --only-binary=:all: --report`. Nothing was installed or built. A throwaway search of about 100
lines did the same on PyPI's data with the rule of [D-2](#d-2--what-the-search-does).

| | ThreatByte, 3.13 | capital, 3.9 | Damn-Vulnerable-GraphQL-Application, 3.10 |
|---|---|---|---|
| Different pins, of them with a fix | 5, 4 | 16, 3 | 46, 13 |
| Pins without any wheel | 0 | 2: `slugify`, `pypika` | 4, one of them `promise`, which others need |
| pip, the file with the fixes | One set | None: stops at the pins without a wheel | None: the same |
| The same, those pins replaced by empty stand-ins | One set | One set | None: four pins stand in the way |
| Other pins that move: pip, all loosened | 1 of 1 | 12 of 13 | 20 of 33 |
| Other pins that move: pip, only what must be loosened | 0 | 0 | 4, **one of them wrong** |
| Other pins that move: the search | **0** | **0** | **3**: `itsdangerous` 2.2.0, `pluggy` 1.5.0, `simple-websocket` 0.10.0 |
| Requests of the search to `pypi.org`, and wheel metadata files | 39 and 9 | 52 and 10 | 57 and 16 |
| Time of the requests to `pypi.org`, one after another | 4.5 s | 5.7 s | 4.2 s |

What else it showed:

- **A wrong move.** `gevent` 23.9.0 needs `greenlet` 3 only from Python 3.12 on. pip reads such conditions with the Python that runs pip, not with
  `--python-version`. So it moved `greenlet` for a project on 3.10, and it refused the right set.
- **"As near as possible to today" is not something pip can be asked for.** It takes the newest release that fits. Two ways around it gave the same four moves:
  to read which pins its message names (5 runs, 4.9 s), or to use only its exit code and halve the list of loosened pins (20 runs, 18.6 s).
  The first way fails when the message names the pin in another sentence. That happened in a made-up case.
- **The machine counts.** Without `--platform`, pip on a Mac finds no wheel of `asyncpg` 0.26.0 for capital, which runs on Linux.
- **Two Python versions give two answers.** ThreatByte on 3.9 has no set: `requests` 2.33.0 needs 3.10. The other three fixes fit there.
  Damn-Vulnerable-GraphQL-Application on 3.13 also moves `greenlet`, and `gevent` 23.9.0 has no wheel there.
- **Two runs over a minute apart were equal**, for pip and for the search. A new release can change either one. With a fixed latest upload
  time the sets were the same too.
- **No set:** pip ends with exit code 1 and "ResolutionImpossible" or "No matching distribution found". pip 21.2.4 ends with "no such option: --dry-run".
- **PyPI's project data says too little.** `requires_dist` is `null` for `alembic` 1.8.1, whose wheel names SQLAlchemy and Mako. The metadata file beside the wheel has it.

## Decisions

### D-1 — A search in Go, not pip

| | pip | uv (not tried) | Go |
|---|---|---|---|
| Needs on the machine | pip 22.2 or later, found and checked | A new tool for each user | Nothing new |
| Conditions of the project's Python | No, see above | Probably | Yes. `PythonRequirementActive` exists |
| Nearest to today | Many runs, or reading messages | Partly | Yes, by the order of the candidates |
| A pin without a wheel | Stops everything, or builds it | Probably can be overridden | Is kept, and its needs are "not known" |
| Runs foreign code | Not with wheels only and no address lines | The same | Never. It reads text |
| Replay without a network | Only from a saved answer | The same | Runs again on the saved facts |
| Cost | A process with many conditions | The same | A search that we own and must test |

**Decision.** Go. **Why:** it gave the better answer on the samples, needs no tool, and Audit already has the hard parts: the order of Python versions,
ranges, conditions, requirement lines and wheel tags in `audit/internal/model`. The owner prefers Go only.

- **The risk:** the search is ours, and a general resolver is a large thing. This one is small because it starts from a file that works today. On the samples it
  never had to go back on a choice. Asked for the newest releases instead, it reached 20,000 tries without an answer in one of them. So [D-3](#d-3--what-it-reads-and-what-is-safe) limits it, and the limit gives "not known" for the fix that reached it.
- **The proof stays outside.** The Agent installs the set with the project's own pip and runs the tests, as for each planned pull request.
- **A missing or old pip** plays no part. The audit itself needs `pip-audit` as today.
- *Rejected:* pip as a second opinion. With another Python than the project's it would refuse right answers.

### D-2 — What the search does

1. **Start:** the pins of all flat inputs of the project, as `pinnedInputs` in `audit/cli/target_needs.go` reads them, constraints and extras included.
2. **Candidates of a package, in this order:**

   | Package | Candidates |
   |---|---|
   | With a vulnerability | The fixed release that Audit names, then later ones, the nearest first. Each only when no published advisory of the package names it |
   | Another pin | Today's version, then later releases, the nearest first. Never an older one |
   | Not in the file | The newest that fits, as pip would take it. Releases that are not stable, or that pip has to build, come last |

3. **A pin moves only to a release** that is stable (unless today's version is not), not withdrawn, old enough for `--min-release-age`, allowed on the project's
   Python, and has a wheel for it. OSV names no advisory for it. So a release between today's and the fix, which closes only some advisories, is not tried. For a package that is not in the file, the advisories, the wheel and "stable" decide nothing:
   [what the build showed](#what-the-build-showed).
   The release that Audit names as the fix is compared like the others, with the advisories that the run already has. When they cannot be compared, the fix may stay in the
   set, because it closes today's advisories. Its change then says `clear: false` with the reason, and the plan does not count it as fixed.
4. **Choose** in a fixed order: packages with a fix, other pins, the rest, each by name. Take a candidate only when everything chosen so far accepts it
   and each package that it needs still has a candidate. Otherwise take the next one, and go back when there is none. The build does not look ahead.
   It goes back to the last choice that has a part in the failure. The first set that it finds is the same.
5. **A condition that cannot be decided**, such as one on the platform, counts as active. A set that also satisfies it is right in both cases. If a pin moves only
   for that, the reason says so. If there is no set only for that, the answer is "not known".
6. **When not all fixes fit:** start with none and add them one by one, the most severe first. A fix with which no set is found is left out, with what blocked it.
   That does not mean that no release helps, see point 3. The documents are read already, so this costs no request worth naming.

The result is near to today, not proven to be the smallest change. Each move has its reason, and that is what the page promises.

**The Python version** is the one of [03f](03f-runtime-sources.md). When it is not known, there is no search. When there is no set for it and the plan has a step to a
newer one, the search runs once more for that one, and the updates then stand on that step.

### D-3 — What it reads, and what is safe

| Source | For |
|---|---|
| `pypi.org/pypi/<name>/<version>/json`, as today | What a chosen release needs, its files and its Python |
| `<address of the wheel>.metadata` on `files.pythonhosted.org`, **a new address** | The same, when PyPI states nothing. Checked against the SHA-256 that PyPI gives for it |
| The source archive on `files.pythonhosted.org`, since issue 988 | What a release without any wheel needs. [Limits and rules](../../../../docs/audit/reference/rules/ecosystems.md#needs-from-a-source-archive) |
| `pypi.org/simple/<name>/` as JSON | Which releases exist, only for a package that must move or is not in the file |

- **No code runs**, neither of a package nor of the target. Of a source archive Audit reads one text file, in memory. Nothing of it is written to disk or installed.
- **When:** only with `--remediation-facts`, and only when each input passes the strict checks of today: `PublicPyPIDefaults`, `PinSourcesPublic`, and each pin proven public.
- **Limits for one step:** 5,000 tries, and 400 releases and indexes that no step before asked for. A step tries all fixes together, or adds one fix to those that fit.
  - **What a step does not know costs only its own fix.** That fix is left out with the reason, such as `set_tries`, and the next one starts with a new share. So one hard
    package cannot use up the share of the others, and each project has its own steps. When nothing is left, the answer is `not_known`.
  - **Files that are not installed together:** a try can concern several files, so a step also ends after 20,000 visits of a file. Files that share no line, directly or through
    others, have steps of their own. A single file never reaches the second limit.
  - **When today's pins already conflict,** each step has to solve that conflict first. If that alone needs more than a step has, every fix ends at the limit.
  - **Why 5,000:** the samples needed at most 53. A `pip freeze` of 240 pins needed at most about 1,400 for a fix that fits.
  - **Why 400:** the same file needed 859 releases and indexes for its 53 steps. The step with all fixes stopped at 400, the one for the first fix read 260 more, and a later
    step at most 90. One release or index is one request, and at most two.
- **Limit for one run:** two minutes for the requests, for all projects together. When they end, the fixes found so far count, and the others have the reason `set_time`.
- **Why a replay gives the same answer:** the limits of a step count what the search does, not how long it takes. The time depends on the network, so what it cut off is saved as unknown.
  The search asks in a fixed order, so a replay asks the same and gets the same.
- **Which names go to PyPI:** a pin with an exact version that these checks prove public, and a package that the metadata of a public release names. No other name.
  A name with an exact version in a constraints file is such a pin, so it is asked too.

| In the file or on the machine | What happens |
|---|---|
| Another index, `--find-links`, `--no-index`, `--trusted-host`, a `pip.conf` | No request. "Not known: the project uses another package source" |
| `-e`, an address or a path as a line | The line stays as it is. The set is given, with "not checked: what this line needs". A fix for the package of that line is left out with the reason `address`. A line whose condition is false on the project's Python does not count |
| A line without an exact version | Its range counts. It is not edited. Its name is not sent to PyPI by itself, because nothing proves it public. When no pin and no release that was read names the package: "not checked", as for an address |
| Files that together pin one package at two versions | [Each file that no other one includes has to fit by itself](#files-that-are-not-installed-together) |
| An include that cannot be read, or two versions in one such file with its includes | "Not known", with the file and the line |
| `--hash` | The set is given. The step says that the hashes of all changed and new lines must be written again. With the hashes on continued lines, as `pip-compile --generate-hashes` writes them: "not known", with the reason `line_continued`, the file and the line. [Not covered yet](#known-after-the-first-review-of-13-1) |
| Made by `pip-compile`, as its head says | The step names the source file. That one is changed and compiled again. [Not built](#known-after-the-build-of-13-2) |

A pin whose version of today has no wheel, such as `promise` 2.3, is like every other pin: it keeps that version while it fits, and then moves to the nearest later
release with a wheel. While it stays, what it needs itself comes from its source archive. When that does not tell, it is "not checked".

#### Files that are not installed together

`vuln-django-play-plus` has `requirements.txt` with `Django==5.2.5` and `requirements-fixed.txt` with 5.2.20. Both include `requirements-common.txt`.
Audit took them for one environment and gave no plan. pip refuses two versions of one package, so nobody installs these files together.

- **The rule:** when the files together pin a package at two versions, each file that no other one includes with `-r` is an environment of its own, with its includes and constraints. No name of a file
  decides this. When the versions do not clash, all files stay one environment, as before. A set that fits all of them says more.
- **One search over all these files.** What gets a version is a line, not a package. A line that two files include has one version in both. Each file with a change has to fit by itself. For a single
  file this is the search of 13-1, with the same answer.
- **Each file that can take a fix gets it,** also when another one cannot. Two lines that no file shares are two choices.
- **A package counts as fixed only when no file keeps its version.** An advisory counts once for the project. So a fix in one file does not close it while another file states the
  vulnerable version. This holds too for a version that one file changes for another package, and for a line of a constraints file.
- **A fix that a file refuses is left out there,** with what is in its way and with the lines that keep the version (`left_out[].at`). The other fixes stay. A fix is left out only because of
  what is in the set. Of two fixes that exclude each other in one file, the more severe one comes first, then the order of the names. That one can stay open because of another file.
- **A file in which nothing changes is not checked.** Nobody asked whether it fits, and it can be broken today.
- **One pull request, also when two files need changes.** They often share a file, as here, so two requests would change the same lines and the second would have to wait for the first. The page
  names the packages because of which the files are apart, and each step names the files that it edits, in the order of file and line. When a package changes more than once, its steps are `pin:<name>@<version>`, and with the same
  version of today `pin:<name>@<version>:<new version>`.

| Way | Why, or why not |
|---|---|
| One search, a line as what gets a version (**built**) | The files have no order in it, so none can decide. "None" is said after a complete search over all files. It needs no rounds and no reason of its own for files that disagree. The search has about 360 lines more than for one file, three times the lines of the rounds |
| All lines with a vulnerable version change together (built, dropped after [review 2](#known-after-the-second-review-of-13-4)) | The count is simple, but a tool in the development file keeps the production file vulnerable |
| A search for each file, and rounds until all agree (built first, dropped after [review 1](#known-after-the-first-review-of-13-4)) | A fix stayed out because of one that another file refused, and a line that a set had moved got no other choice |
| The same rounds, begun again without each refused fix | Fewer lines, and the order of the files could be made to play no part. But when one file moves a shared line and the next file refuses that version, nothing goes back to try another one. So "none" could still be wrong, as in example 3 of that review |

#### A file that another one names with `-c`

`requirements.txt` has `django==3.2.0`, and `requirements-dev.txt` has `-c requirements.txt` and `pytest==8.3.4`. Audit left the production file out: 1 advisory instead of 45, and no word about the
file. When the development file itself had no advisory, it said "No known advisories found". The rule came with the first Python audit (commit `9c72eb0b8`): constraints alone add no packages
([Python audit, D-2](../../audit/03-python.md#d-2--unpinned-files-are-reported-not-resolved)). That is right for a list of constraints. But `-c` tells how the naming file is limited, not whether the named file is installed too.

- **The rule:** a file that Audit finds as requirements stays an input. Only a file whose path inside the project has the word `constraint` or `constraints` is left out when others name it with `-c`
  and none with `-r`. Such a file can be in a folder `requirements/`, where Audit finds every `.txt`. The words for development files are looked for in the path too.
- **Each file that serves only as constraints has a run limit of its own,** also one that Audit does not find as requirements, such as `constraints.txt`. So no list is cut. The clean result names the
  first one before all other reasons of a requirements file, and counts the others. The page lists each under "Not checked".
- **One question decides the limit:** does this run audit the file? It is asked once, when the inputs of all projects and the scope are known. An input of another project gets no limit. It gets one when
  that project uses its lockfile, or when the scope leaves the input out. What only development files obey is not named with `--scope prod`, because those files are not in the run.
- **Why a name decides there:** the text of such a list looks like requirements. As an input it would report packages that nobody installs, and one range in it would make the project incomplete. A name
  already decides what is a requirements file and what is for development. When the name misleads, the limit shows it.
- **In the search** the named file is an environment of its own when files are apart. Its lines also limit the file that names it, and each line has one version for both. In one environment, a file that
  one input installs is read as installed, once.
- **A cycle** of `-c` fails each file in it, as before, and names them. pip refuses it too.

### D-4 — What is saved

| Where | What |
|---|---|
| `raw/remediation-inputs.json.gz`, new optional `python_set_inputs` | For each release read: needs, Python, wheel tags, upload time, or the reason why not. For each index read: its releases |
| `findings.json`, new optional `projects[].pin_set` | The answer, as below |

```json
"pin_set": {"inputs": ["requirements.txt"], "python": "3.10", "status": "found",
  "changes": [{"package": "flask", "from": "2.2.2", "to": "3.1.3", "why": "fix"},
    {"package": "itsdangerous", "from": "2.1.2", "to": "2.2.0", "why": "needed", "by": [{"package": "flask", "release": "3.1.3", "range": ">=2.2.0"}]}],
  "left_out": [], "not_checked": [{"package": "promise", "version": "2.3", "reason": "no_wheel"}]}
```

- `status` is `found`, `none` or `not_known`. The last two have a `reason`, and `none` names the package, its release and what blocked it, in `left_out`. A fix there with a `reason` is one of which Audit does not know whether it fits. Without a `reason`, a complete search found no set with it.
- An entry of `by` is a requirement, from a release or from a line of a file, or a problem of a release, such as `no_wheel_for_python`. `of` names what a range is for when that
  is another package or Python. `condition` holds a condition that Audit cannot decide. The [findings guide](../../../../docs/audit/findings-schema.md#one-set-of-versions-for-the-pins) has all fields.
- `pin_set` is absent when no pin has a fix. When the project's Python is not known it is there, with `not_known`.
- **A replay** searches again in the saved facts and asks nobody. The upload times are compared with the saved time of the run, so the answer has the same bytes.
  `audit report` reads the answer. A bundle without `python_set_inputs` gets no `pin_set`, and a bundle of another evaluator none either, as for `requires_moves`.
- **`remediation.json` does not change**, and the evaluator keeps its version. The search runs after every recommendation, as
  [specification 33](../../audit/33-python-pins-to-move.md) does it.

### D-5 — What the plan shows

- **Each changed pin is a step** from its version to the new one. The adapter `plansteps` makes them from `pin_set`, and "no ordered plan" goes for that project.
- **One planned pull request for the set**, after the tests. It is the ordinary "updates" unit of [03c, D-2](03c-one-upgrade-one-request.md#d-2--the-order-and-on-what-each-one-stands).
  03c gives a major upgrade its own request only where versions state a line. Python versions do not (`VersionLine` in `ecosystems.go`), so its rule already gives one.
  A part of the set was never checked alone. `urllib3` 1.26.13 to 2.8.0 is therefore marked as a large step inside the request.
- **What stays open:** the fixes left out, `pyjwt`-like packages without a complete fix ([03d, D-2](03d-audit-data.md#d-2--fact-2-besidepins_open)), and what was not checked.

| Case | Statement |
|---|---|
| Found, and everything was read | "These versions fit together on Python 3.13. Take them together or not at all." |
| Found, with parts that Audit could not check | "As far as Audit could read, these versions fit together on Python 3.10, but the package manager can refuse them because of `promise` 2.3, which Audit could not check. Take them together or not at all." The sentence names at most four, then "and 8 more". No other sentence says without this limit that they fit |
| Found, with parts that have no wheel for this Python | "Audit read what `sqlalchemy` 1.4.44 needs, but the package manager has to build it on Python 3.13, which can fail." It is never called unchecked: its needs were read and used. The record has `needs_read` for it |
| Found, with needs from a source archive | "As far as Audit could read, these versions fit together on Python 3.10.", and the sentence of the row above. The archive states what held when the publisher built the release. The record has `needs_can_differ` for it |
| Counts with one of these parts | The card, the end and the line about an exploited advisory have ", if the package manager accepts the set", and the green bar has "13 fixed if accepted". "About this page" says that the counts assume it |
| All of these parts | "What can stop the install" in the warnings lists each once, with its reason |
| A move | "It moves because `flask` 3.1.3 needs `itsdangerous` >=2.2.0." |
| Always | "The package manager chooses the packages that no file lists on the day of the install. Audit did not check them for advisories." |
| Files that are not installed together | "`requirements-fixed.txt` and `requirements.txt` are not installed together, because they have different versions of `django`." It names only the files that state one of the versions, at most four of them and four packages. It stands before the first sentence, also when there is no set. When it cannot say all, the warnings have "Files that are not installed together" |
| Found, for such files | "The versions of each file that installs a new one fit together on Python 3.13. Take them together or not at all. Audit did not check whether the other files can be installed." The other first sentences have the same words. Never "these versions fit together" |
| A file keeps a version that another one changes | "The set puts `x` 2.0 in `requirements.txt`. `requirements-dev.txt` keeps `x` 1.0, because `tool` 3.1 needs `x` <2. `x` counts as still open." Without a fix there: "because nothing there asks for another version" |
| One package changes more than once | Its name has the version of today beside it: "`b 1`, `b 2`". With the same version of today it has the new one too |
| A large step | "The first version number of one changes, so code can need changes: `urllib3` 1.26.13 → 2.8.0." |
| A later release than the fix | "Audit names an earlier release as the fix. The set has a later one, because …" |
| Hashes on the line | "`requirements.txt` has the hashes of today's version. Write those of the new one." |
| Not compared | "Whether `flask` 3.1.3 has advisories of its own is not known:", then the reason. The package stays open |
| No clear release | "`bleach` 6.4.0 is not in the set: it has a known advisory. Audit found no later release that can be taken." |
| Minimum age | "Each new version of a listed package was at least 1440 minutes (24 hours) old when Audit looked. Nobody checked the age of the packages that no file lists." It is `min_release_age` of the run in `findings.json`, which the search uses. With 0: "Audit looked for the set without a minimum age." The page and the record do not name a release that the search passed over as too young, except a fix |
| New advisories | "Each new version of a listed package has none that Audit knows. Nobody checked the packages that no file lists." |
| Something that Audit cannot decide (`condition_unknown`) | "it depends on something that Audit could not decide". What is in the way stands behind it |
| Shared warnings about version lines and the evaluation | Words of their own, because the shared ones speak of the steps and the search of the evaluation |
| A continued line | "Audit does not read hashes on lines of their own yet." |
| Left out | "`requests` 2.33.0 is not in the set: it needs Python >=3.10, and Audit looked for a set on Python 3.9." "It can fit after the change to Python 3.11.x. Run Audit again then." stands there only when the plan has that change, the set is not for it, and each range that keeps the fix out allows it |
| Left out by a limit | "Audit does not know whether `urllib3` 2.8.0 fits: the search reached its limit." Never "no set was found" |
| `none` | "No set of versions fits together with any of the fixes." Then one table: each package with its advisories, its fix and what is in the way |
| `not_known` | "Audit does not know whether a set fits together:", then the reason |

**"No set" is said only after a complete search** with every need known. After a limit, a failed request or an unknown need, the fix is left out as not known, and with no other fix the answer is `not_known`. For `none` and `not_known`
the page has one table of the fixes that were tried and what is in the way of each. For `not_known`, and without a search, it keeps what must move together, as 03d built it.
The single pins stand there only when no fix was tried.

### D-6 — Other forms

| Form | Needs |
|---|---|
| `uv.lock`, `poetry.lock`, `pdm.lock`, `pylock.toml` | Nothing here. Their own tool resolves all versions together |
| `Pipfile.lock` | The same search would work. `pipenv` must write the file. Later, when a sample needs it |
| `pyproject.toml`, `setup.py`, `setup.cfg` without a lock | No pins, so nothing to hold. Audit asks for a lock today. `setup.py` is code and is never run |

**The runtime.** A set for today's Python stands before an upgrade of Python, and a set for the newer one stands on it. An ended Python
that had no upgrade for want of an order ([03f](03f-runtime-sources.md)) gets it in the plan. `remediation.json` stays as it is, and the
digest and the report say that the plan has the upgrade.

**What counts as fixed.** A package that the set moves, when its new release was compared with the published advisories and none names it (`clear`).
Without that comparison the package stays open, although the set has the release. The page then does not say that each new version was compared.
The evaluator's own check also asks for the needs of a release. The set answers that part, so a gap there does not count again.

### D-7 — One evaluation for the steps and the counts

A requirement of 13-3, a slice of its own since [the trial](#known-after-the-build-of-13-2). It comes from the third review of 03f-4, see
[what is known there](03f-runtime-sources.md#known-after-the-third-review-of-03f-4). It covers every Python project whose version is known, also
with a lockfile. The first rule is for a Python that is not due; the second is for every Python plan, as acceptance row 13b names 3.9 too.

- **On a Python that is not due, `covered`, `remaining`, `cleared` and the severity at the end come from the same evaluation as the steps.** Today the steps come from the
  projection on today's line, and the counts from a check without a known version. So the page can say "Fixes 0 of 2" beside a right step.
- **On every Python, one package has one release in the plan.** Today the first check and the projection can choose two, and then the record has no plan
  (`plan_not_placed`).
- **The direction of the reviewer:** bind today's version in the first check. Then there is one evaluation, and nothing to merge.

**Built on 2027-01-01.** The lead decided it while the owner was away; the owner has not seen it yet.

- **The first check knows today's Python.** `pythonOfProject` puts the version of the runtime baseline into the environment in which a lockfile is read. One release stands for
  itself. Each other value, such as `3.12` or the floor of `>=3.9`, stands for its whole line, as in the projection. A release that the lockfile names stays when the project
  names only its line, because it says more. An unknown version, or two that disagree, changes nothing.
- **The projection of a line on itself is gone.** It was the second source. Steps, `covered`, `remaining`, `cleared` and the severity come from the first check, and
  `runtime.projections` is absent unless the plan needs another line.
- **One copy, one release.** The projection adds an action only for a copy that no action of today moves.
- **It holds for an ended Python too.** A fix that states `>=3.9` is then a step before the upgrade from 3.9, and it counts. Before, it waited for the upgrade.
- **Only lockfiles.** Pinned files keep the Python on which pip-audit ran, so 13-1 and 13-2 give the answers of before.
- **A package counts once.** The plan's list has copies by place, and two lockfiles give two places. A package is fixed when a copy of it is covered and no copy of it stays open.
  The severity and the open list count the same packages. The rule is for every project that counts packages.
- **What was not assessed stays open and has its name.** A lockfile has packages that today's Python does not install. Each vulnerable one that the plan neither covers nor names
  gets an entry in `plan.remaining`, with a reason. "Not installed on Python 3.12" stands there only when the lockfile and the project file prove it. Otherwise the plan says what
  is known: "Audit did not assess it for Python 3.12". PHP projects follow the same rule.
  When the plan changes Python and the new one installs the package, the entry says so: "Not installed on Python 3.9, but on Python 3.11", or "Audit did not assess it for Python 3.9, and
  Python 3.11 installs it". If a step of the plan moves the package
  there, the entry names that step as the way, and says that it is blocked until Python is changed.
- **Numbers that do not add up are not printed.** When the severity, the open list and the count of fixes disagree, the record has no count of fixes at all. Before, only the
  severity and the open list went away, and the headline kept its number. This is for every project with a plan.
- **More upgrades for a fix.** The exception of [03f](03f-runtime-sources.md), an upgrade because a step needs it, worked for Python only with `==3.12.4` in the lockfile.
  Row 13a asks for the same result with `>=3.9`, so it now works for every known version.

### What the build showed

- **The three samples give the sets of the test,** on PyPI's data of 2026-12-29 and 2026-12-30. No release that appeared since changes a move.

  | | ThreatByte, 3.13 | capital, 3.9 | Damn-Vulnerable-GraphQL-Application, 3.10 |
  |---|---|---|---|
  | Documents of `pypi.org`, metadata files, advisory lists | 39, 9, 0 | 56, 11, 0 | 63, 18, 3 |
  | Tries | 22 | 36 | 53 |

- **The advisories of a package that is not in the file decide nothing.** capital needs `dnspython` through `email-validator`. On Python 3.9 each of its releases has an
  advisory, and the fix needs a newer Python. With the advisory rule there, capital had no set, although the file does not name that package and pip chooses it on the day of the install.
- **Such a package can have no wheel, or only releases that are not stable.** `promise`, which `graphene` 2 needs, is one. pip builds or takes them. Without them "no set" would be said
  of files that install today. What a release without a wheel needs is "not checked".
- **A commit range of OSV beside a version range** left releases of `certifi` undecided. The evaluator drops it, so the search does too.
- **ThreatByte on 3.9** leaves out `requests` 2.33.0 and keeps the other three. **Damn-Vulnerable-GraphQL-Application on 3.13** moves `greenlet` to 3.1.1 and takes `gevent` 24.10.1.

- **An older Flask file on 3.9** (`flask-1` in `audit/testdata/python-set/`) has two pins without a wheel, `MarkupSafe` 1.0 and `itsdangerous` 0.24. Both move, and three of
  four fixes fit. The first build kept such pins and said "no set".

### Known after the first review of 13-4

- **The first build searched each file by itself and put the results together.** Review 1 found that the name of a file could decide the answer, that "none" was said although a fix fits, and that
  one refused move cost the whole plan. All three came from putting results together. Now there is one search.
- **A single file could get `found` without a change** on a newer Python, when the pin with the fix does not count there. Now a search without a fix finds nothing, as in 13-1.
- **When one of the files cannot be read,** the whole folder stays `not_known`, also when another file could have a set.

### Known after the second review of 13-4

- **A fix that one file could take was left out of all files,** and the page said that no set fits. The repair is the rule above.
- **Findings needed one new field,** `left_out[].at`, and the plan's record `left_out[].files`. The same package and version can be in `changes` and in `left_out`, and nothing else that is saved says which file keeps it.
- **The time grew much faster than the number of files.** Each try read every file again. Now it reads the files that it concerns. With one refused fix, on a shared machine:

  | Files and pins | Before | After |
  |---|---:|---:|
  | 20 files of 60 pins, no common line | 90 s | 0.5 s |
  | 20 files, 60 common pins, 2 of their own | 74 s | 2 s |
  | One file, 300 pins | 5 s | 3 s |

- **The page does not say which files were not looked at.** It says that Audit did not check whether the other files can be installed.

### Known after the first review of 13-1

- **Continued lines are not covered.** `pip-compile --generate-hashes` writes them, and other tools do too. To read them, the strict check for a public index must join the lines
  as pip does. That check serves the rest of Audit too, so it is work of its own.
- **A pin of a constraints file can move although it could stay.** The search takes the newest release of a package that no file lists first, and the pin gives way to it. It needs a
  constraints file that pins what only that package needs. In a random test it was 890 of 317,685 found sets, 3 in 1,000. No other kind of pin did it.
- **A release between today's and the fix is not tried,** so a fix can be left out that would fit beside such a release.
- **Packages with very many releases can reach the limit of tries.** `boto3` 1.26.0 with `urllib3` 1.26.12 is the known case: `urllib3` 2.8.0 needs a `botocore` that is hundreds of releases
  later, and the search tries each `boto3` with each `botocore`. That fix is left out as not known, and the other three fit.
- **The search does not remember choices that failed.** Of 400,000 small made-up projects none got another status and none came near the limit (130 tries at most). Of 40,000 larger
  ones, with up to 8 pins and 12 packages, one reached the 5,000 tries and got "not known" where the memory gave an answer.

### Known after the build of 13-3

- **With an upgrade in the plan, the record still counts only what is fixed before it.** So `python-eol-plan` on 3.9 says 1 of 3, and two steps wait for the upgrade. D-7 asks for
  agreement on a Python that is not due. The page says on which version the count was made.
- **A copy that a step of today moves stays there.** When that release leaves an advisory open and a later release on the newer Python would fix it, the plan does not name the later
  one. The package stays in the open list. The next audit, on the new Python, finds it.
- **Locked releases that refuse today's own Python** were blockers of the projection on itself. `report.html` listed them there, and on a Python that is not due it no longer does.
  They were never in the plan or on its page.
- **The warning about missing wheels** is no longer given on a Python without an upgrade. It spoke of a line that the plan did not propose.
- **`Pipfile.lock` still gives no steps,** because it does not say which package brought in which. Its packages are now judged on today's Python as well.
- **The samples in `docs/samples/` were not made again.** They are runs of evaluator 15, and none has a Python lockfile.
- No real project with a Python lockfile was run. All cases are made up.

### Known after the first review of 13-3

- **Two lockfiles counted one package twice.** With a package that has no fix, the page said "Fixes all 2". The repair is the two rules above: the unit, and the check.
- **A project whose only vulnerable packages were not assessed still has no plan.** Then the page has no open list. It says that the data was not enough, as before.
- **An extra can hide the reason.** The reader does not know what an extra brings in. So when the project asks for one, a package is "not installed" only by its own condition,
  and otherwise "not assessed".
- **Beside a `Pipfile.lock`, a second lockfile's fixes no longer count.** The `Pipfile.lock` keeps the vulnerable version, and Audit has no step for it. Before, the page said that all was fixed.
- **Each package has one entry, also when two lockfiles keep it open.** The entry shows the reason of one place, the first with a next step.

### Known after the third review of 13-2

- **When the nearest release of a pin that has to move is too young, the set takes a later one, and no step says so.** It says only which range the pin has to meet. The schema
  and `records.md` promised a reason. They no longer do, because a reason would need a new saved fact.

### Known after the second review of 13-2

- **pip refuses the set of Damn-Vulnerable-GraphQL-Application.** The lead installed the sets on 2026-12-30 in containers. ThreatByte (3.13.3) and capital (3.9.10 and 3.11) install,
  and `pip check` finds nothing. In the third one `flask-graphql-auth` 1.3.3 needs `PyJWT==2.0.1`, and the set has 2.15.0. That package has no wheel, so Audit
  cannot read this. The set had it under `not_checked`, but the page said without a limit that the versions fit together. Now the first sentence and the counts have the limit.
- **Built with issue 988:** the needs come from the source archive of such a package. The owner on 2026-12-30: "YES - Audit also read a package's source archive on PyPI, without running its code."
  - Damn-Vulnerable-GraphQL-Application now has 15 changes and fixes 12 of 13. `pyjwt` is left out, because `flask-graphql-auth` 1.3.3 needs `==2.0.1`. The archives of its four pins without a wheel all state their needs.
  - The changes of ThreatByte, capital and the file of 240 pins stay the same. Of the nine pins without a wheel in the last file, three archives state their needs, four have no list and two are larger than 1 MB.
  - **An archive without the list stays "not checked".** `docopt` needs nothing and has no list. An archive that another tool than setuptools built has none either, but can state its needs in `PKG-INFO`. Audit does not read that yet.

### Known after the first review of 13-2

- **The fix itself was not compared with the advisories.** The set took `django` 5.2.19, `cryptography` 49.0.0, `mako` 1.3.12 and `oauthlib` 4.0.0, which have advisories of
  their own. Now it takes 5.2.20, 50.0.0, 1.4.2 and 4.0.1, as the evaluator does. For `bleach` and `python-jose` no release is clear, so both stay open.
- **The set and the evaluator can still name two releases.** The set takes a later one when another package needs it, such as `httpx` 0.25.1. It leaves a fix out that does not fit
  or that a limit cut off. PyPI has `gevent` 23.9.0 and 23.9.0.post1. The set takes the one that Audit names as the fix, the evaluator the other.
- **For `nltk` and `paramiko` the evaluator names no release,** because OSV lists old versions of them that pip does not take, such as `0.9-eevee`. The search passes these
  over: no fix can be such a version. The ranges of all their advisories leave `nltk` 3.10.4 and `paramiko` 5.0.0 clear.
- **A saved run of an earlier build has no index of a package whose fix has an advisory.** Its replay leaves that fix out as not known. A new run reads the index.

### Known after the build of 13-2

- **D-7 is no small change.** The trial bound today's Python in the first check, in `otherCandidateGraphsOnRuntime`. Ten test functions fail, four of them in the
  Agent's intake. `remediation.json`, `findings.json` and `run.json` of `python-eol-plan` change, and a saved run of today is refused without `--reevaluate`. So it needs a new evaluator
  number, a decision on what the projection still says on a line that is not due, and the Agent. No sample has a Python lockfile. It is slice 13-3.
- **The source file of a compiled file is not named.** `pin_set` does not have it. The page names the lines of the compiled file.
- **"Rework: Not known"** stays in the card, because Python versions state no line. The large steps stand in the box of the pull request.
- **The dates of the releases** in "References" are not known for a set, because `pin_set` does not have them.

### Language-specific conditionals

| Place | What it asks | Why |
|---|---|---|
| The call beside `attachTargetNeeds`, whose check for `python` exists | Whether the project has flat Python inputs | Only here must Audit find the versions itself. The other package managers write a lock with what brought in what. No new check of a name is added |
| The new package `audit/internal/pythonset` | Python ranges, conditions, wheels | It reads one language's forms, so it stands in a package of its own |
| `audit/cli/pin_set.go`, called inside that check | Whether an input is a lockfile (`run.PythonLock`, which exists) | A lockfile names one version for each package and its own tool resolves them, see [D-6](#d-6--other-forms) |
| `projects[].pin_set` and `python_set_inputs`, fields that only Python sets | Nothing. No shared rule reads them | The same reason: no other supported package manager has a file of pins without what brought in what |
| `freshness/registry.go`, which content type to ask for, and that a metadata file is text | The address, not the language | PyPI's index answers HTML unless JSON is asked for. A metadata file is no JSON, so the cache holds it as a string |
| `facts.PythonAffected` | Python versions | It joins two functions that the evaluator already uses for Python: a commit range beside a version range does not count. A listed version that pip does not take, such as `0.9-eevee`, does not count either |
| `plansteps`, `upgradeBesideSet` in `audit/cli` | Whether `pin_set` is there and found | They ask for the field and for no name |
| `fitsLater` in `plansteps/pin_set.go` | Whether a range allows the version of the planned runtime | It uses the comparison that the plan has for each ecosystem, and no name |
| `set` in `plansteps/pin_set.go` | Whether Audit read what an unchecked part needs, and whether from its sources | Only the reasons `no_wheel_for_python` and `source_needs` of `pin_set` say so. The adapter turns them into `needs_read` and `needs_can_differ`, facts without a language, and the page reads only those |
| `freshness/python_source.go` | `<name>.egg-info/requires.txt` and its sections | Only Python source archives have this file. Walking an archive within limits is shared with the npm archives in `candidate_archive.go` |
| `constraintLimits` in `audit/cli/manifest.go` | Whether a project has flat Python inputs | Only requirements files can name another file as a constraint. It reads the inputs that the run has, and lockfiles have no such line |
| `readPinSets` in `audit/cli/pin_set.go` | Whether files are one environment | It is inside the check for flat Python inputs above. Only these state versions in several files without saying which are installed together. The record has the packages and the files in `apart`, without a language. The search takes one file or several and asks for no name |
| `beside.set` in the plan's record, a field that only a project with `pin_set` has | Whether it is there | The planner and the page read a set of versions, not a language. A test gives the same project another language and gets the same plan |
| `pythonOfProject` in `audit/cli`, called in the case for `python` that exists, and only for a lockfile (`run.PythonLock`) | Which Python a lockfile is read on | A Python lockfile can hold packages for several Pythons, and conditions decide which are installed. Node and PHP set their version in their own readers. Pins were selected by pip-audit on its own Python, so another one would contradict what it found |
| `NotOnPython` in `audit/internal/parse/python` | Which locked packages only another Python installs | The conditions of a Python lockfile are read in the Python package. The call stands in the Python case that exists. The shared function gets a reason for a place and knows no language |
| `NameTheRest` in `audit/internal/facts`, called for Python and PHP | Nothing. It asks no name | npm, pnpm and Yarn count copies and have their own rows. Each open copy is in them already |

The planner and the page get steps and facts of the types that they have. With the same facts, another name of the language gives the same plan.

## Files and size

| Slice | Branch | Est. counted | Prerequisites | Boundary check |
|---|---|---:|---|---|
| 13-1, the answer in the bundle | `planner-python-set` | 31 counted by `tools/prsize`, 4 fixtures, 2 mirrors | 03f, for the Python version | The three samples give the sets of the test; a replay gives equal bytes |
| 13-2, the plan and the page | `planner-python-set-page` | 38 counted, 15 fixtures, 2 mirrors | 13-1, 03c, 03d-1 | One planned pull request for each found set |
| 13-4, files that are not installed together | `planner-python-entry-files` | 29 counted, 1 fixture, 2 mirrors | 13-2, issue 988 | The new run of `vuln-django-play-plus` has a set; one file gives the answer of before |
| 13-5, a file that another one names with `-c` | `planner-python-constraint-files` | 14 counted | 13-4 | The example above gives the advisories of both files; no saved run changes |
| 13-3, one evaluation | `python-lockfile-counts` | 31 counted, 49 fixtures, 1 mirror | 13-2, the lead's go of 2027-01-01 for the tests and for evaluator 16 | Rows 13a and 13b |

| Slice | Files |
|---|---|
| 13-1 | New: `audit/internal/pythonset/` (`search.go`, `candidates.go`, `demands.go`, `explain.go`), `audit/internal/freshness/python_set.go`, `audit/internal/model/pin_set.go`, `audit/cli/pin_set.go`, tests, `audit/testdata/python-set/`. Changed: `freshness/candidates.go`, `candidate_registries.go`, `target_requirements.go` (each release is requested once in a run), `registry.go` (the new address), `facts/candidate_advisories.go`, `model/findings.go`, `cli/target_needs.go`, four commands that drop `pin_set` where they drop `requires_moves`, the schemas of the findings and of the inputs, the rules and the findings guide |
| 13-2 | New: `audit/internal/plansteps/pin_set.go`, `internal/planpage/set.go`, tests. Changed: `plansteps/pins.go`, `found.go`, `plansteps.go`, `beside.go` · `audit/cli/plan_output.go`, `pin_set.go`, `recommendation_runtime.go`, `runtime_notes.go` · `freshness/runtime_target.go` · `model/pin_set.go`, `pythonset/search.go`, `explain.go` (the lines of a pin) · `internal/remediationplan/beside.go`, `record.go` · `internal/planpage/words.go`, `path.go`, `rows.go`, `stack.go`, `stays.go`, `view.go`, `page.html` · `audit/internal/digest/outcome.go` (the digest names the plan) · the schemas of the plan and of the findings · the guides |
| 13-3 | New: `audit/cli/python_today_test.go`. Changed: `audit/cli/recommendation_inputs.go`, `recommendation_python_projection.go`, a comment in `facts/candidate_types.go`, one sentence of the schema of `remediation.json`, `runtime.md`, `candidate-data.md`, and [the tests and saved files](#existing-tests-and-saved-outputs-that-change). After its first review, new: `audit/internal/facts/recommendation_rest.go`, `parse/python/not_installed.go`, `audit/cli/python_open_test.go`. Changed: `plansteps/actions.go`, `beside.go`, `found.go`, `model/reason_text.go`, `internal/remediationplan/beside.go` |
| 13-4 | New: `audit/internal/pythonset/files.go`, `apart_test.go`, `random_files_test.go`, `audit/cli/pin_apart_test.go`, `internal/planpage/apart_test.go`, `audit/internal/plansteps/pin_apart_test.go`. Changed: the other files of `pythonset`, `audit/cli/pin_set.go`, `model/pin_set.go`, `plansteps/pin_set.go`, `internal/remediationplan/beside.go`, `internal/planpage/set.go`, `words.go`, `path.go`, `rows.go`, `stays.go`, `warnings.go`, the schemas of the plan and of the findings, the guides |
| 13-5 | New: `audit/internal/run/python_inputs_test.go`, `audit/cli/constraint_inputs_test.go`. Changed: `audit/internal/run/python.go`, `audit/internal/model/coverage_limits.go` and its test, `audit/cli/manifest.go`, `pin_set.go`, `pin_apart_test.go`, one sentence in `internal/planpage/words.go`, `ecosystems.md`, `evidence.md`, the guide of the plan, the Python audit's specification |

The search of 13-1 has about 820 lines with its comments, twice the estimate. The reasons for each move and each fix left out, and going back only to the choices that
have a part in a failure, are most of the difference.

## Existing tests and saved outputs that change

**Measured for 13-1** on 2026-12-30 with all test packages. **Measured for 13-2** and **for 13-4** on the same day. The owner approves the list before anything in it changes.

| Test or file | Slice | Expected change |
|---|---|---|
| `TestRequiresMoves` in `audit/cli/target_needs_test.go` | 13-1 | It lists every request for a release and expects one. The search also reads what the other pins need. The test now has the exact list of two |
| `TestRequiresMovesUncertain` in the same file | 13-1 | It counts the same requests. It now checks which one comes first and that no release is asked for twice |
| All other tests and all saved outputs | 13-1 | None changes |
| `internal/planpage/testdata/records/`, 7 files, and `testdata/work/verademo.json` | 13-2 | Only `algorithm`, 4 to 5, because a bundle of 13-1 gives other bytes with 13-2 |
| `internal/planpage/testdata/work/*.work.json`, 3 files | 13-2 | Only `plan_sha256`, the hash of those files |
| `audit/testdata/remediation-plan/expected/5/`, 3 files | 13-2 | New. They differ from those under 4 in the number only |
| All existing tests, saved pages and mockups | 13-2 | None changes |
| `TestPinSetFiles` in `audit/cli/pin_set_test.go`, the row "two versions of one package" | 13-4 | The input is the same. Before: `not_known two_versions`. Now the two files are two environments, and the set is found. Two versions in one file stay `not_known`, in `TestFilesThatAreNotInstalledTogether` |
| `TestPinSetOnNewerPython` in the same file | 13-4 | The answer is the same. The two versions now stand in one file, because two files no longer give it. The old input has its new answer in `TestFilesOnANewerPython` |
| All other tests and all saved outputs | 13-4 | None changes |
| `TestFirstInputs` in `audit/cli/pin_apart_test.go` | 13-5 | The cases and answers are the same. The function now gets told which file installs which, because an include with `-c` does not count |
| `TestFilesThatAreNotInstalledTogether` in the same file | 13-5 | Only the sentence about the other files, after the third review of 13-4 |
| `TestNotChecked` in `audit/internal/model/coverage_limits_test.go` | 13-5 | One row more, for the new limit. The other rows and their order are the same |
| All other tests and all saved outputs | 13-5 | None changes |
| `TestRuntimeTargetPythonSameLine` in `audit/cli` | 13-3 | Before: one projection, on 3.16 itself. Now none. The three updates without an upgrade stay |
| `TestPythonPlanBeforeTheUpgradeIsDue` | 13-3 | On the ended 3.9 the fixes that state `>=3.9` waited for the upgrade. Now they come before it. That every line has the same updates stays, and the upgrade is still checked |
| `TestPythonProjectionPartialProvider` | 13-3 | Two limits more: the projection finds `action_evidence_incomplete` and `inconclusive_search`, and today's check has neither any more |
| `TestOneRuntimeTargetInEveryView`, row "python, not due" | 13-3 | On 3.11.4 `zz-tool` needs 3.13, so that project now has the upgrade. It is a row of its own. The row "not due" has releases that run on 3.11 |
| `python-eol-plan` in `audit/testdata/agent-intake/`, `runtime/ordering/python-eol-plan.base.json` and `internal/planpage/testdata/records/python-eol-plan.json` | 13-3 | For `zz-web` and `zz-tool`: `runtime_unbound` → `runtime_incompatible` with the range, `unknown` → `none-available`, and `candidates` `partial` → `computed`. The plan's actions are the same. In the page's record the two open packages name the Python that they need, and the search is `complete` |
| The evaluator's number, 15 → 16, and the hashes that follow from it | 13-3 | `schema_test.go`, `runtime_query_test.go`, `evaluator_fallback_test.go`; the other runs in `agent-intake/`, `recommendations/bundle`, `remediation-plan/` with `expected/7/`, `query/two-controllers`, `compare/golden`, `pre19/copier-refs.json`, two READMEs |
| `digest.md` of `DVWA`, `ThreatByte` and `node-ordering` in `remediation-plan/` | 13-3 | They lose the order of the steps and name `remediation-plan.html` instead, and the sentence about the runtime is the one of 03f. The code before 13-3 already writes them so. Nobody had saved them again, and no test compares them |
| `raw/run.json` of `DVWA` and `ThreatByte` in the same folder | 13-3 | `reevaluated_from.lifecycle_algorithm` is gone. It is written only when the saved run had an older rule for support dates, and these two no longer do |
| `TestBesideAddsUp` and `TestBesideChangesNoPlan` in `internal/remediationplan` | 13-3, review 1 | Values that do not fit changed no count of the plan. Now the counts of fixes go when the numbers do not add up. They stay for every other mistake, and the steps stay always |
| `TestBoundedRuntimeLinesSaySo` in `audit/cli` | 13-3, review 1 | A Python case more |
| All other tests and all saved outputs | 13-3 | None changes |

Saved bundles of today have no `pin_set`, so their findings and plans keep their bytes, apart from that number.

## The five questions

1. **Pattern:** several fixes of one file must hold together, and the file does not say how its entries depend on each other.
2. **Rule and cases:** keep what works, take the nearest that fits, name each reason. A file where nothing else moves (capital), one where three others move
   (Damn-Vulnerable-GraphQL-Application), one with no complete set (ThreatByte on 3.9). A made-up one where a pin refuses a fix: `databases` 0.6.0 and `sqlalchemy` 2.0.36.
3. **Every language:** only Python has files of pins without a graph among those that Audit supports. `pythonset` owns the search; the plan's rules stay shared.
4. **Simplest version:** only check whether the pins with the fixes fit, without moving others. It would serve ThreatByte and capital and not the third.
5. **Failure:** a missing fact leaves its fix out with a reason, or gives `not_known`. A wrong set fails at the install or in the tests of its one pull request.

## Acceptance

| # | Slice | Criterion | Evidence |
|---:|---|---|---|
| 1 | 13-1 | The saved PyPI answers of the three samples give 0, 0 and 3 other moves, with the versions of [the test](#what-the-test-showed) | `TestPinSetSamples`, offline |
| 2 | 13-1 | `greenlet` stays on Python 3.10 and moves on 3.13 | A table test over the Python version |
| 3 | 13-1 | Each release in a found set satisfies every active need of the others | A random test over made-up packages, checked by a second, simple function |
| 4 | 13-1 | On small made-up indexes, `none` is said exactly when trying all combinations finds nothing | The same random test |
| 5 | 13-1 | A limit, a failed request, a wrong SHA-256 or an unknown need never gives `none` | A table test, one row for each |
| 6 | 13-1 | A fix that does not fit is left out with its blocker, and the others stay | ThreatByte on 3.9 |
| 7 | 13-1 | Each row of the two tables on [what the file has](#d-3--what-it-reads-and-what-is-safe) gives its result; another index gives no request at all | A table test with a transport that records requests |
| 8 | 13-1 | No process starts, and no address ends in `.whl`, `.tar.gz` or `.zip` | The same transport |
| 9 | 13-1 | No pin moves to a release that is withdrawn, too young or has a known advisory, not even to the fix that Audit names | A table test, `TestFindComparesTheFix`, the random test |
| 10 | 13-1 | A replay without a network gives equal bytes, and `remediation.json` is the same with and without the search | `TestPinSetReplays` |
| 11 | 13-2 | A found set is one planned pull request with each change as a step | `TestPinSetPlans`, and a replay of the samples |
| 11a | 13-2 | A package counts as fixed only when its new release was compared and is clear | `TestASetSaysWhatWasCompared`, and an own check of the saved runs |
| 12 | 13-2 | Each statement of [D-5](#d-5--what-the-plan-shows) stands for its case and for no other | `TestWhatThePageSaysOfASet` |
| 13 | 13-2 | A record without `pin_set` gives the page of before | The saved records |
| 13a | 13-3 | With a lockfile and a Python that is not due, the counts, the open list and the severity agree with the steps. They are the same with `>=3.9` and with `==3.12.4` in `requires-python` | `TestPythonPlanOfBothRanges` on `python-eol-plan`; `TestPythonCountsAgreeWithTheSteps` with uv, Poetry, PDM and `pylock.toml`; `TestPackageOfTwoLockfilesCountsOnce`; `TestUnassessedPythonPackageStaysOpen`, `TestUnassessedPHPPackageStaysOpen`; `TestNoNumberIsFixedWhenTheSumsDidNotHold` |
| 13b | 13-3 | A fix that needs `>=3.9` and a later release that states nothing give one step for the package | `TestPythonPlanHasOneReleaseOfAPackage`, on 3.12, on 3.9, on a line, on a lowest version and on an unknown one, with the same four lockfiles |
| 14 | 13-2 | The project's own pip, on the project's Python, installs each sample's set in a container | The lead runs it once, by hand |
| 15 | 13-4 | The answer holds in each file with a change, `none` is said exactly when trying all combinations finds nothing, and no left-out fix could be added in any file. Each line that keeps a vulnerable version beside a change of it is named. The order and the names of the files change nothing | `TestFindApartAgainstAllCombinations`, with conditions, extras, constraints and shared lines |
| 16 | 13-4 | One file, or files without a clash, give the answer of before | 600,000 made-up projects, compared once by hand with the search of 13-1. 15 of them, all with a limit of a few tries, name a reason that was missing; the tests of 13-1 |
| 17 | 13-4 | The page names the package and only the files that state one of its versions, and tells two changes of one package apart | `TestFilesThatAreNotInstalledTogether`, `TestAPackageThatChangesTwice`, `TestManyFilesApart` |
| 18 | 13-4 | A package counts as fixed only when no file keeps it. The page names the files that get the fix and those that keep the version, with the reason | `TestAVersionThatAFileKeeps`, `TestAFixThatSomeFilesKeepOut` |
| 19 | 13-4 | A step costs the files that it concerns, and a limit that it reaches is said | `TestTheWorkOfManyFiles`, which counts the work and no time |
| 20 | 13-5 | Each requirements file that Audit finds for the requested scope is an input, or a limit names it. This holds with `-c`, with `-c` and `-r`, in a chain, in a cycle and with a constraints file. Each file that serves only as constraints is named, however many there are | `TestInputsOfConstraints`, and whole runs in `TestRunAuditsAConstrainingFile` |
| 20a | 13-5 | A result without advisories, and the page, say which constraints file was not checked | `TestRunAuditsAConstrainingFile`, `TestNotChecked` |
| 20b | 13-5 | No limit names a file that the run audits, in whatever project. It stays with a lockfile in the other project and with an input outside the scope | `TestConstraintsThatTheRunAudits` |
| 21 | 13-5 | A line that one file installs and another one obeys with `-c` gets one version that both accept, also when a third file is apart | `TestSetWithAConstrainingFile` |

**Stop and ask** when a test outside the approved list has to change, when a sample needs more than the limits, when the third review finds one more kind of input that
gives a wrong set, or when the search has to learn a rule for one named package.

## Decisions for the owner

1 and 2 follow the owner's earlier words: Go code where it can do the work, and one pull request for the set.

| # | Decision | Recommendation |
|---:|---|---|
| 1 | The accepted idea names Python's own resolver. May Audit search in Go instead? | Yes. pip gave a wrong move, stopped at old packages, and must be on the machine |
| 2 | One pull request for the whole set, or large upgrades such as `urllib3` 2 apart? | One. That is point 3 of the accepted idea, and the parts were not checked alone. To split later, the search runs once for each part |
| 3 | When one fix does not fit, a set with the other fixes, or no set? | The set with the others, and the one left out is named. **Yes,** the owner on 2026-12-29: "yes, build spec 13 with both rules" |
| 4 | May Audit read small metadata files from `files.pythonhosted.org`, PyPI's own file server? | **Yes,** with the same words. Without them, 4 pins of capital and 14 of Damn-Vulnerable-GraphQL-Application have needs that Audit does not know |

## Not verified

- The sets of the three samples were installed once, see [above](#known-after-the-second-review-of-13-2). No sample was started or tested with its set.
- The sets of the Go search were compared with those of the test, not installed. Its random test covers made-up projects of up to three pins and four packages.
- The time that 13-1 adds to a run without saved answers was measured once by the reviewer: 6 s for `pygoat`, with about 25 Python projects, and 2 s for a small one.
- The tags of a wheel do not say for which system it is. So a set can hold a release that has a wheel for another system only.
- When two wheels of a release state different needs, the search reads those of the first one with a metadata file.
- pip did not run on a Python below 3.12. That `greenlet` can stay on 3.10 follows from the text of `gevent`'s needs.
- That pip builds a line with an address even with `--only-binary=:all:` is read from its source, where only the search in an index uses that option. It was not tried on purpose.
- uv, and the first pip with `--dry-run` (22.2), are named from general knowledge. No documentation was read for them. Windows was not tried. Hashes and several input files were tried with made-up files.
- The check of a moved pin against OSV was not part of the test. The build has it, and it changes none of the three moves.
