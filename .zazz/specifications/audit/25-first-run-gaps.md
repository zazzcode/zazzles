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
- No pnpm command is printed until a rule passes the check of slice 1 with the real pnpm, its random shapes
  included, in an independent review.
- A command changes only what its row names. A refresh changes no manifest.
- No slice makes `remove-unused` or `not-found` easier to reach.
- A plan never loses a copy that an earlier plan cleared.

## 4. Slices

| Slice | Branch | Base | Prerequisites | Est. counted | Content | Boundary checks |
|---|---|---|---|---|---|---|
| 1 | `audit-pnpm-commands-fresh` | `stage` | none | 22 | A check of pnpm commands with the real pnpm, and its result: no pnpm command is printed | The real-pnpm check on both versions; Audit suite |
| 2 | `audit-stable-route` | `stage` | slice 1 merged | 14, and regenerated samples | One route for a leftover copy, before and after its parent moves. Owns the evaluator version change | Saved captures before and after a parent move give the same route |
| 3 | `audit-parent-refresh-note` | `stage` | slice 2 merged | 9 | A note when a parent upgrade admits a corrected child but keeps the locked one | The note never claims clearance |
| 4 | `audit-member-usage` | `stage` | slice 3 merged | 18 | Usage of the declaring workspace member, beside the project's | `remove-unused` and `not-found` rows are unchanged |

`stage` is usable after each slice.

Slices follow one another because they share planning text, digest types and generated samples. The rule of slice 2 is
settled in its own pull request before implementation: an override that beats a breaking parent upgrade
also changes plans for other packages.

## 5. Slice 1

A first attempt (pull request 507, abandoned) added a guard for each case a review found, and five reviews each
found a new case. This slice started again from `stage` with the opposite rule and a check that came first. Its
result is that no pnpm command can be shown right with what Audit captures today.

### The check

`TestPNPMCommandsIntegration` (build tag `pmintegration`, run by hand once per pnpm version) takes each project
shape through the real path:

1. The real pnpm installs the project from the local registry stub. A shape can give the lockfile a history:
   more releases appear and commands change the project. Then the later releases and advisories appear.
2. The real `pnpm audit` writes the reports. The real `audit ingest`, or `audit run` where usage is needed, makes
   the plan: captured declarations, lock graph, candidates and digest.
3. A plain install runs on a copy. A project that it changes must get no command.
4. Each printed command runs with the real pnpm: alone on the captured project, with and without `node_modules`,
   and then all of them one after another, in the plan's order and in the opposite order. A removal's fallback
   command is run too.
5. Manifests, `pnpm-workspace.yaml` and the lockfile are compared before and after with what the row says: each
   named manifest reaches the target, nothing else in a manifest changes, each copy the row counts as cleared is
   gone, no other version of the package moves, no requirement of an untouched package resolves to another
   version, no package script runs, and a frozen install accepts the result.

It has 122 fixed shapes, among them the cases of the five reviews of 507 and of the three reviews of this slice,
and a generator of random shapes (`ZAZZLES_PNPM_CHECK_RANDOM`, a seed and a count).
`ZAZZLES_PNPM_CHECK_SHAPES` names a file with more shapes to try. Each fixed shape states the rows it expects;
today every one is a row without a command.

### What was tried

A rule that printed `pnpm add` and `pnpm remove` only when the capture showed that the command rewrites every
selector of the copies the row counts as cleared and selects nothing else anew. It grew to five conditions:
a plain and settled project, plain declarations, no other holder, no release of the plan that selects the copies
again, and a target that moves nothing else. The branch `audit-pnpm-commands-rule-attempt` keeps it.

| Review | Head | Found | What it showed |
|---|---|---|---|
| 1 | `253644f9` | 8 rock, 4 pebble | The rule did not follow what the target release selects again, and did not ask what else moves |
| 2 | `9bba4cf8` | 4 rock, 3 pebble | Every `pnpm add` and `pnpm remove` brings the whole project in line with its files and resolves peers again |
| 3 | `2f707542` | 3 rock, 4 pebble, 1 sand | More forms of both: a peer named only in `peerDependenciesMeta`, project files the capture does not compare, and two rows that are each right alone |

After review 3 the approach changed, as [the review rule](../../standards/pr-process.md#review-passes-run-in-series)
asks when a third pass finds one more form of the same problem: the printing is split off. The last forms
cannot be closed with what Audit captures. The saved release metadata does not keep a peer that is named only
in `peerDependenciesMeta`; an optional dependency that had no matching version when the lockfile was written is
in no file of the project; and whether a project is in step with its files is something only pnpm answers.
The narrow rule also printed nothing for the repository's own Next.js sample.

### What this slice changes

- **No pnpm command on any version.** pnpm 12 had `pnpm add` and `pnpm remove` for every row on `stage`. The
  check shows them wrong in about half of its shapes, largely the same ones as on pnpm 11, on pnpm 12 for
  example for a peer-only declaration, an `npm:`
  alias, another locked copy of the name whose range admits the target, and a copy that a member has only as
  an automatically installed peer. They are withdrawn. The two templates stay in the code, unconfirmed, with
  scripts off.
- **A pnpm row names every manifest that declares its copy** in `action.edits`, because pnpm keeps the copy of
  a manifest that is not edited, also when its range admits the target. The list is cut at 20, and
  `edits_more` counts the rest, so that a large workspace keeps its digest. Declarations of another copy, such
  as a parent that must admit the target, come first. The cut ones of the row's own copy are among the project's
  other dependency records with the same name and installed version, except one under another name (an alias).
  A bundle that an earlier build
  saved keeps its pnpm 12 commands until its plan is made again with `audit ingest --raw`.
- **An `npm:` alias gets no install command on npm either**: the install would replace the alias by the
  unrelated package of that name.
- **The check and its registry stub**, which moves to `audit/internal/registrystub` and gains the bulk advisory
  endpoint, peers, optional peers, scripts and publish times.

### What a later rule needs

- The peers of every release a plan installs, those named only in `peerDependenciesMeta` included. That
  changes the saved candidate inputs, which slice 2 owns.
- pnpm's own answer that the lockfile is in step with the project, for example
  `pnpm install --frozen-lockfile --ignore-scripts` printed before the command.
- An answer for the optional dependency that the lockfile does not show: on pnpm 11 any later command
  installs it, and a copy the row counts as cleared can stay.
- A pass of the check, random shapes included, in an independent review, for each pnpm version.

### Acceptance

1. The check passes with real pnpm 11.25.0 and 12.23.0 for every fixed shape: no row has a command, and every
   row gives a reason.
2. No pnpm row on any version has a command. A row whose class has a command on other package managers
   gives `template_unverified`, `opaque_declaration` or `template_not_implemented`.
3. A row whose copy several manifests declare lists them in `action.edits`, also those whose range admits the
   target; a unit test holds that and the cut at 20 with `edits_more`, and the check compares the list with
   the lockfile.
4. The sample report of the Next.js application does not change: its pnpm rows had no command.
