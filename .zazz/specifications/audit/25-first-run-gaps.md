# Audit gaps from the first end-to-end remediation

## 1. Capability

A complete remediation of a pnpm 11 workspace on Next.js, started from Audit's plan, showed four places where the
plan left the agent to guess. The owner asked on 2026-12-22 to fix them. Each slice is one pull request to `stage`.

## 2. Required reading

- [Planning rules](../../../docs/audit/reference/rules/planning.md), [usage rules](../../../docs/audit/reference/rules/maintenance.md)
  and [reading a digest](../../../docs/audit/guides/results.md#read-action-commands).
- [Yarn commands](22-yarn-commands.md), for how a command template is confirmed.
- [Testing](../../standards/testing.md) and [PR slices](../../standards/pr-slices.md).

## 3. Invariants

- Audit prints a command only when the hand-run check passed for that manager's major version. Otherwise the row has
  no command and says why.
- A pnpm command is printed only for a form the rule of slice 1 accepts. The rule lists what is proven and
  never what is dangerous: a form it does not know has no command.
- A command changes only what its row names. A refresh changes no manifest.
- No slice makes `remove-unused` or `not-found` easier to reach.
- A plan never loses a copy that an earlier plan cleared.

## 4. Slices

| Slice | Branch | Base | Prerequisites | Est. counted | Content | Boundary checks |
|---|---|---|---|---|---|---|
| 1 | `audit-pnpm-commands-fresh` | `stage` | none | 22 | Commands for pnpm 11 and 12, from a rule that accepts only proven forms | The real-pnpm check on both versions; Audit suite |
| 2 | `audit-stable-route` | `stage` | slice 1 merged | 14, and regenerated samples | One route for a leftover copy, before and after its parent moves. Owns the evaluator version change | Saved captures before and after a parent move give the same route |
| 3 | `audit-parent-refresh-note` | `stage` | slice 2 merged | 9 | A note when a parent upgrade admits a corrected child but keeps the locked one | The note never claims clearance |
| 4 | `audit-member-usage` | `stage` | slice 3 merged | 18 | Usage of the declaring workspace member, beside the project's | `remove-unused` and `not-found` rows are unchanged |

`stage` is usable after each slice.

Slices follow one another because they share planning text, digest types and generated samples. The rule of slice 2 is
settled in its own pull request before implementation: an override that beats a breaking parent upgrade
also changes plans for other packages.

## 5. Slice 1

A first attempt (pull request 507, abandoned) added a guard for each case a review found, and five reviews each
found a new case. This slice starts again from `stage` with the opposite rule.

### The check comes first

`TestPNPMCommandsIntegration` (build tag `pmintegration`, run by hand once per pnpm version) takes each project
shape through the real path:

1. The real pnpm installs the project from the local registry stub. Then newer releases and advisories appear.
2. The real `pnpm audit` writes the reports. The real `audit ingest`, or `audit run` where usage is needed, makes
   the plan: captured declarations, lock graph, candidates and digest.
3. Each printed command runs with the real pnpm: alone on the captured project, with and without `node_modules`,
   and then all of them one after another, in the plan's order and in the opposite order.
   `ZAZZLES_PNPM_CHECK_SHAPES` names a file with more shapes to try.
4. Manifests, `pnpm-workspace.yaml` and the lockfile are compared before and after with what the row says: each
   named manifest reaches the target, nothing else in a manifest changes, each copy the row counts as cleared is
   gone, no other version of the package and no package outside its subtree moves, no package script runs, and a
   frozen install accepts the result.

A shape without a command passes when the row gives a reason. Each shape states which rows get a command, so the
check fails when the rule prints more or less. Unit tests of the rule do not replace it: the first attempt's
tests were built by hand and agreed with its code.

### The rule

A copy leaves a pnpm lockfile when nothing selects it any more. So a row gets a command only when Audit can
show, from the capture, that the command rewrites every selector of every copy the row counts as cleared.
All four conditions must hold. Anything unknown fails a condition.

1. **Plain project.** The capture records the pnpm project's configuration as plain: `pnpm-workspace.yaml`
   holds only keys from a short list (members, overrides, which packages may build, minimum release age), no
   `.npmrc` has a setting, there is no pnpm hook file, no `pnpm`, `overrides` or `resolutions` field in the
   root manifest, and the lockfile has only its standard sections, its default settings and no unresolved
   edge. The capture saves the kinds it found and never a value. A capture from an earlier build records
   none of this and gets no pnpm command.
2. **Plain declarations.** Each declaration the row edits is in `dependencies`, `devDependencies` or
   `optionalDependencies`, its range is an exact version or one with `^` or `~`, the manifest does not also list
   the name as a peer, and a member folder is one plain word. The row edits every manifest that declares the
   copy, because pnpm keeps the copy of a manifest that is not edited.
3. **Only holder.** With the edited declarations taken out of the lock graph, the row's own copy and every copy
   it counts as cleared are unreachable. A peer edge onto the own copy does not count when every manifest that
   reaches the peer's owner is one the row edits: such a peer follows the declaration. No override names one of
   these packages.
4. **No later holder.** No release that another row of the plan installs can come to depend on the row's
   package or on a package of a copy it clears, directly or through packages it would install fresh. A peer on
   the row's own package is accepted as in condition 3. Unknown metadata fails. Without this, a row applied
   after another one can leave the copy for that row's new release.

The conditions are the same for pnpm 11 and 12. Where one version handles a form and the other does not, the
form has no command on either: one rule is easier to keep right than two.

### The commands

- Upgrade: `pnpm add --ignore-scripts NAME@TARGET`, with `-D` for a development dependency, `-w` at the root of
  a workspace and `--filter ./DIR` for a member; one command per manifest that declares the copy.
  pnpm 12 writes the exact target as the range, pnpm 11 keeps a declared `^` or `~`. Both lock the target.
- Remove an unused dependency: `pnpm remove --config.ignore-scripts=true NAME`, with `--filter ./DIR` for a
  member. pnpm 11 rejects `--ignore-scripts` on `remove`; the `--config` form works on both.
- Scripts stay off because `pnpm add` runs the build script of a newly installed release that the project
  allows to build, and `pnpm remove` on pnpm 12 builds what is not built yet.

### No command

- **Refresh sets.** `pnpm update` moves every locked copy of the name, each as far as its range admits. No rule
  for it was proven. The pnpm card of the remediation skill has the steps.
- **Overrides.** pnpm 11 ignores them in `package.json`, and `pnpm config set` replaces the whole map.
- Every row that fails a condition above. The reason is `template_unverified`, or `opaque_declaration` for a
  `catalog:` or other protocol declaration.
- pnpm 10 and older.

A row without a command still names every manifest to edit in `action.edits`.

### What the rule cannot see

- Configuration outside the project: the user's own pnpm and npm configuration and environment variables.
- pnpm releases other than the two the check ran on, 11.25.0 and 12.23.0.

### Acceptance

1. The check passes with real pnpm 11.25.0 and 12.23.0 for every shape, and every case of the abandoned
   attempt's reviews is a shape or is ruled out by a shape of the same form.
2. pnpm 10 and older, and every pnpm refresh and override, keep `template_unverified`.
3. A project captured by an earlier build gets no pnpm command.
4. The sample report of the Next.js application is regenerated and does not change: it is rendered without
   the lockfile, so its pnpm rows have no command, as before.
5. Unit tests hold each condition in place, and the capture's record is read back and refused when it names
   an unknown kind.
