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

### D-2: What a new scan says about an item

`scanned` takes the homes of the new scan, as [01](01-plan-record.md#d-2-items-are-the-homes-that-exist-already) does, and puts each of its findings into an item **of the plan**. The first that fits:

1. Settings of the same files: that `setting`.
2. Code inside a function that is a `function` item, by file and name: that item.
3. An entry point with the same kind and name in the same part: that `entry`. Poor practice goes to the item that has this entry point in `also_for` and that file.
4. Otherwise it is new since the plan.

**Items with the same id but for the number are looked at together.** Nothing tells five `POST /api/Users` apart after an edit. So one of them counts as free of a kind of weakness only when none of that name has it any more.

It adds to `scans` the time, the commit, the checksum of the findings, the digest of each file that it read, and for each item one of these. They are counted for each kind of weakness in the item:

| Result | When | What the page shows |
|---|---|---|
| `gone` | The scan read the place, and finds no more of any kind than were answered with `no_change`, `no_repair` or `left_open` | Each other finding is settled as [repaired or cleared](02-work-file-and-commands.md#d-2-done-is-worked-out-and-never-written). When neither fits: "gone, and nobody knows why", for a person to look at |
| `fewer` | Less than before, and more than that | What is left, by kind |
| `same` | As many as before | "Merged, and still found", when the fix is merged |
| `not_connected` | An entry point with that name is not there any more. For a function: its file or all its routes are not there any more, or it had no route | The facts, and that a person looks at it |
| `not_scanned` | The scan was limited and did not read it, or did not finish it | The last result stays |

- **No problem key and no id of the scan is used,** because both change with each edit above the line.
- **Missing is not repaired.** Only a scan that read the entry point can say `gone`. A limited scan or one with open requests says `not_scanned` for the rest.
- **An item that nobody worked on can be `gone`,** because shared code was repaired. Its findings are settled as `cleared`, and the page names the item that cleared it.
- **A finding that the plan does not have** stands in a list "New since the plan". When it lies in an item whose fix is open, that fix cannot be `ready`.
- **A new plan is made** when the last phase is done, or when the owner asks for it: [`make --replace`](02-work-file-and-commands.md#d-3-the-commands). What was left open is found again by the scan. Decisions for the whole project stand in the preferences (D-5).

### D-3: What waits for what

- A route on shared code of an **earlier** phase starts from the merged repair, after the scan. When nothing is left there, no specification is written.
- A route on shared code of the **same** phase can have its specification written at once. Its fix stacks.
- Browser and server items do not wait for each other, unless a specification says that a repair changes what goes between them.

### D-4: One protection for many routes

The plan already has the offer as an [item without findings](01-plan-record.md#d-5-one-protection-for-many-routes-is-an-item-without-findings). Here the Agent learns to work with it:

- Its specification lists every route that it covers, and each that is meant to stay open to anyone.
- The covered routes stand on it. In a later phase they start after the scan, and what the protection repaired is settled as `cleared`. A further finding of such a route stays in its item and is repaired there.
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
| 1 | One case for each row of D-2, also a limited scan | `TestWhatANewScanSays` |
| 2 | A route with edited lines is connected. One with another path is `not_connected` and stays on the page. A route that is repaired but for its Review item is `gone` | `TestItemsAreConnected` |
| 2a | Five entry points with one name, one of them weak. A sixth is added above them: nothing is `gone` while one of them still has the weakness | `TestSameNameIsOneGroup` |
| 3 | A merged shared fix makes a route of a later phase `gone`, with the item that cleared it | `TestSharedFixClearsARoute` |
| 4 | A new finding in an item holds its fix back from `ready`. Elsewhere it is only listed | `TestNewFinding` |
| 5 | The plan has the same bytes after two more scans | `TestPlanStaysThroughTheScans` |
| 6 | The offer of D-4 taken, taken out again, and not taken. A covered route with a further finding goes to its end. No finding is in two items | `TestOneProtectionForManyRoutes` |
| 7 | The commands of the card for two phases, run as they stand there | `TestScanPlanTwoPhases` |

## Stop and ask

- More than one item in ten of a real application is `not_connected`. Then the id of D-3 in 01 is wrong, and not the number.
