# Fix your own code

[How the remediation agent works](../README.md) · [Shared rules](../shared/README.md) · [Packages and runtimes](../audit/README.md)

This work starts from a [Code Scan](../../scan/README.md). It finds places in your code that can be
dangerous, such as a database query that contains text from a request. The agent reads the code,
repairs it and proves the repair.

| Step | Page | Answers |
|---|---|---|
| 1 | [Choosing findings](choosing-findings.md) | What does the agent work on, and in which order? |
| 2 | [Repairing code](repairing-code.md) | How does it choose a repair, and what must it not break? |
| 3 | [Checking a repair](checking-a-repair.md) | What counts as fixed, and what stays open? |

These shared rules apply too: [before a change](../shared/before-a-change.md),
[proof](../shared/proof.md) and [pull requests](../shared/pull-requests.md).

A report marks a finding as Vulnerable, Exposed, Poor practice or Review.
[Result statuses](../../scan/interpreting-results.md#result-statuses) explains these words. For the
commands and saved files, read [Import Code Scan evidence](../../agent/code-scan-evidence.md).
