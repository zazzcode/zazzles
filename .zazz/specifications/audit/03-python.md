# Dependency Audit 03: Python (`pip-audit` and OSV-Scanner) — Deliverable Specification

**Worktree / branch:** `audit-mvp`, branch `audit-03-python`, cut from `stage` after 01 merges (or
stacked on 01's branch with `gh-stack` if 01 is still in review)
**Feature:** Dependency Audit (`audit/`)
**Milestone:** [Dependency Audit series](README.md), specification 03 of 5
**Deliverable:** Python support in `audit run`, `audit ingest` and `audit tools`: `pip-audit` for
requirements files and OSV-Scanner for Poetry, uv, Pipenv, PDM and `pylock.toml` lockfiles
**Project Owner:** zazzles owner
**Deliverable Owner:** zazzles owner
**Delivery topology:** single-deliverable branch
**Review artifact:** one draft PR into `stage`
**Approved review shape:** one PR
**Decomposition rationale:** Python is its own specification because its inputs are unlike any
lockfile: requirements files that may not be pinned, scope that only file names reveal, and a
resolver that can run package build code. PHP is simpler and is [specification 04](04-php.md).
**Integration branch:** `stage`
**Merge policy:** PR review required — agents commit/push feature branches only
**Drafted:** 2026-11-28
**Shared run log:** `.zazz/ephemeral/dependency-audit-run-log.md` (section `03 Python`)
**Execution tracking:** local run log only
**Implementation coordination:** Lead Agent, with one Sonnet Contributor Agent allowed for the reader
**Companion skills for implementation:** `spec-driven`, `doc-check`

---

## 0. Capability

`audit` audits Python projects with two installed tools, each on the input it reads without
resolving or building anything:

- **`pip-audit`** for requirements files. `audit` finds pinned requirements files, works out which
  are production and which are development-only from their names and their `-r` includes, and runs
  `pip-audit` on each.
- **OSV-Scanner** for lockfiles `pip-audit` cannot read: `poetry.lock`, `uv.lock`, `Pipfile.lock`,
  `pdm.lock` and `pylock.toml` (the standard lockfile of PEP 751). It parses the lockfile and checks every locked package, transitive ones included,
  against OSV.

Every vulnerable package goes into the same `zazzles.audit/v1` findings file and HTML report as npm
and pnpm. Files that are not fully pinned, and projects with only `pyproject.toml` or `setup.py`, are
recorded as not audited with the reason and the command that would make them auditable. `audit
tools` reports both tools like the others, and `docs/audit/install-tools.md` walks the user through
setting up each one (D-8).

---

## 1. Required Reading For The Implementor

### 1.a This Specification

Read this specification end to end first.

### 1.b Feature / Milestone Context

- [Series index](README.md) — the shared rules, and [where OSV is used](README.md#where-osv-is-used)
  for Python.
- [SCA design](../../architecture/sca-design.md) — §Adapter boundary: "resolution/build metadata may
  execute ecosystem tooling and needs explicit handling in that contract". D-2 below is that
  handling.

### 1.c Prior Specifications In This Delivery Effort

- [01 npm and pnpm](01-node.md) — read all of it. This specification reuses its findings model
  (§8 skeleton and `docs/audit/findings-schema.md`), invariants 2 to 7, exit codes (D-10), `--out`
  rule (D-3), report, and tool check (AC15). It changes none of them except where §2 and §4 say so.

### 1.d Standards

The same as [01 §1.d](01-node.md#1d-standards).

### 1.e Existing Code References

- `audit/internal/parse/npm/`, `audit/internal/parse/pnpm/` (from 01) — the reader shape to mirror.
- `audit/internal/run/` (from 01) — detection, tool check and execution to extend.

### 1.f Project Orientation

As [01 §1.f](01-node.md#1f-project-orientation).

---

## 2. Invariants

### INVARIANT 1 — The target is never changed, and nothing is built

`audit` executes only these, with the working directory set to the project directory, no shell,
and no other arguments:

- `pip-audit --version`, `pip-audit --help`, and
  `pip-audit --requirement <file> --no-deps --disable-pip --format json --progress-spinner off`;
- `osv-scanner --version`, `osv-scanner scan source --help`, and
  `osv-scanner scan source --lockfile <file> --format json --no-resolve`, one lockfile per run.

Because `--disable-pip` and `--no-deps` stop `pip-audit` from creating an environment or resolving
packages, and OSV-Scanner only parses the lockfile, no package is downloaded, built or installed,
and no package code runs. OSV-Scanner sends the locked names and versions to OSV, as `npm audit`
sends its tree to the npm registry. Its documentation applies transitive resolution through the
deps.dev service only to Maven `pom.xml` today; `--no-resolve` is passed anyway so a future default
cannot start it, and phase 1 confirms that a Python lockfile scan contacts only OSV. Any file those flags cannot audit is recorded and skipped, never resolved. It writes
only under `--out`.

The exact flag names are from each tool's documentation and MUST be confirmed against the installed
versions in phase 1 before any code is written (halt condition 7). If phase 1 finds that a Python
lockfile scan contacts any service other than OSV, lockfiles are recorded `unsupported` with that
reason rather than scanned.

### INVARIANTs 2 to 7

As in [01 §2](01-node.md#2-invariants): failures are never clean, facts come from the tool, pure Go,
deterministic output, third-party text is data, no absolute paths.

---

## 3. Scope

### Approved Review Shape

One PR. Stop for Deliverable Owner sign-off if a different shape is needed.

### Strict Scope Constraint

Code changes live under `audit/`. Documentation changes are limited to the files below.

### In Scope

| Path | New / Modified | Reason |
| --- | --- | --- |
| `audit/internal/parse/pipaudit/` (`pipaudit.go`, tests) | New | `pip-audit` JSON reader |
| `audit/internal/parse/osvscanner/` (`osvscanner.go`, tests) | New | OSV-Scanner JSON reader for Python lockfiles |
| `audit/internal/run/` (`python.go`, `detect.go`, `tools.go`, tests) | New / Modified | Requirements-file and lockfile discovery, the D-9 tool choice, pin check, scope, execution and tool checks for both tools |
| `audit/internal/model/` | Modified | Python ecosystem value and the new project reasons (§4 D-2, D-5, D-9) |
| `audit/cli/` (`ingest.go`, tests) | Modified | `--pip-all`, `--pip-prod` and `--osv-python` ingest flags |
| `audit/testdata/pip-audit/`, `audit/testdata/osv-scanner/` | New | Captured outputs, requirements and lockfile fixtures |
| `docs/audit/README.md`, `docs/audit/findings-schema.md` | Modified | Python inputs, the pin rule, how scope is decided |
| `docs/audit/rules.md` | Modified | The Python section (D-8) |
| `docs/audit/install-tools.md` | Modified | The Python and `pip-audit` section (D-8) |
| `.zazz/project/implementation-plan.md`, `.zazz/specifications/spec-index.md`, `.zazz/specifications/audit/README.md` | Modified | State |

### Out Of Scope

- Resolving unpinned requirements, in any form. A later specification may add an explicit opt-in
  resolve mode with its own isolation rules.
- Auditing an installed environment (`pip-audit` with no requirements file).
- Exporting Poetry, Pipenv or uv lockfiles to requirements files; OSV-Scanner reads them directly.
- OSV-Scanner for any ecosystem other than Python, its deps.dev resolution, its license checks and
  its call analysis.
- Creating or updating a Python lockfile; `audit` prints the command (D-5) and never runs it.
- Composer (specification 04), SARIF, anything under `agent/`.

---

## 4. Decisions

### D-1 — Audit only what the file lists

**Decision.** Run `pip-audit` with `--no-deps --disable-pip` on each pinned requirements file.
Packages the file does not list (transitive dependencies of a top-level-only file) are not audited,
and the project's `limits` says so.
**Why.** It is the only `pip-audit` mode that installs and builds nothing. A fully locked file (from
`pip-compile`, `uv pip compile` or `pip freeze`) lists every package, so nothing is lost there; a
top-level-only file gets an honest limit instead of a guess.

### D-2 — Unpinned files are reported, not resolved

**Decision.** A requirements file is pinned when every requirement line is `name==version` or
`name[extras]==version`, optionally with `--hash` and environment markers; `-r` and `-c` includes
are followed; comments, blank lines and index options are ignored. A file with any other line gives
that input status `unpinned` with the first offending line, and the project status `failed` with
reason `requirements not pinned`, and the reason names `pip-compile` or `uv pip compile` as the way
to produce a pinned file.
**Why.** Resolving runs pip, and pip can build a source distribution, which runs its code. The
owner's samples show the case is common: Vulnerable-Flask-App lists `flask` unpinned, and
python-insecure-app has only ranged `.in` files.

### D-3 — Scope from file names and includes, recorded per project

**Decision.** Development-only files are those whose name, or directory, contains `dev`, `test`,
`tests`, `lint`, `docs` or `ci` as a word (`requirements-dev.txt`, `requirements/test.txt`,
`dev-requirements.txt`). Every other requirements file is production. A library is `dev` when it
appears only through development files, following `-r` includes, so a `dev.txt` that includes
`base.txt` does not make `base.txt`'s packages development-only. The project records the rule used
(`scope_rule: "file names"`), and a project with one requirements file and no development file
records `scope_rule: "single file, all production"`.
**Why.** Python has no standard split; this matches the common layouts, the include rule avoids the
obvious wrong label, and recording the rule lets the reader judge it.
**Rejected alternative.** Reading `pyproject.toml` dependency groups — lost because without a lock
they are unpinned, so D-2 would reject them anyway.

### D-4 — Severity is `unknown` unless the tool gives one

**Decision.** `pip-audit`'s JSON gives vulnerability IDs, aliases and fix versions but usually no
severity. Record `unknown`; advisory enrichment ([specification 02](02-enrichment.md)) fills it
from NVD and OSV.
**Why.** INVARIANT 3: no guessing.

### D-5 — Neither a lockfile nor a requirements file

**Decision.** A directory with `pyproject.toml`, `setup.py`, `setup.cfg` or `Pipfile`, and neither a
D-9 lockfile nor a requirements file, is a project with status `no_lockfile`. The reason names the
file found and the command that would make it auditable, printed and never run: `uv lock`,
`poetry lock`, `pipenv lock`, `pdm lock`, or `pip-compile pyproject.toml`, chosen by the tool the
project names in `pyproject.toml` (`[tool.poetry]`, `[tool.uv]`, `[tool.pdm]`) or `Pipfile`, and
`uv lock` otherwise. Unlike 01 D-11 there is no prompt: these commands resolve versions and can build
packages, which runs their code.
**Why.** It tells the user what to do instead of silently skipping a Python project, without
running a resolver on their behalf.

### D-6 — Fix target

**Decision.** For each vulnerability, the lowest version in `fix_versions` above the installed
version is its minimum. The record's target is the highest of those minimums, and a vulnerability
with an empty `fix_versions` goes into `fix.unresolved`, as
[01 D-7](01-node.md#d-7--fix-target-and-change-size-only-when-exact) sets for pnpm. The change size,
including a minor step below 1.0 counted as `major`, follows the same rule. When no vulnerability
has a fix version, the fix is `available: false`.
**Why.** Same rule as the other ecosystems, so the Agent groups PRs the same way.

### D-7 — Install hints for `pip-audit` and OSV-Scanner

**Decision.** Add these rows to [01 D-11](01-node.md#d-11--install-hints-are-printed-never-run)'s
table:

| Tool | macOS | Linux | Anywhere |
| --- | --- | --- | --- |
| `pip-audit` | `brew install pip-audit` or `pipx install pip-audit` | `pipx install pip-audit` | `python3 -m pip install pip-audit` |
| `osv-scanner` | `brew install osv-scanner` | the release binary from `https://github.com/google/osv-scanner/releases`, linked rather than copied | `go install github.com/google/osv-scanner/v2/cmd/osv-scanner@<tested version>` |

In CI, `pip install` works after the runner's Python setup step, and OSV-Scanner installs with the
`go install` line after the Go setup step or from the release binary. `audit` prints them and never
runs them. Only the tool a project needs is checked: a requirements-only project never asks for
OSV-Scanner, and a lockfile-only project never asks for `pip-audit`.
Each hint ends with the install guide's path, as in 01 D-11.
**Why.** `pipx` keeps the tool out of the project's environment, which is what a user auditing that
environment wants. OSV-Scanner is one Go binary, so a release download or `go install` needs no
Python environment at all.

### D-8 — Python rules and setup in the user guides

**Decision.** Add a Python section to `docs/audit/rules.md` in the
[01 D-13](01-node.md#d-13--the-rules-are-documented-for-users-what-is-recommended-and-why) form,
"What audit does", "What we recommend" and "Why" for each rule:

| Rule | Recommendation it gives |
| --- | --- |
| Only pinned files are audited (D-1, D-2) | Keep a fully locked requirements file from `pip-compile`, `uv pip compile` or `pip freeze`, and commit it |
| Only listed packages are audited (D-1) | Lock transitive dependencies too; a top-level-only file leaves them unaudited |
| Scope from file names and includes (D-3) | Name development files with `dev`, `test`, `lint`, `docs` or `ci`, and include the base file rather than copying it |
| Lockfile before requirements files (D-9) | Commit the lockfile your tool writes (`uv.lock`, `poetry.lock`, `Pipfile.lock`, `pdm.lock`); requirements files beside it are not audited |
| Scope from a lockfile (D-10) | Expect a development split only from `Pipfile.lock`; for TOML lockfiles every package is reported as production, so review development tools yourself |
| Neither file (D-5) | Create a lockfile with `uv lock`, `poetry lock`, `pipenv lock` or `pdm lock`, review it, commit it |
| What leaves the machine (INVARIANT 1) | Both tools send locked package names and versions to their advisory service, as `npm audit` does; nothing else |
| Severity `unknown` (D-4) | Run with advisory enrichment (02) on, so NVD and OSV supply it |
| Fix target (D-6) | As for npm and pnpm; check `unresolved` |

Add OSV-Scanner to the **Every user** part of `docs/audit/install-tools.md`
([01 D-14](01-node.md#d-14--an-install-guide-for-the-audit-tools)) as a standard install: what it
is and why `audit` uses it (Python lockfiles here, Yarn and Bun in specification 06); installing it
on macOS (Homebrew), on Linux (release binary, checking its SHA-256 against the release's checksums
file), with `go install`, and in GitHub Actions; the tested version; and that `audit` runs it on one
lockfile at a time with resolution off. `audit tools` lists it for every user.

Add a Python section to the **By ecosystem** part. Python users meet two tools and several project
layouts, so this section is a full walk-through, not a list of commands:

1. **Which tool you need.** A decision table from what the project holds (requirements files, a supported
   lockfile, only `pyproject.toml`) to `pip-audit`, OSV-Scanner or "make a lockfile
   first", matching D-9.
2. **Python 3 and `pipx`** on macOS and Linux, and checking them.
3. **`pip-audit`** on macOS, on Linux and in GitHub Actions; the tested version.
4. **OSV-Scanner**: a link to the Every user part, and which Python lockfiles it reads.
5. **Getting an auditable input**, per project tool: `uv lock`, `poetry lock`, `pipenv lock`,
   `pdm lock`, and `pip-compile` or `uv pip compile` for requirements files; each noted as resolving
   versions from the index and possibly building packages, to be run by the user and committed.
6. **Checking the setup** with `audit tools`, with sample output for found, `untested` and missing.
7. **Troubleshooting:** a tool not on `PATH`, an `untested` version, `requirements not pinned`, an
   unsupported lockfile version, and a requirements file skipped because a lockfile is present.
8. **What each tool sends** over the network, and the OSV-Scanner config file a project may hold
   (D-10).
9. **Vulnerability scope and upgrade guidance.** Explain that lockfiles cover transitive
   packages and pinned requirements cover all listed packages. A compiled requirements file
   can include transitive pins. Use explicit declarations, such as dependency groups in
   `pyproject.toml` or a maintained requirements input, as the starting point for upgrade
   guidance. Directness is unknown when only flattened pins are available. A transitive fix
   may require updating a direct parent or refreshing the lock within declared constraints.
   Publication checks in [02 D-12](02-enrichment.md#d-12--opt-in-npm-package-freshness-and-nodejs-support)
   apply to npm and pnpm. Python release-age checks are outside this specification.
**Why.** The series rule: every rule that shapes the findings is explained to users, and every
ecosystem has its setup steps in one guide. The owner asked for extensive setup steps for Python,
because it needs two tools and the right one depends on the project.

### D-9 — Which tool audits which file

**Decision.** In each Python project directory:

| The directory holds | Audited by | Input |
| --- | --- | --- |
| `uv.lock`, `poetry.lock`, `Pipfile.lock`, `pdm.lock` or `pylock.toml` | OSV-Scanner | That lockfile; more than one gives one input each |
| Requirements files and no such lockfile | `pip-audit` | Each pinned requirements file (D-1, D-2) |
| Both | OSV-Scanner | The lockfile; the requirements files are listed in `limits` as not audited |
| Neither | nothing | D-5 |

A lockfile format or version the installed OSV-Scanner rejects gives the input `failed` with its
message.
**Why.** A lockfile lists every package, transitive ones included, at exact versions, so it is the
better input; requirements files beside one are usually its export, and auditing both would count
each advisory twice. OSV-Scanner reads the supported formats without running a resolver, which is what
the series requires.
**Rejected alternative.** Exporting lockfiles to requirements files for `pip-audit` — lost because
the export runs the project's tool, and the export of a top-level-only group drops packages.

### D-10 — OSV-Scanner output: versions, scope and config

**Decision.** Installed versions and advisory IDs come from OSV-Scanner's JSON (INVARIANT 3); fix
minimums for D-6 come from the `fixed` events in the OSV records it returns for that package. Its
JSON `groups` field groups vulnerability aliases, not dependency groups, and its output has no
development marker for any format. So:

- **`Pipfile.lock`** is JSON with `default` and `develop` sections; `audit` reads only the package
  names in each with the standard library and labels `develop`-only packages `dev`, as 01 reads
  `package-lock.json` (INVARIANT 3 allows this computed label).
- **TOML lockfiles** (`uv.lock`, `poetry.lock`, `pdm.lock`, `pylock.toml`): `audit` parses no TOML,
  keeping `audit/` on the standard library. Every package is `prod`, the project records
  `scope_rule: "lockfile has no split"`, and `limits` says development dependencies were not told
  apart.

Exit codes follow the tool's documentation: 0 no vulnerabilities and 1 vulnerabilities, both read
normally; 128 no packages found, which is `audited` with no libraries and a `limits` entry; 127 and
any other code are `failed` with the tool's message. An `osv-scanner.toml` beside the lockfile,
which OSV-Scanner applies (it can ignore advisories), is recorded in `limits` with its path.
**Why.** The tool's own report is the source of facts, a missing split is stated rather than
guessed, and a config file that hides advisories must be visible to the reader.
**Rejected alternatives.** Importing OSV-SCALIBR, OSV-Scanner's lockfile library, which parses
every format: lost because it brings a large dependency tree into a standard-library-only security
tool for one missing label. A TOML parser now: deferred. If the development split for TOML lockfiles
turns out to matter, the change is one well-known TOML parser, pinned, as the only exception to the
standard-library rule, in its own owner-approved change.

---

## 5. Agent Implementation Rules

As [01 §5](01-node.md#5-agent-implementation-rules), with these changes:

- Branch `audit-03-python` in the `audit-mvp` worktree. Scope verification:
  `git diff stage --stat` lists exactly the files in §3.
- Contributor Agents: one Sonnet agent each may write `audit/internal/parse/pipaudit/` and
  `audit/internal/parse/osvscanner/` after phase 1.
- Additional halt conditions:
  7. The installed `pip-audit` or OSV-Scanner does not accept every INVARIANT 1 flag, or its JSON
     shape differs from the captured fixtures.
  8. `pip-audit` is not installed and the owner has not answered OQ-1, or OSV-Scanner, `uv`,
     `poetry` or `pipenv` is not installed and the owner has not answered OQ-3.
  9. Any step would let `pip-audit` or OSV-Scanner resolve, download or build a package, or let
     OSV-Scanner call deps.dev.

---

## 6. Acceptance Criteria

- **AC1 — `pip-audit` reader.** From captured `pip-audit` JSON, the reader produces one library per vulnerable
  package with its version, every vulnerability ID and alias (CVE, GHSA, PYSEC), and fix versions;
  descriptions are not copied into `findings.json`. Fixtures cover: no vulnerabilities, several on one
  package, a package with no fix version, and a skipped-package entry. Verified by `TestPipAuditReader`.
- **AC2 — Pin check.** A table of requirements lines classifies pinned and unpinned per D-2,
  including extras, markers, hashes, `-r` and `-c` includes, include cycles, comments and index
  options; an unpinned file gives the D-2 status and reason. Verified by `TestPinned`.
- **AC3 — Scope.** Fixture trees give: `requirements.txt` plus `requirements-dev.txt` (dev label
  applied); `requirements/base.txt`, `requirements/dev.txt` with `-r base.txt` (base packages stay
  production); a single file (all production, rule recorded). Verified by `TestPythonScope`.
- **AC4 — Runner.** With a fake `pip-audit` on `PATH`, only the INVARIANT 1 commands run, each in
  the project directory, never without `--no-deps` and `--disable-pip`; a non-zero exit with valid
  JSON is read; invalid JSON and a missing executable give `failed`. Verified by `TestRunPipAudit`.
- **AC5 — Detection.** Requirements files and the four lockfiles are found, `.venv`, `venv`,
  `site-packages` and `.git` are skipped, the D-9 table picks the tool for each layout (including
  "both", with the `limits` entry), and D-5 projects are recorded `no_lockfile` with the command for
  the project's tool. Verified by `TestDetectPython`.
- **AC6 — Tool check.** `audit tools` includes `pip-audit` and `osv-scanner` with the AC15 fields
  from 01; `run` refuses a `pip-audit` that lacks `--disable-pip` or `--no-deps` and an OSV-Scanner
  that lacks `--lockfile`, `--format` or `--no-resolve`; a missing tool prints the D-7 commands for
  the current operating system and runs none of them; a project is checked only for the tool D-9
  picks. Verified by `TestToolsPipAudit`, `TestToolsOSVScanner` and the Python rows of
  `TestInstallHints`.
- **AC12 — OSV-Scanner reader.** From captured OSV-Scanner JSON for a `uv.lock`, a `poetry.lock` and
  a `Pipfile.lock`, the reader produces one record per name and version with its advisory IDs and
  aliases, the transitive packages the lockfile holds, fix minimums from the OSV `fixed` events, and
  scope per D-10 (`Pipfile.lock` `develop` packages `dev`; `uv.lock` and `poetry.lock` all `prod`
  with the "no split" limit). Exit 128 gives `audited` with no libraries; a rejected lockfile or
  exit 127 gives `failed` with the tool's message. Verified by `TestOSVScannerReader`.
- **AC13 — OSV-Scanner runner.** With a fake `osv-scanner` on `PATH`, only the INVARIANT 1 commands
  run, one lockfile per run, always with `--no-resolve`; a non-zero exit with valid JSON is read; an
  `osv-scanner.toml` in the project adds a `limits` entry. Verified by `TestRunOSVScanner`.
- **AC7 — Ingest.** `--pip-all`, `--pip-prod` and `--osv-python` accept saved JSON with the
  `[dir=]file` form and give the same findings as `run`. Verified by `TestIngestPip`.
- **AC8 — Golden.** The ThreatByte fixture produces a `findings.json` equal to
  `audit/testdata/golden/threatbyte.findings.json`, with the "transitive dependencies not listed"
  limit. Verified by `TestPipFindingsGolden`.
- **AC9 — Live check on sample copies.** On copies: ThreatByte (pinned `requirements.txt`) is audited
  and its report reviewed; Vulnerable-Flask-App and python-insecure-app are `failed` with
  `requirements not pinned`; vulnpy is `no_lockfile` with the D-5 command. The synthetic uv, Poetry
  and Pipenv projects from §7, copied, are audited with OSV-Scanner and their reports reviewed. `pip-audit` contacts its
  vulnerability service; no package is installed (checked by listing the copy before and after).
  Verified by the run log's evidence entry.
- **AC10 — Clean and in scope.** As 01 AC13 and AC14.
- **AC11 — User documentation.** `docs/audit/rules.md` has the D-8 Python section with the three
  headings for each rule; `docs/audit/install-tools.md` has OSV-Scanner in the Every user part with
  its tested version, and the Python walk-through with all eight D-8 parts and the tested `pip-audit`
  version. The owner follows the
  walk-through on a clean shell (a new user account or a container without the tools) to install
  both tools and audit one synthetic project, and the run log records each step that was unclear or
  wrong and its fix. Verified by the Python rows of `TestRulesDocumented` and by the verifier
  reading both sections against D-1 to D-8.

---

## 7. Test Strategy

Reference data, created in phase 1 after OQ-1, committed under `audit/testdata/pip-audit/`:

- `threatbyte/`: `requirements.txt` copied from ThreatByte at `ede28f2` and `pip-audit` JSON from it.
- `layouts/`: small synthetic trees for AC3 and AC5, with `pip-audit` JSON captured from each.
- `outputs/`: hand-trimmed JSON variants for AC1, each with a note of what was trimmed.
- The installed `pip-audit` version and `--help` output, recorded in the run log.

No Python sample in the catalog has a Python lockfile, so OSV-Scanner fixtures are synthetic,
committed under `audit/testdata/osv-scanner/`:

- `uv/`, `poetry/`, `pipenv/`: each a small project pinning known-vulnerable releases (for example
  `requests` 2.19.1 and `jinja2` 2.10) with one development dependency, its lockfile produced by
  that tool on the owner's machine after OQ-3, and the OSV-Scanner JSON from it.
- `outputs/`: hand-trimmed variants for a rejected lockfile and a package with no fix.
- The installed OSV-Scanner version and `scan source --help` output, recorded in the run log.

Tests: `TestPipAuditReader`, `TestPinned`, `TestPythonScope`, `TestRunPipAudit`, `TestDetectPython`,
`TestToolsPipAudit`, `TestIngestPip`, `TestPipFindingsGolden`, `TestOSVScannerReader`,
`TestRunOSVScanner`, `TestToolsOSVScanner`, and the Python rows of 01's `TestRulesDocumented`. The report needs no new test: 01's
report tests cover the shared model, and one Python row in the golden HTML is enough.

---

## 8. TDD Entry Point + Prescriptive Execution Sequence

### TDD Entry Point

```go
func TestPinned(t *testing.T) {
	// An unpinned line must never reach pip-audit: resolving it could run build code.
	if pinned("flask") {
		t.Fatal(`"flask" must not be pinned`)
	}
	if !pinned("Flask==2.2.5") {
		t.Fatal(`"Flask==2.2.5" must be pinned`)
	}
}
```

### Prescriptive Execution Sequence

**Phase 1: Tool facts and fixtures.** After OQ-1 and OQ-3, record each tool's version and help
output, confirm every INVARIANT 1 flag, build the synthetic lockfile projects, and capture the §7
outputs on copies. Halt on any difference from §2.

**Phase 2: Pin check and scope** (`TestPinned`, `TestPythonScope`).

**Phase 3: Readers** (`TestPipAuditReader`, `TestOSVScannerReader`), which may run in parallel.

**Phase 4: Detection, tool checks and runners** (`TestDetectPython`, `TestToolsPipAudit`,
`TestToolsOSVScanner`, `TestRunPipAudit`, `TestRunOSVScanner`).

**Phase 5: Ingest, golden, docs** (`TestIngestPip`, `TestPipFindingsGolden`, the D-8 sections of
`rules.md` and `install-tools.md`), then AC9 and the AC11 walk-through.

### Skeleton: `audit/internal/run/python.go`

```go
// requirementsFile is one requirements file found in a Python project.
type requirementsFile struct {
	Path     string   // relative to the project
	Dev      bool     // by D-3 name rule
	Includes []string // -r and -c targets, relative to the project
	Pinned   bool
	Unpinned string   // the first line that is not pinned, when Pinned is false
}

// pinned reports whether one requirements line names an exact version (D-2).
func pinned(line string) bool

// pythonProject discovers requirements files under dir and classifies them.
func pythonProject(dir string) ([]requirementsFile, error)
```

---

## 9. Definition Of Done

As [01 §9](01-node.md#9-definition-of-done), with AC1–AC13 of this specification and the AC9 live
check recorded.

---

## 10. Open Questions

- **OQ-1** — `pip-audit` is not installed on the owner's machine. Install it (recommended:
  `pipx install pip-audit`, or `brew install pip-audit`), or provide captured outputs? An agent
  does not install tools without the owner's word.
- **OQ-3** — OSV-Scanner, `uv`, `poetry` and `pipenv` are not installed on the owner's machine. The
  first is needed to run audits; the other three only to build the synthetic lockfile fixtures once.
  Install them (recommended: `brew install osv-scanner uv poetry pipenv`), or provide the lockfiles
  and captured outputs? An agent does not install tools without the owner's word.
- **OQ-2** — The D-3 development name list (`dev`, `test`, `tests`, `lint`, `docs`, `ci`): complete
  enough? Recommended: yes, and an unusual name is reported as production with the rule recorded.

---

## 11. Run Log Protocol

As [01 §11](01-node.md#11-run-log-protocol), section `03 Python`.

---

## 12. Agent Implementation Prompt

```text
You are starting in the zazzles worktree `audit-mvp`. Verify pwd, branch and status per AGENTS.md.
Create branch audit-03-python from stage (01 merged) or stack it on 01's branch with gh-stack.
Implement Dependency Audit 03: Python support with pip-audit and OSV-Scanner.

Specification: .zazz/specifications/audit/03-python.md (read 01-node.md first; this builds on it)
Run log: .zazz/ephemeral/dependency-audit-run-log.md, section "03 Python"
Coordination: Lead Agent; one Sonnet Contributor Agent each may write the two readers after phase 1.
Companion skills: spec-driven, doc-check.

Resolve OQ-1, OQ-2 and OQ-3 with the owner first. Never let pip-audit resolve, download, build or
install a package: every run uses --no-deps and --disable-pip on a pinned file, or does not run.
Every OSV-Scanner run reads one lockfile with --no-resolve. Samples
are read-only; use copies. Follow §5 halt conditions. Finish with the DoD and a verifier:

"Verify Dependency Audit 03 in audit-mvp. Read 03-python.md, 01-node.md and the run log. Run each
AC's test or command. Check every exec call against INVARIANT 1, and that no code path can reach
pip-audit without --no-deps and --disable-pip, or OSV-Scanner without --no-resolve. Read the Python sections of docs/audit/rules.md and
install-tools.md against D-1 to D-8. Check git diff stage --stat against §3. Do not modify
anything. Return PASS or FAIL per AC with evidence."

Prepare a draft PR into stage. Do not merge.
```

---

## 13. Implementation And Review Change Log

### 2026-11-28 — Rules and setup in the user guides; fix target per record

**Source.** Deliverable Owner review of 01.

**Changed Sections.** §3 In Scope, D-6, D-7, D-8 (new), AC11 (new), §7, §8 phase 5, §9, §12.

**Rationale.** 01 now explains every rule to users as what is recommended and why, adds an install
guide, and sets one fix target per record with `fix.unresolved`.

**Summary.** Python sections in `docs/audit/rules.md` and `docs/audit/install-tools.md`. D-6 takes
01 D-7's highest-minimum rule, so vulnerabilities with no fix version are listed in `unresolved`.

**Verification Impact.** New AC11; the verifier reads both sections.

### 2026-11-28 — OSV-Scanner for Python lockfiles

**Source.** Deliverable Owner review.

**Changed Sections.** Title, deliverable, §0, INVARIANT 1, §3, D-5, D-7, D-8, D-9 and D-10 (new),
AC5 to AC7, AC9, AC11, AC12 and AC13 (new), §5, §7, §8, §9, §10 OQ-3 (new), §12.

**Rationale.** `pip-audit` reads requirements files only, so Poetry, uv, Pipenv and PDM projects were
skipped. The owner chose to add OSV-Scanner, which parses those lockfiles without resolving or
building, and asked for an extensive setup walk-through.

**Summary.** D-9 picks the tool per directory, lockfile first. OSV-Scanner runs with
`--no-resolve`, one lockfile at a time; scope comes from the groups it reports or is stated as "no
split". D-5 now records `no_lockfile` with the project tool's lock command, printed and never run.
The install guide's Python section becomes an eight-part walk-through that the owner tests on a
clean shell.

**Verification Impact.** New `TestOSVScannerReader`, `TestRunOSVScanner`, `TestToolsOSVScanner`,
synthetic lockfile fixtures, and the AC11 walk-through test.

### 2026-11-28 — OSV-Scanner facts from its documentation

**Source.** OSV-Scanner V2 documentation, read during review.

**Changed Sections.** Deliverable, §0, INVARIANT 1, D-8, D-9, D-10, AC12.

**Rationale.** The documentation shows no dependency groups in the JSON, transitive resolution only
for Maven, `pylock.toml` support, and its exit codes.

**Summary.** Scope is read from `Pipfile.lock` sections by `audit`; TOML lockfiles are all `prod`
with a stated limit. `pylock.toml` is added. Exit 128 is an empty audit and 127 a failure.
`--no-resolve` stays as a guard, and phase 1 confirms only OSV is contacted.

**Verification Impact.** AC12 asserts the D-10 scope and exit-code rules.

### 2026-11-28 — OSV-Scanner as a standard install

**Source.** Deliverable Owner review.

**Changed Sections.** D-8, AC11.

**Rationale.** OSV-Scanner serves more than Python (Yarn and Bun in specification 06), so the owner
made it a standard install for every user.

**Summary.** Its setup moves to the Every user part of `install-tools.md`; the Python walk-through
links to it.

**Verification Impact.** AC11 checks the Every user section.

### 2026-11-28 — No lockfile parsing library for now

**Source.** Deliverable Owner decision.

**Changed Sections.** D-10.

**Summary.** `audit` stays on the standard library; TOML lockfiles report every package as
production with a stated limit, and `rules.md` tells users to review development tools themselves.
OSV-SCALIBR is rejected for now; one pinned TOML parser is the fallback if the split matters. The
choice for Yarn and Bun is made in specification 06 with measurements.

### 2026-11-29 — Distinguish pinned coverage from upgrade guidance

**Source.** Dependency Audit 02 review with the Deliverable Owner.

**Changed Sections.** D-8 and D-9.

**Summary.** Explain direct-dependency guidance and the limits of inferring directness
from pinned requirements. Keep the full locked or pinned input in vulnerability scope.

**Verification Impact.** AC11 covers the distinction in the Python user guidance.
