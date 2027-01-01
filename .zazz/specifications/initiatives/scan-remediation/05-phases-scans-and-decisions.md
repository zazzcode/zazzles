# Code Scan remediation 05: phases, new scans and decisions

[Initiative](index.md) · [Shared rules](implementation-plan.md#shared-rules) · **Needs:** [04](04-specification-and-two-pull-requests.md), and the owner's approval of each changed text

[Capability](#capability) · [Decisions](#decisions) · [Scope](#scope) · [Acceptance](#acceptance) · [Stop and ask](#stop-and-ask)

## Capability

After a phase the application is scanned again, and the same plan shows what is gone. The next phase starts from there.

## Decisions

### D-1: The end of a phase

1. The owner merges the specifications and fixes that are ready. What is not ready moves to the next phase.
2. The merged commit is scanned once as a whole. The owner starts it, or allows it, because it costs model requests. During a phase only a route whose code changed is [scanned alone](../../../../docs/scan/running-scans.md#rescan-one-caller-during-a-repair).
3. The Agent runs `remediate scan-plan scanned --findings FILE --commit SHA`. The page is drawn again, and the pull request of the phase is merged.
4. The next phase begins.

### D-2: What a new scan says about an item

`scanned` connects by the [id that says what an item is](01-plan-record.md#d-3-the-id-of-an-item-says-what-it-is), and the findings by problem key, then by kind of weakness in that item. It adds to `scans` the time, the commit, the checksum of the findings, and for each item one of:

| Result | When | What the page shows |
|---|---|---|
| `gone` | The scan read the place, and none of its findings is left, except those left open | Checked off as `repaired` when its fix is merged, or as `cleared` when another item repaired shared code that it runs through. Otherwise "gone, and nobody knows why", for a person to look at |
| `fewer` | Some are left | What is left |
| `same` | All are left | "Merged, and still found", when the fix is merged |
| `not_connected` | The route or function is not there any more, or two fit | The facts, and that a person looks at it |
| `not_scanned` | The scan was limited and did not read it, or did not finish it | The last result stays |

- **A Review item that was answered** may still be in the scan. The item stays closed as `answered`, as long as its code did not change.
- **Missing is not repaired.** Only a scan that read the entry point can say `gone`. A limited scan or one with open requests says `not_scanned` for the rest.
- **An item that nobody worked on can be `gone`,** because shared code was repaired. It is closed as `cleared`, and the reason names the item that cleared it.
- **A finding that the plan does not have** stands in a list "New since the plan". When it lies in an item whose fix is open, that fix cannot be `ready`.
- **A new plan is made** when the last phase is done, or when the owner asks for it. `make --replace` then carries over the decisions and what was left open.

### D-3: What waits for what

- A route on shared code of an **earlier** phase starts from the merged repair, after the scan. When nothing is left there, no specification is written.
- A route on shared code of the **same** phase can have its specification written at once. Its fix stacks.
- Browser and server items do not wait for each other, unless a specification says that a repair changes what goes between them.

### D-4: One protection for many routes

When three or more routes of one part have the same kind of weakness and the same repair, and that repair is a check before the code of the route, the page offers one shared item for them. It is an open decision, not a change of the plan.

- **Yes:** the owner puts it into a phase in place of the routes' findings. Its specification lists every route, and each that is meant to stay open to anyone.
- **No, or no answer:** each route stays an item.

The number three and the kinds of repair are [open](implementation-plan.md#open). The build counts first how many offers the 11 samples give.

### D-5: An answer for the whole project

When an answer holds for more than one item, such as "another person's record gives 404", the Agent offers to write it into `.zazzles/standards/project-preferences.md`, in the form of [owner decisions](../../agent/owner-decisions.md). Later specifications name that line and do not ask again.

## Scope

**In:** `scanned`, D-4 in plan, phases and page, the texts for it on the card, the guide.
**Out:** a scan that starts by itself, CI, a comparison of scans outside a plan.

## Acceptance

All tests are new. The second scans are small fixtures, so no model is asked.

| # | What holds | Test |
|---:|---|---|
| 1 | One case for each row of D-2, also a limited scan | `TestWhatANewScanSays` |
| 2 | A route with edited lines is connected. One with another path is `not_connected` and stays on the page | `TestItemsAreConnected` |
| 3 | A merged shared fix makes a route of a later phase `gone`, with the item that cleared it | `TestSharedFixClearsARoute` |
| 4 | A new finding in an item holds its fix back from `ready`. Elsewhere it is only listed | `TestNewFinding` |
| 5 | The plan has the same bytes after two more scans | `TestPlanStaysThroughTheScans` |
| 6 | The offer of D-4 taken and not taken. No finding is in two items | `TestOneProtectionForManyRoutes` |
| 7 | The commands of the card for two phases, run as they stand there | `TestScanPlanTwoPhases` |

## Stop and ask

- More than one item in ten of a real application is `not_connected`. Then the id of D-3 in 01 is wrong, and not the number.
