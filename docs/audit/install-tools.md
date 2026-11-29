# Install the audit tools

[Dependency Audit documentation](README.md)

## Every user

Build from the Zazzles repository using the Go version in [go.mod](../../go.mod).

```bash
CGO_ENABLED=0 go build -o bin/audit ./audit/cmd/audit
./bin/audit tools
```

The tool check shows the executable path, default version, its tested status, and required
audit flags. A captured audit invocation can confirm an omitted help flag for a tested
version. Use trusted absolute PATH directories for the package managers. Project checks can
report different versions when a project pins its package
manager. npm and pnpm are the current tools. OSV-Scanner will be needed for future supported
lockfile types. [Advisory sources and OSV](rules.md#where-findings-come-from)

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
