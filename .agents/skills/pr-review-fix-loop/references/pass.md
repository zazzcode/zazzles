# Brief the reviewer and publish the handoff

## Reviewer brief

```markdown
Review pass <N> of <pull request>, base <commit>, head <commit>. Checkout: <path>, read only for you.
Contract: <specification or issue>. Approved changes to it: <...>. Earlier findings and outcomes: on the pull request.

- Use pr-review for Standards and Spec. Read the project's design principles and applicable PR rules.
- Verify prior outcomes by ID against the original requirement, including alternative fixes and pending challenges.
- Distinguish a failed fix, a new problem and changed scope. Link earlier IDs for a recurring assumption.
- Give the evidence and a check for success. Any proposed solution is optional. Keep preferences and extensions apart.
- Then review what changed since the last pass, and the whole pull request for what earlier passes missed.
- List every requirement and acceptance criterion that this pull request owns. For each one name the code and the test or
  other observation that shows it, and whether you ran it. Look at negative cases. Do not relax a criterion to fit the code.
- Tell missing evidence apart from a shown failure. Say whether the approach is right, not only the code.
- You and any delegates are read-only for this PR. Never implement fixes, approve or mark ready.
- Use only fresh eligible axis delegates. Report their labels and models.
- Follow project requirements for explicit model selection and agent labels.
- <You post the findings on the pull request | Return them, the lead posts them>. The text is
  public: no local paths, secrets or private notes.

Return: findings by size, the state of earlier findings, the table of criteria, the checks you ran, what you could not check,
your exact model and that of every agent you started.
```

## Comment on the pull request

These are two separate posts for a fictional PR. Replace the link, pins and models.
Keep earlier comments intact.

**Reviewer post**

```text
Pass 1 · reviewer R1 · <model> · base A · reviewed B
Standards — no findings. Spec — one [rock].
[rock] P1-Spec-1 exports.go:42 — a comma in a name splits a column.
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
Outcome of pass 1 · author as fixer · <model> · B to C · <review link>
P1-Spec-1 [rock] exports.go:42 — Fixed differently in C. The shared writer
quotes only when needed. TestComma failed on B and passes on C.
TestPlain confirms byte-identical plain rows on both. Required checks passed.
Next review checks C and the full change.
Pass 1 · B · 0 boulders, 1 rock, 0 pebbles, 0 sand.
```
