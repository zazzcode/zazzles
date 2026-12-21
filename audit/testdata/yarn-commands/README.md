# Yarn command confirmations

Recorded runs of real Yarn for
[Dependency Audit 22 (Yarn fix commands)](../../../.zazz/specifications/audit/22-yarn-commands.md),
D-3 and D-4. `TestYarnHarness` in `audit/internal/digest/yarn_harness_test.go` writes this
folder (the case table is in `yarn_cases_test.go`); `TestYarnConfirmations` checks it on every test run with no Yarn and no network.

| Path | Holds |
| --- | --- |
| `confirmations.json` | One record per case and Yarn line: the command text that ran, the result (`confirmed`, `failed` or `observed`), the broken rules, and the lockfile and manifest deltas |
| `<fixture>/package.json`, `workspaces/packages/*/package.json` | The input manifests, written by hand with invented names in the two-space layout Yarn and npm write |
| `<fixture>/<line>/yarn.lock` | The before lockfile Yarn `<line>` wrote from the manifests in phase one |
| `<fixture>/<line>/<case>/yarn.lock` | The lockfile after the case's commands ran on a copy of the phase-one project |

Fixtures: `app` (every root case), `workspaces` (root `zz-root` with members `zz-a` and `zz-b`)
and `journey` (one transitive copy a refresh clears and one direct copy, `zz-tool` declared
`~1.0.0`, that an install to 1.1.0 clears, for the Agent's journey test).

## How the records were made

The harness serves invented packages from a local `httptest` registry in two phases: the
phase-one releases, from which each fixture's before lockfile is written, then the newer ones,
after which each case runs. Every Yarn, Corepack and npm process gets a temporary home, the stub
as its only registry and as its proxy, and scripts off; Yarn 1 and Yarn 4 run through Corepack
from a private copy of the user's Corepack cache with Corepack's network off. The records are
measured on macOS only, with every process under `sandbox-exec`, which denies network connections
other than to the stub's port on the loopback address and file writes outside the harness's
temporary folder; the harness fails, running nothing, on macOS without `sandbox-exec` and on any
other system. Each line runs a canary
first and last whose registry cannot resolve; it must reach the stub as a refused `CONNECT`.

```sh
ZAZZLES_YARN_HARNESS=1 go test -count=1 -run TestYarnHarness -v ./audit/internal/digest/
ZAZZLES_YARN_HARNESS=1 ZAZZLES_UPDATE_YARN_CONFIRMATIONS=1 go test -count=1 -run TestYarnHarness ./audit/internal/digest/
```

The first compares a fresh run with this folder, the second rewrites it.
`ZAZZLES_YARN_HARNESS=canary` runs only the preconditions and the first canary of each line. Both
lines must be in the Corepack cache (`COREPACK_HOME`, or Corepack's default folder); a missing
line fails the run, and nothing is downloaded.

A `procedure` case (`refresh-entry-delete`, `journey-refresh-entry-delete`) first deletes from the
before lockfile each entry block whose descriptors all name the package, then runs its commands.

## Hand edits

The stub's origin, `http://127.0.0.1:<port>`, is replaced with `https://registry.yarnpkg.com` in
every v1 lockfile here, so a lockfile names a public registry, as Audit expects. No other edit
was made. **Never install from these lockfiles:** their integrity hashes are those of the stub's
archives, not of anything a public registry serves. Berry lockfiles name no registry and are as
Yarn wrote them.
