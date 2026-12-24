# Learnings: findings that our own code holds back

Some findings stay in Review because a rule in our Go code stops them before the decision model is asked. This topic says what was
tried to change that for [issue 291](https://github.com/zazzcode/zazzles/issues/291) in December 2026, and what each design taught.
The rules that came out of it are in the contracts of the steps:
[helper functions](../../specifications/scan/unread-helper-functions.md) and [pages](../../specifications/scan/unread-page-output.md).

**How firm it is.** One model (`gemini-decision-1`), one or two runs for each build, and labels written by agents. The sample
applications were built to be vulnerable or were written for the test. The numbers show which design was better, not the accuracy
on other code. Each page says what was closed when it was measured.

## The problem

Code Scan works in two parts. Our Go code reads the application and records each place where outside input reaches a dangerous
operation. Then the decision model gets the code of that place, answers closed questions, and a policy turns the answers into a status.

Between the two stands a gate. When the scanner cannot follow something on the way, it adds a *blocker* to the record. A blocker for
which no question exists fixes the status as Review, and **the model is never asked**. The gate is careful on purpose: without the missing code, an answer
could be a guess. But the missing piece was often harmless, or stood in another file of the same project.

**What the user sees.** The finding is in the report, as Review. Its details and a limitation of the
report say that no request was sent, but the status is the same as for safe code beside it. A person has to sort them, also when anybody could see
the weakness in two lines. In a scan of the Django sample on
2026-12-22, 55 of 127 findings outside input validation were never sent. Issue 291 counted 116 such records in 14 sample applications.

The three forms that the steps of the issue cover, in shortened code:

**1. A helper that was not followed** (`input_helper_unresolved`). `mkdir` gets the folder, the scanner does not read what `mkdir` does, and that alone
stopped the finding. The call has nothing to do with the file name from the request:

```python
folder.mkdir(parents=True)              # not followed: blocker
open(folder / request.GET["name"])      # a real path weakness, in Review, never asked
```

The same blocker also stands before safe code, so sending everything is not the answer. Here a check raises for a bad value:

```python
ipaddress.IPv4Address(host)             # not followed: the same blocker
subprocess.run("ping " + host, shell=True)
```

**2. A page that was not read** (`render_protection_unresolved`). The call says nothing about escaping. The page does, and it is a file of the project:

```js
res.render("products", { q: req.query.q })   // in Review, never asked
```

```html
<p>Results for <%- q %></p>
```

`<%-` writes the value raw, so this is a weakness. With `<%=` the same page would be safe.

**3. A stored value** (`storage_origin_unresolved`, not started). The value comes from a session or a database, and the code that wrote it is elsewhere. In
DVWA the user name of the session goes into SQL text. That is safe, because the login stores it only after an exact match. Without the login
code in the request the model guessed, for the same value: vulnerable nine times, protected seven times.

**Why it is hard.** The gate hides real weaknesses, and it also stops guesses. Opening it for all records confirmed too much safe code. So each
form needs the missing code in the request, the right code, and a question about exactly that code.

## Verdicts

| Design | Accept | Why |
| --- | --- | --- |
| Remove the gate and ask about every held-back finding | **No** | 13 of 34 weak and 13 of 88 safe findings were Confirmed (goals: at least 60 %, at most 10 %) |
| One decision for each reason to hold back | **Yes** | The reasons behave differently: with an unread helper 12 of 14 weak were Confirmed, with an unread page 0 of 15 |
| Name an unread call to the model and ask what the calls let through | **Yes** | Unseen set: 13 of 18 weak and 1 of 18 safe; 12 of 18 after the reviews ([helpers](unread-helpers-and-redirects.md)) |
| Let the judge find the code of a call with text patterns | **No** | Seven forms showed the code of another function. The language reader records it now |
| Ask whether the sender chooses the start of a redirect | **Partly** | Safe redirects Confirmed fell from 27 to 8 of 69. Attacks Confirmed went from 38 to 37 of 68, where the goal was 80 % |
| Compute the start of a redirect and keep the fact out of the request | **Yes** | Most of that fall. 8 of 45 to 1 of 45 on four sets when it was added |
| Send the page with one closed question about it | **Yes** | The same 36 records: 0 of 15 weak before, 12 of 15 after, with 0 of 21 safe ([pages](asking-about-a-page.md)) |
| Let the scanner conclude from settings in another file | **No** | It made a raw finding Protected ([pages](asking-about-a-page.md#the-shortcut-that-caused-both-boulders)) |
| Choose between two files by where they are | **No** | Each way to guess showed a wrong page in review ([designs](which-page-a-call-means.md)) |
| Notice page calls by the page that they name, not by the framework | **Promising, not proven** | A prototype had 21 of 23 weak places Confirmed where the build before had 7. It was tuned on that set ([page calls](../page-calls/noticing-page-calls.md)) |

## The first experiment

On 2026-12-22, before any change, every held-back record of three sample applications that could be sent was sent once: 128 requests,
labels fixed before, goals fixed before. Its lessons started the plan:

- **Look at what is missing before the policy.** The largest group of false alarms was about code that the model could not see. Of the
  13 safe records that were Confirmed, 10 had their deciding line outside the request. Where that line was in the request, 3 of 55
  safe records were Confirmed. This split was made after the answers; the list from before gives 12 of 71.
- **A model does not always say that it cannot tell.** For 12 records with a missing page it did. For 16 records whose deciding line
  was in another file it guessed: nine times vulnerable, seven times protected, for the same value.
- **Our own policy can be the false alarm.** Three safe redirect records, all one line, were Confirmed although the model's answer was
  right. The policy turned "only a path" into Confirmed.
- **Our own policy can also be the miss.** For pages the model called 7 of 15 weak records vulnerable, and the policy could confirm none.

## What the steps taught

- **Naming is not asking.** A request that named the unread call changed little. A question about the call did
  ([helpers](unread-helpers-and-redirects.md)). The same held for the calls that set the values of a page.
- **A word in the request can decide.** Calling the helper a blocker made the model answer `unknown` everywhere. One sentence in a note
  cost two of seven findings ([wording](asking-about-a-page.md#wording)).
- **What the scanner can compute, it should not ask.** And what it computed stays out of the request.
- **Code that is shown must be the code that runs, and whole.** A wrong function or a wrong page gets a confident answer. Showing
  nothing leaves the finding in Review.
- **An unsafe answer may confirm, a safe one may not protect.** The request shows only part of the program. No measurement in the
  log reports a labeled weak place as Protected through an answer of the model. The scanner's own reading of a page did that once,
  in one build during development, and was removed.
- **A held-back finding is the smaller part of what is missed.** On the second set of pages, 15 of 23 weak places had no record at
  all. No change to the gate can reach those. Count the places without a record before choosing what to build.
- **Easy cases carry a goal.** Calls that have nothing to do with the operation gave 6 of 6 in the unseen helper set, the others 6 of 12.

## About the way of working

Short forms; the evidence is in [method, owner decisions and open leads](method-and-open-leads.md).

- **A closed set proves one build, once.** Plan one for each build that will be measured, and measure the old build on it too.
- **Comparing sample applications does not replace small projects written for one rule.** Over 19 applications nothing was lost,
  while reviews with small projects found 2 boulders and 17 rocks on the second pull request.
- **Remove each condition and see a test fail.**
- **When reviews keep finding new forms of one error, remove the choice that causes it.** [Which value a page has](../page-calls/which-value-a-page-has.md) shows it with five rules.
- **Know which build ran**, and count places beside records.

## Index

| Page | Read it for |
| --- | --- |
| [Unread helpers and redirects](unread-helpers-and-redirects.md) | Step 1: four designs and five test sets, what was built and taken out, why redirects missed their goal, what two reviews changed |
| [Asking about a page](asking-about-a-page.md) | Step 2: what blocked Confirmed after the question worked, the builds, the shortcut behind both boulders, one sentence that cost findings |
| [Which page a call means](which-page-a-call-means.md) | Five designs to find the file of a page, and why four were dropped. Read it before changing `parse.PageTemplates` or adding a reader for Java or Go |
| [Method, owner decisions and open leads](method-and-open-leads.md) | Decisions of the owner with dates, mistakes with test sets, measurements and reviews, and leads that nobody has followed |

Page calls, the step after the pages, have [their own topic](../page-calls/README.md): how a render is found without the name of a framework, and why a value that is set earlier stays in Review.

Not tried yet: values that are stored first and read later (step 3 of the issue). In the first experiment 9 of 17 safe findings of
this kind were Confirmed, because the code that stores the value was not in the request.

## References

| Source | What it has |
| --- | --- |
| [Issue 291](https://github.com/zazzcode/zazzles/issues/291) | The problem as it was first reported, with the count for each blocker |
| [PR 509](https://github.com/zazzcode/zazzles/pull/509) | Step 1, helpers and redirects, merged. Reviews: [pass 1](https://github.com/zazzcode/zazzles/pull/509#issuecomment-7974918410) and its [fixes](https://github.com/zazzcode/zazzles/pull/509#issuecomment-7975536420), [pass 2](https://github.com/zazzcode/zazzles/pull/509#issuecomment-7975668069) and its [fixes](https://github.com/zazzcode/zazzles/pull/509#issuecomment-7975844313) |
| [PR 512](https://github.com/zazzcode/zazzles/pull/512) | Step 2, pages. Reviews with their fixes: [pass 1](https://github.com/zazzcode/zazzles/pull/512#issuecomment-7978054748), [pass 2](https://github.com/zazzcode/zazzles/pull/512#issuecomment-7978479028), [pass 3](https://github.com/zazzcode/zazzles/pull/512#issuecomment-7979011457), [pass 4](https://github.com/zazzcode/zazzles/pull/512#issuecomment-7979935684), [pass 5](https://github.com/zazzcode/zazzles/pull/512#issuecomment-7980366676) and its [fixes](https://github.com/zazzcode/zazzles/pull/512#issuecomment-7988735359), [pass 6](https://github.com/zazzcode/zazzles/pull/512#issuecomment-7989530762) |
