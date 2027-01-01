# Mockups of the Code Scan remediation plan

[Initiative](../index.md) · [Workflow guide](../workflow.md) · [Implementation plan](../implementation-plan.md)

Each page is one file without a network. Download it and open it in a browser. None was made by Zazzles itself.

| Page | What it shows | Its data | Used by |
|---|---|---|---|
| [Own phases, juice-shop](own-phases-juice-shop.html) | **The page as decided:** counts for each part, phases of the owner, saving to a file, the plan that follows | The published scan of juice-shop | [Proposal](../../../../proposals/code-scan-remediation-plan.md), [03](../03-plan-page.md) |
| Saving: [before the first save](initialize-plan-before.png), [after it](initialize-plan-after.png) | Two pictures of that page: "Initialize plan" and "Open a saved file", as the owner chose them on 2027-01-01 | The same | [03](../03-plan-page.md#d-2-saving) |
| [In progress, maple-shop](tiered-plan-maple-shop-in-progress.html) | The same kind of page after some work: both pull requests, answers, decisions, items cleared by shared code | Made up | [02](../02-work-file-and-commands.md), [03b](../03-plan-page.md#d-4-the-progress-03b) |
| [Before the work, maple-shop](tiered-plan-maple-shop.html) | Settings, middleware, one protection for many routes, and open decisions before the work | Made up | [05](../05-phases-scans-and-decisions.md#d-4-one-protection-for-many-routes) |
| [First draft, juice-shop](first-draft-juice-shop.html) | "Waves" in a fixed order. **Not followed.** The owner wishes to keep it, to compare | The scan of 2026-12-24 | Nobody |

## Save your phases

The page cannot write a file before you chose it once. This is a rule of the browser.

1. Put an item into a phase. The button **Initialize plan**, near the top, begins to pulse.
2. Click it. It copies the folder and opens the file dialog.
3. Go to `.zazzles/plans/scan/` in the application. On a Mac press Shift, Command and G, paste and press Return, because the Mac hides a folder that starts with a dot.
4. Keep the name `remediation-phases.json` and save.

The button turns grey, and a green line says "Saved to remediation-phases.json". From then on every change is saved by itself. After a reload Chrome may ask once more. This works in Chrome. Firefox and Safari download the file instead.

"Open a saved file" and "Start from the suggestion" replace all phases. **Bring back the phases from before** undoes that.

## What does not hold in the two maple-shop pages

They are from the first draft of 2026-12-31, and the [proposal](../../../../proposals/code-scan-remediation-plan.md#two-drafts-joined) says why it changed:

- Four fixed phases and their names. The owner makes the phases.
- The checkboxes with a text to copy. The page saves a file.
- The states of the specification, such as "awaiting approval", and the JSON at the beginning. [02](../02-work-file-and-commands.md) has the form that holds.

Slice 03b replaces both with a page that Go drew.
