# Asking about a page

**Finding (2026-12-22).** When a finding has a record and the request shows the page, one closed question about the output is enough:
12 of 15 weak records Confirmed and 0 of 21 safe ones, where none could be Confirmed before. The goal on unseen code was still missed,
7 of 23, because 15 weak places had no record. The dangerous part of the design was not the question. It was a shortcut that let the
scanner itself conclude from borrowed settings.

The change is [PR 512](https://github.com/zazzcode/zazzles/pull/512). Rules and result tables are in the
[contract](../../specifications/scan/unread-page-output.md#4-results). How the page is chosen has its own page:
[which page a call means](which-page-a-call-means.md).

**How firm it is.** `gemini-decision-1`, one run for each build. The 36 records are from two sample applications that were read during
development. The two test sets were written by one agent that did not see the scanner. The second set was closed, was measured once,
and was opened afterwards, so no unseen set proves the final build. What the review passes call Confirmed is the policy with a fixed
answer from a stub. It shows what our code accepts, not what the model answers.

## What stood between a good answer and Confirmed

Before this step the model's own answer was "vulnerable" for 7 of the 15 weak records and "unknown" for the other 8, without the page
([first experiment](README.md#the-first-experiment)). With the page in the request the question separated at once: an unsafe answer for
all 15 weak records, and none for 19 of 20 safe ones. Still nothing was Confirmed. Three rules of our own stood in the way:

- the report lowered a confirmation whose scanner fact was unknown;
- the family policy read an answer `unknown` about encoding or a sanitizer as a contradiction;
- a record whose page was found had no `render_binding` evidence.

So a new question is half of the work. Replay its answers through the whole policy and the report before judging the question.

## Builds on the open first set

| Build | Weak Confirmed | Safe Confirmed | What was learned |
| --- | --- | --- | --- |
| First | 9 of 23 | 3 of 29 | The model lacked the helpers and filters of the page, the import of a sanitizer and the layout |
| With those shown | 13 of 23 | not recorded | The Python reader read Flask pages itself and made one weak place Protected. That reading was removed |
| First push, with `cleaned_before` | 14 of 23 | 1 of 29 | A cleaner before the output line had been missed. It got an answer of its own, which gives Review |
| After review pass 1 | 14 of 23 | 0 of 29 | The scanner takes no fact from settings of another file |
| After review pass 2, and final | 14 of 23 | 2 of 29 | The two are one record with two safe places. Its answer changes between builds with an almost equal request |

The closed second set was measured once, on the build that was committed just before the two corrections below. It gave 7 of 23 and
1 of 29. Every later build gave the same, except the one with the wording below.

Two corrections came from a scan of the samples after the second set was opened:

- **A result that is not shown is not raw.** A JSON interface of DVWA was Confirmed. The value came out of a project function whose code
  was not in the request, and the model answered "written raw". The question now asks for `cannot_tell` there. One false alarm of
  this kind is left in DVWA: a JSON response that is taken for a page.
- **"Escaped, but not enough" needs one more known answer.** One safe page with a sanitizer was Confirmed in some builds, with answers
  that contradict each other. With this answer, one of the answers about encoding and sanitizer now has to be known.

## The shortcut that caused both boulders

The approved design had two parts for finding a page. The reader takes the template settings from the main file of the application.
Then, for an engine that it knows, the scanner reads "raw" or "escaped" itself. The lead called this part the safest gain, because the
scanner reads the fact and does not ask the model.

Review pass 1 showed the opposite on small projects. Settings of another application, or of a test file, replaced the page of a route.
The scanner then read an escaped page that the route never renders, and a raw finding became Protected without any request. Records
also disappeared: once a page counted as readable, an output form that the reader does not match gave nothing, where the record was
in Review before. Seven page forms did that, among them a Pug `p!= q` and an EJS include.

**The model path of this step can never give Protected. The scanner path could.** A fact that the scanner concludes itself has the
strongest effect, so it needs the strongest evidence. The fix put the scanner's own reading back exactly as it was. Settings of other
files are shown to the model as evidence, with the remark that they can belong to another application.

## Wording

One sentence cost two of seven findings. To tell the model that settings can belong to another application, a sentence was added to
the note of the question. The first set stayed at 14 of 23. The second set fell from 7 to 5 of 23: both lost places were answered
"raw" and "vulnerable", but without a place of the output. The remark moved into a field of its own beside the settings, and the
result was 7 again. The first wording was measured once, so chance is not excluded. The direction matches
[request wording and agreement](../detection-generalization/request-wording-and-agreement.md): a remark is a change to the request, and
where it stands matters.

## What else the reviews found, as rules

- **One wrong flag in a pattern hides the page.** A comment pattern ran from a `//` line to the end of the file, so the model got a
  page without the output and a raw answer still counted. A second comment pattern ran across tags two passes later. Masking comments
  is worth it, because a comment can claim safety. But each mask needs a test that the code after it stays.
- **An unsafe answer must rest on a line that is shown.** A long page is sent in parts, and a setting or helper can be left out for
  size. Each of these now holds the record in Review.
- **"Not established" had two spellings.** The gate held back a content type `unknown`. One reader writes an empty text for the same
  thing, and those records were asked. Accept only known values instead of excluding one unknown value.
- **Another question could still give Protected.** The question about stored values could close such a record as Protected. Now every
  Protected result of a record with this question becomes Review.
- **A limit that cuts must say so, and must cut the right thing.** Settings beyond a limit first vanished without a trace. Then the
  record was held back for any cut, and a main file wrapped in one function counted as one long setting. Now only a cut call about
  engines, folders or escaping holds a record back.
- **Cost grows where one record searches all files.** Looking up helpers for each record took 21.4 s where the scan took 3.4 s before.
  One index for each package gave 3.8 s.

## Not measured

- No set that the author of the code had not seen proves the final build.
- A labeled place counts as Confirmed when a finding names its line or the call that renders it. A finding that names only the call
  does not count against a safe value when the same call also writes a weak one. The safe counts depend on this rule.
- Java and Go: hand-built records only. No engine of theirs was tried.
- Known errors of the model in these runs are listed in the [contract](../../specifications/scan/unread-page-output.md#4-results).
