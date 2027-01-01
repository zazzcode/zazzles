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
| **Plan** (03a without, 03b with progress) | For each phase: specifications, fixes that stand alone, fixes on shared code, release and scan | The same, "Show the plan", and [in progress](mockups/tiered-plan-maple-shop-in-progress.html) |

`remediate scan-plan make` and each `set` draw it from plan, phases and work file. The [proposal](../../../proposals/code-scan-remediation-plan.md#choose-the-first-page) says what stands on it, and the [standard of the page](../../../standards/remediation-plan-page.md) how it looks.
**Why one file:** the browser remembers the chosen JSON file for a page, and the owner has one link.

### D-2: Saving

- **One button, "Initialize plan", makes `remediation-phases.json`** (owner, 2027-01-01: it was not obvious that a place has to be chosen). It stands near the top, above the filters and checkboxes. From the first item in a phase until the file is saved it pulses, its box is yellow and stays in view while the page scrolls, and it stands still for a person who asked their system for less motion. Beside it stand the reason, and three steps: click, go to the folder, save. The click also copies the folder, because a Mac hides one that starts with a dot.
  ![Before the first save: a pulsing button in a yellow box, with three steps](mockups/initialize-plan-before.png)
- **After that it is grey and says "Plan initialized"** (owner, 2027-01-01). That needs a write that worked: when the first one fails, the button stays as it was. Each change is written at once, and a green line says "Saved to … at …". A yellow one says that a change is not in the file. The bar at the bottom repeats it, and "Save to another file" is a button of its own.
  ![After the first save: a grey button in a green box](mockups/initialize-plan-after.png)
- **A file that is there already is opened** with its own button, "Open a saved file". When the browser does not allow writing to it, nothing is opened, and the phases and the file chosen before stay as they are. A browser empties a file that is chosen for saving, so the page says this beside the button.
- **Replaced phases come back with one click.** "Open a saved file", the suggestion, and "the file" as the answer below replace all phases. The page keeps the old ones in the browser and shows "Bring back the phases from before" with their number. A second click changes back.
- **Nothing is written when the page is opened.** The browser remembers the phases, the chosen file, and the text that it wrote last.
- **Before each write the page reads the file.** When it is neither empty nor what this browser wrote last, and has other phases, the page stops and asks which ones count: the file, or this page. Until then it writes nothing.
- A browser that cannot write to a chosen file gets a download button. After a download the line is green, and it turns yellow with the next change.
- When the browser refuses a file that was chosen before, "Save to another file" stays possible.
- The file is refused as a whole when it is of another plan, has an unknown item or an item in two phases. It is not changed then.
- The page shows the folder for the file, with a button that copies it.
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
| 6a | The button pulses only while there is a choice and no file, it is grey and the steps are gone after the first save, and both come back when the file is gone. A first write that fails leaves the button as it was | The same |
| 6b | A file that the browser does not allow to write is not opened, and the file chosen before keeps its phases. The phases before "Open a saved file" and before the suggestion come back with one click, in the page and in the file, also after the same click twice. "Show the plan" and "Back to the phases" go there and back | The same |
| 6c | Without the function for saving: after a download nothing is called open until the next change | The same |
| 7 | An item with a merged fix cannot be moved. One with an open specification can, and keeps its pull request | `TestMergedItemStays` |
| 8 | After some work the page shows each state of both pull requests, each answer and each decision | `TestScanPlanPageAfterTheWork` |

## Stop and ask

- The real file dialog of Chrome does not work on a page from the disk. Then the download button is the only way, and the owner decides whether that is enough.
