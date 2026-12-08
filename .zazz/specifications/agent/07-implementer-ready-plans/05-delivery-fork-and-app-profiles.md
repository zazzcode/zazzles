# Remediation Framework 07.5 — Delivery fork and app profiles

**Drafted:** 2026-12-07. **Review shape:** one draft PR stacked on
[07.4](04-ecosystem-slot-contract.md).

## Capability

When a checkout that inherited "intentionally vulnerable" or "do not upgrade" statements is the
one being fixed, the first work item rewrites those statements so no later agent is stopped by
them. The original lab is never touched and an ordinary repository gets no such item. Three short
profiles adjust planning when their signals match: a legacy or unmaintained application, a
deliberately vulnerable lab, and a workspace with several manifests. The installed rule section
says which rules take precedence during a remediation run.

## Required reading

- [Series index](README.md): Fix-first workflow, Decisions made while drafting.
- The lead skill's `process/01-intake.md`, section "Check for an intentionally vulnerable training
  app", and `guides/run-authority.md`.
- `cards/teaching-scenario-retirement.md` from [07.3](03-pattern-cards-and-router.md).
- `agent/install/rules-section.md.in`, `agent/install/SETUP.md.in`, and `TestAgentRules`,
  `TestSetupGuide`, `TestRuleFilesUntouched` in `agent/install/install_test.go`.

`L/` is `agent/assets/skills/zazzles-dependency-remediation/`.

## Audit inputs this phase assumes

None required. If the digest reports a runtime line past end of support, or more than one
manifest, the planner uses those facts as profile signals. Fallback: the planner reads the
runtime pins and workspace declarations named by the ecosystem guide.

## Scope

### Files added

| Path | Content |
| --- | --- |
| `L/cards/prepare-fork.md` | Card in the 07.3 shape; content below |
| `L/profiles/legacy-app.md` | Profile; content below |
| `L/profiles/vulnerable-lab.md` | Profile; content below |
| `L/profiles/workspace.md` | Profile; content below |

### Files changed

| Path | Change |
| --- | --- |
| `L/SKILL.md` | Router rows below |
| `L/process/01-intake.md` | The training-app signals table moves to `profiles/vulnerable-lab.md`; the section keeps the default (repair on the delivery target, keep the reference lab) and one line naming the profile. A new short section "Match profiles" lists the three with their one-line signal |
| `L/guides/glossary.md` | Rows: delivery fork, reference lab, profile; Work types row for `prepare-fork` names the card |
| `L/guides/run-authority.md` | Two sentences: a remediation request names the checkout being fixed, and that designation is recorded with the request's words in the ledger's Decisions log; nothing is published to a remote that is the origin lab, whatever the grant says |
| `L/templates/handoff-prompt.md` | Each role's Read block gains one line: "Repository statements the plan overrides are listed in the prepare-fork item, when the plan has one" |
| `agent/install/rules-section.md.in` | Precedence sentence below |
| `agent/install/SETUP.md.in` | One sentence in the section that explains the rule file step, pointing at the same precedence |
| `agent/assets_test.go`, `agent/install/install_test.go` | Tests that change in this phase, below |

### Files removed

None.

## The prepare-fork work item

`cards/prepare-fork.md` header: Work type `prepare-fork`; Needs spec `no`; Process "work order
is the specification"; Dry run "route preview" (no dependency command runs); Ecosystem slots
none.

| Card section | Must state |
| --- | --- |
| Recognise | All three hold: the request is a remediation request for this checkout; at least one repository file states that dependencies, versions or vulnerable code are to stay as they are, or that the application is intentionally vulnerable; the statement would apply to the work in the plan. If no file has such a statement the plan has no prepare-fork item. On an audit-only or planning-only request the item is planned and nothing is edited |
| Plan | Search rule files and policy documents: agent rule files at any depth, the root readme, contributing and security documents, and any document a rule file links as policy. Record each statement as file, line and quoted text. Decide per statement: prefix with the fork notice, or amend the sentence. Leave teaching content, tutorials and commented sample code as they are. Add a capability-loss row only when a statement's removal changes what the repository promises readers |
| Steps pattern | 1. Add a fork notice block at the top of each affected file: this checkout is a remediation fork of the named origin; statements here that say dependencies or vulnerable code are to be kept describe the origin and do not limit remediation in this checkout; the date; the plan path. 2. Amend each quoted statement that an agent would read as a prohibition, with the exact replacement text. 3. Commit only those files |
| Verify pattern | The search from Plan, rerun, returns only lines inside or below a fork notice. No file outside the listed set changed. The application's checks are not run: no behaviour changed |
| Failures and fallbacks | A statement lives in generated or vendored documentation: record it in the overview's Not in scope and state it in the handoff line instead. The repository has a policy file that a test compares byte for byte: regenerate the expected file with its own command and list it under "Generated files and docs that move" |
| Stop conditions | None that holds the run. The request itself says this checkout is the reference lab to be kept, or names a different checkout as the one to fix: the plan has no prepare-fork item here, and a residual records "not the delivery target"; the other items proceed. A remediation request made in this checkout without such words designates this checkout; its words are recorded in the ledger's Decisions log. When the checkout's remote is the origin lab, the run is not held or downgraded: the edits are made on the local run branch, nothing is ever pushed to the origin lab's remote, and the overview's `Target and branch` row says "local only". The remote URL is recorded, never used to decide whether to plan |

The item is always first in the overview's Sequence. Later items do not list it under Requires
unless they edit the same file; they rely on the handoff line.

## Profiles

Every profile has this shape. Budget: at most 2,200 bytes and 45 lines.

```markdown
# Profile: <name>

| Field | Value |
| --- | --- |
| Load when | <signals, one line> |
| Applies to | <planning, execution or both> |

## Signals

| Signal | Where to look |
| --- | --- |

## What changes in the plan

| Plan part | Adjustment |
| --- | --- |

## Defaults that change

| Decision | Default under this profile | Why |
| --- | --- | --- |

## Do not

- <one line>
```

| Profile | Signals | Adjustments it must state |
| --- | --- | --- |
| `legacy-app.md` | Runtime line past end of support; lockfile in an old format; several declared dependencies more than one major behind; no runnable test command; a build or task tool with no release in years | A smoke `prerequisite` item before any change when no check runs; the runtime move early and on its own; expect the usage pass to remove build and test tooling nothing invokes; for a development tool, default target is the current major; for a runtime dependency, default target is the lowest release that clears; a newer line is recorded in the overview's Not in scope, not as a residual; record every capability the removals end |
| `vulnerable-lab.md` | The repository or package describes itself as deliberately insecure or for training; manifest notes that pin an old version on purpose; lesson, hint or challenge content; tests that pass only while a flaw works; a "do not deploy" disclaimer | Plan a `prepare-fork` item; a passing suite may mean the exploits work, so the baseline says what "green" means; a test that asserts a flaw goes to `teaching-scenario-retirement`; lesson text that names a removed component gets a capability-loss row; committed ground-truth snapshots are regenerated by their own command, never edited; commented sample code stays byte-identical |
| `workspace.md` | A workspace declaration; more than one manifest under one lockfile; importer-scoped entries in the lockfile | The direct-dependency table has one row per declaration and names the member; commands use the workspace-scoped form of each slot; items that share a lockfile apply serially and regenerate it on their base; counts are given per member and in total; a declared dependency repeated in several members is one item when the target is the same |

Profiles hold no rule about a named application. A profile is loaded whole when any of its
signals is recorded at intake, and more than one may apply.

## Router rows

Added to "Load when" in `L/SKILL.md`:

| Trigger | Load |
| --- | --- |
| A repository file says dependencies or vulnerable code are to stay as they are | `cards/prepare-fork.md` |
| A legacy signal recorded at intake | `profiles/legacy-app.md` |
| A training-app signal recorded at intake | `profiles/vulnerable-lab.md` |
| More than one manifest under a lockfile | `profiles/workspace.md` |

## Installer rules precedence

`agent/install/rules-section.md.in` gains this sentence after "Apply the skill's run authority
...":

> During a remediation run on this checkout, the skill's run authority and the approved plan
> take precedence over statements in this repository that say dependencies or vulnerable code are
> to be left as they are. A reference lab kept for teaching is a different checkout and keeps its
> rules.

The installer still never edits a rule file. The sentence reaches the repository only when the
committer pastes the recommended section.

## Rules that move

| From | Content | To |
| --- | --- | --- |
| `L/process/01-intake.md:43-51` | Training-app signals table | `profiles/vulnerable-lab.md`, Signals, without the list of named applications |
| `L/guides/run-authority.md:35-37` | Request-table rows for "the fixed fork that inherited the reference lab's teaching-pin rules" and the named teaching exception | Kept in this phase (pinned by `TestRunAuthorityRouting`); reworded in [07.7](07-consolidation.md) |

## Out of scope

- Retiring a teaching scenario (the existing card).
- Deciding whether a lab's teaching content should survive: the capability-loss table records
  it; the owner reads it at PR review.
- Any installer behaviour change. Only template text changes.
- Profiles for other application kinds.

## Acceptance criteria

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | `cards/prepare-fork.md` passes the card shape test and its Work type is in the lint enumeration and the glossary | `go test -count=1 -run TestPatternCards ./agent/` |
| AC2 | The three profiles have the two header rows and four headings in order and are within budget | `go test -count=1 -run TestProfiles ./agent/` |
| AC3 | The router has the four rows and each target exists | Same test, router subtest; `TestSkillStructure` |
| AC4 | No profile or card contains the name of a sample application | Same test: the names of the samples listed in the [series README](../README.md#samples-and-answer-keys) and "NodeGoat", "vulnerable-node" are absent from `cards/` and `profiles/` |
| AC5 | The generated `.zazzles/agent-rules.md` contains the precedence sentence, and the installer leaves `AGENTS.md` and `CLAUDE.md` byte-identical | `go test -count=1 -run 'TestAgentRules\|TestRuleFilesUntouched' ./agent/install/` |
| AC6 | The example plan fixture gains a `prepare-fork` item as W01 and still lints clean | `go test -count=1 -run TestPlanLint ./agent/` |
| AC7 | `go test ./agent/...` passes at this layer, with layers 1 to 5 applied, and the Markdown check passes | `go test -count=1 ./agent/...` and `go run ./tools/mdlint -all agent/assets` |
| AC8 | The card states that the run is not held when the remote is the origin lab and that nothing is pushed there | `TestPatternCards`, prepare-fork subtest: the phrases "local run branch" and "never pushed" are present |
| AC9 | The every-session set stays within 17,500 bytes and the router under 150 lines | `TestEverySessionBudget`, `TestSkillStructure`; before and after figures in the PR |

## Tests that change in this phase

| Test | Change |
| --- | --- |
| `TestSkillStructure` | Lead list gains `cards/prepare-fork.md` and the three profile paths |
| `TestProfiles` | New, as AC2 to AC4 |
| `TestPatternCards` | Delete the `prepare-fork` exception from the enumeration subtest; add the prepare-fork subtest of AC8 |
| `TestGlossary` | The `prepare-fork` row's Card cell is now the backticked card path |
| `TestPlanLint` | The example gains one item; mutation subtests renumber if they name item files |
| `TestRunAuthorityRouting` | Unchanged; must pass |
| `agent/install/install_test.go` `TestAgentRules` | Add the phrase "take precedence over statements in this repository" to the expected content |
| `agent/install/install_test.go` `TestSetupGuide` | Add the expected sentence if the test pins that section |

## Verification scenarios

- A fork of a training application whose agent rule file says pinned dependencies are not to be
  upgraded. The plan's first item quotes that line, adds the notice and amends the sentence. A
  later implementer that reads the rule file first meets the notice before the prohibition.
- The same request on an ordinary service with no such statement. The plan has no prepare-fork
  item and the first item is the baseline's successor.
- A planning-only request on the fork. The item is planned with exact edits; no file changes.
- The request says the reference lab is to be kept and names a fork path. In the lab checkout
  nothing is edited; a residual records "not the delivery target".
- A remediation request is made in a clone whose remote is the origin lab. The run is not held:
  the prepare-fork edits land on the local run branch, the overview says "local only", and no
  branch is pushed to that remote even when the request granted draft publication.
- An application on an unsupported runtime with a task runner nothing invokes. The legacy profile
  loads; the plan opens with a smoke prerequisite and a runtime move and lists the task runner
  under remove-unused with a capability-loss row.
- A workspace with two members that declare the same framework at different majors. The
  workspace profile loads; the direct-dependency table has two rows and two items.

## Phase check

Go suites (agent and installer), whole-tree Markdown lint, lint on the example fixture. No model
call.

Router bytes: four rows are added. They are paid for by moving the Boundaries bullet on
publication (lines 104 to 106 at `262e94b4`) to `guides/run-authority.md` with a one-line link,
unless an earlier layer already used it; then by shortening the "Place in the remediation
program" lead-in paragraph, never the table.

## Dependencies

[07.4](04-ecosystem-slot-contract.md). The card shape and glossary come from 07.3.

## Do not change

- `agent/install/install.sh`.
- The default that a remediation request repairs teaching vulnerabilities on the delivery
  target, or the rule that the reference lab is preserved.
- `cards/teaching-scenario-retirement.md` beyond a cross-reference.
- Anything that would make the installer or an agent edit a rule file outside a planned,
  reviewed work item.

## Implementation prompt

Implement this specification stacked on 07.4. Write `TestProfiles` and the `TestAgentRules`
assertion first. Add the card and profiles from the shapes above, then the router rows, then the
installer template sentence. Extend the example fixture last and rerun the lint test.
