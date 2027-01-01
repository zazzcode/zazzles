# Code Scan remediation 03: the page

[Initiative](index.md) · [Shared rules](implementation-plan.md#shared-rules) · [Mockups](mockups/README.md) · **Needs:** [02](02-work-file-and-commands.md)

[Capability](#capability) · [Decisions](#decisions) · [Scope](#scope) · [Acceptance](#acceptance) · [Stop and ask](#stop-and-ask)

## Capability

The owner opens one file in a browser, makes phases, and later sees on the same page what became of each item. No server and no network are needed.

## Decisions

### D-1: One file with two views

| View | What it is for | Mockup |
|---|---|---|
| **Choose** (03a) | The counts of each part, all items, phases, groups, filters, the suggestion | [Own phases](mockups/own-phases-juice-shop.html) |
| **Plan** (03a without, 03b with progress) | For each phase: specifications, fixes that stand alone, fixes on shared code, and scan again (release cadence is the owner's choice) | The same, "Show the plan", and [in progress](mockups/tiered-plan-maple-shop-in-progress.html) |

`remediate scan-plan make` and each `set` draw it from plan, phases and work file. The [proposal](../../../proposals/code-scan-remediation-plan.md#choose-the-first-page) says what stands on it, and the [standard of the page](../../../standards/remediation-plan-page.md) how it looks.
**Why one file:** the browser remembers the chosen JSON file for a page, and the owner has one link.

### D-2: Saving

- **One button, "Initialize plan", makes `remediation-phases.json`** (owner, 2027-01-01: it was not obvious that a place has to be chosen). It sits in a clean two-tier saving panel near the top, above the filters and checkboxes: a header row with a status dot, short bold status (`Not saved to a file yet`), calm one-line subtitle, and a compact top-right undo button; an uncluttered action row (`Initialize plan` + `Open existing file`); and a quiet setup footer with a copyable `.zazzles/plans/scan/` path pill, inline `Copy` button, and a concise OS-aware dialog hint (on Mac: `⇧⌘G` + paste). From the first item in a phase until the file is saved, `Initialize plan` pulses, the panel is yellow and stays in view while the page scrolls (below the fixed bottom bar's z-index), and it stands still for a person who asked their system for less motion. The click also copies the folder path (using the full local directory from `location.pathname` when opened over `file://`, without baking any local path into the HTML file).
- **After the first save that worked, the yellow panel collapses to a calm green bar** showing `Auto-saving to remediation-phases.json · HH:MM:SS` with quiet `Open existing file` and `Change file` actions (the setup footer and pulsing `Initialize plan` button hide). If the first write fails, the yellow panel and `Initialize plan` button stay as they were. Any unsaved state shows `Your plan choices are NOT saved. See the yellow box above.` in the bottom bar.
- **A file that is there already is opened** with its own button, `Open existing file`. When the browser does not allow writing to it, nothing is opened, and the phases and the file chosen before stay as they are.
- **Replaced phases come back with one click.** `Open existing file`, the suggestion, and "the file" in a conflict prompt replace all phases. The page keeps the old ones in the browser and shows a compact, low-emphasis `↩ Undo (N)` button on the top-right of the saving bar. A second click changes back.
- **Nothing is written when the page is opened.** The browser remembers the phases, the chosen file, and the text that it wrote last.
- **Before each write the page reads the file.** When it is neither empty nor what this browser wrote last, and has other phases, the page stops and asks which ones count: the file, or this page. Until then it writes nothing.
- A browser that cannot write to a chosen file gets a `Download phases JSON` button and download-and-move instructions in the footer. After a download the bar is green, and it turns yellow with the next change.
- When the browser refuses a file that was chosen before, `Change file` stays possible.
- The file is refused as a whole when it is of another plan, has an unknown item or an item in two phases. It is not changed then.
- The form of the file is [02 D-1](02-work-file-and-commands.md#d-1-the-two-files). The page writes no finding and no address into it.

### D-3: Once work began

- **Only an item whose fix is merged stays in its phase.** Its checkbox is gone, and its box says why.
- Every other item can be moved, also one that is begun. Its pull requests and answers go with it, and its box says "begun in phase 1". So a phase can end without an item that is late.
- What changed in the phases counts for the Agent at its next `show`. The page says so.

### D-4: The progress (03b)

- **A protection** stands in the list as an offer, with the routes that it covers. Taking it into a phase is the yes, and taking it out is the no. An offer that nobody took is not counted as open.
- Each part shows how much is done: shared code, entry points, Review items.
- **A later fix that is not merged** has a box of its own in the phase after the one before it, and after the last phase in a list "Still to release".
- Each box shows its [state](02-work-file-and-commands.md#d-2-done-is-worked-out-and-never-written) and its pull requests with link and state, the answer for each finding, and the decisions in the amber boxes of the standard. Open decisions also stand in a list at the top.
- The list of pull requests is a copy to read. Nothing is read back from it.
- "Merged, not scanned again" stands until a later scan shows the result.
- **"To look at"** is a list at the top: each item in which [the last whole scan misses something](05-phases-scans-and-decisions.md#d-2-what-a-new-scan-says-about-a-finding) that the Agent did not look at yet.
- A finding in shared code stands once, with the entry points that reach it.

### D-5: Safe to open

Names, paths and notes come from the scanned code, so they are shown as text and never as HTML. The page loads nothing, and its own script is allowed by its checksum alone. This is a difference to the [page standard](../../../standards/remediation-plan-page.md), whose script stores nothing. The standard gets one sentence for the page for choosing.
Without a script the plan, the links and the decisions can be read. Choosing needs the script, and the page says so.

### D-6: One style for both pages

Style sheet, header and boxes that both use have one owner, `internal/planpage/`. The pages of Audit keep their bytes.

## Scope

**In:** `agent/internal/scanplanpage/`, the shared parts of `internal/planpage/`, drawing in `make` and `set`, a page for each published sample, and the guide of the page. **The guide begins with saving:** which folder, how to reach it in the dialog of a Mac and of Windows, what a reload asks, and how to see that it worked. `make` prints the same folder and the name of the button.
**Out:** a server, a button that starts the Agent, a change of Audit's page.

## Acceptance

All tests are new, and the page tests of Audit pass unchanged.

| # | What holds | Test |
|---:|---|---|
| 1 | The same three files give the same bytes | `TestScanPlanPageIsTheSame` |
| 1a | The commands make plan and page from the saved scan of a real application, such as juice-shop. Nothing comes from the mockup | `TestScanPlanFromARealScan` |
| 2 | The counts of each part are those of the plan, in all 11 samples | `TestScanPlanPageCounts` |
| 3 | Headings name the entry points that exist, for an application with HTTP routes alone, and for one with two kinds | `TestHeadingsNameWhatIsThere` |
| 4 | A name with HTML, a script or a wrong address is shown as text or refused | `TestScanPlanPageHostileText` |
| 5 | The page allows no address of a network, and the checksum of its script is right | `TestScanPlanPageLoadsNothing` |
| 6 | In a browser: three phases, a reload, a file that is newer, a deleted file and a file of another plan behave as in D-2 | A test in a headless browser, and by hand in Chrome from the disk |
| 6a | `Initialize plan` pulses only while there is a choice and no file; after the first save it collapses to the green auto-saving bar without the setup footer, and both return when the file is gone. A first write that fails leaves the yellow panel and button as they were | The same |
| 6b | A file that the browser does not allow to write is not opened, and the file chosen before keeps its phases. The phases before `Open existing file` and before the suggestion come back with one click on `↩ Undo (N)`, in the page and in the file, also after the same click twice. "Show the plan" and "Back to the phases" go there and back | The same |
| 6c | Without the function for saving: after a download nothing is called open until the next change | The same |
| 7 | An item with a merged fix cannot be moved. One with an open specification can, and keeps its pull request | `TestMergedItemStays` |
| 8 | After some work the page shows each state of both pull requests, each answer and each decision | `TestScanPlanPageAfterTheWork` |

## Stop and ask

- The real file dialog of Chrome does not work on a page from the disk. Then the download button is the only way, and the owner decides whether that is enough.
