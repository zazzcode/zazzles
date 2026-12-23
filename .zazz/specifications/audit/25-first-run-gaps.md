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

| Slice | Branch | Base | Prerequisites | Est. counted | Content | Boundary checks |
|---|---|---|---|---|---|---|
| 1 | `audit-pnpm-11-commands` | `stage` | none | 7 | Commands for pnpm 11, and refresh on pnpm 11 and 12 | Hand-run check on both versions; Audit suite |
| 2 | `audit-stable-route` | `stage` | slice 1 merged | 14, and regenerated samples | One route for a leftover copy, before and after its parent moves. Owns the evaluator version change | Saved captures before and after a parent move give the same route |
| 3 | `audit-parent-refresh-note` | `stage` | slice 2 merged | 9 | A note when a parent upgrade admits a corrected child but keeps the locked one | The note never claims clearance |
| 4 | `audit-member-usage` | `stage` | slice 3 merged | 18 | Usage of the declaring workspace member, beside the project's | `remove-unused` and `not-found` rows are unchanged |

`stage` is usable after each slice.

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

- The first review found declarations for which a printed command did something else. These get no command: an
  `npm:` alias (npm too), a member folder that a shell would not read as one plain word, a peer-only declaration, the
  removal of a name that is also a peer, and a refresh that could cross a major version. pnpm locks a peer as a
  dependency, so the capture records the peers.
- Three reviews each found one more way for a refresh to cross a major. So the rule accepts only what is known to be safe:
  every range that can move a locked copy of the name (an override first, then the declared range or that of the
  dependent's release, a peer range only when nothing else provides the copy) is known and admits no known release of a
  later major than the locked version. Everything else has no command.
- pnpm keeps the copy of every manifest that is not edited, so a row edits each manifest that declares its copy.

### Acceptance

1. The hand-run check passes with real pnpm 11.25.0 and 12.23.0. In a workspace each command changes only the named
   manifest, a refresh changes none and moves only the named packages, and a frozen install accepts the lockfile.
2. pnpm 10 and older, and every pnpm override, keep `template_unverified`.
3. Each shape above has a test that no command is printed. With two ranges for one copy, the row's commands leave no
   affected version on pnpm 11 and 12.
4. The sample report of the Next.js application shows the upgrade commands. It is rendered without the lockfile, so it
   shows none for the refresh; a run does.
