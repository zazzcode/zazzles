# Skill organization and rules from the first end-to-end run

## 1. Capability

One complete dependency remediation of a pnpm 11 workspace on Next.js showed what the installed `remediate` skill
leaves to guesswork. The owner reviewed each recommendation and accepted them on 2026-12-22. This deliverable puts
them into the skill. An agent opens the common cards and the card of its own package manager, and no other manager's.
A new language is added as new cards and table rows.

## 2. Required reading

- [08 skills](framework-rebuild/08-skills.md) and the [strategy cards](../scan/remediation-strategies/02-strategy-cards.md),
  which set the installer's rule for folders below `references/`.
- [Target preferences](target-preferences.md): the seeded file that links into the installed guides.
- [Docs hygiene](../../standards/docs-hygiene.md), [testing](../../standards/testing.md) and
  [PR slices](../../standards/pr-slices.md).

## 3. Invariants

- No rule becomes weaker. Slice 1 moves text and changes no rule.
- A common card names no manager's command. A manager's command, file or hold is in that manager's card.
- Below `references/` only `strategies/` and `ecosystems/` exist, each one level deep. The installer refuses any other
  folder, a link and an invalid name. `strategies/` keeps its place: the program writes that path into packets.
- Every link between installed guides resolves, in both installed copies.
- A team's own files in the target are never rewritten.

## 4. Slices

| Slice | Branch | Base | Prerequisites | Est. counted | Content | Boundary checks |
|---|---|---|---|---|---|---|
| 1 | `audit-remediation-e2e-iteration` | `stage` | none | 22 | `ecosystems/` folder, grouped `SKILL.md`, installer allowlist, map in `docs/agent/README.md` | Installer suite, installed links, file list |
| 2 | `remediation-rules-first-run` | slice 1 | slice 1 | 14 | The rules of section 5; npm and pnpm cards filled | Installer suite with a check per rule |
| 3 | `remediation-card-names` | slice 2 | slice 2 | 60 | `strategy.md` becomes `dependency-upgrades.md`, `sources.md` becomes `code-scan.md` | Installer suite; no link to an old name; an upgraded target's links resolve |

`stage` is usable after each slice. Slice 3 is separate because it touches many files and adds no rule.

## 5. Rules of slice 2

| Rule | Card |
|---|---|
| An override is written where the installed manager version reads it, with the narrowest key, and is proved in the lock or the resolved list | `dependencies.md`, manager cards |
| A blocked attack must be shown to fail because of the fix | `behavior.md` |
| The major version is chosen once, before the stack is built: support end date, findings and impact of the higher version, with a trial. Similar rework takes the higher version; more rework takes the lower one while it is supported | `strategy.md` |
| One plan holds for the whole stack; a later capture changes it only for a stated reason | `dependencies.md` |
| pnpm steps for upgrade, refresh, override, lock check and clean installs | `ecosystems/pnpm.md` |
| An override whose caller the application never reaches is proved by running the dependent's code, or held | `dependencies.md` |
| Each layer states its behavior change and its proof; stale statements and companion packages are searched for | `migration.md`, `behavior.md` |
| Plans are kept in `.zazzles/specs/` unless the project or owner names another place | `migration.md`, `stack.md` |
| Each review report is saved as returned, with model, round and revision, before it is acted on | `stack.md`, `migration.md` |

The user guide `docs/agent/running-a-remediation.md` also says how to list the project roots of a first capture from
the committed lockfiles. It is not installed in a target.

## 6. Acceptance

1. A fresh install and an upgrade hold every card in both copies, and every link between them resolves.
2. The installer refuses a folder other than the two, a deeper folder and a linked folder, and leaves the target untouched.
3. `SKILL.md` routes each task it routed before, once.
4. Each rule of section 5 is present in the installed copies; a test names each. A test reads the root listing in
   the user guide.
5. After slice 3 a target that was set up earlier still resolves the link in its own preferences file.

## 7. Out of scope

- Java and Go cards. They follow Audit's support for those languages.
- Splitting the Code Scan card by step.
- New preference entries for where plans, results and records are kept (issue 501).
- Changes to Dependency Audit. They are separate deliverables.
