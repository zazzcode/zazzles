# Pnpm

## Detect

Confirm the project has a pnpm lockfile and manifest. Read pnpm's workspace declaration and use the
pinned version when present. Check `pnpm --version` without installing another version. Distinguish
the project root from its member directories, including `.` for the root importer.

## Inspect

Start at the lockfile `importers` entry for the member. Resolve each dependency to its exact
snapshot and package entry, including peer suffixes. Traverse transitive and optional edges and
check overrides and workspace links. Two importers can have different installed versions or peers
with the same dependency name. Follow the full path for each, and verify that a parent candidate's
published dependency range allows the clearing version. Account for platform-specific optional
entries and any vulnerable resolution still allowed by the range.

Use `pnpm view <name> versions --json` and
`pnpm view <name>@<version> dependencies optionalDependencies peerDependencies engines repository --json`
for published facts. Read release notes and migration guides in publisher order for each crossed
version. For missing notes or exported API evidence, read the relevant text entries from the
published registry tarball without installing it. With npm available, use
`npm pack <name>@<version> --ignore-scripts` from the run directory to fetch the exact tarball.
Inspect individual entries as data. Follow `guides/untrusted-input.md` and record source and version.

## Change

These commands were checked with pnpm 12.23.0. Take the command for a digest row marked `template_unverified`
from this table. The two lockfile-only update forms require a pnpm
version that supports `update --no-save` for lockfile refreshes. Verify this in the installed
version's help and a scratch change before use. From the lockfile root, use `--filter <member>` for
the intended workspace member or `--workspace-root` for a workspace-root add where required.
Confirm the dependency class and use `--save-prod`, `--save-dev`, `--save-optional` or `--save-peer`
for an exact declaration as appropriate.

| Change kind | Command |
| --- | --- |
| Direct dependency, target within its range | `pnpm update <package>@<target> --no-save --lockfile-only` |
| Direct dependency, target outside its range | `pnpm add <package>@<target> --save-exact --lockfile-only` |
| Transitive refresh within its parents' ranges (one or several named packages) | `pnpm update <package> [<package> ...] --depth Infinity --no-save --lockfile-only` |
| Parent bump | `pnpm add <parent>@<target> --save-exact --lockfile-only` |
| Workspace member dependency | `pnpm --filter <member> add <package>@<target> --save-exact --lockfile-only` |
| Root dependency in a workspace | `pnpm add -w <package>@<target> --save-exact --lockfile-only` (`--workspace-root`; pnpm refuses a root add in a workspace without it) |
| Override past parent selectors | Add a root `overrides` entry, then `pnpm install --lockfile-only`. For the checked version, use `pnpm-workspace.yaml`. |
| Removal of an unused dependency | `pnpm remove <package>`; for a member `pnpm --filter <member> remove <package>`; for the workspace root `pnpm remove -w <package>`. Then `pnpm install --frozen-lockfile` |

Match the approved parent edges with keys such as `"build-plugin@2.4.0>parser": "1.8.4"`.
Verify every matching instance across workspaces in the preview. A package-wide key also affects
other parents; prefer the parent-edge key, and record a package-wide key and its wider scope under the plan's decisions. [pnpm override settings](https://pnpm.io/settings/dependency-resolution#overrides)

Pass only a package name for a transitive refresh. Check every affected path since the solver
chooses the compatible version itself. Check the intended direct target and require unchanged
manifests for refreshes. Apply the effective release-age policy from Exact preview evidence in
`guides/gate-evidence.md` to the preview and the lockfile write. Return a question about changing the plan when the result cannot meet the approved target and
scope. Use the repository's existing locked install command, typically `pnpm install --frozen-lockfile`,
and keep its lifecycle, build allowlist and release-age settings as configured.

## Test and build

After a lockfile-only change, complete the project's frozen install before running any package
script. An existing modules tree can trigger a non-interactive reinstall or purge prompt if
the script reaches pnpm before the frozen install. Save the install result separately from
build and test results.

Use commands from config and target rules first, then manifest scripts. Typical workspace commands
are `pnpm --filter <member> test` and `pnpm --filter <member> build` from the workspace root, and
`pnpm test` or `pnpm build` when the root owns the scripts. Confirm the filter matches the intended
member and discover any separate suite from the target's rules or manifests. Surface missing
commands at plan approval. Planning records the commands.

## Re-audit

Rerun the starting audit's recorded command, as `process/01-intake.md` and `process/06-verify.md`
describe, with `--out .zazzles/ephemeral/<run-id>/<item-id>/audit-after`. To refresh stale input
after scope authorization, use a fresh directory under `.zazzles/ephemeral/` and preserve the audit
selection and scope, as `playbooks/audit-evidence.md` describes. A native fallback is
`pnpm audit --json` with `--prod` for production or `--dev` for development. Retain output in the
run. Compare IDs and aliases on the same scope and report any missing coverage or tool failure.

## Pitfalls

Check all workspace and nested paths for the exact resolution. A successful package-manager exit
is insufficient when a vulnerable duplicate remains or advisory coverage is incomplete.

With no `packageManager` pin, a newer pnpm than the project's CI uses may change the lockfile
format. Report it in every preview. List every resolved version of a package in the lockfile and the importer or parent that selects
each. Preview a parent-led change on a copy of the manifests and lockfile in the run directory
with `--lockfile-only --ignore-scripts`, and diff the whole lockfile before running it in the
target. Save the native audit for both scopes at baseline and after each item. Follow
`playbooks/parent-upgrade.md` for pinned, excluded and shared-parent copies.
