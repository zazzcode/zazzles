# Dependency remediation planning on a second target

## Capability and required reading

Make the installed planning workflow produce a reviewable C2 plan on `cr0hn/vulnerable-node`,
an npm application with a different dependency graph and test layout from the Next.js pilot.
After independent C2 approval, run a local dependency-remediation trial and deliver the
remediated target with tested, reusable framework improvements evidenced by the trial.
The [phased plan contract](03-4-phased-remediation-plan.md#acceptance-criteria) and
[known-lab policy](03-3-known-lab-remediation.md) govern the plan. Follow the repository's
[verification discipline](../../docs/agent-execution-discipline.md#verification-discipline)
and [spec hygiene](../../standards/spec-hygiene.md) when changing the framework.

## Scope and invariants

| Path | Change |
| --- | --- |
| `.zazz/specifications/agent/03-6-second-target-planner.md` | Add this contract and record final acceptance evidence. |
| `.zazz/specifications/agent/README.md` | Index the contract in the series. |
| `agent/assets/skills/` | Correct reusable planning and execution rules in their owning files. |
| `docs/agent/` | Align affected user instructions with the planning and execution workflow. |

The planning stage stops at C2. The Lead retains one local pilot branch, one frozen starting
audit and a consistent planning brief. Planners generate new plan bundles from committed
framework revisions and the same audit. A separate read-only reviewer judges each bundle.
The framework editor changes reusable guidance only.

The authorized trial starts after an independent reviewer returns `ready` on the frozen C2
bundle. Execute the reviewed plan in the local pilot checkout with the approved iteration
gates. Scope the trial to the full supported local dependency objective in the reviewed plan.
The reference clone stays untouched. Code-level remediation, vulnerability reproduction,
paid scanner or judge calls, scanner, Audit and installer implementation changes, and
publication are outside the trial scope.

## Decisions and execution

Use committed framework exports so a later round can reproduce each installation. Keep the
starting audit fixed so differences between plans can be evaluated against the same evidence.
Route each reusable rule to one owning file so planners can load planning material selectively
and maintainers can resolve its changes in one place.

1. The Lead verifies the starting framework, installs it in the pilot copy and freezes the audit.
2. A fresh planner writes a new C2 bundle. The Lead records provenance and freezes the bundle.
3. An independent reviewer states `ready` or `revise`, identifies evidence for each finding and
   traces defects to their owning skill, playbook, template or user guidance where warranted.
4. The framework editor implements the Lead's accepted findings one rule per local commit.
   The Lead verifies the diff and tests, reinstalls from the new revision and repeats from step 2.
   Regenerate a plan for each round and preserve previous bundles as evidence.

Surface an unavailable required input, a proposed scope change or an unresolved policy choice
to the owner. A choice with multiple defensible outcomes includes a recommendation. Recurring
framework defects are addressed within this contract. End the planning stage when the reviewer
returns `ready` with every criterion met, or record the external blocker and unproven criterion.

### Local execution trial

Capture W00 on unchanged dependencies. Use the approved gates to establish release-line
support and other prerequisites, implement each eligible item on its verified base, and
obtain independent item review before advancing local integration. Record a genuine blocker
with its evidence, owner and next decision, and continue eligible independent work. Preserve
the frozen plan and record changes through the live plan's revisions and approved gates.

The owner made these decisions for the trial.

- A combined enriched-audit gate may reuse reviewed item evidence on an exact candidate,
  input, selection, scope, option, freshness and coverage match. The independent verifier
  records the determination and requires a new audit when the match cannot be established.
- When an independent item has advanced integration, resolve the hold and resume from the
  current reviewed head. Recompute the cumulative preview and gates there, reauthorize any
  changed contract, and review the resumed work before advancing integration.
- Dependency Audit owns release-activity sources, classifications and cutoff configuration.
  The remediation trial consumes available report evidence and shows gaps as unknown. The
  separate local `dependency-audit-release-inactivity-proposal.md` tracks the Audit follow-up.

Record gaps encountered during execution and their dispositions. Put each accepted reusable
fix in its owning framework file and verify it on a committed revision. Preserve the trial
evidence and distinguish fixes verified by framework checks from those also exercised in a
local trial step.

## Acceptance and verification

| Criterion | Required evidence |
| --- | --- |
| Input provenance | Installer verification and recorded SHAs for the framework, setup and inputs. The audit records `audited`, and its SHA-256 manifest verifies across rounds. The overview routes the reader to input commits, lock digest, audit scopes and report hashes. |
| Coverage and navigation | Each record and affected path has a route, owner or blocker. Counts name their units. Unverified or bundled coverage is shown separately from lockfile totals. The root plan summarizes scope, installed and proposed versions or dispositions, holds, expected results and sequence. Its assignment table links each role and item to existing implementation documents and identifies pending specifications. The ledger and baseline retain their owners. |
| Sequencing and checkpoints | The reviewer can derive the critical path, parallel lanes, starting heads and integration gates from the bundle. Each phase names its inputs, owner, decisions, exact acceptance commands and expected results at the applicable base, evidence paths and exit. Previews are identified. |
| Test decisions and transferability | Affected tests and untested gaps each have a disposition, owner and pass criterion. A new reader can use the plan bundle without prior pilot context. Framework fixes apply across repositories and ecosystems. |
| Framework verification | `go test ./agent/...` passes at the starting revision. `go test -count=1 ./agent/...`, the [branch Markdown lint](../../../docs/markdown-linting.md) and `go run ./tools/mdlint -all agent/assets` pass on every edited revision used in a round. |
| Review and closeout | The final independent `ready` verdict cites the frozen plan. The local report records each round's revision, plan digest, findings and disposition, names remaining gaps and compares the earlier rules against this pilot. |
| Trial baseline and prerequisites | Record the W00 starting revision, inputs, commands, ordinary behavior checks, outcomes and evidence. Link release-line support and other prerequisite evidence to each consuming gate, including any missing or rejected evidence. |
| Trial items | For each item, record its reviewed specification, actual start and resulting head, verification receipts and independent review. Reconcile all in-scope findings and affected paths against the supported dependency objective. Identify blocked items and the checks they leave unproven. |
| Trial deliverables | Provide the locally remediated target revision and reviewed closeout. Bind the combined re-audit and ordinary behavior results to that revision, record any accepted evidence reuse, and disclose remaining findings, coverage gaps or blocked gates. Provide the tested framework revision and trace execution gaps to each fix, retained limitation or follow-up. |

The frozen round bundles, planner and reviewer reports and verification logs are planning
evidence. Record trial artifacts and their locations in the local run log and summarize final
acceptance here.

## Implementation and review change log

The starting framework revision is `dcad96030d8e70d37a0479723b8cf509d36b30b5`.

### Final acceptance

Planning ran 16 rounds on `cr0hn/vulnerable-node` against one frozen `audited` starting audit.
Rounds 1–15 returned `revise` and each accepted finding became one framework commit. Round 16 on
framework `6f1f7a24` returned `ready` on all six rubric dimensions (plan SHA-256
`039761da5475d0c47c1b48a37b02509691b70f5a8fa2e224d68cab87947302e7`). From round 9 the new
`zazzles-remediation-plan-review` companion served as the independent reviewer.

The local trial ran after a scoped C2 and reached independent `ready` at target revision `9dd9bee0`.
All seven starting advisory associations across five production package records cleared, and both
native npm scopes report zero findings. All 19 ordinary checks passed. Only `package.json` and
`package-lock.json` changed. Execution gaps became framework changes `2adc19c0`, `03c1a615`,
`c60ed028`, `2ca53d70`, `17f17348` and `ff515f2d`.

Commit `8f054f36` reconciled this work with stage's #77, and branch `agent-03-7-remediation-framework`
merged stage's #78 and #79 into it. `go test -count=1 ./agent/...`, branch and whole-asset Markdown
lint, a clean install, a reinstall over that install and companion discovery pass on the merged
revision. Coverage limits remain: eight unsupported graph edges, offline external advisory details
and unversioned bundled internals. Code Scan and image OS audits were outside this scope. The
release-inactivity cutoff is an Audit follow-up. Summary and reading:
[remediation framework learnings](../../learnings/remediation-framework/README.md). Round bundles,
reviews and trial receipts stay local in the pilot checkout's `.zazzles/runs/2026-12-06-vulnerable-node/`.
