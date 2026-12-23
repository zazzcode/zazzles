# Tool checks, timeouts and failures

[Dependency Audit](../../README.md) · [Rules index](../../rules.md)

[Timeouts and cancellation](#timeouts-and-cancellation) · [Failures and exit codes](#failures-and-exit-codes) · [Trusted folders](#trusted-folders) · [Tool versions](#tool-versions) · [Pinned package manager](#pinned-package-manager)

## Timeouts and cancellation

Each command has a positive `--timeout`, defaulting to five minutes. A timed-out project is
[failed](../../findings-schema.md#projects) and the audit continues. An interrupted run stops the tool,
marks remaining included projects canceled and writes the result with incomplete coverage.

**What we recommend.** Increase the timeout for a slow registry and resolve failures before relying on the coverage.

**Why.** A canceled or timed-out run has incomplete evidence even when it could write a report.

## Failures and exit codes

When interpreting [run exit codes](../../guides/ci.md#exit-codes), give incomplete coverage priority over a
[threshold](../../findings-schema.md#findings-schema) hit. A successful run covers eligible projects and meets no gate.
The gate accepts `critical`, `high`, `moderate`, `low` or `info` and includes equal or higher
severity. An unknown severity meets every threshold. Excluded projects do not participate, and
at least one included project must be audited.

**What we recommend.** Use `--fail-on high` in CI and add `--scope prod` for a
production-only gate. Investigate exit 3 first using stderr and the project's
coverage limits. Check [`summary.md`](../../guides/ci.md#reading-the-job-summary)
for the gate outcome. To identify individual advisories, check `findings.json` or
[`audit query advisories`](../../query.md#advisories) against the configured
threshold and scope. If you selected workspace members, check the whole project's
findings because the gate covers all members.

**Why.** Incomplete coverage takes priority over a threshold hit, and unrated advisories still receive
review when a gate is configured.

## Trusted folders

Audit runs a tool only when its `PATH` entry is an absolute path outside the audited project and
only the owner can write to the folder and to the file. A tool in another folder is not used. The
project then fails with "it is installed, but not used because …". Standard error names the folder
and, when the file itself is in a folder that passes the check, that folder. The saved reason names
no local folder. The same message appears for `php` or `node` when Composer or npm cannot start
because of it.

Example: Composer is in `/opt/homebrew/bin`, which its group can write to. Audit does not use it and
names `/opt/homebrew/Cellar/composer/<version>/bin`.

**What we recommend.** Follow [Trusted folders](../../install-tools.md#trusted-folders). Do not change
the rights of a shared folder.

**Why.** An account that can write to the folder could replace the tool that Audit runs.

## Tool versions

Preflight checks the installed [tool version](../../findings-schema.md#projects) and required audit
flags. If help omits a needed flag, captured invocations can establish capability for a
tested version. A version outside that set can proceed with an untested limit if help confirms
the required flags and its configuration is supported.

The reader requires one complete JSON document with the expected objects and required
entry fields. npm must report `auditReportVersion: 2` and a vulnerabilities object. pnpm must
supply an advisories object and `metadata.vulnerabilities`. A tool error envelope takes
precedence. Exit 0 with a valid report is accepted. Exit 1 additionally requires findings.
Signals, other exit codes, invalid or unrecognized JSON, and positive counts with an empty
finding collection fail coverage.

**What we recommend.** Use a [tested version](../../install-tools.md#nodejs-npm-and-pnpm) and address installation or
configuration hints before treating an audit result as complete.

**Why.** Package managers can change report formats and scope flags between versions.

## Pinned package manager

Audit uses executables from trusted absolute PATH entries. It uses the locally available
Corepack pin and records the effective version and [pin](../../findings-schema.md#projects).
It disables Corepack downloads and project environment-file
loading, and prevents pnpm from downloading a different manager. If the pin conflicts with
the lockfile or a pinned pnpm version is unavailable, the project fails. npm may report a
different installed version with a limit.

The read-only configuration check rejects any `pnpm` setting in `package.json` except an
`overrides` object and uses an allow-list for `pnpm-workspace.yaml`. It accepts top-level
`autoInstallPeers` with a Boolean value. In a workspace the gate reads configuration at the
workspace root and applicable ancestors. The member's own `package.json` settings and
`.npmrc` are outside that check. Override keys may be a package name, `name@range` or
`parent>name`, with a version or range as the value. Link, file, workspace and npm alias
values, URLs and `-` are rejected. A tree that carries the override set the digest recommends
can therefore be audited again. Each `minimumReleaseAgeExclude` item accepts a package name
or pattern and optionally an `@` followed by one or more exact versions joined by `||`.
Audit removes whitespace before validating and recording the exclusion. An invalid item fails
the project's configuration check.

The check admits a minimum release age from one list of locations, which the declaration
reader uses too: the project directory and each ancestor inside the audited repository
(`--target`), where npm reads `min-release-age` (days) from `.npmrc`, pnpm reads
`minimumReleaseAge` (minutes) from `pnpm-workspace.yaml`, and pnpm before 11 reads
`minimum-release-age` (minutes) from `.npmrc`. Lines end at every run of CR and LF, as npm's
`.npmrc` parser and YAML split them, so a bare CR hides no setting. An `.npmrc` key is compared
exactly, as npm does: `MIN-RELEASE-AGE` is not the setting, and as an unknown key it fails the
check. In `pnpm-workspace.yaml` only a plain top-level `minimumReleaseAge:` line is read, and the
check and the reader both require the YAML decoder to read the same key and value; a quoted,
repeated or flow-style key fails. A value is trimmed and loses one pair of surrounding quotes;
it must then be digits with an optional fraction and at most 3,650 days (5,256,000 minutes).
Minutes are rounded to the nearest whole, and a positive value below one minute counts as one
minute, not as an explicit zero. Anything else, such as `abc`, `1e3`, `NaN`, `-1` or `1.`, fails
the project with exit 3 and the unsupported-configuration message, as does the other manager's
key. The key
in an `.npmrc` above the repository, in the user `~/.npmrc`, in pnpm's user `rc`, `.npmrc`,
`auth.ini` or `config.yaml`, in npm's builtin `npmrc` (the file `npmrc` in npm's own package
directory) or in pnpm's global `etc/npmrc` under the Node prefix fails the project with exit 3
and a reason that starts with `release_age_scope_unsupported`; any other setting the audit does
not accept fails those files as it fails the repository's. Audit finds the two installation
files from the resolved tool paths without running the tool: npm's package directory is the
one holding `bin/npm-cli.js` that the resolved `npm` (or its Corepack shim) sits in or beside,
and the Node prefix is `PREFIX` when set, else two directories above the `node` on `PATH`. If
npm's directory cannot be found, or `PREFIX` is not absolute, the project fails closed with exit 3. Environment variables such as `npm_config_min_release_age` are
neither read nor passed to the package manager.

**What we recommend.** Keep `packageManager` aligned with the lockfile. Provision the requested pnpm using
`corepack install` in a trusted project. [Pin setup](../../install-tools.md#package-manager-pins)
Set a minimum release age in the repository's own `.npmrc` or `pnpm-workspace.yaml`, not in
user configuration.

**Why.** The pin can affect how the lockfile is read and which report fields the tool emits. Audit reads
a release-age setting only from the repository, so the bundle holds the evidence for every
target. Accepting a setting it does not read could recommend a release the package manager
refuses, and reading user configuration would take evidence from outside the audited tree. A
malformed value fails instead of letting the floor stand in silently.
