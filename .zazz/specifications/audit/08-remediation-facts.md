# Dependency Audit 08 remediation facts plan

Review plan agreed 2026-12-05. Develop the milestone in `audit-improvments` and review it in
one draft PR into `stage`, as agreed with the Deliverable Owner.

## Why this work

During the first measured remediation round, the agent spent about 25 minutes getting to its
first plan. It reconstructed the audit options, counted findings again, walked the lockfile for
installed copies and searched registry releases to find the parent changes that could clear
them. The pilot covered one npm application with 138 vulnerable package-version records and
about 1,480 lockfile entries. Use those figures as a baseline for comparison.

The audit should supply reproducible inputs and evidence a human or agent can inspect. Audit
computes facts from captured evidence. The remediation agent assesses application compatibility,
previews and tests changes, and records discrepancies found during verification.

## Dependency reporting milestone

| Slice | Outcome | Evidence for review |
| --- | --- | --- |
| A | [Run provenance and reporting totals](08a-run-record-and-totals.md) for npm, pnpm, Python and Composer. | Offline CLI and replay checks. A two-project count fixture with hand-computed totals. |
| B | [Installed copy evidence](08b-installed-copies.md) for flagged npm and pnpm names, including unaffected copies, dependent ranges and manifest-declared dependencies. | Fictional fixtures with a fixed and affected copy side by side, multiple workspace importers, hoisted and bundled copies, and pnpm peer variants. |
| C | [Candidate and coverage evidence](08c-candidate-evidence.md) for the audit output and report. | Stubbed registry snapshots, a candidate ledger with explicit unknowns, and group coverage checked against package-manager previews during remediation. |

Implement and verify A, B and C in order on the same branch. Each slice has its own contract and
acceptance evidence. A uses existing sources. B owns the lockfile evidence C consumes. C adds a
registry evidence layer with its own tests. The single PR lets the reviewer follow the same fixture
from detection to reporting through all three slices.

### NodeGoat acceptance comparison

Build the milestone audit binary and run it against an independent, clean, unfixed NodeGoat
checkout pinned to the recorded baseline revision. Use the saved 2026-12-05 pilot bundle as
the previous iteration. Reproduce the confirmed `all` scope, `npm,pnpm` ecosystem filter and
enabled advisory detail and package freshness, with npm 12.2.0. Record any other original flags
whose values remain unknown. Enable 08C in a separate run so candidate coverage is observable
alongside the parity comparison.

| Check | Passing evidence |
| --- | --- |
| Checkout identity | HEAD matches the recorded baseline revision. The `package.json` and `package-lock.json` digests match the saved audit, before and after. The tracked checkout remains clean. |
| Frozen comparison | Replay archived raw evidence with the new binary and compare project coverage, package-version keys, original advisory IDs, scopes, fix data and gate outcome with the saved findings. Record intended report changes and investigate substantive differences. |
| Fresh comparison | Run the new binary on the pinned checkout. Compare the same finding keys and provenance. Account for any changed results with raw tool or advisory evidence and report unmatched differences. Verify that the JSON, HTML and CI summary agree on named totals. |
| Candidate comparison | Check representative direct, pinned, bundled and multi-copy dependencies against their recorded evidence. Confirm the distinctions among assessed copies, partial coverage and unknowns, plus the restored result during raw replay. |

Keep both runs, the offline replay and a short comparison under the isolated NodeGoat checkout's
`.zazzles/ephemeral/` directory. Record the exact baseline and result paths in the local run log.
The auditor excludes this reserved evidence subtree from project discovery on subsequent runs.
The saved previous run has 138 affected package-version records and 231 distinct tool advisory IDs.
Treat the frozen bundle as the parity reference and the live run as a separate observation.

## Decisions to carry into the later contracts

- **Copy inventory.** Compute lockfile-only facts by default for supported npm and pnpm
  formats. Put full copy evidence in a digest-bound `remediation.json` companion. Keep
  displayed dependency chains in `findings.json`. Specify handling for missing manifests,
  unsupported lockfiles, and unreadable ranges before locking the companion schema. A copy
  is clear only for the advisories evaluated in that audit's scope and evidence.
- **Registry evidence.** Keep C opt-in with `--remediation-facts`. Capture the evidence used so
  replay can be network-free. Restrict requests to eligible packages at the public registry.
  Report missing or insufficient evidence as `unknown` with a reason. Bundle contents are
  unknown without evidence from the published artifact. The Deliverable Owner approved archive
  inspection as a separate opt-in.
- **Candidate scope.** If all earlier candidates were conclusively rejected, report the lowest
  evidence-backed clearing release. An unresolved earlier candidate makes the minimum unknown.
  Group only copies covered by the same concrete change, including the same target release.
  Show partial coverage by copy and describe how shared parents and multiple paths were evaluated.
  Use the agreed action, change size and status fields as the shared consumer vocabulary.
- **Verification and cost.** Use the pilot-scale inputs to measure runtime and artifact size.
  Keep resource ceilings explicit, including the result when the ceiling is reached. Review the
  measurements before fixing performance thresholds and compare time to the first remediation
  plan and the amount of evidence the agent still has to reconstruct.

## Platform follow-on and PR sequence

Include platform evidence in the improvement initiative. Use three review units in the same
`audit-improvments` worktree. The original 08 milestone remains one PR as agreed.

| Review unit | Scope | PR base |
| --- | --- | --- |
| 1. Dependency reporting | 08A–C through provenance, copy evidence and candidate coverage. | `stage` |
| 2. Database and image declarations | [07A](07a-service-driver-and-image-declarations.md) adds driver maintenance, declared server versions and compatibility across Node.js JavaScript and TypeScript, Python, PHP and Symfony. It also adds language-independent image inventory. | The reviewed 08 branch if the first PR remains open, otherwise `stage` |
| 3. Image OS and package findings | [07B](07b-image-os-findings.md) adds image-bound inventory, OS lifecycle and distribution package advisories. | The 07A branch while open, then `stage`. |

The required interface is between 07A's image inventory and 07B's per-digest, per-platform
evidence. A reviewer can establish declaration accuracy and MongoDB compatibility without
reviewing inventory or distribution version logic. Use the [same-worktree stack workflow](../../docs/using-gh-stack.md)
when dependent drafts overlap. Rebase and recheck the upper PR against its parent until that
parent lands, then retarget it to `stage`. Review each parent-to-child diff for scope.

## Implementation and independent review

The lead coordinates review and integration in the assigned worktree. Specification reviewers
check the contracts against the audit's current code and evidence. Give implementation
contributors disjoint file ownership within an acceptance slice. The lead integrates and runs
the combined gates. Use fresh reviewers who did not implement the slice to check the diff,
acceptance evidence and cross-slice behavior. Record decisions and findings in the shared run
log, and carry accepted contract changes into the affected specifications.

## Owner decisions recorded

- Review A, B and C together in one milestone PR.
- Lead the repository headline with distinct advisory IDs. Show affected package-version
  records and occurrences alongside them.
- Include opt-in verified archive inspection in the candidate slice.
- Open the 08 milestone as one draft PR into `stage`. Keep database and image declarations
  and OS findings in separate follow-on PRs. Stack OS findings on the declaration PR while
  both are open.
- Require database and container coverage for Node.js JavaScript and TypeScript, Python,
  PHP and Symfony. Prove this with per-stack fixtures and a mixed repository.
- Use separate agents for specification review, bounded implementation and independent code
  review, coordinated by the lead.
- Verify the new binary on unfixed NodeGoat against the saved 2026-12-05 audit.
- Publish the action, change size and candidate status fields defined in 08C for the
  remediation framework to adopt.
- Advance the stack after independent review and verification at each layer. Refresh the six
  published audit examples from the final platform branch so GitHub shows the complete behavior
  after the stack lands.

## Decisions for discussion

Review the platform evidence details in the 07 contracts.

The [audit series](README.md#dependency-audit-specifications) tracks deliverable status.
