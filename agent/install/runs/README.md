# Records of remediation runs

This folder holds the private records of remediation runs on this computer.
Agents write here, and a later session reads it to go on with the work.

**Git ignores this folder.** A fresh clone does not have it, so copy what you
want to keep to a safe, private place. Do not commit it: it can describe
weaknesses that are still open. Never put passwords, keys or other secrets
here.

## What stands here

| Name | Content |
|---|---|
| `audit-before/`, `audit-after-1/` and so on | What Audit found before and after the repairs |
| `audit/`, `scan/` | Reports of runs that name no folder themselves, one folder for each project |
| The work record | The plan of the run and what is done; the lead chooses the file name |
| `remediation-log.md` | Difficulties and how they were solved, and decisions with their reason |
| `review/` | The [review log](../docs/remediation/references/review-log.md) of Code Scan work, if there is one. Never edit or delete a file in it |

A run creates only what it needs. The
[remediation guide](../docs/remediation/SKILL.md) has the rules.

## What you may delete

Delete nothing during a run. Afterwards your team decides what to keep.
Keep `review/` as long as you work on Code Scan findings: the next run needs it.
Scratch files belong in `.zazzles/ephemeral/`, not here.
