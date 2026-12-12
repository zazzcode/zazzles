# Native and targeted trial comparison

## Capability

`remediate trials REPOSITORY PLAN.json` compares native manager and targeted
dependency trials against one independently captured baseline. The report
preserves the evidence for each trial and reports elapsed time from baseline
capture to candidate capture and, when supplied, to the first draft.

## Required reading

- [Strategy and trials](04-strategy-and-trials.md#implementation-contract)
- [Application verification](application-verification.md#acceptance-contract), item 6
- [Evidence and testing conventions](../../../standards/testing.md#9-evidence-expected-on-a-pr)

## Invariants

- Every comparison binds to the same baseline revision, manifest and findings
  digests, and exact original association keys. Each candidate binds to its
  exact committed inputs and combined Audit capture for all and production.
- Read timing from the bound Audit assessment on each side. Preserve the
  order of observation and attribute a supplied draft time to its exact head.
- Preserve every `outcome` state, association identity, whole transition
  count, and hold. Count affected copies once per project and copy ID and
  preserve their production and unknown scope counts.
- Output stays descriptive with `complete: false`. The signed workflow owns
  completion, the host workflow owns publication, and the operator chooses
  among trials. Native manager proposal counts belong to the retained resolver
  evidence.

## Scope and review shape

Review this slice on the trial comparison branch stacked on the application
verification draft. The command dispatch lives in `agent/cli/cli.go`, with
`agent/cli/trials.go` and `agent/cli/trials_test.go` owning the comparison plan,
report, and offline CLI tests. This contract, `agent/assets/remediate/references/control.md`,
and `docs/agent/running-a-remediation.md` describe the delivered interface.
Resolver execution, Audit changes, signed receipt changes, and host operations
are outside this slice.

## Interface and decisions

The plan supplies a `baseline` inventory path and one or more `trials`.
Each entry supplies a unique `label`, a `kind` of `native` or `targeted`, and a
`candidate` inventory path. Resolve relative paths from the plan's directory
so an operator can replay the same plan from another working directory.
Reject unknown fields, duplicate labels, duplicate candidate heads, and
reuse of the baseline head. A distinct commit with the same locks can serve
as an unchanged control.

When both `first_draft_utc` and `published_commit` are supplied, require a
zero-offset RFC3339 timestamp at or after the baseline assessment and a full
commit matching the candidate revision. A draft may precede or follow
candidate capture because the audit can be performed after publication.
Emit the supplied time with `source: provided` to retain its provenance.

Reuse `outcome` to preserve its reconciled evidence decisions. Report its
results in label order for repeatability. For every trial in a multi-trial
plan, `exclusive_clear_keys` lists exact baseline keys cleared by only that
trial. For a single trial, return an empty list because exclusivity needs a
comparison. Review the holds attached to each outcome.

## Agent implementation rules

Work in the assigned checkout and retain Git and capture evidence in private
storage. Use the existing inventory binding and public Audit comparison.
Keep the command read-only and defer hosted actions to the independently
authorized workflow. Record any evidence gaps for the reviewer.

## Acceptance criteria

1. A changed candidate and an unchanged control preserve distinct states,
   exact baseline digests, both affected copy scopes, association counts,
   and all Audit holds. Reordering the plan produces identical report bytes.
   Verified by `TestTrialsCompareBoundCaptures/changed_and_unchanged_trials`.
2. A shared clear appears in both outcomes and in neither exclusive list.
   A single-trial report retains its clears and has an empty exclusive list.
   Verified by `TestTrialsCompareBoundCaptures/shared_clears_and_single_trial`.
3. Refuse missing or inconsistent evidence, a different declared baseline,
   a repeated label or head, reversed chronology, and a published commit
   that differs from the candidate. A refusal emits a diagnostic and no
   report. Verified by the refusal cases in `TestTrialsCompareBoundCaptures`.
4. Exercise the installed launcher on saved before and after evidence.
   Inspect its exact revisions, affected copy scopes, transitions, and holds.

## CI evidence for the selected trial

Ship the [CI reference](../../../../agent/assets/remediate/references/ci.md)
with the skill. Exercise a failed installation, a missing optional recording
credential, an invalid runtime assumption and an ignored custom profile.
Show the parent and candidate behavior, selected inputs and actual test counts.
A corrected local run must leave hosted checks pending until observed on the
new revision. CI monitoring is an operator procedure in this slice.

## Test and execution sequence

Start with the offline CLI test and verify it fails when `trials` is absent.
Its synthetic npm fixtures use committed locks, real Audit capture and
comparison, a frozen feed, and fixed assessment times. Wire the command,
bind both inventories, and reconcile the report against the same captures
before calculating exclusive clears. Rerun the test and then run
`go test -race ./agent/...` and `go vet ./agent/...`. Lint the changed Markdown
and shipped assets. Install into a disposable directory and rehearse with
saved application captures.

## Definition of done

Pass the scoped and Agent verification commands, verify the documented
launcher invocation, and retain the offline and saved-capture readings.
Obtain independent review of the exact stacked diff before sign-off.

## Open questions and execution record

The plan shape and draft timing semantics are settled. Keep verification
commands, saved-capture results, and review dispositions in the ignored
framework redesign execution record.

## Contributor handoff

Use the plan and invariants above with the Agent CLI tests. Confirm the lead's
baseline and preserve the exact outcome for each candidate. Give the lead the
verification results, capture identity mismatches, and outstanding holds.

## Implementation and review change log

- Accept post-publication Audit captures. Validate a supplied draft against
  the baseline time and exact candidate head, then report it as provided.
