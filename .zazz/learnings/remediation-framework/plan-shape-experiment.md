# Plan-shape experiment: implementer-first remediation plans

What a one-day experiment on 2026-12-07 showed about the shape of a dependency remediation plan,
for a session that changes the framework's plan templates, playbooks or process. It is the
evidence behind
[Remediation Framework 07](../../specifications/agent/07-implementer-ready-plans/README.md).

Firmness overall: low to medium. Three Node applications, one reader per model tier per plan,
subjective scores, and **nothing was executed**. The working files (reviews, prototype plans,
planner notes) are in the ignored `.zazz/ephemeral/plan-shape-experiment/` of the checkout that
ran it and are not tracked; this record restates what matters.

## What was tried

1. **A read-only review of the installed framework** at commit `262e94b4`: document map,
   duplicated rules, contradictions, planner load, and a prioritised punch list.
2. **Lower-tier reader reviews of three existing plans** written by the framework: fresh readers
   played a lower-cost implementer who had not seen the audit or the skills, walked each item and
   scored "could implement correctly without asking questions" from 1 to 5.
3. **Three prototype plans in an implementer-first shape**, written by strong-model planners from
   the same audits plus a one-page shape document: an overview, a baseline, one self-contained
   document per item, a final verification and a ledger. Planners kept notes on what the audit
   gave them and where the shape was awkward.
4. **The same reader review on the three prototypes.**
5. **A sufficiency review of the audit output** as planner input.

Start commits: vulnerable-node `0c8b2caa405ea40e943c0bdeb1acf2eac6369098`; vuln-nextjs
`b362c9ba0f201595ead7f413e0459b5fa3130908`; NodeGoat `28ae922b2e393a6cee5c1464338ff20393b60b03`.

## Scores

| Target | Existing plan, Sonnet-class / Haiku-class | Prototype, Sonnet-class / Haiku-class | Governance share, existing to prototype | Documents per item, existing to prototype |
| --- | --- | --- | --- | --- |
| vulnerable-node | 2 / not scored | 4 / 3 | about 85% to about 35% | 6 to 1-2 |
| vuln-nextjs | 3.5 / 2 | 4 / 3 | about 80% to about 55% | 4-5 to 2-3 |
| NodeGoat | 1.5 / not scored | about 4 / 2.5-3 | about 70-75% to about 25-33% | 6-8 to 3 |

- NodeGoat coverage: the existing plan routed 41 of 189 installed copies and held 148. The
  prototype planned zero residual, with 118 of 189 cleared by removing unused direct
  dependencies, 10 mechanical items and 2 refactor briefs. This is a prediction from lockfile
  paths and registry metadata.
- Planner load at `262e94b4`: about 182,000 bytes for one planning run. The budget test counts
  about 62,000 because files named at their point of use are excluded.
- Of 819 plan-template lines, about 30 ask for content an implementer acts on.

## What worked

- **One self-contained document per item.** Every reader of an existing plan asked for it first;
  every reader of a prototype named it as the thing to keep. Firmness: medium (six of six
  reports).
- **One action per step with an expected result,** exact before and after text for edits, and a
  rule that no step says "as appropriate". Readers verified about 40 quoted edits on one target
  and found the line references correct. Firmness: medium.
- **Separating what the work is from how far the version moves.** The hardest item on one target
  was a minor bump whose own test asserted the vulnerability; the easiest was a two-major jump.
  Size-keyed classes mislabelled both. Firmness: medium, two targets.
- **Deciding each direct dependency first, removal before upgrade.** On the large legacy target
  it turned 148 held copies into about twenty decisions. Firmness: low to medium, one target,
  unexecuted.
- **A "what this code base uses" table** made a 13-major jump visibly config-only and a driver
  upgrade a two-line change. Firmness: medium for planning value; readers called it rationale an
  implementer does not need.
- **Spec briefs for work that needs design:** investigation so far, open questions with defaults,
  tests to write first, a suggested split. Firmness: medium, three briefs.
- **Explicit markers for unverified values** with the command that establishes each.
- **Owner decisions with a default and an alternative, in one place.**
- **From the existing plans:** pre-run, digest-checked command blocks; hand-written edits
  supplied as verified patches; a table of expected residuals per sequence; frozen spec tables
  for the test suite. Keep these properties.

## What did not work

- **Prototype commands were never run, and some fail.** Readers reproduced a `jq` precedence
  error, a search that claimed two output lines and returns more, a smoke check that races the
  server's start, and an update command that rewrites the manifest by default. A plan that reads
  well can still fail at step one. This is the case for running commands once before approval.
- **No approval, PR or evidence slots.** No branch, base, title or commit message per item;
  evidence written to a temporary directory; no line saying which decisions gate which item; no
  definition of done tied to ledger rows.
- **Field-by-field expected diffs were brittle.** One was wrong about a metadata block the
  registry adds. A mechanical rule (files allowed, package-key set, named versions) is safer.
- **Capability loss on the legacy target.** Zero findings was reached partly by removing a
  security regression test, a formatter, a watcher and a process supervisor, and by making
  teaching text historical. The plan listed these as owner decisions but had no single table and
  no gate.
- **Soft handling of unknowns.** Some unverified values had a soft-pass branch; some dead ends
  ended in "report and wait".
- **Cross-references between items and the baseline.** Items said "per the baseline" and readers
  had to infer which checks; Haiku-class readers lost points here.
- **Classes that mixed different work.** "Replace or remove" joined a mechanical removal with a
  design task; "parent-led or override" joined a side effect with a forced version; enabling work
  (a smoke test, a runtime move, a final sweep) fitted no class; a residual did not fit the item
  sections.
- **Inconsistent ordering statements** between the overview and items.
- **The existing framework's own defects** (below) are why the existing plans scored low; they
  are not failures of the planners.

## Framework review findings

Priorities as recorded by the review. `L/` is
`agent/assets/skills/zazzles-dependency-remediation/`.

| Item | Problem | Evidence |
| --- | --- | --- |
| P0-1 | No per-item runbook; plans carry one table cell of instruction per item | `L/process/03-plan.md:61-68`; the track template's item table has no command, version or file column |
| P0-2 | Plan output structure is not deterministic; the only check on a generated plan is a placeholder search | Two compliant runs had 4 and 5 headings against 15 in the template, different file sets and different ID schemes |
| P0-3 | No workflow view separating simple bumps from majors that need tests or refactors | Five partial views across skill and user documents |
| P0-4 | Majors under-specified: no card for a major with application change; "refactor specification item" undefined; four meanings of "refactor" | `L/playbooks/compatible-major-upgrade.md:14-16` |
| P0-5 | Simple bumps pay for a second document | `L/process/04-specify.md:9-10,39-41` |
| P1-1 | Previews placed both inside the run directory and outside the audited target | Ecosystem files against the audit-evidence playbook |
| P1-2 | A test edit in an upgrade item is always blocking, which blocks sanctioned retirement edits | PR review checks against the phase template |
| P1-3 | Procedure lives in templates and is cited as owner by execution files | Nine template sections |
| P1-4 | Rules accreted one per pilot finding inflate planner load | Eight paragraphs map one to one onto commits |
| P1-5 | The budget test hides two thirds of the planner load | `agent/assets_test.go:720-728` |
| P1-6 | Eight classification axes with no crosswalk; "state" means four things | Tier, size, kind, mechanism, route, route per controller, audit step, candidate state |
| P1-7 | The plan reviewer is not in the roles guide, the handoff prompts or the router | - |
| P1-8 | Override, removal, runtime and replacement lack the standard playbook shape; no removal command in either ecosystem file | - |
| P1-9 | npm and pnpm specifics in neutral files | Fourteen content groups |
| P1-10 | Planning is told to preview but directed to load only the inspection section | - |
| P2-1 to P2-10 | Stale stacking wording; stale checkpoint names and design page; Tier 1 described as "inside the range"; broken references; duplicate rule statements (fifteen clusters); delegation residue in companions; one spec template with inline variants and no test-spec template; two after-audit paths and three reviewer lists; framework-evaluation fields in customer plans; provenance lines in shipped skills | - |

The review's recommendations 3.3: a fixed file tree; pure fill-in templates; one work-item
document per item; a workflow table; legends where vocabularies are used; `W<nn>` IDs only; an
integration skeleton; a plan-review report and structure section; a structural lint; one filled
example used by a test.

## Audit as planner input

- Sufficient on a small graph (5 of 7 routes taken from the report); not on a large legacy graph
  (41 of 189 copies routed).
- The missing artefact is a short, ordered list of actions per declared direct dependency with
  what each clears and leaves. One planner built a 160-row ledger by scripting over a 16 MB
  companion file; that ledger is what the audit should emit.
- The largest single cause of residuals: a controller release with a changed dependency tree is
  reported as unknown instead of resolved.
- A plan keyed by install location does not carry to Python or Composer; keyed by declared
  dependency it does.
- The planner should still own: usage of each controller, bounded what-if previews for unknown
  routes, release-note reading for majors, and order.

These go to the audit initiative. The framework is specified against audit capabilities, not
fields.

## Firmness of each conclusion

| Conclusion | Firmness | Why |
| --- | --- | --- |
| A per-item work order raises lower-tier readability | Medium | All six reports agree; scores moved on all three targets; single readers |
| Governance text in the implementer path lowers readability | Medium | Same |
| Plans need a deterministic structure and a lint | Medium to high | Shown by file listings of two real runs, not by opinion |
| The planner load is about three times the budgeted figure | High | Byte counts |
| Removal-first planning clears the most on legacy applications | Low | One target, predicted |
| The work order can replace the specification for simple items | Low | Inferred from readability; no execution, no comparison of defect rates |
| Commands must be exercised before approval | Medium | Broken commands found in every prototype; cost unmeasured |
| Automatic overrides and removals are safe as defaults | Unmeasured | Owner directive, not an experimental result |
| The restructured skills will reproduce prototype quality | Unmeasured | Prototypes were hand-guided |
| The shape ports to Python and Composer | Unmeasured | Reasoned from the audit review only |

## After the independent review (2026-12-08)

A clean-context review of the specification series returned "not ready" with 43 findings, all
applied ([review record](../../specifications/agent/07-implementer-ready-plans/README.md#review-record)).
What it taught about the design, beyond wording:

- **The planner's load will not halve.** Summing the series' own per-file caps gives about
  143,000 bytes for a typical plan against about 182,000 today. The first draft's 90,000-byte
  target was not reachable. The measured gain is in the implementer's path. Firmness: high for
  the arithmetic, unmeasured for the real files.
- **A governance measure must match the template it judges.** Counting mandatory work-order
  sections as governance would have made the 35% target unreachable by construction.
- **Single-reader score differences of half a point are noise** until shown otherwise. The series
  now uses two readers per tier and treats less than 0.5 as no change.
- **Seven restructuring PRs before any measurement was the weakest part of the plan.** Two
  required checkpoints now measure after layer 2 and after layer 6.
- **Sequenced specifications need a per-layer test argument.** Eleven findings were tests that
  would have gone red at one layer because a later layer supplied the missing piece.

## Not yet measured

- Execution of any fixed-tree plan by a lower-cost implementer.
- Planner tokens and time for the new shape; the cost of the dry-run rule.
- Reader variance within one model tier.
- Workspaces with many members, plans with more than about fifteen items, non-Node ecosystems.
- Whether one plan review catches what the per-item specification review caught.
