# Checking a repair

[How the remediation agent works](../README.md) · [Your own code](README.md)

The [shared rules on proof](../shared/proof.md) apply first. The rules here are for your own code only.

## End with one of three results

**What the agent does.** It gives each finding that it worked on one result:

| Result | Meaning | What must be shown |
|---|---|---|
| Repaired (`repaired`) | The weakness is gone, and no open doubt remains | A test that failed before and passes now |
| No change needed (`no_change`) | The code was already safe, and an ordinary request reaches nothing that it should not | A test of the protection, which fails when the protection is removed, and a short explanation |
| Question for the owner (`needs_owner`) | Your project does not show the right answer, or the weakness could not be tested | The question, with possible answers |

**Why.** "Could not reproduce it" is not the same as "safe". A clear question is better than a guess.

**Example.** The agent cannot find a harmless input that shows a confirmed weakness, and nothing in the code
protects against it. The result is a question for the owner and not "no change needed".

**In the pull request.** You see the result and its evidence for each caller. If no harmless input
shows a finding of Poor practice, a simpler proof is enough: the dangerous code is gone and ordinary use still
works.

**Can you change it?** You answer the questions. A finding with an open doubt cannot be marked as repaired.

[Instructions for the agent](../../../agent/assets/remediate/references/sources.md#prove-the-result)

## Scan again

**What the agent does.** After a repair it runs Code Scan again on the same route and compares the same
operation before and after. At the end, the whole application is scanned again.

**Why.** The new scan shows whether the finding is still reported and whether something new appeared.

**Example.** After the repair, the scan still reports the query. The agent finds out whether the repair is
wrong or the scan could not follow the new code. It does not change good code only to silence the scan. The
finding stays open as long as the scan reports it.

**In the pull request.** You see the result of the new scan for each caller, also when the finding is still
reported.

**Can you change it?** A scan with a decision model costs money, so you decide when it may run. Without a new
scan the finding stays open.

[Compare two saved runs](../../agent/code-scan-evidence.md#compare-two-saved-runs) ·
[Instructions for the agent](../../../agent/assets/remediate/references/sources.md#recheck-the-same-operation)

## Call it fixed only after an independent check

**What the agent does.** Its own result is only a claim. A finding counts as fixed when an independent
checker has accepted it: the tests of every caller, a comparable new scan and the final version of the
code. Until then it stays open.

**Why.** A finding can disappear because a file moved or was not scanned. A finding that is missing from a
report is not proof.

**Example.** Five routes share one weak function. The new scan covers only two of them. The other three
stay open, although the report no longer shows them.

**In the pull request.** The text names what is still open, with the reason. "Repaired" in a draft is the agent's own
result. The last check runs later, on the final code with all repairs together. The agent's report then gives
the number of accepted findings.

**Can you change it?** No.

[Verify a rescan sequence](../../agent/code-scan-evidence.md#verify-a-rescan-sequence) ·
[Instructions for the agent](../../../agent/assets/remediate/references/sources.md#review-a-missing-claim)
