# Dependency remediation planning on a second target

## Capability and required reading

Make the installed planning workflow produce a reviewable C2 plan on `cr0hn/vulnerable-node`,
an npm application with a different dependency graph and test layout from the Next.js pilot.
The [phased plan contract](03-4-phased-remediation-plan.md#acceptance-criteria) and
[known-lab policy](03-3-known-lab-remediation.md) govern the plan. Follow the repository's
[verification discipline](../../docs/agent-execution-discipline.md#verification-discipline)
and [spec hygiene](../../standards/spec-hygiene.md) when changing the framework.

## Scope and invariants

| Path | Change |
| --- | --- |
| `.zazz/specifications/agent/03-6-second-target-planner.md` | Add this contract and record final acceptance evidence. |
| `.zazz/specifications/agent/README.md` | Index the contract in the series. |
| `agent/assets/skills/` | Correct evidenced planning rules and the affected templates in their owning files. |
| `docs/agent/` | Align affected user instructions with the planning workflow. |

The pilot stops at C2. Application remediation, application execution and vulnerability
reproduction, scanner and installer changes, paid scanner or judge calls, pushes and pull
requests are out of scope. The target's reference clone remains untouched. The Lead retains
one local pilot branch, one frozen starting audit and a consistent planning brief. Planners
generate new plan bundles from committed framework revisions and the same audit. A separate
read-only reviewer judges each bundle. The framework editor changes reusable guidance only.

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
framework defects are addressed within this contract. The Lead stops when the reviewer returns
`ready` with every criterion met, or identifies the external blocker and the unproven criterion.

## Acceptance and verification

| Criterion | Required evidence |
| --- | --- |
| Input provenance | Installer verification and recorded SHAs for the framework, setup and inputs. The audit records `audited`, and its SHA-256 manifest verifies across rounds. The overview routes the reader to input commits, lock digest, audit scopes and report hashes. |
| Coverage and navigation | Each record and affected path has a route, owner or blocker. Counts name their units. Unverified or bundled coverage is shown separately from lockfile totals. Facts have one owner and each role has a clear entry point. |
| Sequencing and checkpoints | The reviewer can derive the critical path, parallel lanes, starting heads and integration gates from the bundle. Each phase names its inputs, owner, decisions, exact acceptance commands and expected results at the applicable base, evidence paths and exit. Previews are identified. |
| Test decisions and transferability | Affected tests and untested gaps each have a disposition, owner and pass criterion. A new reader can use the plan bundle without prior pilot context. Framework fixes apply across repositories and ecosystems. |
| Framework verification | `go test ./agent/...` passes at the starting revision. `go test -count=1 ./agent/...`, the [branch Markdown lint](../../../docs/markdown-linting.md) and `go run ./tools/mdlint -all agent/assets` pass on every edited revision used in a round. |
| Review and closeout | The final independent `ready` verdict cites the frozen plan. The local report records each round's revision, plan digest, findings and disposition, names remaining gaps and compares the earlier rules against this pilot. |

The frozen round bundles, planner and reviewer reports and verification logs are the execution
evidence. Record results and their locations in the local run log and summarize final acceptance
here. Framework tests and the independent plan review provide the verification for this
documentation-only change.

## Implementation and review change log

The starting framework revision is `dcad96030d8e70d37a0479723b8cf509d36b30b5`.
