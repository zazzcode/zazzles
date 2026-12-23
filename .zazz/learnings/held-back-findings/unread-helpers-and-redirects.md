# Unread helper functions, and the start of a redirect

**Finding (2026-12-22).** A finding with an unread helper can be sent when the request names each unread call, shows its code only
where the language reader resolves it exactly, and asks one question about the calls whose answer can only lower a Confirmed. That
took four designs, each measured on a test set that it had not seen. Redirects were added to the same step and missed their goal: the step removed most
false findings and found no more attacks.

The change is [PR 509](https://github.com/zazzcode/zazzles/pull/509), merged on 2026-12-22. The rules and the result tables are in the
[contract](../../specifications/scan/unread-helper-functions.md#5-results). This page has what the contract does not say: the order of
the designs, what was dropped and why.

**How firm it is.** `gemini-decision-1` only. Five test sets written by agents that did not see the scanner, 18 or fewer weak helper
records in each. Each set was closed until one build was fixed, was measured, and was then opened to find the causes. So a set proved
one build only. One author wrote sets one and two; each later set had a new author. The labels and the saved answers are outside the
repository, with the other scan results.

## Helpers: the approved design and three more builds

| Build | What it did | First measurement on a set that it had not seen (weak, safe Confirmed) |
| --- | --- | --- |
| Approved design | Sent the record and named the unread calls in the request. No question about them | Set one: 4 of 9, 2 of 6 |
| First | Added the question `resolve_unread_calls`, whose answer only lowers | Set two: 3 of 7, 1 of 6 |
| Second | Stated the helper as a limit and not as a blocker. Stated when a result is not used | Set three: 10 of 18, 2 of 19 |
| Third | Showed the class of an object that the handler itself constructs | **Set four: 13 of 18, 1 of 18. Goals met** |
| Final | After two reviews: the reader, not the judge, finds the code of a call | Set four again: 12 of 18, 1 of 18 |

Goals: at least 60 % of the weak records Confirmed, at most 10 % of the safe ones, none Protected. None was Protected in the
measurements that the session log reports.

What each miss taught:

- **Naming a call is not asking about it.** In the approved design the request named `ipaddress.IPv4Address(host)`, which raises for a bad value, and
  the model still answered vulnerable. No question was about the call, and the family question counts a raw value as unsafe.
- **Ask what passes, not whether the call can stop.** The first idea for the question was "could a call stop the request or change the
  value". A weak helper with a length check can stop a request too, so weak records would have fallen. The question asks what the calls
  let through.
- **"Blocker" is a word that the model obeys.** In the first build the request still listed the helper under blocking gaps. The instruction says
  that nothing can fill a blocker, so the model answered `unknown` to the other questions as well. The second build sends the gap as a limit
  and says that the question about the calls alone judges them.
- **A safe answer needs the code.** One safe record was Confirmed because the model answered `still_unsafe` for a package call without
  any code. Since then `still_unsafe` keeps a Confirmed only when the code of every named call is in the request.
- **Probability does not separate.** One true record had 0.66 and one false record 0.67. A threshold was rejected.

Tried and dropped, each after a measurement or a counter-example:

- **An answer for package functions that only report through their result** (`reports_by_result`). The model then called `Decimal(x)`
  and `uuid.UUID(x)` harmless although both raise. Replaced by one sentence: a call that converts or parses can raise.
- **A Go rule "Confirmed only with the code of the helper".** It would lose every unrelated call without code, such as a log or
  `mkdir`, and those were 12 of the 14 real weak records of the first experiment.
- **Sending every method of that name as candidates.** Rejected before it was built: the model would choose the class.
- **Looking up the code of a call in the judge with text patterns** (next section).
- **A rule for FastAPI parameters that a dependency fills.** It removed two false alarms in one application. The review showed that it
  also took Confirmed from every parameter that a dependency passes on from the query. It was taken out and needs its own change.

**The result is carried by easy calls.** In set four, calls that have nothing to do with the operation gave 6 of 6 weak records. The
other calls gave 6 of 12. With the code of the call in the request, 1 of 3 weak records was Confirmed and 0 of 2 safe ones. So the step
proves that an unrelated call no longer hides a finding. It does not prove that the model judges a real check well.

## What the reviews changed

Two passes, both by Opus 5.6: 4 rocks and 7 pebbles, then 3 pebbles.

- **The judge guessed which code a call runs.** A file `called_code.go` in the shared judge matched imports, classes and assignments
  with regular expressions. The review showed seven forms in which it gave the model the code of another function: a package with the
  name of a project file, a renamed import, a shadowed name and others. The fix was not seven patches. The Python and JavaScript
  readers now record what a call is (`analysis.UnreadCall`) from their own imports and scopes, and the judge lost about 390 lines.
  A design review by Fable had listed the same weakness as a medium finding before the pull request was opened, and it was left in.
- **A call around the operation does not always run after it.** `send(render(x))` runs after `render`. A validator that gets the
  operation in a callback runs before it and decides. The first rule compared only positions in the text.
- **Shown code must be whole and must be the code that runs.** A definition is never cut at a line limit. No code is shown where the
  file can replace names while it runs. This is strict: any `eval` or `exec` in a Python file removes the helper code of that file,
  and six requests of three test sets lost a definition for that reason. The goals held (12 of 18, 1 of 18).
- **Removing each condition once** found eight conditions without a test in pass 1. After the fixes, 31 removals each failed a test.

## Redirects: why the goal was missed

The goal was 80 % of the labeled attacks Confirmed and no safe redirect to the request's own path Confirmed. Over all five sets the
build before the step confirmed 38 of 68 attacks and 27 of 69 safe redirects. The final build confirms 37 and 8.

- **The goal was set before the base was measured.** The build before the step was run on an unseen set only late, on set four. It
  confirmed 4 of 12 attacks there. What holds the attacks back is older than the step: a middleware without a registration that the
  scanner reads, a check whose effect is not established, a reader that does not record that a value is a path. No question about
  the start of a destination can reach these. The [contract](../../specifications/scan/unread-helper-functions.md#redirects-miss-the-mark)
  lists them.
- **Computing worked where asking did not.** The owner asked for ideas beyond more wording (2026-12-22). The scanner now puts attack
  values such as `//host` and `@host` after the fixed text that the code writes, and reads the result as a browser does. When no value
  changes the host, the redirect is not Confirmed. On sets one to four this took safe redirects Confirmed from 8 of 45 to 1 of 45,
  measured against the build just before it. The reviewer tried 8.9 million combinations against a URL parser and none left the host.
- **A computed fact stays out of the request.** With the fact visible in one run, the model changed its start answer for one record,
  which fell from Confirmed to Review. The fact is used by the policy only. This agrees with
  [facts in a request](../detection-generalization/facts-in-requests.md).
- **More wording made it worse, three times.** A sentence about a host without a closing slash and about the full address of the
  request turned three safe redirects into Confirmed. Naming the source of the value helped 9 of 61 records of one sample and hurt
  the open sets. A longer note about settings is the same story in [step 2](asking-about-a-page.md#wording).
- **A rule that trusts one answer over another is expensive.** "When the start answer says that the sender chooses, read an unknown
  control as a path" gained one true finding and made 24 safe redirects of DVWA Confirmed. It stays only behind a verified flow answer.
- **The flow question for an unknown origin** gave four false alarms on unseen sets and no true finding. It is asked only for a value
  that the reader knows to be a path.
- **The step cost two attacks.** On set five two attacks that were Confirmed before are in Review now, because the model answers that
  their start is fixed. On that set the build confirmed 13 of 24 attacks (16 before) and 6 of 24 safe redirects (6 before). Two rules
  were corrected after it was opened, which gives 14 and 4. No unseen set proves that correction.

Not built: trying the registered route pattern against `//host`. The misses that it would help have no registration on the record.
Splitting the answer `path_only` of the family question is the right fix of the wording, but it changes every redirect request.

## Not measured, and still open

- No application outside the test sets confirms the helper goals. Such records are rare: 3 in one application, none in five others.
  The owner accepted set four as the proof on 2026-12-22. The three outside records were not labeled before they were sent.
- The JavaScript reader records an unread helper for few handlers and the PHP reader for none, so most of their findings are
  judged as before. Java and Go are covered by hand-built records only.
- One level deeper: only the called function is shown, not the functions that it calls.
- Other leads are in [method and open leads](method-and-open-leads.md#leads-that-nobody-has-followed).
