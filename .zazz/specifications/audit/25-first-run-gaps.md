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
- A command changes only what its row names. A refresh changes no manifest.
- No slice makes `remove-unused` or `not-found` easier to reach.
- A plan never loses a copy that an earlier plan cleared.

## 4. Slices

| Slice | Base | Prerequisite | Est. counted | Content |
|---|---|---|---|---|
| 1 | `stage` | none | 7 | Commands for pnpm 11, and refresh on pnpm 11 and 12 |
| 2 | `stage` | slice 1 merged | 14 | One route for a leftover copy, before and after its parent moves |
| 3 | `stage` | slice 2 merged | 9 | A note when a parent upgrade admits a corrected child but keeps the locked one |
| 4 | `stage` | slice 3 merged | 18 | Usage of the declaring workspace member, beside the project's |

Slices follow one another because they share planning text, digest types and generated samples. The rule of slice 2 is
settled in its own pull request before implementation: an override that beats a breaking parent upgrade
also changes plans for other packages.

## 5. Slice 1

`pnpm add`, `pnpm remove` and `pnpm update --no-save` are confirmed for pnpm 11 and 12, in a single project and in a
workspace: the root (`-w`), one member (`--filter`) and a refresh of all members (`-r`).

- Without `--no-save`, `pnpm update` rewrites declared ranges, so the refresh template was not confirmed before.
- `pnpm add` writes the exact target on pnpm 12 and keeps a declared caret on pnpm 11. Both lock the target.
- Overrides stay without a command. pnpm 11 ignores them in `package.json`; `pnpm config set` writes
  `pnpm-workspace.yaml` but replaces the whole map. The remediation skill's pnpm card has the manual steps.

### Acceptance

1. The hand-run check passes with real pnpm 11.25.0 and 12.23.0. In a workspace each command changes only the named
   manifest, a refresh changes none and moves only the named packages, and a frozen install accepts the lockfile.
2. pnpm 10 and older, and every pnpm override, keep `template_unverified`.
3. The sample report of the Next.js application shows the commands.
