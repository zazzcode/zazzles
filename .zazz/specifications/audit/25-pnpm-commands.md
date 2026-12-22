# Dependency Audit 25: pnpm fix commands on pnpm 11 and 12 — Deliverable Specification

**Worktree / branch:** one branch, `audit-pnpm-command-templates`, from `stage`
**Feature:** Dependency Audit (`audit/`), the digest's command templates
**Milestone:** [Dependency Audit series](README.md), specification 25
**Deliverable:** pnpm install, remove, refresh and override commands printed for pnpm 11 and 12
projects wherever a hand run of real pnpm confirmed them, and the version-scoped override key
confirmed nowhere
**Deliverable Owner:** zazzles owner
**Delivery topology:** one branch, one draft PR
**Integration branch:** `stage`
**Merge policy:** PR review required. Agents commit and push feature branches only
**Drafted:** 2026-12-22, from an end-to-end remediation run on a pnpm 11 workspace in which every
plan row had `command_reason: template_unverified`
**Execution tracking:** the PR evidence
**Evaluator change:** none. No saved field or schema changes.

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
- The version-scoped override key `<name>@<from>` is confirmed for no tool: npm and pnpm match it
  against the range a dependent asks for, not the installed version, so it also moves a copy at
  another version. An override member gets the flat key under its existing guards.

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
| Override entries the gate accepts | `audit/internal/run/config.go` (`SafeOverride`, `workspaceSettings`) |
| The hand-run check | `audit/internal/digest/commands_integration_test.go` (build tag `pmintegration`), stub in `registry_stub_test.go` |

## 2. Rules

**R1 — Confirmed majors only.** A pnpm template is emitted only for a major listed for it in
`confirmed`, from a run of the check on that major. Nothing is extrapolated to another major.

**R2 — Refresh skips declared names.** For pnpm, `refreshCommand` gives no command
(`template_unverified`) when any of its names is declared by a manifest of the project: a root
edge of the digest, or any edge of the lockfile graph from a manifest or a workspace member,
installed or not. A refresh set's command names only its members that got their own command;
a declared member keeps `template_unverified`. `manifest_edit` stays false.

**R3 — Override writes the whole map.** pnpm config set replaces the whole top-level `overrides`
map of the project's `pnpm-workspace.yaml`, so the template writes the map the project already
has plus the set's keys:

- The existing map is the saved lockfile's top-level `overrides:` block, keys and values. When
  the lockfile is not in the bundle or cannot be read, no command.
- Each existing entry must pass the configuration gate's override rule (`run.SafeOverride`: a
  package name, `name@range` or `parent>name`, and a version or range; no link, file,
  workspace, alias, URL, removal or empty value) and hold no single quote or control
  character. Otherwise no command.
- Collision: an existing key that forces the same package as a new key (the last name of a
  `parent>name` chain, without its `@range`) gives no command, unless it is the same key with the
  same value.
- New keys are flat, `<name>`, one per set member, with the member's single target; names and
  versions pass `validName` and `validVersion`. The map is JSON with sorted keys, no HTML
  escaping, single-quoted.
- Each member record carries its own line (existing map plus its key). The set record carries
  one line of the union. A set line cut to fit its record is rebuilt in `digest.md` by joining
  the members' maps. Run the set's command, not the members' one after another: each replaces the
  map.

`manifest_edit` stays true. The file the template edits is `pnpm-workspace.yaml`, not
`package.json`; pnpm creates the file in a single project that has none. The guards of a flat
key (every installed copy of the name is a member copy with one target, no other row moves the
name, `command_conflicts_earlier_row`) are unchanged.

**R4 — No version-scoped key.** `override-scoped` is confirmed for neither npm nor pnpm (R1, from
the run of section 4). The npm 12 confirmation of 2026-12-08 is withdrawn: its other copy was
pinned exactly, which hid the range match.

**R5 — Single project.** A single pnpm project gets the override command too: the run of
section 4 showed that pnpm creates `pnpm-workspace.yaml` holding only `overrides`, that the
lockfile-only install moves the copies, and that the configuration gate and discovery
(`run.Detect`) accept the tree as the same single project.

## 3. Acceptance criteria

| AC | Criterion | Verified by |
| --- | --- | --- |
| AC1 | On pnpm 11 and 12 install, remove, refresh and override give the commands of R1 to R3; on 10, 13 or an unknown version each gives `template_unverified` | `TestPnpmCommands` |
| AC2 | A refresh with a declared name, with declared names not known or with no valid name gives `template_unverified`; a workspace refresh has `-r` | `TestPnpmCommands`; `TestPnpmOverrideSet` (a declared refresh member) |
| AC3 | The override map keeps the lock's existing keys and values; the same key with the same value is accepted; another value, a version-scoped or `parent>name` key for the name, an unsafe existing value and unknown existing overrides give `template_unverified` | `TestPnpmCommands` |
| AC4 | An override set gets one line of the union of its members' keys with the lock's overrides, `manifest_edit` true; a colliding set gets `template_unverified`; a cut set line prints whole, once, in `digest.md` | `TestPnpmOverrideSet` |
| AC5 | `LockDeclarations` keeps each override's value; a value that is not a scalar is empty | `TestLockDeclarations` in `audit/internal/parse/pnpm` |
| AC6 | The `confirmed` table and its comment match the run of section 4 for both majors; `override-scoped` is confirmed for no tool | The check of section 4, which fails on a confirmed template that fails |
| AC7 | The pnpm 11 sample report in the gallery prints the new pnpm commands, and the npm sample prints flat override keys under their guards | `TestAuditPlanningGallery`, regenerated |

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
  the same project and members.
- override-scoped, for npm and pnpm, on a second project where a dependent asking for `^1.0.0`
  installs 1.0.1 beside an exact 1.0.0: the copy at 1.0.1 must stay.

For every case the check compares the changed files with the files the template edits, so
`manifest_edit` and the file named in R3 are both checked.

Run on 2026-12-22 (node 24.21.0; npm 12.2.0, pnpm 11.25.0 and 12.23.0): pnpm install, remove,
refresh and override passed on both majors; override-scoped failed on npm 12 and on both pnpm
majors (the copy at 1.0.1 moved to 2.0.0); npm install, refresh, override and remove passed.

## 5. Out of scope

- A guard that would allow version-scoped keys again where the lockfile's edge ranges show that
  no other copy is reached. npm locks record transitive ranges; pnpm locks do not.
- The Agent's reading of a `pnpm-workspace.yaml` without `packages` in a single project, and its
  remediation reference's wording about where an override is written.

## 6. Definition of done

Every AC has its test passing; the check of section 4 was run on both pnpm majors and its output
is in the PR; `gofmt`, `go vet ./audit/...`, `go test ./audit/... ./tools/...` and `mdlint`
pass; the [planning rules](../../../docs/audit/reference/rules/planning.md#pnpm-commands), the
[results guide](../../../docs/audit/guides/results.md#read-action-commands) and the command
reasons state the new behavior.
