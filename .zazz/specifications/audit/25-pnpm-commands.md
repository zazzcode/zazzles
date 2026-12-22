# Dependency Audit 25: pnpm fix commands on pnpm 11 and 12 — Deliverable Specification

**Worktree / branch:** one branch, `audit-pnpm-command-templates`, from
`audit-npm-override-scoped-withdrawal`
**Feature:** Dependency Audit (`audit/`), the digest's command templates
**Milestone:** [Dependency Audit series](README.md), specification 25
**Deliverable:** pnpm install, remove, refresh and override commands printed for pnpm 11 and 12
projects wherever a hand run of real pnpm confirmed them, and the version-scoped override key
confirmed nowhere
**Deliverable Owner:** zazzles owner
**Delivery topology:** one branch, one draft PR, stacked on `audit-npm-override-scoped-withdrawal`
([PR #487](https://github.com/zazzcode/zazzles/pull/487))
**Integration branch:** `stage`
**Merge policy:** PR review required. Agents commit and push feature branches only
**Drafted:** 2026-12-22, from an end-to-end remediation run on a pnpm 11 workspace in which every
plan row had `command_reason: template_unverified`
**Execution tracking:** the PR evidence
**Evaluator change:** none. One saved field: `pnpm_workspace_overrides_match_lock` in
`declarations.json`; a bundle without it gets no pnpm override command

---

## 0. Capability

The digest prints a package-manager command on a plan row only for a template the hand-run
integration check confirmed on the project's tool major
([13/03 Command templates](13-agent-ready-output/03-per-dependency-digest.md#command-templates)).
Before this deliverable pnpm rows got commands only on pnpm 12, for install and remove. pnpm
refresh and override never got one: `pnpm update` rewrote a declared range, and
`pnpm pkg set 'pnpm.overrides[…]'` fails, while pnpm 11 reads no `pnpm.overrides` from
`package.json` at all.

After it:

- install and remove are confirmed on pnpm 11 as on 12.
- refresh prints `pnpm update <names>` (`-r` in a workspace) when no manifest of the project
  declares any of the names.
- override prints one `pnpm config set --location=project --json overrides '<map>'` of the
  project's whole overrides map, then `pnpm install --lockfile-only`.
- The version-scoped override key `<name>@<from>` is not confirmed for pnpm: pnpm, like npm,
  matches it against the range a dependent asks for, not the installed version, so it also moves
  a copy at another version. An override member gets the flat key under its existing guards.
  The template itself is removed on its own branch, `audit-npm-override-scoped-withdrawal`
  ([PR #487](https://github.com/zazzcode/zazzles/pull/487), the
  [13/03 amendment](13-agent-ready-output/03-per-dependency-digest.md#command-templates)); this
  deliverable stacks on it.

## 1. Required reading

- [13/03 Command templates](13-agent-ready-output/03-per-dependency-digest.md#command-templates)
  and its integration check in section 7; the override guards in its section on targets per
  location.
- [22 Yarn commands](22-yarn-commands.md) D-6 and D-7, for the same rule on Yarn.
- [Spec hygiene](../../standards/spec-hygiene.md), [testing](../../standards/testing.md).

| Topic | Where |
| --- | --- |
| Template table and templates | `audit/internal/digest/commands.go` (`confirmed`, `refreshCommand`, `overrideCommands`, `pnpmOverride`) |
| Set commands and override members | `audit/internal/digest/commands_plan.go` (`assignCommands`, `overrideMember`) |
| A cut set command printed whole | `audit/internal/digest/markdown.go` (`wholeCommands`) |
| The lock's overrides, keys and values | `audit/internal/parse/pnpm/declarations.go` (`LockDeclarations`), `audit/cli/digest_output.go` (`pnpmOverrides`) |
| Whether `pnpm-workspace.yaml`'s overrides are the lock's | `audit/cli/recommendation_node_overrides.go` (`readPNPMOverrides`), saved as `pnpm_workspace_overrides_match_lock` in `declarations.json` (`audit/cli/copy_evidence.go`) |
| Override entries the gate accepts | `audit/internal/run/config.go` (`SafeOverride`, `workspaceSettings`) |
| The hand-run check | `audit/internal/digest/commands_integration_test.go` (build tag `pmintegration`), stub in `registry_stub_test.go` |

## 2. Rules

**R1 — Confirmed majors only.** A pnpm template is emitted only for a major listed for it in
`confirmed`, from a run of the check on that major. Nothing is extrapolated to another major.
A `--filter ./<member>` form is printed only for a plain member directory: letters, digits and
`_ . @ + / -`, not starting with `+`, `/` or `-` (`plainDir`, shared with Yarn). The directory
stands unquoted in a shell line, so any other gives `template_unverified`. So does one ending in
`...`, which pnpm reads as a filter operator and not as part of the path. pnpm's other filter
operators cannot occur: a leading `...`, `^` or `!` would have to precede the `./` the command
writes, and `^`, `!`, `{}` and `[]` are not in the pattern.

**R2 — Refresh skips declared names.** For pnpm, `refreshCommand` gives no command
(`template_unverified`) when any of its names is declared by a manifest of the project: a root
edge of the digest, or any edge of the lockfile graph from a manifest or a workspace member,
installed or not. A refresh set's command names only its members that got their own command;
a declared member keeps `template_unverified`. The declared names need the saved lockfile
graph: without it a member's or an uninstalled declaration is not known, so a pnpm project
without the graph gets no refresh command. `manifest_edit` stays false.

**R3 — Override writes the whole map.** pnpm config set replaces the whole top-level `overrides`
map of the project's `pnpm-workspace.yaml`, so the template writes the map the project already
has plus the set's keys:

- The existing map is the saved lockfile's top-level `overrides:` block, keys and values. When
  the lockfile is not in the bundle or cannot be read, no command.
- The lock must be current with the file the command rewrites. At capture Audit compares the
  top-level `overrides` of the project's `pnpm-workspace.yaml` (none when there is no file) with
  the lock's, keys and values, and saves whether they are equal. When they are not, or the
  comparison was not saved, no command: an entry only the file holds (not installed yet), or a
  value the lock records differently (`$name` recorded as a version), would be dropped or
  rewritten without an error.
- Each existing entry must pass the configuration gate's override rule (`run.SafeOverride`: a
  package name, `name@range` or `parent>name`, each side with or without a range, and a version
  or range; no link, file,
  workspace, alias, URL, removal or empty value). Every `||` alternative of a range must be
  valid, not only the first that matches. Otherwise no command.
- Known characters only: every selector and value of the written map, existing and new, holds
  only letters, digits, space and `@ / . _ + = < > | ~ ^ * -`. A space separates the comparators
  of a range (`>=1.0.0 <2`). Any other character gives no command; the rule names what is
  allowed, not what is dangerous.
- Collision: an existing key that forces the same package as a new key (the last name of a
  `parent>name` chain, without its `@range`) gives no command, unless it is the same key with the
  same value. The parent ends at the first `>` that does not follow a space, `|` or `@`, which is
  pnpm's rule; a `>` after one of those belongs to a range (`<name>@>=1.0.0 <1.6.0`, the form
  `pnpm audit --fix` writes). The configuration gate, the capture, the evidence reader and this
  check use one reader of that rule (`pnpm.SplitOverride`).
- New keys are flat, `<name>`, one per set member, with the member's single target; names and
  versions pass `validName` and `validVersion`. The map is JSON with sorted keys, no HTML
  escaping, single-quoted.
- A member's line may be at most 1,500 bytes (`maxPnpmOverrideLine`). A longer one, from a large
  existing map, gives `template_unverified`: a package record holds the line whole, and one over
  its 4,096-byte bound would fail the whole digest. The set's line has no bound, because it is
  cut to fit its record and rebuilt.
- Each member record carries its own line (existing map plus its key). The set record carries
  one line of the union. A set line cut to fit its record is rebuilt in `digest.md` by joining
  the members' maps. Run the set's command, not the members' one after another: each replaces the
  map.

`manifest_edit` stays true. The file the template edits is `pnpm-workspace.yaml`, not
`package.json`; pnpm creates the file in a single project that has none. The guards of a flat
key (every installed copy of the name is a member copy with one target, no other row moves the
name, `command_conflicts_earlier_row`) are unchanged.

**R3a — One last check on every command.** Before the records are written, one step checks every
command of every row and fallback, for every package manager and template (`settleCommands`):

- A command may hold only printable ASCII without a backtick or a backslash. Those are the
  characters `digest.md` and the HTML report print unchanged; `digest.md` writes a backtick as a
  single quote, which would close a quoted argument. Any other command is withheld with
  `template_unverified`.
- When a record does not fit its size bound with its commands, even with every list trimmed, the
  commands of its action and its fallback are withheld with the same reason. The lists are then
  trimmed only as far as the record without commands needs, and the digest fails only if that
  record does not fit.
- When a set member's commands are withheld here, its set's commands are too, because they hold
  the same text. The set's entry in `digest.md` and `report.html` then says that the set has no
  command because of that member, names it, and says that the other packages keep their own
  commands. No record field marks a withheld command, so when several members have
  `template_unverified` the entry names them all and says at least one. For a pnpm override set it
  adds that the members' lines must not be run one after another.

**R4 — No version-scoped key.** There is no template for a `<name>@<from>` key. pnpm matches it
against the range a dependent asks for (the run of section 4), as npm does.
[PR #487](https://github.com/zazzcode/zazzles/pull/487), on which this deliverable stacks,
removes the template and its code.

**R5 — Single project.** A single pnpm project gets the override command too: the run of
section 4 showed that pnpm creates `pnpm-workspace.yaml` holding only `overrides`, that the
lockfile-only install moves the copies, and that the configuration gate and discovery
(`run.Detect`) accept the tree as the same single project. `TestDetectPnpmOverridesOnlyWorkspaceFile`
keeps that file as pnpm wrote it. The Agent's intake refused such a file until
[PR #485](https://github.com/zazzcode/zazzles/pull/485) (section 5), which must merge with or
before this deliverable.

## 3. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC1 | On pnpm 11 and 12 install, remove, refresh and override give the commands of R1 to R3; on 10, 13 or an unknown version each gives `template_unverified`, and so does a member directory that is not plain | `TestPnpmCommands` |
| AC2 | A refresh with a declared name, with declared names not known or with no valid name gives `template_unverified`; a workspace refresh has `-r`; through the builder, a name only the lockfile graph declares (a member manifest's declaration without an installed copy, an edge from a workspace member) keeps its member `template_unverified` and out of the set's command, and a project without the graph gets no refresh command | `TestPnpmCommands`; `TestPnpmOverrideSet` (a declared refresh member); `TestPnpmRefreshDeclaredNames` |
| AC3 | The override map keeps the lock's existing keys and values; the same key with the same value is accepted; another value, a version-scoped or `parent>name` key for the name, an unsafe existing value and unknown existing overrides give `template_unverified`; so does a member line over 1,500 bytes, and the digest still builds | `TestPnpmCommands`; `TestPnpmOverrideLineBound` |
| AC4 | An override set gets one line of the union of its members' keys with the lock's overrides, `manifest_edit` true; a colliding set gets `template_unverified`; a cut set line prints whole, once, in `digest.md` | `TestPnpmOverrideSet` |
| AC5 | `LockDeclarations` keeps each override's value; a value that is not a scalar is empty | `TestLockDeclarations` in `audit/internal/parse/pnpm` |
| AC6 | The `confirmed` table and its comment match the run of section 4 for both majors, the workspace forms of install and remove included; no tool confirms a version-scoped override key | The check of section 4, which fails on a confirmed template that fails; `TestNoVersionScopedOverrideTemplate` |
| AC7 | The pnpm 11 sample report in the gallery prints the new pnpm install commands; its refresh set has none, because the gallery renders without the saved lockfile graph (R2) | `TestAuditPlanningGallery`, regenerated |
| AC8 | The capture saves whether `pnpm-workspace.yaml`'s overrides equal the lock's; the digest input carries the lock's overrides only when they do, so a file entry the lock lacks or records differently gives no override command | `TestPNPMOverridesHoldOnlyThePackagesTheyPin`, `TestPNPMDigestOverridesNeedTheWorkspaceFileToMatchTheLock` in `audit/cli` |
| AC9 | The tree the override command leaves in a single project (a `pnpm-workspace.yaml` with only `overrides`) is one pnpm project to discovery and passes the configuration gate | `TestDetectPnpmOverridesOnlyWorkspaceFile` in `audit/internal/run`; the check of section 4 |
| AC10 | From a saved capture whose overrides hold hostile text (a value and a `name@range` key, after an alternative that matches; a range that starts with `>`, on either side of `parent>name`; a two-line key and its value), through the builder, `digest.md` and `report.html` print no pnpm override command; the same capture with a plain map prints the command exactly as its record holds it | `TestHostileOverridesReachNoCommand` in `audit/cli` |
| AC11 | For every tool and template, a backtick in any field that reaches a command (name, target, member directory, override key or value) gives no command that holds it, and every printed command equals its record | `TestHostileFieldsReachNoCommand`, `TestSettleCommands` in `audit/internal/digest`; `TestPrintableCommandsRenderUnchanged` in `audit/internal/report` |
| AC12 | The configuration gate and the capture refuse a range with an invalid alternative, wherever it stands | `TestSafeOverride` in `audit/internal/run`; `TestValidRange` in `audit/internal/parse/npm`; `TestPNPMOverridesHoldOnlyThePackagesTheyPin` |
| AC13 | A key with a `>` inside a range, scoped or not, alone or on either side of `parent>name`, passes the gate, is captured as the package it forces, collides with a new key for that package and is kept in the map for any other; a long key as pnpm 12 writes it (`? <key>` and `: <value>` on two lines) is read as one entry; an unquoted value that starts with `>` or `|` is refused in both forms, because YAML reads a block header (after `>1`, a more indented `link:` line is the value); so is a two-line key with any space but the ASCII one around it; a key with other text in the range is refused; the npm gate does not read these keys, and the npm capture holds the package they name | `TestSafeOverride`, `TestConfigGateAcceptsPlanOverrides`, `TestConfigGateLeavesNPMOverrides`; `TestOverrideSelector`; `TestPnpmCommands`; `TestReadDeclaredOverrideNames`; `TestPNPMOverridesHoldOnlyThePackagesTheyPin`; the check of section 4 |

## 4. The hand-run check

`audit/internal/digest/commands_integration_test.go` runs each template with the installed npm
and pnpm against the local registry stub, isolated as 13/03 section 7 requires. Run it once per
pnpm major, with that major first on `PATH` (a `corepack pnpm@<version>` shim with
`COREPACK_ENABLE_NETWORK=0` works):

```bash
go test -tags pmintegration -run Integration -count=1 -v ./audit/internal/digest/
```

Besides the earlier cases it now checks, for pnpm:

- refresh with undeclared names, on the single project and with `-r` on a workspace whose
  `pnpm-workspace.yaml` has comments and an override: lockfile moved, no manifest changed. The
  same command with a declared name is run as logged evidence only.
- override on the single project (no `pnpm-workspace.yaml` before) and on the workspace: only
  `pnpm-workspace.yaml` changed, the lock records exactly the template's map, the workspace file
  keeps its comments and `packages`, the configuration gate accepts the tree and discovery finds
  the same project and members. In the single project the new file holds only `overrides`.
- a workspace whose overrides hold range keys (`<name>@>=1.0.0 <1.6.0`, scoped, and under a
  parent with a range): pnpm forces the package the reader names, the gate accepts the tree, the
  override template keeps the keys, and a new key for one of their packages gets no command.
- install and remove in the workspace: `pnpm add -w` on the root, `pnpm add --filter
  ./<member>` and `pnpm remove --filter ./<member>` on a member, and `pnpm remove` with no
  filter on the root. Only the manifest the row names changed; a removed name left the lock.
- a version-scoped key `<name>@1.0.0`, for npm and pnpm, as logged evidence only, on a second
  project where a dependent asking for `^1.0.0` installs 1.0.1 beside an exact 1.0.0: the copy
  at 1.0.1 moves too.

For every case the check compares the changed files with the files the template edits, so
`manifest_edit` and the file named in R3 are both checked.

Run on 2026-12-22 (node 24.21.0; npm 12.2.0, pnpm 11.25.0 and 12.23.0): pnpm install, remove,
refresh and override passed on both majors, on the single project and on the workspace (root
and member forms); the version-scoped key also moved the copy at 1.0.1 to 2.0.0 on npm 12
and on both pnpm majors; npm install, refresh, override and remove passed.

## 5. Out of scope

- A guard that would allow version-scoped keys again where the lockfile's edge ranges show that
  no other copy is reached. npm locks record transitive ranges; pnpm locks do not.
- **Required companion, not optional follow-up:** the Agent's reading of a
  `pnpm-workspace.yaml` without `packages` as a single project
  ([PR #485](https://github.com/zazzcode/zazzles/pull/485), `[AGENT] Inventory accepts a pnpm
  workspace file without packages`). The override command leaves exactly that file in a single
  project, and the Agent's intake refused it. #485 merges with or before this deliverable. The
  Agent's remediation reference on where a pnpm override is written and on a cut override set is
  [PR #483](https://github.com/zazzcode/zazzles/pull/483).

## 6. Definition of done

Every AC has its test passing; the check of section 4 was run on both pnpm majors and its output
is in the PR; `gofmt`, `go vet ./audit/...`, `go test ./audit/... ./tools/...` and `mdlint`
pass; the [planning rules](../../../docs/audit/reference/rules/planning.md#pnpm-commands), the
[results guide](../../../docs/audit/guides/results.md#read-action-commands) and the command
reasons state the new behavior.
