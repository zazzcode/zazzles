# Code Scan remediation 05: phases, new scans and decisions

[Initiative](index.md) · [Shared rules](implementation-plan.md#shared-rules) · **Needs:** [04](04-specification-and-two-pull-requests.md), and the owner's approval of each changed text

[Capability](#capability) · [Decisions](#decisions) · [Scope](#scope) · [Acceptance](#acceptance) · [Stop and ask](#stop-and-ask)

## Capability

After a phase the application is scanned again, and the same plan shows what is gone. The next phase starts from there.

## Decisions

### D-1: The end of a phase

1. The owner merges the specifications and fixes that are ready. What is not ready the owner moves to the next phase on the page, with its pull requests and answers.
2. The merged commit is scanned once as a whole. The owner starts it, or allows it, because it costs model requests. During a phase only a route whose code changed is [scanned alone](../../../../docs/scan/running-scans.md#rescan-one-caller-during-a-repair).
3. The Agent runs `remediate scan-plan scanned --findings FILE --commit SHA`. The page is drawn again.
4. The Agent looks once at each item in "To look at" and says with `looked` what is still there (D-2).
5. The owner merges the pull request of the phase. The results and the looks are in it, also for the last phase.
6. The next phase begins.

### D-2: What a new scan says about a finding

`scanned` asks for each finding of the plan whether its place is still weak. It compares places and never items: the kind of weakness, the file, [the code](01-plan-record.md#d-7-the-file) without its line, and for an entry point its name. A function without a route is compared without a name, because its saved name has the line in it. An open finding of any status counts, also a Review item.

| Result | When |
|---|---|
| `found` | The new scan has at least as many findings at this place as the plan. Most often that is one |
| `missing` | The new scan has none there |
| `fewer` | The same line stood there several times, and the new scan has some of them. Which ones, a scan cannot say |

**Missing is not yet gone.** A weak line can be edited, moved, reached by a renamed route, or stand where the scan can no longer read. So the scan never decides this. **The Agent looks once at each item with something missing,** and says with `looked` which of its weaknesses are still there.

- **`gone`** means that a whole scan misses the finding and that the Agent looked and did not name it as still there.
- **Gone holds** until a scan finds it again. No later scan asks about it, whatever else changed in the application.
- **Still there** holds until the next whole scan. When that one misses it too, the Agent looks again.
- **Several equal lines** are looked at together. When a later scan has more of them than were left, also a limited one, all of them are looked at again.
- **Only a whole scan can miss something.** A limited one, such as that of one route, can only show that a finding is still there, or a new one.
- **What helps to look:** `show --item` gives the old place, and each finding in `new` with the same code, or with the same kind in the same file or at the same entry point. These are hints, and decide nothing.

*Tried on 2027-01-01 with the 11 published scans, as a simulation:*

- Each scan against itself: all 1,111 findings are `found`, and there is nothing to look at.
- Each of the 251 findings to repair was taken out alone. That costs one look each, and without it none is gone.
- Everything is repaired, and each item is looked at once. A second scan then asks nothing, and all 251 stay gone.
- **440 random lives of a plan with 8 scans each:** lines were repaired, hidden from the scan and brought back, and some scans were limited. At no time was a finding gone that the scan had only missed. What stays open is a line that was gone, came back, and that no whole scan has seen yet.

*Rejected:* a list of what can hide a weak line, such as a new finding nearby or a file that the scan cannot read, with a question only then. Four reviews each found one more way, such as a line that moved into a loop. It saves looks, and a wrong "gone" is the one mistake that this page must not make.
*Rejected:* connecting items, and counting the findings in each. It called 5 items of an unchanged juice-shop gone.

`scanned` adds one entry to `scans`, in [the form of 02](02-work-file-and-commands.md#d-1-the-two-files): the time, the commit, the checksum of the findings, the digest of each file that it read, the fixes that were merged, and the results. The same scan a second time takes the place of its entry.

- **No problem key and no id of the scan is used,** because both change with each edit above the line.
- **An item that nobody worked on can be done,** because shared code was repaired. Its findings are settled as `cleared`, and the page names the item that cleared them.
- **Gone, and no merged fix explains it:** the page says so, and a person looks.
- **A new finding** stands in the list "New since the plan", with the item of the plan that has the same home, when there is one. It comes into the next plan and holds nothing back. When that item is not merged yet, the Agent names the new finding in its pull request, so the reviewer and the owner see whether the fix made it.
- **A later fix after the last phase** gets a small pull request for the progress of its own, merged after its scan and the look.
- **A new plan is made** when the last phase is done and no fix is open, or when the owner asks for it: [`make --replace`](02-work-file-and-commands.md#d-3-the-commands). What was left open is found again by the scan, or carried over when the scan misses it. Decisions for the whole project stand in the preferences (D-5).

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
| 1 | One case for each row and each rule of D-2, with several scans in a row: a limited scan before and after a whole one, "still there" twice and then a repair, two equal lines of which one comes back, also in a limited scan, a new finding in a limited scan, and a done item that no later scan asks about | `TestWhatANewScanSays` |
| 2 | Each of the 11 published scans against its own plan: everything is `found` | `TestSameScanFindsEverything` |
| 2a | Each finding to repair of the 11 scans, taken out alone: it is `missing`, and no finding is gone before a look. All taken out: one look for each item, and none after a second scan | `TestNothingWeakIsGone` |
| 2b | Five entry points with one name, one of them weak. A sixth is added above them: the weak one is `found` | `TestSameNameStaysFound` |
| 3 | A merged shared fix makes a route of a later phase `gone`, with the item that cleared it | `TestSharedFixClearsARoute` |
| 4 | A new finding stands in the list with its item, and the item can still go to its end | `TestNewFinding` |
| 5 | The plan has the same bytes after two more scans | `TestPlanStaysThroughTheScans` |
| 6 | The offer of D-4 taken, taken out again, and not taken. A covered route with a further finding goes to its end. No finding is in two items | `TestOneProtectionForManyRoutes` |
| 7 | The commands of the card for two phases, with `looked`, run as they stand there | `TestScanPlanTwoPhases` |

## Stop and ask

- A scan after a phase misses findings in more items that nobody worked on than in those of the phase. Then two scans of the same code differ too much, and the looks cost more than they give.
