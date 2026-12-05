# npm

## Detect

Confirm the audited project has an npm lockfile and manifest. Check the manifest's package-manager
pin against `npm --version`. Use one project per lockfile and consult the workspace declarations
and the audited paths to identify the member whose manifest owns a direct dependency. Keep
independent nested projects distinct.

## Inspect

Use the lockfile `packages` map to resolve installed versions. In that map the empty key denotes
the root and workspace keys identify member manifests. Follow the resolved package entries and the
containing manifest's dependency, development, optional and peer declarations to check parents.
Check how overrides and hoisted or nested duplicates affect each path. When a compatible range
already admits a fixed transitive version, record that possibility and verify the resolution in a
later audit. A different installed version of the same package can require a separate path rule.

Use `npm view <name> versions --json` to check published versions. Use
`npm view <name>@<version> dependencies optionalDependencies peerDependencies engines repository --json`
to inspect a candidate. These queries read metadata. Use `guides/untrusted-input.md` before
passing any fields into a command. Compare the target and installed package releases. Use the
maintainer's release history and migration guide for crossed versions. When shipped declarations
or changelogs are needed, prefer a registry tarball inspected as data, or from the run directory use
`npm pack <name>@<version> --ignore-scripts` to download the exact published tarball there. Inspect
its listing and read selected changelog, manifest or type entries without loading any package code.
Record the versions, source, and any unresolved compatibility question.

## Change

These commands were checked with npm 12.2.0. Use the project's pinned version. Run from the lockfile
root and select the intended member with `--workspace <member>` for a workspace-scoped change.
Confirm the command keeps the existing dependency class. When replacing a declared pin, use
`--save-prod`, `--save-dev`, `--save-optional` or `--save-peer` as appropriate.

| Change kind | Command |
| --- | --- |
| Direct dependency, target within its range | `npm update <package> --package-lock-only --no-save` |
| Direct dependency, target outside its range | `npm install <package>@<target> --save-exact --package-lock-only` |
| Transitive refresh within its parents' ranges | `npm update <package> --package-lock-only --no-save` |
| Parent bump | `npm install <parent>@<target> --save-exact --package-lock-only` |

An update selects a compatible version and provides no exact-version selector. Inspect each target
path and require the approved version and unchanged manifest for both refresh commands. Return a
C4 question when the solver keeps a vulnerable version, resolves above the approved target or
changes unrelated packages. Keep written changes local and restore only the attempted unit's
files when the playbook directs. Use the repository's existing locked install command, typically
`npm ci`, before running verification. Keep install-script and release-age settings as configured.

## Test and build

Record configuration or target-rule commands first. Otherwise use the declared scripts. Typical
root commands are `npm test` and `npm run build`. If the project defines the corresponding scripts
for a workspace, record `npm test --workspace <member>` and `npm run build --workspace <member>`
with their working directories. Ask at C2 if a command is unclear. Planning records the commands.

## Re-audit

For the same project selection and dependency scope, prefer
`audit run --target . --scope <scope> --no-input --out .zazzles/runs/<run-id>/items/<item-id>/audit-after`
when available. To refresh stale input after C1 authorization, choose a fresh directory under
`.zazzles/runs/<run-id>/` and use the original audit's selection and scope. A native fallback is
`npm audit --json` with `--omit=dev` for production. Retain the raw output in the run and compare
advisory IDs and aliases for equivalent coverage. Report any unmatched scope or failed tool run.

## Pitfalls

Check all workspace and nested paths for the exact resolution. A successful package-manager exit
is insufficient when a vulnerable duplicate remains or advisory coverage is incomplete.
