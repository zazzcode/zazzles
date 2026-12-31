# Run the axes and report the result

## 7. State The Preamble

Before dispatching, state what was discovered. Put it at the top of the review too. Then dispatch without waiting. If a person
corrects something, update the context.

```
**Review preamble:**

- **Target**: <branch/PR> against `<base-branch>` (merge base: `<short-sha>`)
- **Pass**: <N | Pass 1 verification> at head `<short-sha>`; earlier findings: <none, or N to check>
- **Reviewer & model**: <label>, `<exact model>` [add "cross-model rotation" when active]
- **Standards**: <N standards matched from `<docs-root>/standards/index.yaml`> [or "none found — running with general judgment"]
- **Spec**: <tier> — <spec source description> [or "none found — Spec axis will be skipped"]
- **Changed files**: <N files> across <services/areas>
- **Assigned checks**: <who owns expensive/shared checks to avoid duplication>
- **Assumed or missing**: <what no source answered, or none>
```

## 8. Dispatch Sub-Agents

Use fresh eligible delegates in parallel when supported. Give both the project
instructions, applicable review rules, design principles and pass number.
Otherwise the independent reviewer runs both axes sequentially and keeps their evidence separate. The review contract is the two
independent axes and a separate aggregation, not a particular agent API or delegate type.

Read these files from the skill root for both sequential and delegated reviews:

- [shared-rules.md](../shared-rules.md) — both sub-agents receive this
- [standards-axis.md](../standards-axis.md) — Standards sub-agent only
- [spec-axis.md](../spec-axis.md) — Spec sub-agent only

**Standards sub-agent prompt — include:**

- The pinned merge base, diff command, commit list, and changed-files list from step 3
- The changed-file groups from step 4
- On a later pass, the earlier findings with their outcomes and the last reviewed commit
- The list of matched standards files and their contents from step 5
- The full text of `shared-rules.md`
- The full text of `standards-axis.md`
- Instruction: "You are the Standards axis reviewer. Review the diff using the shared rules and the standards-axis
  brief. Produce findings in the specified output format. Focus exclusively on standards conformance, code quality,
  test value, agentic slop, and redundant computation. Do not assess specification compliance — the Spec axis handles
  that independently."

**Spec sub-agent prompt — include:**

- The pinned merge base, diff command, commit list, and changed-files list from step 3
- The changed-file groups from step 4
- On a later pass, the earlier findings with their outcomes and the last reviewed commit
- The spec contents or path from step 5, with the tier classification from step 6
- The full text of `shared-rules.md`
- The full text of `spec-axis.md`
- Instruction: "You are the Spec axis reviewer. Review the diff using the shared rules and the spec-axis brief. The
  spec availability tier for this review is: [tier]. Produce findings in the specified output format. Focus exclusively
  on specification compliance, scope drift, acceptance-criteria coverage, and methodology. Do not assess coding
  standards or test quality patterns — the Standards axis handles that independently."

If the Spec axis is being skipped (tier 3 with no usable context), send only the Standards sub-agent and note the skip
in the aggregation.

## 9. Aggregate

Check that each finding has a unique pass, axis and number. Present the reports separately. Do **not** merge or rerank findings across axes — the two axes are
deliberately separate so the user sees them independently.

### Cross-Axis Overlap

If both axes flag the same `file:line`, they are flagging it for different reasons (one for standards, one for spec
compliance). This is a signal the issue is important, not a duplicate. Note the overlap: "Both axes flagged `file:line`
— this may indicate a systemic issue worth prioritizing."

Do not deduplicate across axes. Do not merge findings from different axes into one block.

### Final Output Structure

```markdown
## Standards Review

[Standards findings, each with its ID]

## Spec Review

[Spec findings, each with its ID]
[Or: "Skipped — no spec, PRD, or linked issue available. Residual risk: ..." ]

## Earlier Findings

[For each prior ID, verify the outcome or flag it open. Answer any written push-back
(accept with reason or hold with evidence). Show evidence for an alternative or a
preference left in place. Classify any new finding as missed substantive defect,
incomplete repair, new effect of a repair, or changed base/input. Link repeated
assumptions and flag the Stop Rule if a repair introduced a regression.]

## Criteria and approach

[Map each criterion to the implementation, check and result. Identify missing proof,
what you ran, and whether the approach solves the problem.]

## Cross-Axis Overlap

[Any file:line locations flagged by both axes, if applicable]
[Omit this section if there is no overlap]

## Summary

- **Reviewed**: pass N by <reviewer and delegates, labels and exact models> [note cross-model rotation if used], base A, head B
- **Standards axis**: N findings (X boulders, Y rocks, Z pebbles, W sand)
- **Spec axis**: N findings (X boulders, Y rocks, Z pebbles, W sand) [or "skipped — no spec"]
- **Checks executed**: <concrete checks actually run vs read from logs>
- **Verdict**: [Approvable | Not approvable — open blockers, pending challenges or missing review evidence]
- **Residual risk**: [anything not checked, sandbox-skipped loopback tests, spec gaps, standards gaps]

## Proposed Extensions

[Each as a ready issue: title, area label, case, checked example, today, expected, approach. Omit when none.]
```

**Approval rule:** any open `[boulder]`, `[rock]` or `[pebble]` from *either* axis means the PR is **not approvable**
until resolved. Only `[sand]` never blocks. Proposed extensions are listed after the summary, never sized.

### Targeted Tests And Static Checks

Run targeted tests or static checks when they materially increase confidence (at least one concrete check in Pass 1).
Assign shared or expensive checks to one axis before dispatch so reviewers do not duplicate identical runs. If a check
cannot run (including read-only sandbox loopback-socket restrictions), do not retry-loop; state it clearly in
`Residual risk`. Prefer running shared checks before dispatch so both sub-agents benefit from the results.
