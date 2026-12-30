# Dependency Audit 03: Python (`pip-audit` and OSV-Scanner) — Deliverable Specification

**Worktree / branch:** `audit-mvp`, branch `audit-03-python`, cut from current `origin/stage`
after 01 and 02 merged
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
cannot start it, and phase 1 confirms that a Python lockfile scan contacts only OSV. Any input those flags cannot audit is recorded with a coverage failure. Store evidence under
`--out` and isolate tool caches and scratch files in run-owned directories outside the target.
Strip inherited `PIP_AUDIT_*` settings that can change the service, output or audit behavior,
and keep Audit credentials out of both child tool environments.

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
| `audit/cli/` (`ingest.go`, tests) | Modified | Python ingest flags and per-input run and replay evidence (D-9) |
| `audit/testdata/pip-audit/`, `audit/testdata/osv-scanner/` | New | Captured outputs, requirements and lockfile fixtures |
| `docs/audit/README.md`, `docs/audit/findings-schema.md` | Modified | Python input identities, replay, pinning, and coverage scope |
| `docs/audit/rules.md` | Modified | The Python section (D-8) |
| `docs/audit/install-tools.md` | Modified | The Python and `pip-audit` section (D-8) |
| `.zazz/project/implementation-plan.md`, `.zazz/specifications/spec-index.md`, `.zazz/specifications/audit/README.md` | Modified | State |
| `README.md`, `audit/README.md`, `docs/README.md` | Modified | Current Audit summary, Python quick start and sample links |
| `docs/audit/how-it-works.md` | Modified | Python tool selection, input validation, scope and coverage |
| `docs/samples/README.md`, `docs/samples/index.html`, `docs/samples/dependency-audit/` | New / Modified | Saved Audit samples and links for the existing GitHub Pages workflow |

### Out Of Scope

- Resolving unpinned requirements, in any form. A later specification may add an explicit opt-in
  resolve mode with its own isolation rules.
- Auditing an installed environment (`pip-audit` with no requirements file).
- Exporting Poetry, Pipenv or uv lockfiles to requirements files; OSV-Scanner reads them directly.
- OSV-Scanner for any ecosystem other than Python, its deps.dev resolution, its license checks and
  its call analysis.
- Creating or updating a Python lockfile; `audit` prints the command (D-5) and never runs it.
- Python publication dates and release-age reporting. A follow-on maintenance slice can use
  [PyPI's registry metadata](https://docs.pypi.org/api/json/) for eligible public packages.
  Use the earliest available file upload for each release as its observed publication date.
  Distinguish the locked release, latest publication, and stable upgrade compatible with the
  target Python version. Define index provenance before enabling lookups for private or mixed
  registries, and leave removed or undated artifacts unknown.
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

**Decision.** Require one exact PEP 440 version per requirement. Accept `name==version` and
`name[extras]==version`, with optional hashes and environment markers. Wildcard pins, direct
URLs and editable installs do not qualify. Validate the complete local `-r` and `-c` include
graph before invocation. Paths resolve relative to the including file. Reject remote includes,
project escapes, symlink escapes, non-regular files and cycles. Use validated snapshots for tool
inputs so the bytes read match the raw evidence. Constraints alone do not add packages to
coverage. A requirements file that Audit finds stays an input when another one names it with `-c`, unless its
path has the word `constraint` or `constraints`. A limit names each constraints file that the run does not audit
(2026-12-30 entry). Confirm the tested parser's treatment of constraints, markers and hash continuations
during phase 1.

Record the Python interpreter version and platform used for marker evaluation. A run covers the
active marker environment. Check every exact pin and list each other
line as not audited (2026-12-23 entry). Without any exact pin, record the input as `unpinned` and the
project as `failed` with reason `requirements not pinned`. Show the project-relative source
file and line without echoing sensitive content. Suggest `pip-compile` or `uv pip compile` for
creating pinned inputs. Report unsafe or unreadable includes as coverage failures.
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

**Decision.** Order Python installed and fixed versions by
[PEP 440](https://packaging.python.org/en/latest/specifications/version-specifiers/).
For each advisory, identify the lowest applicable fixed release above the installed version.
For OSV range events, use a fixed event for the affected package and range containing the
installed version. The highest supported minimum is a candidate. Check it against any other
applicable affected intervals the tool supplies, including reintroduced ranges. Add advisory
IDs to `fix.unresolved` when the version cannot be ordered, the evidence is incomplete, or
the candidate is still affected. Preserve a partial candidate with its unresolved IDs when
supported. If no candidate is supported, set `available: false`. Use `unknown` change size
where Python's version components cannot support a reliable change label.
**Why.** PEP 440 ordering accounts for epochs and development, pre- and post-releases. Fix
evidence may apply to one affected release line.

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
Each hint ends with the install guide's path, as in 01 D-11. For Miniconda, document a separate
tool environment and activation in the terminal that runs Audit. Use Conda to launch the Audit
process in non-interactive shells so its existing trusted-PATH lookup can find `pip-audit`.
**Why.** `pipx` and a dedicated Conda environment isolate the tool from the audited project. OSV-Scanner is one Go binary, so a release download or `go install` needs no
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
2. **Python and isolated tool setup.** Cover `pipx` and Miniconda. The owner verified
   `pip-audit 2.10.1` with Python 3.12 in a dedicated Conda environment on Apple Silicon.
   Document creation, terminal activation, and a non-interactive availability check:

   ```bash
   conda create -n zazzles-audit --override-channels -c conda-forge 'python=3.12' 'pip-audit=2.10.1'
   conda activate zazzles-audit
   command -v pip-audit
   pip-audit --version
   conda run -n zazzles-audit -- pip-audit --version
   ```

   Activation applies to the current terminal and its child processes. For Audit in a separate
   shell or agent process, activate there or run `conda run -n zazzles-audit -- ./bin/audit tools`
   once Spec 03 is implemented. Audit still invokes the resolved tool directly.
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

Identify each audited input by project directory, input path relative to that project, and scope.
Keep the exact inputs and tool output digests in the run bundle. Allow repeatable external
ingest arguments of the form `--osv-python 'project::input=output.json'`, with the same
selector for `--pip-all` and `--pip-prod`. Retain the existing `[dir=]file` shorthand when there
is exactly one matching input. Reject ambiguous or duplicate bindings. Raw replay restores
the same input grouping and findings without invoking either tool. Deduplicate overlapping
advisories without merging distinct versions. Preserve findings from successful inputs when
another input fails, and mark project coverage incomplete.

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

For valid JSON, exit 0 is a completed scan without vulnerabilities and exit 1 is a completed
scan with findings. Exit 128 means no packages were extracted. Treat it as a coverage failure
unless the reason the input is empty can be independently established. Record exit 127 and
unexpected exits as `failed` even if stdout contains parseable JSON. Preserve useful tool diagnostics. An `osv-scanner.toml` beside the lockfile,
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
  8. A required tool is unavailable after the setup in OQ-1 or OQ-3. Pause only work
     that requires the missing tool and continue with independent fixture-backed work.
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
  options, continued hash lines, wildcard pins, remote includes and project or symlink escapes.
  Assert constraints alone add no packages, and that a rejected input never reaches the runner.
  A file without any exact pin gives the D-2 status and reason. Verified by `TestPinned`.
  A file with exact pins and other lines gives the pins alone to `pip-audit`, lists the other lines
  and stays incomplete, also when no advisory is found. Verified by `TestPrepareRequirementsKeepsPins`,
  `TestUnauditedLine` and `TestRunPipAuditPartial`.
- **AC3 — Scope.** Fixture trees give: `requirements.txt` plus `requirements-dev.txt` (dev label
  applied); `requirements/base.txt`, `requirements/dev.txt` with `-r base.txt` (base packages stay
  production); a single file (all production, rule recorded). Verified by `TestPythonScope`.
- **AC4 — Runner.** With a fake `pip-audit` on `PATH`, only the INVARIANT 1 commands run, each in
  the project directory, with `--no-deps` and `--disable-pip` on every scan. Read a valid
  findings response with exit 1. Invalid JSON, skipped packages with incomplete coverage,
  unexpected exits and a missing executable are surfaced. Check the captured tool environment and
  interpreter marker context. Verified by `TestRunPipAudit`.
- **AC5 — Detection.** Requirements files and all five supported lockfiles are found, `.venv`, `venv`,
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
  with the "no split" limit). Exit 128 without independently confirmed empty input reports
  incomplete coverage. A rejected lockfile or exit 127 gives `failed` with tool diagnostics. Verified by `TestOSVScannerReader`.
- **AC13 — OSV-Scanner runner.** With a fake `osv-scanner` on `PATH`, only the INVARIANT 1 commands
  run, one lockfile per run, always with `--no-resolve`. Valid findings with exit 1 are read
  and fatal exits remain failures. An
  `osv-scanner.toml` in the project adds a `limits` entry. Verified by `TestRunOSVScanner`.
- **AC7 — Ingest.** `--pip-all`, `--pip-prod` and `--osv-python` accept saved JSON with the
  D-9 selector and the unambiguous `[dir=]file` shorthand. Test two lockfiles in one directory,
  duplicate or ambiguous input bindings, one failed input alongside a successful input, and
  equivalent network-free raw replay. Verified by `TestIngestPip`.
- **AC8 — Golden and Python fix ordering.** Cover PEP 440 pre-, post- and developmental releases,
  epochs, and a candidate still affected by a later interval. The ThreatByte fixture produces a `findings.json` equal to
  `audit/testdata/golden/threatbyte.findings.json`, with the "transitive dependencies not listed"
  limit. Verified by `TestPipFindingsGolden`.
- **AC9 — Live check on sample copies.** Audit disposable copies from the sample matrix in §7
  and a supported lockfile fixture. Record the revision, input, exact flags, tool version, exit
  code, coverage and report paths. Confirm the read-only sample inputs did not change and show
  that the unpinned cases never invoked dependency resolution. Keep unavailable cases pending
  and record the reason. Verified by the run log.
- **AC10 — Clean and in scope.** As 01 AC13 and AC14.
- **AC11 — User documentation.** `docs/audit/rules.md` has the D-8 Python section with the three
  headings for each rule; `docs/audit/install-tools.md` has OSV-Scanner in the Every user part with
  its tested version, and the Python walk-through with all nine D-8 parts, Miniconda activation
  and the tested `pip-audit` version. The owner follows the walk-through on a clean shell (a new user account or a container without the tools) to install
  both tools and audit one synthetic project, and the run log records each step that was unclear or
  wrong and its fix. Verified by the Python rows of `TestRulesDocumented` and by the verifier
  reading both sections against D-1 to D-8. The root and Audit READMEs identify Python as supported
  and link to its setup and audit behavior. The root README shows a Python-only run.
  `docs/audit/how-it-works.md` explains tool selection, scope, and incomplete coverage.
  Verify the links and example during documentation review.

---

## 7. Test Strategy

The owner is moving vulnerable application checkouts from `$HOME/Dev` into
`$HOME/Dev/vulnerable`. Search `$HOME/Dev/vulnerable/<sample>` first and fall back to
`$HOME/Dev/<sample>`. If both locations exist, prefer the checkout under `vulnerable` and
record the selected path and revision. The table describes the inputs observed during review.
Keep originals read-only and inspect the current input before making a disposable copy.

| Sample relative to `$HOME/Dev` | Expected from the observed input |
|---|---|
| `vulnerable/capital` | Pinned `requirements.txt`. Audit the Python project and exclude other ecosystems for this smoke check. |
| `vulnerable/Damn-Vulnerable-GraphQL-Application` | `requirements.txt` has a Git URL dependency. Reject the input without invoking the audit tool. |
| `vulnerable/python-insecure-app` | Ranged `requirements/*.in`. Report an unpinned input without resolving. |
| `ThreatByte` | Pinned `requirements.txt`. Use as the positive fixture and golden source. |
| `Vulnerable-Flask-App` | Unpinned and wildcard requirements. |
| `vulnpy` | Root project metadata with no root lockfile or pinned requirements. The nested test requirements are unpinned and provide no coverage for the root. |

Reference data, created in phase 1 after OQ-1, committed under `audit/testdata/pip-audit/`:

- `threatbyte/`: `requirements.txt` copied from ThreatByte at `ede28f2` and `pip-audit` JSON from it.
- `layouts/`: small synthetic trees for AC3 and AC5, with `pip-audit` JSON captured from each.
- `outputs/`: hand-trimmed JSON variants for AC1, each with a note of what was trimmed.
- The installed `pip-audit` version and `--help` output, recorded in the run log.

No Python sample in the catalog has a Python lockfile, so OSV-Scanner fixtures are synthetic,
committed under `audit/testdata/osv-scanner/`:

- `uv/`, `poetry/`, `pipenv/`: each a small project pinning known-vulnerable releases (for example
  `requests` 2.19.1 and `jinja2` 2.10) with one development dependency, a captured or generated lockfile, and the OSV-Scanner JSON from it. Also exercise PDM and
  `pylock.toml` with distributable representative fixtures before claiming support for those inputs.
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

**Phase 1: Tool facts and fixtures.** Use the existing Conda environment in OQ-1. Record the
resolved executable, Python version, platform, tool versions and flags. Use existing captured
lockfiles first. Confirm exit codes and JSON shape using the accepted flags on disposable inputs.
Capture stdout, stderr and exit code separately. If a tool or fixture is blocked after OQ-3,
record the missing evidence and continue independent phases. Apply the §5 halt conditions to
the affected execution path.

**Phase 2: Pin check and scope** (`TestPinned`, `TestPythonScope`).

**Phase 3: Readers** (`TestPipAuditReader`, `TestOSVScannerReader`), which may run in parallel.

**Phase 4: Detection, tool checks and runners** (`TestDetectPython`, `TestToolsPipAudit`,
`TestToolsOSVScanner`, `TestRunPipAudit`, `TestRunOSVScanner`).

**Phase 5: Ingest, golden, docs** (`TestIngestPip`, `TestPipFindingsGolden`, the D-8 sections of
`rules.md` and `install-tools.md`), then AC9 and the AC11 walk-through. Rerun existing npm and pnpm
audit and replay tests against the merged 02 base.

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

- **OQ-1 — Resolved.** The owner installed `pip-audit 2.10.1` in the Miniconda
  `zazzles-audit` environment. Verified with Python 3.12.16 on Apple Silicon.
- **OQ-2 — Unattended default.** Use the D-3 development name list as written. Record the
  scope rule and use the documented production default for unusual filenames.
- **OQ-3 — Tool and fixture availability.** Use an existing OSV-Scanner v2 if it passes the
  phase 1 checks. The overnight prompt authorizes a pinned upstream release in workspace-owned
  scratch if needed. Use captured lockfiles before generating fixtures. `uv`, Poetry and
  Pipenv are fixture generators, rather than runtime prerequisites. Record any remaining gap
  without claiming that the affected acceptance criterion passed.

---

## 11. Run Log Protocol

As [01 §11](01-node.md#11-run-log-protocol), section `03 Python`.

---

## 12. Agent Implementation Prompt

```text
Implement Dependency Audit 03 in the assigned zazzles audit-mvp worktree.
Verify pwd, branch, worktree registration and status per AGENTS.md. PR #60 merged into stage.
Fetch origin/stage and create audit-03-python from that updated base. Preserve and carry over
the reviewed local 03-python.md edits before switching. Preserve all unrelated work.

Read .zazz/specifications/audit/01-node.md, 02-enrichment.md, and 03-python.md.
Use .zazz/ephemeral/dependency-audit-run-log.md, section "03 Python".
Coordination: Lead Agent. A Sonnet contributor may own each reader after phase 1.
Companion skills: spec-driven, doc-check.

Run unattended. OQ-1 is resolved: use the existing Miniconda zazzles-audit environment
with pip-audit 2.10.1. In a non-interactive shell verify with
conda run -n zazzles-audit -- pip-audit --version and run Audit via conda run when
it needs the same PATH. Verify exact audited-run flags and JSON before implementing runners.
Use the documented OQ-2 defaults. For OQ-3 you may provision a pinned OSV-Scanner v2
release from upstream in workspace-owned scratch after verifying its published digest.
Use existing captured lockfiles before generating fixtures. Keep the base Conda
environment and system tools as they are.

Use the sample matrix in §7. Check $HOME/Dev/vulnerable first, then $HOME/Dev for samples
still in their old location. Keep original checkouts read-only. Record the selected paths
and revisions, and audit disposable copies. Every requirements audit uses
--no-deps and --disable-pip on validated pinned input. Every OSV-Scanner audit reads
one lockfile with --no-resolve. Unit tests use fixtures and fake tools, with no network.

Follow §5 halt conditions. For an unavailable tool, a missing sample or a failed live service,
record the exact blocker and continue independent work. Do not report a coverage
failure as a clean result or mark an unverified criterion passed. Run each AC and finish with
the DoD. Ask the verifier to read 01, 02, 03 and the run log. Have it verify every tool
invocation and input boundary, Python fix ordering, multi-input ingest and raw replay, current
docs, and the scope diff against origin/stage. The verifier must return PASS or FAIL per AC
with reproducible evidence and make no edits.

Commit verified work and prepare a draft PR into stage. Leave incomplete checks visible
in the draft and do not merge.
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


### 2026-11-29 — Prepare the unattended Python audit run

**Source.** Deliverable Owner confirmed the Miniconda install, the Audit 02 merge, and the local
Python sample location before starting the new implementation session.

**Changed Sections.** §2, §3, D-2, D-6 to D-10, §5 to §8, §10 and §12.

**Summary.** Record the verified tool environment, sample matrix and unattended setup. Clarify
safe include handling, marker coverage, PEP 440 fix ordering, per-input replay and incomplete
OSV-Scanner results. Record PyPI publication dates as follow-on maintenance work.

**Verification Impact.** Expand the fixture cases for failed or ambiguous coverage, multi-input
replay and Python fix targets. Verify the prompt against the merged 02 base.

### 2026-11-29 — Link saved Audit reports from the sample gallery

**Source.** Deliverable Owner requested report links in the Audit README and the GitHub sample
gallery after reviewing the Python output.

**Changed Sections.** §3.

**Summary.** Include the saved pnpm, Python requirements and Python lockfile examples in the
existing GitHub Pages sample directory. Record input provenance and distinguish vulnerability
findings from package maintenance evidence.

**Verification Impact.** Re-render the four HTML reports offline from their saved findings and
verify the README and gallery links. The Pages workflow publishes the gallery when it lands in
`stage`.

### 2026-11-29 — Document the Python Audit entry points

**Source.** Deliverable Owner requested current README coverage, Python audit behavior, and setup.

**Changed Sections.** §3 and AC11.

**Summary.** Add a Python quick start to the root README and document Python tool selection
and coverage in the Audit workflow guide. Link the workflow and setup from the Audit README.

**Verification Impact.** Review the walkthrough, links, and commands alongside the existing
Python documentation checks. The owner setup walkthrough remains part of AC11.

### 2026-12-23 — One unreadable line does not stop the audit of a requirements file

**Source.** Deliverable Owner accepted the change after a remediation run in which one Git line hid
the advisories of every other package in the file. Branch `audit-python-uncheckable-lines` into `stage`.

**Changed Sections.** D-2 and AC2.

**Summary.**

- Audit checks every exact pin. Each line from a source repository, a URL or a path, without an exact
  version, with an unsupported option, or with an include that cannot be read is listed with file,
  line and kind. `pip-audit` never receives such a line.
- Audit reads a file as pip does: it splits lines at every line end pip knows, and `-r` inside a
  constraints file adds requirements.
- The input is `partial`, the project stays `failed` and the run exits 3, also without any advisory.
  The lines are in `findings.json` (`python_inputs[].not_audited`), in `evidence.json` (the detector's
  source row, gap `requirement_not_auditable`), in the limits and in the count of the SBOM gap.
- A package name comes from the line, or from the repository name of a Git URL on a public code host. Only a public code host is
  named. No other part of a URL or path is in these fields or a report, because it can hold a credential.
  The original file stays byte for byte in the raw evidence, as for a fully pinned file (01, INVARIANT 7).
- Without any exact pin nothing is checked: status and reason stay as before, and the lines are listed.
  An include cycle, too many inputs, and an unsafe or unreadable file named by the project still fail the input.

**Verification Impact.** AC2 names the tests.

### 2026-12-30 — A requirements file that another one names with `-c` is audited

**Source.** The third review of slice 13-4 of the
[remediation planner](../initiatives/audit-remediation-planner/13-python-version-set.md#a-file-that-another-one-names-with--c), and a run that proved it.

**Changed Sections.** D-2.

**Summary.** With `-c requirements.txt` in `requirements-dev.txt`, Audit left out the production file and did
not say so. Now each requirements file that Audit finds is an input. Only one with the word `constraint` or
`constraints` in its path inside the project stays out when others name it only with `-c`. A run limit names
each constraints file that no input of the run covers, and a clean result says that its packages were not checked.

**Verification Impact.** `TestInputsOfConstraints`, `TestRunAuditsAConstrainingFile` and
`TestConstraintsThatTheRunAudits`.
