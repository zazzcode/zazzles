# 350 H · A smaller report page

Shared code in Code Scan results · A · 2026-12-21. The project owner is the deliverable owner.
One tracked contract, one future draft from `report-page-size` to `stage`, human merge only.
**Proposal: it is built when the owner asks for it.** It sends no request to the decision model.
Lead with bounded contributors, local series log, no tracker.

## 0. Capability

### Why we need this

**Most reports are real scans that are never committed** (owner, 2026-12-21). They are opened
locally, and a large page opens and scrolls slowly: the page of the largest sample is 63.1 MB.
A smaller page is faster for every reader. For the published samples only, size has a second
cost: GitHub recommends less than 50 MB for one file and refuses more than 100 MB, and every
committed page stays in the history.

**No detail is removed.** Every text that a person or the remediation Agent can read in the page
today is still in the page afterwards, in the same section. Only repetition and markup are reduced:
a text that is printed many times is printed once, and the other places link to it.

**What was measured for this plan** (2026-12-21, free exports of the same saved reports with the
builds of each step, no scan and no model request):

| Page | Last published | Start of this bundle | After shared cards (03) | Before P2 | Today |
| --- | ---: | ---: | ---: | ---: | ---: |
| vulnpy | 39.4 MB | 54.4 MB | 67.0 MB | 63.0 MB | 63.1 MB |
| dvwa | 5.8 MB | 8.0 MB | 9.2 MB | 9.6 MB | 9.6 MB |
| juice-shop | 3.3 MB | 4.5 MB | 5.1 MB | 5.1 MB | 5.2 MB |

So slice P2 is not the cause. It added 0.2 to 0.4 percent. The growth has two older parts: the
changes merged between the last publication and the start of this bundle, and the shared cards of
step 03. The re-export of D2 was only the first time that both were seen.

**Where the bytes are today.** One page is 18 KB of style and script. Everything else is records.

| What repeats | vulnpy | dvwa | juice-shop |
| --- | ---: | ---: | ---: |
| **Raw saved records in “Full metadata values”.** Each entry's invocation record is printed whole. In vulnpy 2,214 records hold 4,572 closure parts, and only 1,157 of them differ. | 32.5 MB · 51% | 0.7 MB · 7% | 0.3 MB · 6% |
| **Source excerpts printed again.** An excerpt is printed once for each card, and the older record layout prints it every time. Printed once for the page it would save (the owner chose once per card and entry: dvwa 24 percent, juice-shop 9 percent): | 0.8 MB · 1% | 2.5 MB · 26% | 0.8 MB · 15% |
| **“What this answer means”.** The same question and meanings under every model answer, and again in two attributes. dvwa prints 659 KB of them, and 60 KB differ. | 1.6 MB · 2.5% | 0.8 MB · 8% | 0.2 MB · 3% |
| **Link targets of 64 hex digits.** Each link and each target carries a whole SHA-256. | 2.4 MB · 4% | 0.1 MB · 1% | 0.1 MB · 3% |
| **Equal evidence blocks** of the records of one problem. | 1.6 MB · 2.5% | 0.1 MB · 1% | 0.1 MB · 1% |
| **A marker attribute on every link** (`data-review-link`), 65,000 links in vulnpy. | 0.9 MB · 1.5% | 0.2 MB · 2% | 0.04 MB · 1% |
| **Quotes written as five characters** (`&#34;`) in text. | 7.1 MB · 11% | 0.5 MB · 5% | 0.1 MB · 2% |

Space between tags is 0.3 to 0.5 percent. It is not worth a change.

### What changes

Six changes to the page writer. Each prints a repeated text once and links to it.

1. **A part of a long value that repeats is printed once.**
2. **A source excerpt is printed once for each card and each entry.**
3. **An answer meaning is printed once for the page.**
4. **Equal evidence blocks of one problem are printed once.**
5. **A link target has 12 hex digits, not 64.**
6. **A link needs no marker attribute.**

A small example of change 2. The first record keeps the text. Every later use of the same excerpt,
anywhere in the page, is one line:

```html
<p class="technical">call_binding · app/util.py:45</p><pre id="review-excerpt-17">run(cmd)</pre>
…
<p class="technical">call_binding · app/util.py:45 · <a href="#review-excerpt-17">shown above</a></p>
```

**Expected sizes** (computed by rewriting the three exported pages with a script, not by a build;
expect a few percent of difference):

| Page | Today | After this step | Kept |
| --- | ---: | ---: | ---: |
| vulnpy | 63.1 MB | 34 MB | 54% |
| dvwa | 9.6 MB | 6.2 MB | 65% |
| juice-shop | 5.2 MB | 4.3 MB | 83% |

The saved report, SARIF, text output, every model request and every ID stay byte for byte as they
are. Only the HTML page changes.

### Review model

One independent pull request against `stage`. It needs no paid request. **It is built before the
published samples are exported again.** That export runs after [06](06-middleware.md) and
[07](07-middleware-report.md), as the owner decided on 2026-12-21. The step may be built before 06.
[07](07-middleware-report.md) then prints its new parts through the same writer, and the tests of
section 6 hold for them too.

## 1. Required reading

Read this file through section 13. Use [delivery order](README.md#delivery-order) and
[implementation gates](README.md#implementation-gates). Read
[the HTML rules of saved results](../../architecture/saved-results.md#html),
[HTML layout and interaction](350-result-columns.md#html-layout-and-interaction), the
[report walkthrough](350-repair-impact.md#html-navigation-for-a-shared-fix), the
[HTML standard](../../standards/html-reports.md) and the Agent's guide
`agent/assets/remediate/references/shared-code.md`, which sends the Agent to the page.
Check [the index](../../standards/index.yaml) again against section 3 before editing.

## 2. Invariants and cross-branch contract

- **Only the page changes.** The saved report, SARIF, text output, request bodies and every entry,
  use, invocation and finding ID are identical to the parent's on the same source
  ([rule 2](README.md#rules-for-every-implementation) has nothing to validate: no saved field is new).
- **No detail is removed.** After every link of the kinds below is replaced by the text of its
  target, each record, each entry row and each card has the same text as in the parent's page.
- **One local file, no network.** The content security policy, the single built-in script and
  `html/template` as the only writer of untrusted text stay as they are.
- **The page works without the script.** Every text is in the file as HTML. A link is a plain
  `href` to an `id` of the same file. No text is built by the script, and no data block is added
  for the script to render.
- **The Agent reads the page as text.** Its guide sends it to the “Shared code” section for the
  entries of a shared place. That section, its heading and every entry it lists stay in the file as
  HTML that can be read without running anything.
- **Same counts.** Tiles, columns, totals and the members of each problem are those of text and
  SARIF, as today.
- **Accessible.** A link has words that say where it goes. A target can take focus. Headings and
  native `details` stay.

**Warning sign.** When a change needs the script to put a text into the page, or removes a text
because “it is in the saved report anyway”, stop. That is a different plan
([open questions](#10-open-questions)).

## 3. Scope

**Approved shape** · One pull request. Paths are relative to the repository root. M means modify and
N means new.

| Change | Files | Purpose |
| --- | --- | --- |
| M | `scan/internal/report/report.html` | Plain excerpts use the `excerpt` template. Meanings and parts get their lists. Links lose the marker. |
| M | `scan/internal/report/homes.go`, `scan/internal/report/review.go`, `scan/internal/report/html.go` | One excerpt index for the page. Parts of long values. Meanings once. Equal evidence blocks. Short link targets. |
| M | `scan/internal/report/report-sort.js` | The link handler matches `a[href^="#"]`. It still opens the rows and `details` around a target. |
| N | `scan/internal/report/page_size_test.go` | The tests of section 6. |
| M | `scan/internal/report/model_answers_test.go`, `agent/cli/scan_model_answers_test.go`, `scan/internal/report/testdata/shared-code-section.html` | The two meaning attributes are read at the meaning. The golden shrinks once. |
| M | `.zazz/architecture/saved-results.md`, `docs/scan/interpreting-results.md` | One rule: a repeated text is printed once. What “shown above” and “Full value” mean for a reader. |

**Excluded** · No change to the saved report, SARIF, text output, requests or IDs. No change to
the Agent's guide: its two sentences about the page stay true. No new layout, column, count or
color. No shorter class names. No text rendered by the script. No compression inside the page.
No refresh of published samples: that is the re-export after 07.

## 4. Decisions

- **One rule: a text that repeats is printed once, and the other places link to it.** The link is
  an `href` to an `id` in the same file, with words. *Why:* it keeps every text in the file for a
  person without the script and for the Agent, and the measured repetition is two fifths to a half
  of the page.
- **1 · Parts of a long value.** A value longer than the label limit is printed in “Full metadata
  values”, as today. When such a value is a JSON object, each element of a list at its top level is
  a part. A part that is longer than the label limit and stands in two or more values is printed
  once in the same list, with its own target. In the value a link stands in its place. The writer
  knows no field name. *Why:* 2,214 values of the largest sample repeat 1,157 parts, 21 MB in all.
  **Rejected for now:** print only the record's ID and name the saved report as the place of the
  record. It is smaller by another 8 MB, and it takes a text out of the page
  ([open questions](#10-open-questions)).
- **2 · Excerpts once for each card and each entry** (owner, 2026-12-21). Each card and each entry
  section keeps one index, so an excerpt stays near its record. The record layouts that print a plain `pre` use the same template. The key stays file, byte
  range and text. The first use in page order keeps the text. *Why:* a large saving for PHP and Node samples (dvwa 24 percent, juice-shop 9 percent) while the
  code stays beside the record. Once for the page would save 26 and 15 percent, but “shown above”
  could then lead to another card or entry.
  The link handler opens the rows around the target, also with a route filter on, and the browser
  does the same for a plain link without the script.
- **3 · Meanings once for the page.** Each different meaning block (question, answer, next answer)
  is printed once in a closed list “Answer meanings” after the glossary. Under a model answer
  stands the link “What this answer means”. The attributes `data-meaning` and `data-next-meaning`
  move to that one block. The fixed last sentence is printed once at the head of the list.
  *Why:* 3 to 8 percent, and several thousand fewer elements for the browser.
- **4 · Equal evidence blocks of one problem.** When a record's evidence block is equal, byte for
  byte, to the block of an earlier record of the same problem, it is one line that links to that
  record. This is the existing “Same as the first record of its group” line with one more part.
  Blocks that differ in one line stay whole.
- **5 · Link targets of 12 hex digits.** `review-<kind>-` and the first 12 digits of the same
  SHA-256. They stay equal for equal input and do not depend on page order. When two targets of
  one page would be equal, both take 4 more digits, and so on. *Why not numbers in page order:*
  they save 0.5 percent more and change whenever a record is added.
- **6 · No marker on links.** The script finds links by `href^="#"`.
- **Not chosen.**
  - *Data once as JSON, rendered by the script.* It would be the smallest page. It breaks reading
    without the script, the Agent's reading as text and goldens that a person can review, and a
    browser must still build every element.
  - *Shorter class names and fewer `data-` attributes.* Class names are 5 percent. Tests and the
    script read them, and a reviewer reads them in a golden.
  - *Compressed text inside the page.* The Agent and a search in the file could not read it.
- **A size check at re-export.** The re-export reports the bytes of each page beside the parent's.
  A page above 45 MB is not committed without the owner's word.

## 5. Agent implementation rules

Work from the verified repository root. Read `AGENTS.md` and apply `spec-driven`. Use the
[series gates](README.md#implementation-gates) for checks, scope, tracking and base pinning.
No paid request. Only publish a draft with owner permission. Never merge into integration or force-push.

| Assignment | Ownership and return |
| --- | --- |
| Lead | Contract, the free comparison, the size table, local log and final commands |
| Independent verifier | Read-only check of section 6 against the integrated tip and its parent |

Use explicit model labels and report the agent table. Stop for an unresolved decision, a changed
byte outside the HTML page, a text that is in the parent's page and not in the tip's, a target
that the script must build, three consecutive failures of the same test or contract drift. Record
the issue and obtain owner direction.

## 6. Acceptance criteria

| ID | Observable result | Verifier |
| --- | --- | --- |
| H.1 | In a page built from a fixture with two cards and three entries that use one excerpt, the excerpt's text stands once. Every other use is a link to it, in page order after it. No `pre` in the page is printed outside the `excerpt` template, except the remediation example. | `TestExcerptOncePerPage` |
| H.2 | Two long values that share one long list element print that element once, with a target, and each value links to it. A value that is not JSON, a short element and an element used once are printed as today. | `TestLongValueParts` |
| H.3 | Each different meaning block stands once, with both attributes. Every model answer links to its block. An answer without a meaning has no link. | `TestAnswerMeaningOnce`, the two changed meaning tests |
| H.4 | Two records of one problem with equal evidence blocks print one block and one line with a link. Blocks that differ are both printed. | `TestEvidenceBlockOnce` |
| H.5 | Every target is unique in the page. Every `href="#…"` names exactly one `id`. A target is `review-<kind>-` and 12 hex digits, and a forced collision gives 16. No link carries `data-review-link`. | `TestLinksResolve` |
| H.6 | **Nothing is lost.** For each of the 11 published samples whose saved report the build reads: after each link of changes 1 to 4 is replaced by its target's text, in the parent's page and in the tip's, the text of every record, entry row, card and list item is equal. | Expanded comparison, section 7 |
| H.7 | **The Agent can still read the section.** Read as text, with no script: the page holds `<section … id="shared-code">` with its heading, and for each shared place the same place label, location and list of entries (label and status words) as the parent's page. Each entry's link names an `id` of the file. | `TestSharedCodeReadableAsText` and the same check on the 11 samples |
| H.8 | A link to an excerpt, a part or a meaning inside a closed row opens the row and moves focus to the target, also while a route filter hides the row. Without the script the target is reached and its text is in the file. | `TestRevealOpensRows`, extended |
| H.9 | On the 15 free applications the saved report, SARIF, text output and every request body are byte for byte the parent's. | Free comparison, section 7 |
| H.10 | Size: vulnpy at most 36 MB, dvwa at most 6.5 MB, juice-shop at most 4.5 MB. No page of the 11 samples is larger than the parent's. The table of all 11, bytes and gzip bytes, is in the pull request. | Size table, section 7 |
| H.D | A reader knows what “shown above”, “Full value” and “What this answer means” lead to. | [User guide walkthrough](README.md#user-guide-walkthrough) |
| H.U | The [Supported scenarios](../../../docs/scan/detection-capabilities.md) table and the language pages state what this step supports: none: the scenarios do not change; the table is checked unchanged. Each changed cell says supported, partial with its reason, or not covered. | Docs diff in the pull request, [README rule 9](README.md#rules-for-every-implementation) |
| H.G | No lower-contract drift or outside paths. Required tests, formatting, build, vet and lint pass. | [Series commands](README.md#implementation-gates) |

## 7. Test strategy

**Fixtures are synthetic.** One small report with two cards, three entries, one excerpt used five
times, two long JSON values with one shared element, and two records with equal model answers.
No name of a sample enters a fixture.

**How size is measured.** Export the page from the same saved report with the parent's build and
with the tip's build (`--export-html`), and count the bytes of each file. State the gzip bytes
beside them: Git stores a file compressed, so they are what each committed page adds to the
history, and the limits of GitHub count the plain bytes. The three targets of H.10 are the plain
bytes. Today the three pages are 5.6 MB, 1.0 MB and 0.65 MB as gzip.

**The expanded comparison (H.6).** A test-only script, kept with the local evidence, reads two
pages as HTML. In each it replaces a “shown above” link, a part link, a meaning link and an
equal-block line by the text of the target, and drops the lists that only hold targets. It then
compares the text of each record, entry row and card by its ID. Any difference is listed. The
pass rule is no difference, and it is written down before the first run.

**Free comparison (H.9).** Run the 15 applications with the parent and with the tip, guarded, one
at a time, as in [350 section 7](350-result-columns.md#comparison-with-the-parent). Compare the
four outputs with `cmp`. One sample's saved report is refused by the current build; it is skipped
in H.6, H.7 and H.10 and named in the record.

**Not tested apart.** Colors, columns and counts are unchanged and keep their tests. The goldens
are reviewed once, as a smaller file.

Use `go test ./scan/internal/report ./agent/cli -count=1` for the focused run. Names in section 6
are proposed tests.

## 8. TDD entry point and prescriptive execution sequence

1. Pin the parent: export the 11 pages, record bytes and gzip bytes, and pin the free outputs of
   the 15 applications.
2. Write the expanded comparison and `TestSharedCodeReadableAsText`. Both pass on the parent
   against itself.
3. Fail `TestLinksResolve`. Shorten the targets and drop the marker (changes 5 and 6).
4. Fail `TestExcerptOncePerPage`. Give the page one index (change 2). Measure.
5. Fail `TestAnswerMeaningOnce`, then `TestLongValueParts`, then `TestEvidenceBlockOnce`
   (changes 3, 1 and 4). Measure after each.
6. Run H.6, H.7, H.9 and H.10 on the tip. Update the two documents and the gates.

Each change is its own commit, with the bytes of the three pages before and after in its message.

## 9. Definition of done

- [ ] The owner asked for this step.
- [ ] Every section 6 row has passing evidence. No byte outside the HTML page moved.
- [ ] The expanded comparison shows no difference for the 11 samples.
- [ ] Public guidance ships with this change.
- [ ] Diff, size table and all series gates reviewed. A fresh verifier reports no unresolved defect.
- [ ] Draft review text links this contract and names evidence by criterion. Human acceptance stays with the owner.

## 10. Open questions

- **The raw saved record in the page: decided** (owner, 2026-12-21): keep it and print its repeated parts once, as planned. This plan keeps each invocation record in the page and
  prints its repeated parts once (vulnpy about 34 MB). The owner can choose instead that the page
  shows only the record's ID and says that the record is in the saved report, by that ID (vulnpy
  about 25 MB, dvwa and juice-shop 5 to 9 percent smaller again). That is the one choice here that
  takes a text out of the page. The Agent's guide never sends the Agent to that list. Or the
  values stay as they are, and vulnpy stays above 50 MB.
- **How far “shown above” may lead: decided** (owner, 2026-12-21): once for each card and each entry,
  so an excerpt stays near its record. This replaces the plan's once for the page; sections 0 to 9 and
  the size targets for dvwa and juice-shop follow this answer. As first offered: this plan prints an excerpt once for the page. Once for each
  card and each entry keeps every excerpt near its record. It saves almost the same for dvwa
  (24 percent instead of 26) and less for juice-shop (9 instead of 15).
- **Quotes written as themselves: decided** (owner, 2026-12-21): left out; the safe template stays the only writer. `html/template` writes a quote in text as `&#34;`. A small
  filter after the template could write `"` between tags and nowhere else. It saves 1.5 to 4 percent
  after the changes above. It also puts a second writer behind the one that keeps untrusted text
  safe. This plan leaves it out.
- **Very large reports: decided** (owner, 2026-12-21): not now. Only if a page of the re-export after middleware is above 45 MB does the owner decide on a layout change. After this step the largest sample is still 3,456 records of about 4 KB
  and 2,214 entry rows of about 4 KB. A smaller page than that needs fewer lines for each record of
  a group, which is a change of layout and not part of this step.

## 11. Run log protocol

Read the entire ignored [series log convention](README.md#implementation-gates) and latest commits
before resuming. Append under 350 H after each phase: the size table, the result of the expanded
comparison, the free comparison, deviations and the verifier report. No tracking service.

## 12. Agent implementation prompt

```text
Lead only 350 H in the assigned sibling checkout at its root on report-page-size.
Read AGENTS.md, .zazz/specifications/report-shared-code-middleware/350-page-size.md,
the linked prerequisites in section 1 and the full local report-shared-code-middleware series log.
Confirm path, branch, parent, standards, scope and the owner's request before editing. Copy the
invariants of section 2 into every brief of an agent that changes or reviews the page writer.
Start with section 8: pin the parent, then the expanded comparison. Send no paid request. Verify
every criterion on the combined tip. Dispatch a fresh, explicitly modelled verifier with this prompt.
“Read this step, its prerequisites and private evidence. Inspect the parent-to-tip diff, repeat the
focused checks and assess each acceptance row. Check that no byte outside the HTML page changed,
that no text of the parent's page is missing, that the Shared code section reads as text without
the script and that no text is built by the script. Return PASS or FAIL with evidence per row.
Change nothing.”
Resolve findings. Return scoped work, test evidence, the size table, log updates and draft PR text.
No push, PR creation, merge or following step without owner instruction.
```

## 13. Implementation and review change log

2026-12-21 · Owner decision “shrink pages first” at the 350 checkpoint · New proposal. Exports of
the same saved reports with the build of each step showed that slice P2 added under half a percent,
and that half of the largest page is raw saved records.
