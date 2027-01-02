# Code Scan remediation plan page

`remediation-plan.html` is a self-contained page drawn from a saved Code Scan plan.
Open it directly from disk in a browser to group items into ordered phases and save
`remediation-phases.json` for the Agent. No server and no network access are used.

## Saving your phases

### Which folder holds the files

By default `remediate scan-plan make` writes both `remediation-plan.json` and
`remediation-plan.html` into `.zazzles/plans/scan/` inside the target application
(or the custom folder set in `plans.scan_folder` of `.zazzles/settings.yaml`). Save
`remediation-phases.json` in that same folder so the Agent can read it.

### First save: Initialize plan

1. Pick one or more items for Phase 1 (or click **Start from the suggestion**).
2. A yellow saving panel stays visible near the top until your choices are written to disk.
3. Click **Initialize plan**. When opened directly from disk (`file://`), the button copies
   the exact local folder path to your clipboard and opens the browser's save dialog.
4. Reach the hidden `.zazzles/plans/scan/` folder in the save dialog:
   - **macOS:** press `⇧⌘G`, paste the copied folder path, press Return, and save
     `remediation-phases.json`.
   - **Windows:** click the dialog's address bar, paste the copied folder path, press
     Enter, and save `remediation-phases.json`.
5. You can also click the inline **Copy** button next to the `.zazzles/plans/scan/` pill
   at any time.

### How to tell saving worked

After the first write succeeds, the yellow panel collapses into a green bar:

- `Auto-saving to remediation-phases.json · HH:MM:SS`
- Every subsequent checkbox click saves automatically without opening the dialog again.
- The setup footer and pulsing **Initialize plan** button disappear, and **Change file**
  becomes available.

If your browser does not support direct file writing (for example Firefox or Safari),
the button reads **Download phases JSON**. Download the file and move it into
`.zazzles/plans/scan/`; the bar turns green until your next change.

### Reloading the page

Browsers remember the file handle in IndexedDB, but after a reload they pause write
permission until you interact with the page:

- Nothing is written when you open or reload the page.
- Click **Reconnect remediation-phases.json** (or make a change and accept the browser's
  permission prompt) to resume auto-saving.
- If someone else edited `remediation-phases.json` since your last write, the page pauses
  before writing and asks which version counts: **The file** or **This page**.

### Opening an existing file and Undo

- To load an existing `remediation-phases.json`, click **Open existing file** (do not use
  **Initialize plan**, because a browser's save dialog empties an existing file).
- Whenever **Open existing file**, **Start from the suggestion**, or choosing **The file**
  replaces your current phases, a compact **↩ Undo (N)** button appears on the top-right
  of the saving bar. Click it to restore the previous phases, or click again to toggle back.

## Commands

```sh
remediate scan-plan make --findings FILE [--target DIR] [--plans DIR] [--name APP]
remediate scan-plan draw [--target DIR] [--plans DIR]
```

`make` writes `remediation-plan.json`, draws `remediation-plan.html`, and prints the plans
folder and the **Initialize plan** next step. `draw` redraws `remediation-plan.html` from
the saved plan, optional `remediation-phases.json`, and optional `remediation-work.json`.

## Reading progress after work begins

Once `remediation-work.json` exists alongside the plan, `remediate scan-plan set` and
`remediate scan-plan draw` include live progress on the same page:

- **To look at** at the top lists every item where the last whole scan missed a finding that
  the Agent has not verified yet.
- **Open decisions** at the top collects unanswered questions across all items; inside each
  item card, open questions appear in amber **Decision required** boxes and answered decisions
  show their answer, date, and scope.
- **Per-part progress** shows how many shared-code items, entry points, and Review items are
  done or answered in each part.
- **Merged, not scanned again** marks a merged fix until a later whole scan verifies the result.
- **Still to release** lists unmerged follow-up fixes (`fix-2`, etc.) after the last phase.
- **Moving items after work starts:** only an item whose fix is merged stays locked in its
  phase (its checkbox is removed). Any other item — including one with an open specification —
  can still be moved to another phase and keeps its pull requests and answers; phase edits take
  effect for the Agent at its next `show`.

