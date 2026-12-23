# 01 — Inventory and placement

Parent: [Source remediation workflow](README.md). Read from branch `scan-strategy-index` (`5966f695`) on 2026-12-15.
The `docs/scan/` rows were rechecked against `stage` (`6b8e4726`) on 2026-12-15, after the judge limit was removed.

## 1. What each document says today

Paths are repository-relative. "Loop" means the cycle from a full scan to the next full scan.

### 1.1 User documentation

| Document | What it says about the loop | Gap, duplicate or contradiction | Action |
| --- | --- | --- | --- |
| `README.md`, "Recurring security maintenance" | Audit nightly or weekly in your own CI; "rescan changed source on an authorized cadence"; draft refresh by an operator; built-in scheduling and automatic draft refresh are future | No source loop, no owner routine. Second copy of the schedule advice in `docs/README.md` | Loses text: three sentences and a link to `docs/automation.md` (slice 1) and later to `docs/source-remediation-flow.md` (slice 4) |
| `docs/README.md`, "Recurring security maintenance" | Links to the README section, Audit CI, Scan CI, draft PRs | Links only | Extended: rows for the two new pages |
| `docs/dependency-remediation-flow.md` | Who does what for dependencies; "Follow dependency work with Code Scan": full source baseline at the integrated commit | Source work is one paragraph | Extended: one link to `source-remediation-flow.md` |
| `docs/agent/README.md` | Dependency workflow; Code Scan through the "independent source handoff" | No entry for source work or owners | Extended: two links |
| `docs/agent/running-a-remediation.md` | Dependency walkthrough; "Work in draft PRs" (review, owner marks ready) | Draft rules repeated in four installed guides | Kept. Owns the draft rules for users; the new pages link it |
| `docs/agent/code-scan-evidence.md` | Commands per item: inspect, bind, packet, locate, compare, verify, exit status | Mechanics, no order of work | Kept. The flow page links its sections |
| `docs/agent/how-it-works.md`, "Code Scan handoff" | Architecture of the handoff | None | Kept |
| `docs/agent/planning-review-units.md` | Sizing and stacking drafts, mostly dependency examples | No source example | Kept. Workflow settings link it for draft size |
| `.zazz/docs/scan-remediation-iterative-improvement-guide.md` | Pilot loop for Zazzles maintainers: full baseline, reconcile the whole report, evidence to repair, evaluation kept apart | Overlaps steps 2, 3 and 6 of the loop; it is about improving Zazzles, not maintaining an application | Loses "Move from evidence to a repair" to a link to the flow page; keeps evaluation and separation |
| `docs/scan/running-scans.md` | Run, run bundle, `--entry`, `--route`, `--entry-kind` and `--entry-id` for a rescan of one caller | None | Kept. Owns scan flags |
| `docs/scan/ci.md` | Scan in GitHub Actions, artifacts, exit 0 and 1, a verification job | No schedule, no forks, no cost guidance | Kept for Scan flags and the artifact example; gains one link to `docs/automation.md` |
| `docs/scan/decision-models.md` | RPM, TPM, concurrency, reliability, exit 1 on account failure or outage. Since 2026-12-15 no request limit ([no hard caps](../../scan/no-judge-cap.md)) | None | Kept. Owns cost controls |
| `docs/scan/getting-started.md` | Build and first scan | None | Kept |
| `docs/audit/README.md`, "CI and exit codes" | `--fail-on`, `--scope prod`, `summary.md`, exit 0 to 3 | None | Kept. Gains one link |

### 1.2 Installed guides (`agent/assets/remediate/`)

| File | What it says | Gap, duplicate or contradiction | Action |
| --- | --- | --- | --- |
| `SKILL.md` | Lead chooses strategy, delegation, recovery. Objectives: dependency-only, combined by default, `source_only` explicit. Local repair or design change; one draft per repair; owner merges | No order of source work, no batching by entry, no shared-code step, no full rescan cycle | Extended: one row to `workflow.md`, one to `shared-code.md` (06b) |
| `references/sources.md` | Per item: select, packet, triage, dispositions, reach question, proof, verification, recheck | Per item only. "Choose the repair" sends shared code to `migration.md`, which is about refactor design | Kept for items. 06b adds the shared-code route. Loop steps link it |
| `references/stack.md` | Review units, stacking, "group shared fixes once" | Dependency language | Kept. `workflow.md` links it for stacking |
| `references/migration.md` | Refactor design with `zazzles-spec-builder`, caller groups | Correct for a contract change; not for a plain shared repair | Kept; `shared-code.md` links it for the "safe function beside the old one" case |
| `references/dependencies.md` | Unattended dependency loop, six steps | The source loop has no equivalent | Model for `workflow.md` |
| `references/recovery.md`, `control.md`, `records.md` | Signed controller for dependency work; roles lead, reviewer, owner, verifier | The source loop does not use the signed journal; role names agree | Kept. `workflow.md` uses the same role names |
| `references/ci.md` | Diagnosing the target's own CI | Not about running Zazzles in CI | Kept |
| `references/project-settings.md` | Standards customization, logging policy | Lists four starters while five are seeded | Extended in slice 3: the workflow starter. The count is corrected by the target-preferences slice |
| `agent/install/` | Seeds `.zazzles/specs/`, `settings.yaml`, `policies/`, five standards and `index.yaml`; manages the guides and tools; never replaces an existing standard or index | No seeded process settings | Slice 3 seeds `remediation-workflow.md` and its route |

### 1.3 Specifications and learnings

- [Remediation strategies](../../scan/remediation-strategies/README.md): confidence (00), index (01), cards (02), attempt
  limit and review log (04), shared code (06), design test. The loop uses all of them; none describes the cycle.
- [Remediation evidence](../../scan/remediation-evidence/README.md): the packet and its follow-ups.
- `.zazz/learnings/remediation-framework/working-with-agents.md`: review one draft before stacking the next; the scanner
  is not the judge; questions belong in the log; finding and work IDs do not identify an item across edits.

### 1.4 Contradictions found

1. `README.md` says to rescan "changed source on an authorized cadence"; the owner wants a full rescan after the merges
   and then on a schedule. The README text is replaced.
2. `sources.md` sends "shared code or contract changes" to the refactor design. A shared repair that keeps the contract is
   not a design change. 06b corrects the route.
3. `project-settings.md` says fresh installs seed four rules; five are seeded. Corrected by the target-preferences slice.
4. Done on 2026-12-23: the iterative guide moved from the user docs to `.zazz/docs/`, and the spelling mistake in its
   filename is corrected.

## 2. Placement

### 2.1 One home for each topic

| Topic | Home | Others link, never repeat |
| --- | --- | --- |
| The loop, for people | `docs/source-remediation-flow.md` | README, `docs/README.md`, agent README, dependency flow |
| The loop, for the lead agent | `references/workflow.md` | `SKILL.md` |
| Per-item repair rules | `references/sources.md` and the cards | `workflow.md` |
| Shared code | `references/shared-code.md` | Cards, `sources.md`, `workflow.md`, flow page |
| Owner's part: install, decide, weekly routine, `REPORT.md`, questions, cost, merging a stack | `docs/source-remediation-flow.md` | Automation page |
| Automation policy and combined examples | `docs/automation.md` | README, `docs/README.md` |
| Scan flags, exit codes, artifact example | `docs/scan/ci.md`, `running-scans.md`, `decision-models.md` | `docs/automation.md` |
| Audit flags and exit codes | `docs/audit/README.md` | `docs/automation.md` |
| Draft rules | `docs/agent/running-a-remediation.md#work-in-draft-prs` | Every page |
| Team process settings | `.zazzles/standards/remediation-workflow.md` in the application | `workflow.md` reads it |
| Team engineering preferences | `.zazzles/standards/project-preferences.md` | Engineers read it first |

### 2.2 Why these places

- **User pages in root `docs/`.** The [documentation map](../../../docs/zazzles-agent-orientation.md#documentation-map) and `AGENTS.md` give root `docs/` the shared guides,
  including `dependency-remediation-flow.md`. The loop spans Scan and the Remediation Framework, and the automation page
  spans all three modules.
- **The installed guide.** Agents in an application read only installed files. `references/` already holds one card per
  concern, which the installer manages, verifies and rolls back.
- **Team settings as a standard.** The installer already seeds standards once, keeps edited ones byte-identical, routes
  them by activity, and asks for a route when it adds a file beside an existing index. The planned standards README
  names team preferences as one type of standard.

**Rejected: `.zazzles/workflow/`.** A new directory needs a new installer allowlist entry, its own seeding and removal
rules, and its own routing, and gives agents one more place to look. It would hold one file. The owner's teams would also
meet two places for project rules.

**Rejected: settings inside the installed guide.** Installed guides are managed and a refresh refuses a local edit. Team
changes would be lost or block upgrades.
