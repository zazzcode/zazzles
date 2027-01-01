# Code Scan remediation 05: phases, new scans and decisions

[Initiative](index.md) · [Shared rules](implementation-plan.md#shared-rules) · **Needs:** [04](04-specification-and-two-pull-requests.md), and the owner's approval of each changed text

[Capability](#capability) · [Decisions](#decisions) · [Scope](#scope) · [Acceptance](#acceptance) · [Stop and ask](#stop-and-ask)

## Capability

After a phase the application is scanned again, and the same plan shows what is gone. The next phase starts from there.

## Decisions

### D-1: The end of a phase

1. The owner merges the specifications and fixes that are ready. What is not ready the owner moves to the next phase on the page, with its pull requests and answers.
2. The merged commit is scanned once as a whole. The owner starts it, or allows it, because it costs model requests. During a phase only a route whose code changed is [scanned alone](../../../../docs/scan/running-scans.md#rescan-one-caller-during-a-repair).
3. The Agent runs `remediate scan-plan scanned --findings FILE --commit SHA`. The page is drawn again, and the pull request of the phase is merged.
4. The next phase begins.

### D-2: What a new scan says about a finding

`scanned` asks for each finding of the plan whether its place is still weak. It compares places and never items: the kind of weakness, the file, [the code](01-plan-record.md#d-7-the-file) without its line, and for an entry point its name. A function without a route is compared without a name, because its saved name has the line in it. An open finding of any status counts, also a Review item.

| Result | When |
|---|---|
| `found` | The new scan has as many findings at this place as the plan. Most often that is one |
| `not_read` | It is not found, and the scan was limited and did not read all its entry points. What was known before stays |
| `missing` | Anything else |

**Missing is not yet gone.** Something in the new scan can hide a weak line. `scanned` writes each such thing as one **question**, with the findings that it concerns:

| `cause` | The question | It concerns |
|---|---|---|
| `new_finding` | The plan does not have this finding. Is it one of these, edited, moved or reached by a renamed route? | Each missing finding with the same code, or with the same kind of weakness in the same file or at the same entry point |
| `new_gap` | The scan could not read something here, and the plan does not have this gap. Does one of these stand there now? | Each missing finding. For a gap of an entry point only the findings there |
| `fewer` | The same line stood here several times, and now fewer times. Which one is left? | The findings at this place |
| `file_not_listed` | The scan does not say that it read this file. Is the weakness still there? | The missing findings of this file |

- **The Agent answers a question once,** for all its findings: it looks at the one place that the question names, and says with `looked` which of them are still there.
- **A missing finding is `gone`** when it is in no question, or when all its questions are answered and no answer names it as still there.
- **Gone stays gone** until a scan finds it again. A later scan asks nothing more about it. So a new gap in another file never opens an item again.
- **A gap is what the scan itself says it could not read.** It is new when [the plan](01-plan-record.md#d-7-the-file) does not have one of its kind in this file. Every kind counts, so no list of kinds can miss one. **Example:** a repair adds `await using` to a file, and the scan cannot read that file any more. Its weak line is missing, and the Agent is asked to look into that file.

*Tried on 2027-01-01 with the 11 published scans:*

- Each scan against itself: all 1,111 findings are `found`, and there is no question.
- Each of the 251 findings to repair was changed alone. Taken out, 238 are gone at once and 13 after one question: for 8 the same line stands there twice, and 5 lie in settings files that the scan does not list. Edited, moved to another file, or saved with another kind of weakness, each of the 251 is in a question. With a new name for the entry point, 213 are in a question, and the 38 in shared code, settings and functions without a route are `found`. No other finding became gone.
- **All 251 taken out at once, and one new gap in each application:** 15 questions in all, 11 for the gaps and 4 for the files. After the answers a second scan with that gap asks nothing, and all 251 are still gone.

*Rejected:* connecting items, and counting the findings in each. It was written here before, and called 5 items of an unchanged juice-shop gone.
*Rejected:* deciding each finding anew in each scan, with "unclear" as a result. One new gap in any file made all findings unclear, also those of finished items.

`scanned` adds one entry to `scans`, in [the form of 02](02-work-file-and-commands.md#d-1-the-two-files): the time, the commit, the checksum of the findings, the digest of each file that it read, the fixes that were merged, the results and the questions.

- **No problem key and no id of the scan is used,** because both change with each edit above the line.
- **An item that nobody worked on can be done,** because shared code was repaired. Its findings are settled as `cleared`, and the page names the item that cleared them.
- **Gone, and no merged fix explains it:** the page says so, and a person looks.
- **Brought back later:** a scan finds it at the same place, or it is a new finding.
- **A new finding** stands in the list "New since the plan", with the item of the plan that has the same home, when there is one. It comes into the next plan and holds nothing back. When that item is not merged yet, the Agent names the new finding in its pull request, so the reviewer and the owner see whether the fix made it.
- **A second fix after the last phase** gets a small pull request for the progress of its own, merged after its scan.
- **A new plan is made** when the last phase is done and no second fix is open, or when the owner asks for it: [`make --replace`](02-work-file-and-commands.md#d-3-the-commands). What was left open is found again by the scan. Decisions for the whole project stand in the preferences (D-5).

### D-3: What waits for what

- A route on shared code of an **earlier** phase starts from the merged repair, after the scan. When nothing is left there, no specification is written.
- A route on shared code of the **same** phase can have its specification written at once. Its fix stacks.
- Browser and server items do not wait for each other, unless a specification says that a repair changes what goes between them.

### D-4: One protection for many routes

The plan already has the offer as an [item without findings](01-plan-record.md#d-5-one-protection-for-many-routes-is-an-item-without-findings). Here the Agent learns to work with it:

- Its specification lists every route that it covers, and each that is meant to stay open to anyone.
- The covered routes stand on it. In a later phase they start after the scan, and what the protection repaired is settled as `cleared`. In the same phase their specification answers it with `repair` and names the protection in `by`. A route with nothing else to repair then has no fix of its own. A further finding of such a route stays in its item and is repaired there.
- When the owner takes it out again, nothing else changes: each route still has its findings.

### D-5: An answer for the whole project

When an answer holds for more than one item, such as "another person's record gives 404", the Agent offers to write it into `.zazzles/standards/project-preferences.md`, in the form of [owner decisions](../../agent/owner-decisions.md). Later specifications name that line and do not ask again.

## Scope

**In:** `scanned`, the texts for D-4 and for the end of a phase on the card, the guide. No schema changes: `scans` has its form since 02.
**Out:** a scan that starts by itself, CI, a comparison of scans outside a plan.

## Acceptance

All tests are new. The second scans are small fixtures, so no model is asked.

| # | What holds | Test |
|---:|---|---|
| 1 | One case for each row of D-2, also a limited scan, and a file that the scan cannot read any more. An item that is done stays done when a second scan has a new gap in another file, and that scan asks nothing about it | `TestWhatANewScanSays` |
| 2 | Each of the 11 published scans against its own plan: everything is `found` | `TestSameScanFindsEverything` |
| 2a | For each finding to repair of the 11 scans: taken out, edited, moved, with another route name, with another kind of weakness. Then all taken out with one new gap, and a second scan. The numbers are those of D-2, and nothing that is still there is gone | `TestNothingWeakIsGone` |
| 2b | Five entry points with one name, one of them weak. A sixth is added above them: the weak one is `found` | `TestSameNameStaysFound` |
| 3 | A merged shared fix makes a route of a later phase `gone`, with the item that cleared it | `TestSharedFixClearsARoute` |
| 4 | A new finding stands in the list with its item, and the item can still go to its end | `TestNewFinding` |
| 5 | The plan has the same bytes after two more scans | `TestPlanStaysThroughTheScans` |
| 6 | The offer of D-4 taken, taken out again, and not taken. A covered route with a further finding goes to its end. No finding is in two items | `TestOneProtectionForManyRoutes` |
| 7 | The commands of the card for two phases, run as they stand there | `TestScanPlanTwoPhases` |

## Stop and ask

- A scan after a phase of a real application asks more questions than the phase has items. Then the Agent looks at too much by hand, and the rule is wrong.
