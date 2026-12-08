# Remediation Framework 07.4 — Ecosystem slot contract

**Drafted:** 2026-12-07. **Review shape:** one draft PR stacked on
[07.3](03-pattern-cards-and-router.md).

## Capability

Every package manager guide fills the same named slots, and notes about one framework (Next.js,
Express, Django, Flask, Symfony) have a defined home, shape and load rule beside them. Cards and process files name a slot;
only the ecosystem guide holds the command or rule. npm and pnpm content that sits in neutral
files moves behind the contract, so adding Python and then Composer means writing one guide per
manager and editing no neutral file.

## Required reading

- [Series index](README.md): Target architecture, Risks.
- The lead skill's `ecosystems/npm.md` and `ecosystems/pnpm.md` in full.
- Every card from [07.3](03-pattern-cards-and-router.md) (their `Ecosystem slots` rows).
- Draft [06](../06-python-composer-closure.md) D-1 to D-3, for the commands the first non-Node
  guides will supply.

`L/` is `agent/assets/skills/zazzles-dependency-remediation/`.

## Audit inputs this phase assumes

None to implement. The digest's "exact package-manager command" for an action is expected to be
the command the matching slot gives; phase 6 states what the planner does when they differ.

## Scope

### Files added

| Path | Content |
| --- | --- |
| `L/ecosystems/README.md` | The slot contract below: purpose, the heading list, the command slot table with meanings, the rule for an unsupported slot, the definition of dependency class, and the stack-note contract. At most 5,000 bytes |

### Files changed

| Path | Change |
| --- | --- |
| `L/ecosystems/npm.md`, `L/ecosystems/pnpm.md` | Restructured to the contract. Existing text is kept and re-homed under the new headings; the gaps listed below are filled |
| `L/SKILL.md` | One line, "Supported package managers: npm, pnpm", is the only place neutral text lists managers. Rows that named `ecosystems/npm.md` or `ecosystems/pnpm.md` say "the ecosystem guide for the audited manager" |
| `L/process/01-intake.md`, `02-triage.md`, `03-plan.md`, `04-specify.md`, `06-verify.md`, `09-closeout.md` | Manager-specific text moves out per Rules that move |
| `L/cards/*.md` | Any remaining command or manager name is replaced by a slot name |
| `L/guides/guardrails.md`, `audit-recommendations.md`, `hard-cases.md`, `baseline-procedure.md`, `plan-authoring.md` | As Rules that move |
| `L/templates/closeout-report.md`, `handoff-prompt.md`, `investigation-report.md` | "Native audit in both scopes" becomes "the native audit slot"; disposable copies are outside the target |
| `agent/assets_test.go` | Tests that change in this phase, below |

### Files removed

None.

## Slot contract

Each `ecosystems/<manager>.md` has a title, then exactly these `## ` headings in this order.

| # | Heading | Holds | Python reading | Composer reading |
| ---: | --- | --- | --- | --- |
| 1 | `Detect` | Files that identify the manager, the version pin, one project per lockfile | Which tool wrote the lock (pip-tools, Poetry, uv, PDM) | `composer.json` and `composer.lock` |
| 2 | `Version semantics` | The breaking-step rule: which version steps are recorded as `major` | PEP 440 specifiers (`~=`, Poetry `^`); calendar versions; the step is breaking when the publisher's policy says so | Semantic versions; a framework family that moves in step |
| 3 | `Graph shape` | What an installed copy is; how to attribute a transitive copy to the declared dependency that controls it; bundled or vendored copies | One version per environment; flat lock formats give no parent | One version per package; `why` gives the parent |
| 4 | `Compatibility signals` | Runtime and platform constraints of a target; peer or extension requirements; module-format signals | `requires-python`, markers, platform wheels | `require.php`, `ext-*`, platform config |
| 5 | `Inspect` | Read-only registry and lockfile queries | Index metadata queries | Packagist and `show` queries |
| 6 | `Commands` | The command slot table below | - | - |
| 7 | `Runtime pins` | Files that pin the runtime and must move together | Version files, `requires-python`, images, CI | `config.platform`, images, CI |
| 8 | `Install policy` | Install or lifecycle scripts, plugin allowlists, release-age setting and where it is declared, offline install and cache | `exclude-newer` style settings; no scripts | `allow-plugins`, scripts; no release-age setting |
| 9 | `Test and build` | How to find the project's commands | `pytest`, `unittest` discovery | The project's script or its test runner binary |
| 10 | `Re-audit` | The Zazzles re-audit path rule; native audit scopes and how to read its exit status and totals | Native tool has no scope flag | Native audit by `require` and `require-dev` |
| 11 | `Pitfalls` | Manager-specific traps | - | - |

The `Commands` section is one table, `Slot | Command | Notes`, with exactly these rows in this
order:

| Slot | Meaning |
| --- | --- |
| `locked-install` | Install exactly what the lockfile says, as CI does |
| `lock-only-preview` | Resolve a change into the lockfile without installing and without running scripts |
| `refresh-in-range` | Move a package to the newest version its declared ranges admit, manifest unchanged |
| `bump-direct` | Set a declared dependency to an exact target, keeping its dependency class |
| `bump-parent` | Set the controlling declared dependency so a transitive copy clears |
| `remove` | Remove a declared dependency |
| `force-version` | Force a transitive version (override, resolution, constraint), narrowest selector first; or, where the manager has no override, a direct requirement on the transitive package, recorded with the same removal condition |
| `explain-copy` | List every installed copy of a package and what requires each |
| `native-audit` | The manager's own audit, one row per scope it supports |

A manager that lacks a slot writes `not supported` in the Command cell and, in Notes, what the
planner does instead (a manager with no audit of its own names the alternative under
`native-audit`). Each row's Notes give the form for one workspace member or dependency group
(pnpm `--filter`, uv `--package`, Poetry `--group`), or `no workspace form`. Cards cite a slot
as "slot `remove`".

Dependency class, defined once in `ecosystems/README.md`: the manifest section or group the
declaration sits in (`devDependencies`, `require-dev`, a Poetry group, an extra). "Keeping its
dependency class" means the declaration stays in that section.

Each manager guide is at most 11,000 bytes.

Gaps to fill in this phase:

- `npm.md` and `pnpm.md`: the `remove` row (neither has one today).
- `npm.md`: the `force-version` row (the Change table has no override row).
- Both: `Version semantics`, `Graph shape`, `Compatibility signals`, `Runtime pins` and
  `Install policy` sections, populated from the text moved in.
- Both: the note that a plain refresh command may rewrite the manifest unless told not to, and
  the flag that prevents it.

Commands are verified against the manager versions the guides already name before they are
written. A command that was not run is marked "not verified on <version>" in Notes.

## Stack notes

A stack note holds what is particular to upgrading one framework. It is not an app profile (a
profile describes a kind of application) and not a card (a card describes a kind of work).

| Rule | Value |
| --- | --- |
| Path | `ecosystems/stacks/<framework>.md` under the lead skill, lower-case name (`nextjs`, `express`, `django`, `flask`, `symfony`) |
| Load when | The framework is a declared direct dependency of a manifest in scope and the plan has an item that moves it or a package the note lists as its companion. One line in the router states this rule; notes are not listed one by one |
| Loaded by | The planner for that item; the implementer only when the work order's `Read first` names it |
| Budget | At most 2,500 bytes and 45 lines each |
| Holds | General facts about the framework. No rule about a named application |
| Written when | This phase ships the contract, the skeleton and the test, and no note. A note is added by a keep-or-revert change in [07.8](08-validation-loop.md#keep-or-revert) when a measured round shows planners or implementers missing a framework fact. Django and Flask notes arrive with the Python guide and the Symfony note with the Composer guide |

Skeleton, pinned by `TestStackNotes` for every file present:

```markdown
# Stack: <framework>

| Field | Value |
| --- | --- |
| Ecosystem | <package manager guide this note belongs to> |
| Load when | <the declared dependency name> |

## Packages that move together

| Package | Rule |
| --- | --- |

## Files the framework owns

| File or directory | What changes on an upgrade |
| --- | --- |

## Upgrade aids

<official upgrade guide, codemod or recipe command, as a pointer and the slot it pairs with>

## Checks that prove it

| Check | Proves |
| --- | --- |

## Pitfalls
```

## Rules that move

Line numbers are at commit `262e94b4`; files renamed by earlier phases are named by their new
path with the original in parentheses.

| From | Content | To (heading in each manager guide) |
| --- | --- | --- |
| `L/SKILL.md:11-12,67`; `process/01-intake.md:33,114-119,131,138`; `process/02-triage.md:14`; `process/03-plan.md:16`; `process/09-closeout.md:28`; `guides/audit-recommendations.md:17-19` | Hard-coded "npm and pnpm" | One "Supported package managers" line in `SKILL.md`; elsewhere "the audited manager" |
| `process/02-triage.md:123-124,139`; `cards/refresh-in-range.md` and `cards/major-no-code-change.md` (playbook line 5 of each source) | "`0.x` minor as a major" | `Version semantics` |
| `process/02-triage.md:124-126,143`; `process/03-plan.md:50-52` | Module format, entry points, type declarations, `engines`, peers | `Compatibility signals` |
| `process/02-triage.md:144-148` | Native-build peer and install permission | `Install policy` |
| `process/02-triage.md:35-41`; `cards/parent-led.md` (playbook 66, 84-86) | Bundled copies, hoisting, two lockfile representations | `Graph shape`; neutral text keeps "a copy the parent ships" |
| `process/03-plan.md:52-53`; `cards/override.md`; `guides/guardrails.md:25` | Override and resolution mechanics | `Commands`, slot `force-version` |
| `guides/hard-cases.md` (offline install); `guides/baseline-procedure.md` (cache keys, lifecycle and build allowlists); `guides/guardrails.md:15-16` | Offline install, install scripts | `Install policy` |
| `cards/parent-led.md` (playbook 63); `guides/audit-recommendations.md:94-101`; rubric rows from `templates/plan-phase.md:266-269` | Release-age policy | `Install policy`; the rubric row says "the effective release-age setting from the ecosystem guide" |
| `process/06-verify.md:34-36`; `process/09-closeout.md:15`; `templates/closeout-report.md:28` | "Native audit in both scopes, all dependencies and production only" | `Re-audit`; neutral text says "each scope the native audit slot supports" |
| `cards/refresh-in-range.md` (playbook 49, 68) | "Node.js and package-manager versions" | Neutral wording "runtime and package-manager versions" |
| `cards/runtime-move.md` (playbook 20-22) | Pin file names | `Runtime pins` |
| `process/04-specify.md:23-24`; rubric row from `templates/plan-phase.md:230-232` | Locked install command, lockfile-only flags | `Commands`, slots `locked-install` and `lock-only-preview` |
| `ecosystems/npm.md:55-56`; `ecosystems/pnpm.md:85`; `templates/handoff-prompt.md:15-16`; `templates/investigation-report.md:3-4` | Previews on a copy "in the run directory" | One rule, stated in `guides/guardrails.md`: a disposable copy lives outside the audited target; only diffs and receipts are kept in the run directory. The four places link to it |

`cards/test-first.md` keeps the HTTP collection default and states its runtime prerequisite in
one sentence; it is the single allowlisted manager reference in neutral files.

## Out of scope

- Writing `ecosystems/python.md` or `ecosystems/composer.md` (draft 06, after this series).
- Writing any stack note.
- Changing what any command does or which flags the project policy allows.
- The audit's own ecosystem support.

## Acceptance criteria

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | `npm.md` and `pnpm.md` have exactly the eleven headings in order | `go test -count=1 -run TestEcosystemSections ./agent/` |
| AC2 | Each guide's `Commands` table has exactly the nine slot rows in order, each with a non-empty Command cell | Same test, slots subtest |
| AC3 | `ecosystems/README.md` lists the same eleven headings and nine slots | Same test, contract subtest |
| AC4 | Every slot name in a card's `Ecosystem slots` row is one of the nine | `go test -count=1 -run TestPatternCards ./agent/`, slots subtest |
| AC5 | No neutral file contains a manager-specific token. Neutral files: every shipped skill file outside `ecosystems/`. Tokens: `npm`, `pnpm`, `npx`, `node_modules`, `package.json`, `package-lock`, `pnpm-lock`, `.nvmrc`, `engines`, `Node.js`, `0.x`, `devDependencies`, `peerDependencies`, `optionalDependencies`, `overrides`, `resolutions`, `yarn`, `ESM`, `CommonJS`, `hoist`. Neutral files exclude `ecosystems/` and everything under it. Allowlist: the "Supported package managers" line in `SKILL.md`; one sentence in `cards/test-first.md`. Any further entry needs a reason in the PR | `go test -count=1 -run TestEcosystemNeutrality ./agent/` |
| AC6 | The managers named on the `SKILL.md` line equal the guide files present in `ecosystems/` other than `README.md` | Same test, supported subtest |
| AC7 | The disposable-copy rule is stated once and no file places a copy inside the run directory | Same test, preview subtest: the phrases "copy in the run directory" and "copies inside your assigned directory" are absent |
| AC8 | `go test ./agent/...` passes at this layer, with layers 1 to 4 applied, and the Markdown check passes | `go test -count=1 ./agent/...` and `go run ./tools/mdlint -all agent/assets` |
| AC9 | `ecosystems/README.md` states the stack-note contract and skeleton; the router has one line with the load rule; any file under `ecosystems/stacks/` has the skeleton's header rows and five headings and is within budget. With no note present the test passes | `go test -count=1 -run TestStackNotes ./agent/` |
| AC10 | `ecosystems/README.md` is at most 5,000 bytes and each manager guide at most 11,000 | `TestEcosystemSections`, size subtest |
| AC11 | The every-session set stays within 17,500 bytes and the router under 150 lines | `TestEverySessionBudget`, `TestSkillStructure`; before and after figures in the PR |

## Tests that change in this phase

| Test | Change |
| --- | --- |
| `TestEcosystemSections` | Heading list replaced; slots and contract subtests added; iterates over every guide file present |
| `TestStackNotes` | New, as AC9 |
| `TestEcosystemNeutrality` | New, as AC5 to AC7. Tokens are matched as whole words outside fenced blocks and inside them |
| `TestPatternCards` | Slots subtest added |
| `TestAuditPlannerRoutes` | The `guides/audit-recommendations.md` terms `ecosystems/npm.md` and `ecosystems/pnpm.md` become `ecosystems/README.md` |
| `TestStartingAudit`, `TestAuditStepZero` | Iterate over the guide files present instead of the two names; assertions unchanged |
| `TestScopedRemediationExecutionContract` | "effective release-age setting" stays asserted on `cards/parent-led.md`; the card keeps the phrase and points to `Install policy` |
| `TestGuardrails` | Unchanged; must pass |

## Verification scenarios

- A planner writing a `remove-unused` work order for a pnpm workspace reads slot `remove` in
  `pnpm.md` and finds the workspace-scoped form.
- A maintainer drafts `ecosystems/uv.md`. Every heading has something to say or says
  `not supported` with the alternative; `TestEcosystemSections` passes for it without any neutral
  file changing, and the `SKILL.md` line gains one word.
- A card says "run slot `lock-only-preview`, then slot `native-audit`". The planner writes the
  two literal commands from the guide into the work order's Steps.
- An investigator is told to preview a parent bump. Every instruction it reads places the copy
  outside the target.

## Phase check

Go suites, whole-tree Markdown lint, lint on the example fixture. Run each new or changed
command row once against the `agent/testdata/fixtures/npm-batch` fixture where the fixture can
exercise it, offline, with the fixture's cache, and record the output in the PR. pnpm rows cannot
run there and are marked "not verified on <version>" unless run elsewhere.

Router bytes: the "Supported package managers" line and the stack-note load line replace the two
rows that named the manager guides one by one; net growth is expected to be nil. If it is not,
move the Boundaries bullet on publication to `guides/run-authority.md` with a one-line link.

## Dependencies

[07.3](03-pattern-cards-and-router.md).

## Do not change

- The meaning of any moved rule.
- Install-script, registry or release-age policy defaults.
- The lint, the plan templates, run authority.
- Fixtures under `agent/testdata/fixtures/`.

## Implementation prompt

Implement this specification stacked on 07.3. Write `TestEcosystemNeutrality` first and let it
list every offending line; that list is the work queue. Restructure one guide at a time, then
move neutral text slot by slot, keeping a move table in the PR description.
