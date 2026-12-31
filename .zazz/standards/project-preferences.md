---
last_updated_at: 2026-12-31
---

# Project preferences

This standard records how work on Zazzles is done: the work method, where decisions live, specifications and review,
agents, remediation, evaluation, paid model calls and writing. Where another document owns a rule, this standard gives
one line and the link. Where no tracked document owned it, this standard is its home and cites the owner's direction
with its date. How Code Scan itself is designed is in [scan design](scan-design.md).

## Work method

Try a change early: checkpoint, make the change, measure it, then keep it or revert it (owner direction, 2026-11-25).
Experiments follow [scan design §Experiments](scan-design.md#experiments-and-measurement). Decide small things by the
documented rules and defaults, and report the decision afterward. Ask the owner only when a choice changes policy and
has two or three valid answers (owner direction, 2026-12-15).

Detection work prefers general patterns and the decision model over framework or database specific code
([scan design, the goal](general-detection.md#the-goal-general-patterns-and-the-decision-model)).

### Desired ✅

```text
Decision (lead default, 2026-12-15, open to the owner's revision)
# .zazz/specifications/scan/remediation-strategies/README.md, effect on earlier work
```

```text
Round 2: one fix kept, one reverted
# .zazz/learnings/detection-generalization/sql-driver-independence.md
```

## Where decisions live

Framework and process decisions, and what worked or failed, MUST go into tracked documents. A chat report or a
private note is not a home. Learnings go to `.zazz/learnings/<topic>/`, a failed experiment as much as a passed one;
tables of runs go to `.zazz/evaluation/`
([how to add learnings](../learnings/README.md#how-to-add-to-this); owner direction, recorded 2026-12-15). The
[record reach page](../learnings/detection-generalization/record-reach.md) is a failed experiment recorded this way.

### Not desired ❌

```text
Questions that exist only in a chat report get lost. They belong in the log and on the branch.
# .zazz/learnings/remediation-framework/working-with-agents.md, unattended runs
```

### The design of a measured detection change

The design of a Code Scan detection change that passes its measurement MUST be written in `.zazz/architecture/`, in the
document that owns the topic, with the tested benefit: what changed, why, the measured result per family and the limits.
Write it with the change that passes, not before (owner direction, 2026-11-25).

## Specifications and review

- Work starts with a [tracked contract](agent-execution.md#authorization-and-delivery).
- [PR process](pr-process.md#review-passes-run-in-series) owns review passes and findings,
  including which findings must be resolved in the PR and which extensions need a Feature
  issue (owner, 2026-12-15 and 2026-12-17). See also [stacking and updates](pr-process.md#review-before-stacking).
  The following rule covers limits outside the change.

- **A known gap is fixed or has an issue.** A limit that a pull request, a review or a specification names and does not fix gets a GitHub
  issue before the pull request is called ready, and the pull request links it. The issue has the type Feature, or Bug when something
  that should work does not, and the labels `enhancement` and `code scan`. It shows small examples that were checked with the current
  scanner, what happens today, and what should happen (owner direction, 2026-12-16).

## Agents

Implementation and review are done by different agents. An independent review of real code paths found defects that
tests and implementers missed in almost every slice
([working with agents](../learnings/remediation-framework/working-with-agents.md)). Every agent's model is visible
([delegation](agent-execution.md#delegated-agents)).

### Models for each role

Owner, 2026-12-23. This is the one place for these choices. Every name means the latest available model of that family.
Rules and briefs MUST name the family only, never a version number. A report of a run names the exact model that ran.

| Vendor | Lead, plan and review | Implement and simpler tasks | Most difficult work |
|---|---|---|---|
| Anthropic | Latest available Opus | Latest available Opus where the work needs judgment, Sonnet for routine, fully specified work | Latest available Fable |
| OpenAI | Latest available Astra | Latest available Sol | Latest available Astra |
| Google Gemini | Latest available Neon | Latest available Neon, Hydrogen for simpler tasks | Latest available Carbon |

- **The most difficult work** is strategy, a difficult specification, a difficult review, and a review-fix loop that does not
  close. Fable and Carbon are reserved for it.
- The lead MAY call in the model of the last column for a part of the work that is stuck. An application agent of the
  improvement loop MAY do so when the scope that the owner confirmed includes it. Any other agent that is stuck tells its lead.
- This table is no permission for paid calls. The models that judge findings in Code Scan are a separate choice
  ([live model calls](agent-execution.md#credentials-and-live-model-calls)).

#### Optional cross-model review rotation

Owner, 2026-12-31. Not every committer or coding host has access to multiple model vendors.
**Default behavior** stays on the active single-vendor stack: fresh independent subagents on
the committer's available review model, varying the discriminating controls across passes and
always recording the exact model that ran.

When **requested by the owner** (for example to reduce correlated blind spots on high-risk
changes or to balance subscription quotas and reset windows across vendors), reviews MAY rotate
model families across author, Pass 1 reviewer and triggered Pass 2 reviewer:

| Lead & Author/Fixer | Pass 1 Reviewer (Fresh, Full) | Pass 1 Verification | Triggered Pass 2 Reviewer (Fresh) | Stuck / Redesign Escalation |
|---|---|---|---|---|
| **Neon** (Antigravity) | **Opus** (design principles & contract) | Same (**Opus**) | **Astra** (adversarial controls & repair audit) | **Carbon** / **Fable** / **Astra** |
| **Opus** (Claude Code) | **Astra** (adversarial controls & commands) | Same (**Astra**) | **Neon** (broad-context & artifact audit) | **Fable** / **Carbon** / **Astra** |
| **Astra** (Codex) | **Opus** (design principles & contract) | Same (**Opus**) | **Neon** (broad-context & artifact audit) | **Fable** / **Carbon** / **Astra** |

- Where a host can dispatch two model families side by side in Pass 1, Standards MAY run on
  **Astra** (commands, tests, counts, mechanical controls) and Spec on **Opus** (contract,
  design principles, scope) — substituting **Neon** when the author is Opus or Astra.
- On a single-vendor host, do not block delivery waiting for another vendor. When the owner
  requests cross-model review, the lead MAY hand off a pass to another configured client
  session or invoke an explicitly authorized read-only peer CLI (such as `codex`, `claude`, or
  `agy` where installed and permitted). Always record each agent's role, exact model and
  whether cross-model rotation was used.

## Remediation

- Dependency advisories: the framework clears every critical or high finding, and MAY close a moderate or low one
  with a written explanation only when the vulnerable code is not reachable
  ([Audit 13, decision 29](../specifications/audit/13-agent-ready-output/README.md#15-decisions-made-while-drafting),
  owner, 2026-12-08).
- Code Scan items follow the rules below, not the severity rule.
- Agents triage judged Review items and decide whether the code needs a change
  ([remediation learnings](../learnings/remediation-framework/README.md)).
- A Code Scan item gets at most three failed attempts over all runs. Then it is logged for the owner
  ([attempt limit](../specifications/scan/remediation-strategies/04-attempt-limit-and-review-log.md#6-decisions);
  owner direction, 2026-12-15).
- A repair uses the libraries and layers the project already uses, and uses them correctly. Where a strategy and the
  project's standard differ, follow the standard unless it leaves the weakness open
  ([remediation strategies, rule 4](../specifications/scan/remediation-strategies/README.md#rules-for-every-specification-here);
  owner direction, recorded 2026-12-15).

## Evaluation

- Answer keys stay away from anyone who repairs. The evaluator and the verifiers may read a key; the engineers never do
  ([working with agents](../learnings/remediation-framework/working-with-agents.md#isolation);
  [keep evaluation separate](../docs/scan-remediation-iterative-improvement-guide.md#keep-evaluation-separate)).
- A comparison of scanners lists every known vulnerability of an application, shows every miss, gives each false
  positive its own row, and holds Code Scan to the same standard (owner direction, 2026-11-24;
  [scanner comparison](../evaluation/scanner-comparison.md)).

## Paid model calls

Use [live permissions](agent-execution.md#credentials-and-live-model-calls) for authorization,
model choice and retries. A session-specific approval ends with that session.

**Real scans always use a decision model** (owner, 2026-12-21). A scan without a model is a development tool:
free comparisons, parity checks and tests. Judge a design by its result in a judged scan. That a change also
works, or changes nothing, in a scan without a model is no reason to choose it. A change to free output is a
cost only for development checks, which the comparison explains.

## Writing

Use plain words and short sentences, and say what a change means for the reader (owner direction, recorded
2026-12-15). Voice, examples and links follow [docs hygiene](docs-hygiene.md).
