# Npm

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

List every installed copy of a package by scanning the `packages` map for keys ending in its
name, not only the hoisted one. An entry marked as bundled ships inside the parent whose folder
contains it, and no update of the child can change it. Older lockfile formats also keep a nested
`dependencies` tree. When both representations exist, read and compare both.

To find the first parent release that clears a pinned or excluded child, list the parent's
versions above the installed one and read each candidate's declared dependency on the child, in
ascending order, until one admits a clearing version. For a bundled child, read the candidate
parent's `bundleDependencies` and then confirm the child version from the published artifact's
file listing. Changed metadata does not prove the bundle changed. When the parent is itself
transitive, repeat one level up until a package the application declares.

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

A digest row's command is copied exactly when present. This table serves a row with no command
(`template_unverified`) and a step the planner derives, in the same forms the digest emits, so one
plan does not mix styles. They were checked with npm 12.2.0; use the project's pinned version. Run
from the lockfile root and select a workspace member with `--workspace <member>`. Keep the
dependency class with `--save-dev`, `--save-optional` or `--save-peer` as the declaration has it.

| Change kind | Command and what it does to the manifest range |
| --- | --- |
| Direct dependency, target within its range | `npm update <package>`: the declared range stays, the lockfile moves |
| Direct dependency, target outside its range | `npm install <package>@<target>`: the declared range becomes `^<target>`; add `--save-exact` only when the declaration is an exact pin, which then stays exact |
| Transitive refresh within its parents' ranges | `npm update <package> [<package> ...]`: manifest unchanged |
| Parent bump | `npm install <parent>@<target>`, as a direct dependency |
| Override past parent selectors | `npm pkg set 'overrides[<name>@<from>]=<to>'` for each installed version, then `npm install --package-lock-only` |
| Removal of an override entry | `npm pkg delete 'overrides[<name>@<from>]'` (the dry run proves the key form), then `npm install --package-lock-only` |
| Removal of an unused dependency | `npm uninstall <package>` (`--workspace <member>` for a member), then the project's locked install |

Preview every parent-led change, and any refresh that earlier moved unrelated packages, on a copy
of the manifest and lockfile in the run directory, adding `--package-lock-only --ignore-scripts` to the
command.
Apply the effective release-age policy from Exact preview evidence in `guides/gate-evidence.md`
to the preview and the lockfile write. Diff the whole lockfile before running the command in the target.

When a plain update moves or removes unrelated paths, restore and try narrower strategies in a
fresh preview, one at a time. `--install-strategy=nested` on the single command can keep other
consumers in place. `--before <date>` on the single command can select an exact release when the
update would overshoot it. Both are accepted only for the reviewed command and its reviewed diff,
and neither is written to project configuration. Record the command exactly as run.

An update selects a compatible version and provides no exact-version selector. Inspect each target
path and require the approved version and unchanged manifest for both refresh commands. Return a
plan change question when the solver keeps a vulnerable version, resolves above the approved target or
changes unrelated packages. Keep written changes local and restore only the attempted unit's
files when the playbook directs. Use the repository's existing locked install command, typically
`npm ci`, before running verification. Keep install-script and release-age settings as configured.

Release age. npm reads `min-release-age` (days) from the project's `.npmrc`; the dry-run clone
carries that file, so the install passes nothing. A project that declares none runs under the audit's
floor, which the planner checks as a publish-time comparison, with no flag added.

npm's manifest-writing commands (`npm pkg set`, `npm pkg delete`, `npm install <package>@<target>`) may add a final newline: prefer a patch file for a hand edit, and let the package manager write only the lockfile.

An audit of a copy that has only the manifest and lockfile (no source) turns direct dependencies into
removal rows, so a preview audit on such a copy is read for affected copies only, or is run on a full
copy.

## Test and build

Record configuration or target-rule commands first. Otherwise use the declared scripts. Typical
root commands are `npm test` and `npm run build`. If the project defines the corresponding scripts
for a workspace, record `npm test --workspace <member>` and `npm run build --workspace <member>`
with their working directories. Ask at plan approval if a command is unclear. Planning records the commands.

## Re-audit

Rerun the starting audit's recorded command, written in the phase exactly as it is to be typed
(`process/03-plan.md`), as `process/01-intake.md` and `process/06-verify.md` describe, with `--out .zazzles/ephemeral/<run-id>/<item-id>/audit-after`. To refresh stale input
after scope authorization, choose a fresh directory under `.zazzles/ephemeral/` and use the original
audit's selection and scope, as `playbooks/audit-evidence.md` describes. Also save the native reports
for both scopes: `npm audit --package-lock-only --include=dev --json` and
`npm audit --package-lock-only --omit=dev --json`. A non-zero exit with a valid report means
findings were reported. The native report counts vulnerable package names and includes packages
affected through their dependencies, so its totals are not comparable with record or advisory
counts. A native fallback is
`npm audit --json` with `--omit=dev` for production. Save native evidence. The recorded command passes `--comparison-context` with npm and Node identities. Without Audit the effect remains unverified.

## Pitfalls

Check all workspace and nested paths for the exact resolution. A successful package-manager exit
is insufficient when a vulnerable duplicate remains or advisory coverage is incomplete.

- A refresh can report success while a nested or bundled copy keeps the old version.
- An update of one package can remove or re-nest dozens of unrelated entries, often by merging
  duplicate copies. Compare the entry count and the list of changed keys, not only the target.
  For each removed key, list the packages that depended on it and the version each resolves to
  before and after. Removals that leave every consumer on the same version are a pure merge and
  can be predicted in the specification. Anything else is a halt.
- With no package-manager pin, a newer npm than the project's CI uses may change
  `lockfileVersion` or drop the older nested tree. Report it in every preview.
- A refresh can rewrite integrity or license fields on an untouched version. Verify the same
  artifact against both digests before accepting a metadata-only change.
- The package manager's suggested fix is a time-stamped recommendation. Record it with its date
  and check it like any other candidate.
- When the full install is blocked, see the escalation steps in
  `playbooks/regression-baseline.md` before judging any item unverifiable.
