# Install the audit tools

[Dependency Audit](README.md)

[Node.js](#nodejs-npm-and-pnpm) · [Yarn](#yarn) · [Maven](#maven) · [Gradle](#gradle) · [Python](#python) · [OSV-Scanner](#osv-scanner) · [PHP](#php-and-composer) · [Trusted folders](#trusted-folders) · [CI setup](guides/ci.md#github-actions)

## Every user

Choose the setup that matches how you obtained Audit.

- **Prebuilt binary** — If you have a release binary on your `PATH`, use `audit tools`.
  Prebuilt binaries are planned for releases from `main`.
- **Source checkout** — Use Go 1.27.2 or newer for this checkout. Audit builds
  without a C compiler. From the Zazzles repository root, check the Go version,
  build Audit and check the tools it can find.

```bash
go version
CGO_ENABLED=0 go build -o bin/audit ./audit/cmd/audit
./bin/audit tools
```

The tool check lists executable paths, default versions, tested status and support
for required flags. Install only the tools for the [inputs you want to audit](guides/running.md#choose-an-input).
A missing tool for another ecosystem is expected. Audit uses a tool only from a
[trusted folder](#trusted-folders) on `PATH`. A project pin can change the effective version, and a captured invocation
can confirm a flag omitted from a tested tool's help.

Run Audit commands from the Zazzles checkout. Run commands that prepare the
application's lockfile or package manager in the trusted application checkout.
Once the required tools are available, [run your first audit](README.md#first-steps).

## Trusted folders

Audit runs the tools it finds, so it takes them only from folders on `PATH` that other accounts
cannot change:

- The `PATH` entry is an absolute path and is not inside the audited project.
- Only the owner can write to the folder and to the tool's file.

Homebrew's shared folder, such as `/opt/homebrew/bin`, is often writable for a group. Then Audit
does not use a tool there, although your shell does. `audit tools` says "it is installed, but not
used because other accounts can write to its folder", and names the folder on standard error.
Installing the tool again with Homebrew does not help. **Do not change the rights of Homebrew's
folder.** Choose one of these instead. With a source checkout, write `./bin/audit` for `audit`.

### Use the tool's own folder

When the file itself is in a folder that passes the check, the message names that folder. With
Homebrew you can also name it yourself. This holds for the current shell only:

```bash
export PATH="$(brew --prefix composer)/bin:$(brew --prefix php)/bin:$PATH"
audit tools
```

For [pip-audit from Homebrew](#install-pip-audit):

```bash
export PATH="$(brew --prefix pip-audit)/bin:$PATH"
audit tools
```

Without it, `audit run` leaves the pinned Python files out and ends with exit code 3: "pip-audit was not found on a
trusted absolute PATH". The report then says "Not audited" for them. That is not a clean result.

### Make a private folder

```bash
mkdir -p "$HOME/audit-tools" && chmod 700 "$HOME/audit-tools"
install -m 0755 "$(command -v composer)" "$HOME/audit-tools/composer"
ln -s "$(command -v php)" "$HOME/audit-tools/php"
export PATH="$HOME/audit-tools:$PATH"
audit tools
```

- **Copy** a tool that is a single file, such as Composer or OSV-Scanner. To update the copy, copy the
  new file by its full path, such as `"$(brew --prefix)/bin/composer"`: `command -v` now finds the copy.
- **Link** a program that needs its other files, such as PHP.
- **pip-audit** needs its Python packages. Use a virtual environment. If your shell creates files that
  a group can write to, run `umask 022` first:

```bash
mkdir -p "$HOME/audit-tools" && chmod 700 "$HOME/audit-tools"
python3 -m venv "$HOME/audit-tools/pip-audit"
"$HOME/audit-tools/pip-audit/bin/pip" install 'pip-audit==2.10.1' filelock
export PATH="$HOME/audit-tools/pip-audit/bin:$PATH"
audit tools
```

### What you still trust

Audit checks the folder on `PATH`, the tool's file and that file's rights. It does not check the
folders above them or the libraries that the tool loads. A link, a Homebrew formula folder and a
virtual environment made with Homebrew's Python still use Homebrew's files. An account that can write
to Homebrew's folders could replace them. A copy cuts this only for the copied file. On a computer
that you share with people you do not trust, install the tools from their publishers into a folder of
your own.

## By ecosystem

### Node.js, npm and pnpm

On macOS, install Node.js with `brew install node` or use the official Node.js installer.
On Linux, use your distribution's `nodejs` package or the official installer, checking that
it also supplies npm. Use a Node.js version supported by the selected package manager.

For pnpm, run `npm install --global corepack` if your Node.js distribution does not include
Corepack, then run `corepack enable pnpm`. You can also install a standalone pnpm with `npm install -g pnpm`.
Check the version of the manager you use with `npm --version` or `pnpm --version`,
then run `./bin/audit tools` again.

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
| Yarn 2 or later | `yarn install --mode=update-lockfile` |
| Yarn 1 | `yarn install --ignore-scripts` |

These commands resolve versions available today and may contact configured registries and use
local caches. pnpm may update `package.json`. Review the generated lockfile and any manifest
changes before committing. For configurations whose write footprint can be verified, audit
offers the exact command and project at an interactive terminal. Answer `y` or `yes` to
approve that project. For other configurations, generate the lockfile manually. CI and
`--no-input` skip the prompt.

### Yarn

Audit reads a Yarn project's `yarn.lock`, Yarn 1 or Yarn 2 and later, without running Yarn, so
Yarn need not be installed. [OSV-Scanner](#osv-scanner) is the only tool a Yarn project needs.
A Yarn project without `yarn.lock` is reported as `no_lockfile`, and Audit does not offer to
create one: run the [Yarn command](#create-a-lockfile) in a trusted checkout, review the
lockfile and commit it. `yarn install --mode=update-lockfile` writes only the lockfile and runs
no install scripts. Yarn 1 has no lockfile-only mode, so `--ignore-scripts` keeps its install
from running package scripts; it also writes `node_modules`.

### Maven

Install [OSV-Scanner](#osv-scanner). Audit reads the `pom.xml` files and Maven Central itself, so
Maven, a JDK and the local Maven repository are not used. The computer needs a connection to
`https://repo.maven.apache.org`. The flag that a Maven project needs is `--all-packages`, as for Yarn.
See the [Maven rules](reference/rules/ecosystems.md#maven).

### Gradle

Install [OSV-Scanner](#osv-scanner). Audit does not run Gradle: you let the build
[write an inventory](guides/running.md#java-inventory-from-the-build) and supply it.

### Run and open a local report

Return to the [first audit](README.md#first-steps) for the command and report path.
To allow the [lockfile prompt](#create-a-lockfile) in an interactive terminal,
omit `--no-input`. If you already ran the example, use a fresh output directory.

### GitHub Actions

Follow the [CI setup and sharing guidance](guides/ci.md#github-actions) for the build,
Corepack pin, exit status and handling of artifacts.

### Python

#### Which tool you need

| Project input | Tool |
| --- | --- |
| `uv.lock`, `poetry.lock`, `Pipfile.lock`, `pdm.lock`, or `pylock.toml` | [Install OSV-Scanner](#install-osv-scanner) |
| Pinned requirements and no supported lockfile | [Install pip-audit](#install-pip-audit) or use [Miniconda](#python-and-isolated-tool-setup) |
| Project metadata only, such as `pyproject.toml` | Create and review a lockfile first |

When both are present, Audit uses the lockfile and records the requirements files it skipped.

#### Python and isolated tool setup

For pinned requirements, this Miniconda setup is an alternative to installing
pip-audit with pipx or Homebrew. Skip it if you use only Python lockfiles.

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

On macOS use `brew install pip-audit` or `pipx install pip-audit==2.10.1`. After Homebrew, [put its own
folder first on `PATH`](#use-the-tools-own-folder), because Audit does not use Homebrew's shared folder. On Linux, use
`pipx install pip-audit==2.10.1`. On GitHub Actions, set up Python first, then run
`python -m pip install 'pip-audit==2.10.1' filelock`. The tested version is **2.10.1** with
Python 3.12 on Apple Silicon. `filelock` supplies the tool's HTTP cache dependency.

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

For an optional Python-only check, [set `TARGET`](README.md#first-steps) first.
Here `--offline` skips new enrichment requests. Cached responses may still apply,
and the Python detector still queries its advisory service.

```bash
./bin/audit run --target "$TARGET" --ecosystems python --no-input --offline --out ./audit-python
```

For the Miniconda setup, prefix the run with `conda run -n zazzles-audit --` when the shell
has not activated the environment. Open `audit-python/report.html` to review per-input coverage.

#### Troubleshoot a run

| Symptom | Check |
| --- | --- |
| Tool installed, but not used | Its folder is not a [trusted folder](#trusted-folders). |
| Tool missing on `PATH` | Check `command -v` in the shell that starts Audit, or use `conda run` for pip-audit. |
| Tool version is `untested` | Use a tested version to reproduce audit findings. Audit requires the relevant help flags. |
| `requirements not pinned` | Check the reported file and line. Compile a pinned input in a trusted checkout. |
| `requirements line not audited` | Audit checked the exact pins of the file and left this line out, for example a package from a source repository, a URL or a range. Pin the package to an exact version, or read the advisories of the named project. The result stays incomplete until every line is pinned. |
| Lockfile rejected or no packages extracted | Check the input format, lockfile version, and scanner stderr. |
| Requirements skipped | Review lockfile coverage and confirm the lockfile represents the intended dependencies. |
| pip-audit reports missing `filelock` | Install `filelock` in the isolated tool environment. |

#### What the tools send

pip-audit queries PyPI for pinned package names and versions. OSV-Scanner sends locked package
identities to OSV. Audit records adjacent `osv-scanner.toml` because that file can suppress advisories.

#### Review vulnerability scope and upgrades

See [Python coverage](how-it-works.md#python-audits) and [how to identify direct upgrades](guides/recommendations.md#vulnerability-coverage-and-upgrade-guidance).
[Package freshness](guides/maintenance.md#check-package-freshness) applies to npm, pnpm and Yarn.

<a id="install-osv-scanner"></a>

### OSV-Scanner

OSV-Scanner reads a lockfile and queries the OSV advisory database. Audit runs it for Python
lockfiles, for Yarn's `yarn.lock` and for the packages of a Maven project, one file per invocation with resolution off. Install it
if your projects use one of the [lockfiles that need it](#which-tool-you-need) or Yarn, Maven or Gradle; it is the
only tool that Audit runs for these three. The tested version is **2.7.1**. For them Audit also
passes `--all-packages`, so the output lists every package OSV-Scanner examined and Audit can
check that none was skipped. A version whose help does not show that flag leaves such a project
`failed` with `osv-scanner audit flag support is unverified for a Yarn project, which needs
--all-packages`, or the same for a Maven project; Python projects do not need it.

- **macOS**. Run the Go command below, or `brew install osv-scanner`, then check `osv-scanner --version`. Homebrew can
  install a newer release than the tested one. `audit tools` marks it `untested`.
- **macOS 27**. The Homebrew build can stop at startup with `SIGSEGV` in `go-m1cpu`. Build the
  tested release without C code instead, and put `$(go env GOPATH)/bin` before Homebrew on
  `PATH`:

  ```bash
  CGO_ENABLED=0 go install github.com/google/osv-scanner/v2/cmd/osv-scanner@v2.7.1
  ```

- **Linux**. Download the binary for your architecture from the release. Compare its output from
  `sha256sum` with the SHA-256 digest published for that exact release asset.
  [OSV-Scanner v2.7.1 release ↗](https://github.com/google/osv-scanner/releases/tag/v2.7.1)
- **Go and GitHub Actions**. After setting up Go, run
  `go install github.com/google/osv-scanner/v2/cmd/osv-scanner@v2.7.1`.
  Put the installed executable directory on a trusted absolute `PATH` and check
  `osv-scanner --version`.

Run `./bin/audit tools`. A working install shows `osv-scanner found … 2.7.1 tested`. The
rows `osv-scanner (yarn)`, `osv-scanner (maven)` and `osv-scanner (gradle)` are the checks for those projects, which also need
`--all-packages`.

### PHP and Composer

Install PHP CLI with the extensions required by Composer, including JSON, OpenSSL for HTTPS,
and cURL for the tested transport. Audit supports **Composer 2.11.4** and **2.11.3** with PHP 8.6.0.
For remediation work, use **Composer 2.11.4**. Bound capture was qualified with
that version on macOS arm64. Audit reports incomplete coverage for live runs
with an unverified Composer version.

- **macOS**. Run `brew install composer`; Homebrew supplies PHP as a dependency. Audit often cannot
  use Homebrew's shared folder: see [trusted folders](#trusted-folders). Or use the
  [Composer downloads ↗](https://getcomposer.org/download/).
- **Linux**. Install PHP CLI, the required extensions and your distribution's Composer package,
  for example `sudo apt install php-cli php-curl composer`. Check the Composer version. If
  your distribution carries a different release, use the official installation instructions
  and signature check. [Composer downloads ↗](https://getcomposer.org/download/)
- **GitHub Actions**. Add PHP and Composer setup before the Audit step. For example, use
  `shivammathur/setup-php` with `php-version: '8.5'`, `extensions: curl`, and
  `tools: composer:2.11.4`. Use the action revision pinned by your repository.
  [PHP setup action ↗](https://github.com/shivammathur/setup-php)

Check the CLI and Audit preflight from the shell that will run Audit.

```bash
php --version
composer --version
./bin/audit tools
```

If the message says that Composer or PHP is installed but not used, see
[trusted folders](#trusted-folders).

Look for `composer` with version `2.11.4`, `tested`, and `audit flags: supported`.
A PHP-only run needs PHP and Composer. The tools listing also checks other ecosystems.
[How PHP audits work](how-it-works.md#php-audits) · [PHP audit rules](reference/rules/ecosystems.md#php)
