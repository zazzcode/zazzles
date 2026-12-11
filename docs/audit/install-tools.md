# Install the audit tools

[Dependency Audit documentation](README.md)

## Every user

Releases from `main` will include a prebuilt Audit binary. Contributors can build from their
feature checkout. [Contributor setup](../contributing.md#development-setup)

```bash
CGO_ENABLED=0 go build -o bin/audit ./audit/cmd/audit
```

Run `audit tools` with the release binary on your PATH, or `./bin/audit tools` from a contributor
checkout after building. The tool check shows the executable path, default version, tested status, and required
audit flags. A captured audit invocation can confirm an omitted help flag for a tested
version. Use trusted absolute PATH directories for the package managers. Project checks can
report different versions when a project pins its package
manager. [Advisory sources and OSV](rules.md#where-findings-come-from)

### OSV-Scanner

OSV-Scanner reads Python lockfiles and queries the OSV advisory database. Audit uses one
lockfile per invocation with resolution off. The tested version is **2.7.1**.

- **macOS**. Run `brew install osv-scanner`.
- **Linux**. Download the binary for your architecture from the release. Compare its output from
  `sha256sum` with the SHA-256 digest published for that exact release asset.
  [OSV-Scanner v2.7.1 release](https://github.com/google/osv-scanner/releases/tag/v2.7.1)
- **Go and GitHub Actions**. After setting up Go, run
  `go install github.com/google/osv-scanner/v2/cmd/osv-scanner@v2.7.1`.
  Put the installed executable directory on a trusted absolute `PATH` and check
  `osv-scanner --version`.

## By ecosystem

### Node.js, npm and pnpm

On macOS, install Node.js with `brew install node` or use the official Node.js installer.
On Linux, use your distribution's `nodejs` package or the official installer, checking that
it also supplies npm. Use a Node.js version supported by the selected package manager.

For pnpm, run `npm install --global corepack` if your Node.js distribution does not include
Corepack, then run `corepack enable pnpm`. You can also install a standalone pnpm with `npm install -g pnpm`.
Run `npm --version` and `pnpm --version` to confirm the installed versions, then run
`./bin/audit tools` again.

Tested versions are npm **12.2.0** and pnpm **11.25.0** and **12.23.0**. Other versions must
advertise the required flags and run under supported configuration. Reports from untested
versions carry a limit.

### Package manager pins

A project can record an exact version in `package.json`, for example
`"packageManager": "pnpm@11.25.0"`. With the Corepack shim enabled, run `corepack install` in
that trusted project once to make the pinned version available. Audit uses the pinned pnpm
when it is available locally. The preflight disables Corepack network access and automatic
package manager downloads. npm ordinarily uses its installed executable and reports a
difference from its pin. Keep the pin and lockfile on the same manager.

### Create a lockfile

Run the matching command in a trusted checkout without a lockfile.

| Tool | Command |
|---|---|
| npm | `npm install --package-lock-only --ignore-scripts` |
| pnpm | `pnpm install --lockfile-only --ignore-scripts --ignore-pnpmfile` |

These commands resolve versions available today and may contact configured registries and use
local caches. pnpm may update `package.json`. Review the generated lockfile and any manifest
changes before committing. For configurations whose write footprint can be verified, audit
offers the exact command and project at an interactive terminal. Answer `y` or `yes` to
approve that project. For other configurations, generate the lockfile manually. CI and
`--no-input` skip the prompt.

### Run and open a local report

Set `TARGET` to the trusted project and run from the Zazzles checkout.

```bash
./bin/audit run --target "$TARGET" --out ./audit-results
./bin/audit run --target "$TARGET" --out ./audit-noninteractive --no-input
```

Open `audit-results/report.html` and start with the repository overview and project status.
Exit 0 means the eligible projects were audited and no configured threshold was met. Exit 1
identifies a threshold hit, exit 2 an argument problem, and exit 3 incomplete coverage or
an operational failure. [Exit codes](README.md#ci-and-exit-codes)

### GitHub Actions

Set up the Go version declared in the repository and the project's Node.js version before
building audit. Set up the tested package manager or provision the Corepack pin before
running audit. Keep generated lockfiles in version control so jobs can reproduce the audit.
For a pnpm job using Corepack, enable its shim and fetch the pin after checkout.

```bash
corepack enable pnpm
(cd "$TARGET" && corepack install)
```

Run the build and audit after tool setup. The standalone `audit tools` check reports both npm and
pnpm. A repository run requires only the tools for the projects it includes.

```bash
CGO_ENABLED=0 go build -o bin/audit ./audit/cmd/audit
./bin/audit tools
./bin/audit run --target "$TARGET" --out "$RUNNER_TEMP/audit" --no-input --fail-on high
```

Use the [CI exit-code table](README.md#ci-and-exit-codes) when wiring the audit step. Upload
the run directory even when the threshold is met or coverage is incomplete.

### Python

#### Which tool you need

| Project input | Tool |
| --- | --- |
| `uv.lock`, `poetry.lock`, `Pipfile.lock`, `pdm.lock`, or `pylock.toml` | OSV-Scanner |
| Pinned requirements and no supported lockfile | pip-audit |
| Project metadata only, such as `pyproject.toml` | Create and review a lockfile first |

When both are present, Audit uses the lockfile and records the requirements files it skipped.

#### Python and isolated tool setup

Install the tool with pipx or use a dedicated Miniconda environment. From the Zazzles checkout:

```bash
conda create -n zazzles-audit --override-channels -c conda-forge 'python=3.12' 'pip-audit=2.10.1' filelock
conda activate zazzles-audit
command -v pip-audit
pip-audit --version
conda run -n zazzles-audit -- pip-audit --version
```

Activation applies to the current shell and its children. In a separate terminal activate it again,
or use `conda run -n zazzles-audit -- ./bin/audit tools`. Audit looks for the trusted executable
on that process's `PATH`.

#### Install pip-audit

On macOS use `brew install pip-audit` or `pipx install pip-audit==2.10.1`. On Linux, use
`pipx install pip-audit==2.10.1`. On GitHub Actions, set up Python first, then run
`python -m pip install 'pip-audit==2.10.1' filelock`. The tested version is **2.10.1** with
Python 3.12 on Apple Silicon. `filelock` supplies the tool's HTTP cache dependency.

#### Install OSV-Scanner

Use the [OSV-Scanner setup above](#osv-scanner). With Audit it reads uv, Poetry, Pipenv, PDM,
and `pylock.toml` lockfiles.

#### Get an auditable input

In a trusted checkout, run the command for your project tool. Each command can resolve releases
from an index and may build packages. Review and commit the result.

| Project tool | Command |
| --- | --- |
| uv | `uv lock` |
| Poetry | `poetry lock` |
| Pipenv | `pipenv lock` |
| PDM | `pdm lock` |
| Compiled requirements | `pip-compile pyproject.toml` or `uv pip compile pyproject.toml -o requirements.txt` |

#### Check the setup

Run `./bin/audit tools`. A shortened example shows a working tool, an untested version,
and an alternative output line when a tool is missing.

```text
pip-audit    found    /opt/tools/bin/pip-audit    2.10.1    tested      audit flags: supported
osv-scanner  found    /opt/tools/bin/osv-scanner  2.8.0     untested    audit flags: supported
osv-scanner  missing                                       —          audit flags: unverified
```

Run a Python-only audit with the external tools already installed. The example omits advisory
enrichment and still queries the tool's advisory service.

```bash
./bin/audit run --target "$TARGET" --ecosystems python --no-input --offline --out ./audit-python
```

For the Miniconda setup, prefix the run with `conda run -n zazzles-audit --` when the shell
has not activated the environment. Open `audit-python/report.html` to review per-input coverage.

#### Troubleshoot a run

| Symptom | Check |
| --- | --- |
| Tool missing on `PATH` | Check `command -v` in the shell that starts Audit, or use `conda run` for pip-audit. |
| Tool version is `untested` | Use a tested version to reproduce audit findings. Audit requires the relevant help flags. |
| `requirements not pinned` | Check the reported file and line. Compile a pinned input in a trusted checkout. |
| Lockfile rejected or no packages extracted | Check the input format, lockfile version, and scanner stderr. |
| Requirements skipped | Review lockfile coverage and confirm the lockfile represents the intended dependencies. |
| pip-audit reports missing `filelock` | Install `filelock` in the isolated tool environment. |

#### What the tools send

pip-audit queries PyPI for pinned package names and versions. OSV-Scanner sends locked package
identities to OSV. Audit records adjacent `osv-scanner.toml` because that file can suppress advisories.

#### Review vulnerability scope and upgrades

Lockfiles cover transitive packages. Pinned requirements cover listed packages, including transitive
pins when present. Use maintained declarations and dependency groups to decide which direct
dependencies to update. A transitive fix may require updating a direct parent or refreshing the
lockfile within existing constraints. Package publication checks apply to npm and pnpm.

### PHP and Composer

Install PHP CLI with the extensions required by Composer, including JSON, OpenSSL for HTTPS,
and cURL for the tested transport. Audit supports **Composer 2.11.4** and **2.11.3** with PHP 8.6.0.
Bound capture was qualified with 2.11.4 on macOS arm64. Audit reports incomplete coverage for live runs with an unverified
Composer version.

- **macOS**. Run `brew install composer`. Homebrew supplies PHP as a dependency.
- **Linux**. Install PHP CLI, the required extensions and your distribution's Composer package,
  for example `sudo apt install php-cli php-curl composer`. Check the Composer version. If
  your distribution carries a different release, use the official installation instructions
  and signature check. [Composer downloads](https://getcomposer.org/download/)
- **GitHub Actions**. Add PHP and Composer setup before the Audit step. For example, use
  `shivammathur/setup-php` with `php-version: '8.5'`, `extensions: curl`, and
  `tools: composer:2.11.4`. Use the action revision pinned by your repository.
  [PHP setup action](https://github.com/shivammathur/setup-php)

Check the CLI and Audit preflight from the shell that will run Audit.

```bash
php --version
composer --version
audit tools
```

If Homebrew's shared `bin` directory is group-writable, put the formula directories on PATH
for the audit so the tool check can use the installed executables.

```bash
export PATH="$(brew --prefix composer)/bin:$(brew --prefix php)/bin:$PATH"
audit tools
```

Look for `composer` with version `2.11.4`, `tested`, and `audit flags: supported`.
A PHP-only run needs PHP and Composer. The tools listing also checks other ecosystems.
[How PHP audits work](how-it-works.md#php-audits) · [PHP audit rules](rules.md#php)
