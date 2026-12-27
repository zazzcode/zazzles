# Local remediation contract

This is the implementation decision record for [the milestone](README.md).
One reviewed change on the assigned branch targets stage. Integration belongs to
the human owner. The lead coordinates disjoint contributor scopes and fresh read-only
reviews. Keep UTC evidence under the ignored framework-redesign run directory.
Apply [testing](../../../standards/testing.md), [structure](../../../standards/code-structure.md),
[Remediation skill authoring](../../../standards/remediation-skill-authoring.md) and [spec hygiene](../../../standards/spec-hygiene.md).

## Architecture and capability inventory

The lead chooses a strategy. One Go command, remediate, exposes read-only evidence
operations and a signed run journal. Use the public Audit CLI in process for analysis,
so it shares the framework build pin. No dependency on private Audit packages.
Treat observations from the application, including tests and resolver output, as data.
Operator-pinned independent identities attest to capture, isolation and review.
An untrusted checkout cannot safely provision these identities.

| Milestone and owner under agent/ | Input, output and acceptance test |
|---|---|
| M1 internal/intake, contributor | Reconcile independently declared projects, members, revision and locks with saved Audit evidence. Return exact association keys, coverage by scope, reasons and maintenance facts. Remove a scope or change a lock in a synthetic pair and retain an independently qualified peer. |
| M1 internal/comparison, contributor | Pin objective and both sides. Validate public Audit detail and reconcile the exact union under confirmed overflow. Test [10](10-audit-output.md) with generated controls and replay the saved 109 associations. Separate descriptive outcomes from source-qualified proof. |
| M1 internal/control and CLI, lead | Pin an immutable run, role keys and policies. Replay signed actions into original finding states. A refactor waits for design, caller inventory, normal and error assertions, controls, reviewed migration and exact approval. A disjoint upgrade advances. Reject forged roles, unknown routes, missing assertions, stale approvals and regrouped capped work. |
| M2 local execution, lead | Accept isolated resolver trials and exact candidate commits. Verify parent, changed paths and Git tree before a signed exclusive claim. Promote only to a private local ref by compare-and-swap. No checkout writes. Reconcile a missed response by inspecting that ref. Reject a direct writer call, drift, overlap or denied review without creating a ref. |
| M2 verification and recovery, lead | Require independent evidence on each exact candidate and fresh combined evidence for every original ID and behavior on one integrated tree. Test unknown source, regressions, missing child, changed candidate, failed attempt and incomplete blockers. A verified local result confers no publication authority. Exercise [draft decisions](07-delivery.md) offline. |
| M3 install, contributor | Build trusted Go tools, protect the launcher, install one discoverable skill plus identical local cards. Prove fresh-process use, dry run, repeat, altered tools, collisions and removal preserving edits and runs. |
| M3 guides, lead | Test documented commands against the installed package. Rehearse saved application data read-only and report limitations per source. |

The first writer is a local Git reference transaction. A candidate must already
exist from an authorized, isolated trial. This makes the entire multi-file result
observable after interruption and keeps user worktrees untouched. No command runs
application scripts, invokes a model, creates hosted effects or edits scanner modules.
Source changes require an external supervised trial. Unqualified ecosystems and
unavailable provenance stay held. A future Code Scan adapter must supply its own
identity and coverage proofs. Do not infer them from dependency evidence.

## Verification and stops

Start with failing tests using synthetic fixtures and real local Git repositories.
Run go test -race ./agent/... and go vet ./agent/..., changed Markdown lint,
shipped asset lint, installer syntax and protected-path checks. Run public Audit
replay against immutable local captures. Check behavior in a clean target. Do not
ship a release unless the [full matrix](acceptance.md) passes. A missing provider,
runtime or authority pauses only dependent work. Never merge or close a PR.

## Preview verification scope

The signed journey uses a synthetic npm detector with real offline Audit runs
and real temporary Git commits. The control tests isolate group recovery,
refactor holds, approvals, assertion failures, retry identity, draft readback and
concurrent claims. The intake tests cover npm and pnpm inventory, observed
resolver inputs, publication age and production contradictions. Comparison
tests cover frozen and unqualified evidence, partial output and nested splits.
Installation tests cover rollback, collisions, ownership and interruption.

The broader release matrix remains open for alternate ecosystems, supervised
execution, image and service qualification, hosted providers and independent
application migrations. The preview consumes authorized external trial records.
There is no production release or claim of automatic application repair.

## Implementation and review change log

- Selected one private ref per approved candidate for atomic recovery. Distribution,
  signed control and Audit intake share a single release boundary. Hosted writes and
  running untrusted project code remain external capabilities.
- Independent review added regression cases for committed capture binding,
  role separation, lost refactor obligations, failed trial relabeling, overlap,
  missing host lookup state, raw companion paths and protected manifest changes.
  Require retained resolver and test observations and verify signed receipt
  identity again on replay. Reopen verified work before regrouping.
- Exact-diff review added rejection tests for conflicting outcomes, stale dependent
  approvals, unqualified baseline sources, copied final observations and interrupted
  first publication. Share a single committed-input snapshot, one raw Git diff per
  candidate and one signed replay per action. Bound each comparison snapshot to
  referenced evidence and public companion files, 4,096 files and 1 GiB per side.
- A second review caught a replayed report with a new render time, an excess
  write-lock duration and a lost path from a rejected trial to an evidenced hold.
  Use the observed assessment time, prepare comparisons before locking and
  allow exact failed alternatives in a hold with new evidence after resumption.
- Scale testing identified repeated full-group hashing. Compute each shared design
  or proposal subject once per action. Restore the reviewed design subject after
  rejection. Preserve every member's permission, rejection and trial checks.
