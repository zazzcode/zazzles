# Brief the reviewer and publish the handoff

## Reviewer brief

### Pass 1 full review brief (fresh independent reviewer)

```markdown
Review pass 1 of <pull request>, base <commit>, head <commit>. Checkout: <path>, read only for you.
Contract: <specification or issue>. Approved changes to it: <...>.

- Use pr-review for Standards and Spec. Read the project's design principles and applicable PR rules.
- Run at least one concrete check where applicable (tests, generated inputs, timing check,
  maintainer replay of published commands or a trial merge with the base) and state what you ran.
  Do not retry-loop on read-only sandbox loopback-socket errors; record skipped checks in Residual risk.
- Assign each shared expensive check to one axis before dispatch so axes do not duplicate work.
- For every finding, state its observable Effect: product/runtime, verification/reproducibility
  (including broken commands or operational doc errors), or text/metadata-only. Grade severe
  latency/time regressions as [rock] or [boulder]. If you cannot name a real cost, grade it [sand].
- Your findings form the closed working list for this loop. Give evidence and a verifiable check
  for success. Any proposed solution is optional. Keep preferences and extensions apart.
- List every requirement and acceptance criterion that this pull request owns. For each one name
  the code and the test or observation that shows it, and whether you ran it. Look at negative
  cases and compare against the base so pre-existing limits are distinguished from regressions.
- Tell missing evidence apart from a shown failure. Say whether the approach is right, not only the code.
- You and any delegates are read-only for this PR. Never implement fixes, approve or mark ready.
- Follow project requirements for explicit model selection, optional cross-model rotation and agent labels.
- <You post the findings on the pull request | Return them, the lead posts them>. The text is
  public: no local paths, secrets or private notes.

Return: findings by size with Effect, the table of criteria, the checks you ran, what you could
not check, your exact model and that of every agent you started.
```

### Same-reviewer verification brief (Pass 1 reviewer, resumed read-only)

```markdown
Verification of Pass 1 fixes on <pull request>, base <commit>, prior head <commit>, new head <commit>.
Checkout: <path>, read only for you. Earlier review and author outcome: <links>.

- Verify each Pass 1 finding ID against the original requirement and the repair diff, including
  alternative fixes and written push-back.
- For each written push-back, either accept it with a short reason or hold the ID with evidence.
- Check that the repair touched only what the listed IDs required and inspect any newly added
  helper, diagnostic or command block as a new claim.
- Do NOT reopen settled items or add new text-only pebbles on untouched lines. Raise a new
  finding ONLY if a fix is incomplete or introduced a new behavioral, test or reproducibility defect.
- If a repair introduced a new wrong result or behavioral regression, flag the Stop Rule immediately.

Return: per-ID verification status (verified / push-back accepted / still open), any repair-induced
finding with Effect, checks run and your exact model.
```

### Triggered fresh Pass 2+ brief (fresh independent reviewer)

```markdown
Review pass <N> of <pull request>, base <commit>, head <commit> (prior reviewed head <commit>).
Checkout: <path>, read only for you.
Contract: <specification or issue>. Earlier reviews, outcomes and settled items: on the pull request.

- Use pr-review for Standards and Spec. Read the project's design principles and applicable PR rules.
- Verify prior outcomes by ID against the original requirement, including alternative fixes and
  pending challenges, then inspect the repair delta and the full PR.
- Do NOT reopen items settled in earlier passes unless the repair delta broke them, and do NOT
  raise fresh text-only pebbles on untouched prose. Report only findings with a concrete effect.
- Choose a different discriminating control from Pass 1 (e.g., same-count substitution, swapped
  roles, reordered inputs, empty-selection command guard or seam between two remedies) and state
  what plausible error it tests.
- Classify any new finding as: missed substantive defect, incomplete repair, new effect of a
  repair, or changed base/input. Link earlier IDs for any recurring assumption and flag the Stop
  Rule if a repair introduced a regression or the same assumption broke again.
- You and any delegates are read-only for this PR. Report exact models and any sandbox skips.
```

## Comment on the pull request

These are two separate posts for a fictional PR. Replace the link, pins and models.
Keep earlier comments intact.

**Reviewer post**

```text
Pass 1 · reviewer R1 · <exact model> · base A · reviewed B
Standards — no findings. Spec — one [rock].
[rock] P1-Spec-1 exports.go:42 — a comma in a name splits a column.
Effect: product/runtime — corrupts exported rows containing commas.
Why: the two-column contract breaks for "Lee, Pat".
Check: read the export back. Expect two fields with the name intact.
Suggestion: quote every field.
Criterion | Evidence on B | Result
Two fields | Ran TestComma, got three | Fails
Plain names unchanged | Ran TestPlain, same bytes | Passes
Approach: use standard CSV quoting. No earlier findings or unchecked criteria.
Verdict: blocked by P1-Spec-1.
```

**Fixer post**

```text
Outcome of pass 1 · author as fixer · <exact model> · B to C · <review link>
P1-Spec-1 [rock] exports.go:42 — Fixed differently in C. The shared writer
quotes only when needed. TestComma failed on B and passes on C.
TestPlain confirms byte-identical plain rows on both. Required checks passed.
Next step: same-reviewer verification and triggered fresh Pass 2 (code fix) on C.
Pass 1 · B · 0 boulders, 1 rock, 0 pebbles, 0 sand.
```
