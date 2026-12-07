# Run state

Save as `.zazzles/runs/<run-id>/run-state.md`. The Lead rewrites it after every event; a resumed
session reads it first. It is the one place that lists what the committer must do next.

| Field | Value |
| --- | --- |
| Checkpoint reached | `<scope, plan approval and so on, with the plan review status>` |
| Files written | `<paths under the run folder>` |
| What the committer must do next | `<exceptions and requested approvals only; decided questions are not listed>` |
| Pending separate-agent steps | `<plan review, investigator confirmations: step, consumer checkpoint or item, state>` |
| Next action | `<one sentence and its owner>` |

The independent plan review runs first; the committer's reply, when one is requested, follows it.
State that order here only as it appears in the integration document.
