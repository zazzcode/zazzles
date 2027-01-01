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

`scanned` asks for each finding of the plan whether its place is still weak. It compares places and never items: the kind of weakness, the file, [the code](01-plan-record.md#d-7-the-file) without its line, and for a route its name. An open finding of any status counts, also a Review item.

| Result | When |
|---|---|
| `found` | The new scan has as many findings at this place as the plan. Most often that is one |
| `gone` | It has none there, and no **new** finding that could be the same one |
| `unclear` | Anything else: fewer of several equal places, or a new finding that could be the same one. The Agent looks at the code and says with `looked` what it is, with file and line |
| `not_read` | The scan was limited and did not read all entry points of the finding. The result of the scan before stays |

**A new finding is one that the plan does not have. It could be the same one** when it has the same code, or the same kind of weakness in the same file or at the same entry point. So a weak line that was edited, moved into a helper, or reached by a renamed route is never called gone.

*Tried on 2027-01-01 with the 11 published scans:* each scan against itself gives `found` for all 1,111 findings. Then each of the 251 findings to repair was changed alone. Taken out, 243 are `gone` and 8 `unclear`, because the same line stands there twice. Edited, moved to another file, or saved with another kind of weakness, all 251 are `unclear`. With a new name for the route, 223 are `unclear`, and the 28 in shared code and settings are `found`. In no case another finding became `gone`.

*Rejected:* connecting items, and counting the findings in each. It was written here before, and called 5 items of an unchanged juice-shop gone.

`scanned` adds one entry to `scans`, in [the form of 02](02-work-file-and-commands.md#d-1-the-two-files): the time, the commit, the checksum of the findings, the digest of each file that it read, the items whose fixes were merged, and the results.

- **No problem key and no id of the scan is used,** because both change with each edit above the line.
- **An item that nobody worked on can be done,** because shared code was repaired. Its findings are settled as `cleared`, and the page names the item that cleared them.
- **Gone, and no merged fix explains it:** the page says so, and a person looks.
- **A new finding** stands in the list "New since the plan", with the item of the plan that has the same home, when there is one. When the fix of that item is open, it cannot be `ready`.
- **A new plan is made** when the last phase is done, or when the owner asks for it: [`make --replace`](02-work-file-and-commands.md#d-3-the-commands). What was left open is found again by the scan. Decisions for the whole project stand in the preferences (D-5).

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
| 1 | One case for each row of D-2, also a limited scan, and `looked` | `TestWhatANewScanSays` |
| 2 | Each of the 11 published scans against its own plan: everything is `found` | `TestSameScanFindsEverything` |
| 2a | For each finding to repair of the 11 scans: taken out, edited, moved, with another route name and with another kind of weakness. The numbers are those of D-2, and nothing that is still there is `gone` | `TestNothingWeakIsGone` |
| 2b | Five entry points with one name, one of them weak. A sixth is added above them: the weak one is `found` | `TestSameNameStaysFound` |
| 3 | A merged shared fix makes a route of a later phase `gone`, with the item that cleared it | `TestSharedFixClearsARoute` |
| 4 | A new finding in an item holds its fix back from `ready`. Elsewhere it is only listed | `TestNewFinding` |
| 5 | The plan has the same bytes after two more scans | `TestPlanStaysThroughTheScans` |
| 6 | The offer of D-4 taken, taken out again, and not taken. A covered route with a further finding goes to its end. No finding is in two items | `TestOneProtectionForManyRoutes` |
| 7 | The commands of the card for two phases, run as they stand there | `TestScanPlanTwoPhases` |

## Stop and ask

- More than one finding in ten of a real application is `unclear` after a phase. Then the Agent looks at too much by hand, and the rule is wrong.
