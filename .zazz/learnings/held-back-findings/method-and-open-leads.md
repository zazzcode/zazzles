# Method, owner decisions and open leads

What the work on [issue 291](https://github.com/zazzcode/zazzles/issues/291) taught about the way of working, which decisions of the
owner shaped it, and what nobody has followed yet. The source is the log of one lead session of 2026-12-22 and 23 with its agents.
Statements about a single event are from that log and were not repeated.

## Decisions of the owner

| Date | Decision | What it changed |
| --- | --- | --- |
| 2026-12-22 | One step for each reason to hold back, each its own pull request: helpers, pages, stored values | No single switch for the gate |
| 2026-12-22 | The solution is general over the supported languages and the planned Java and Go, with comments for whoever adds Java | Gate, policy and questions read shared records only. Each contract lists what a new reader records |
| 2026-12-22 | Paid requests as needed, only `gemini-decision-1` | Each design could be measured on a new set |
| 2026-12-22 | A missed goal is fixed before the pull request, with Fable for the cause | The later builds of step 1 |
| 2026-12-22 | It has to be a strong base, and edge cases need ideas beyond the usual | The scanner computes the start of a redirect and does not ask |
| 2026-12-22 | "Accept it": the unseen set four proves the helper goals in place of an outside application | Step 1 could be merged |
| 2026-12-22 | The samples `vuln-django-play-plus` and `vuln-nextjs` get weak and safe pairs afterwards, in their own repositories | They are tests and no proof, because their author knows the results. Not started |
| 2026-12-22 | "Yes, page calls first", before stored values | The order of the next steps |
| 2026-12-23 | One more narrow review after the checkpoint of pass 5 | PR 512 was neither split nor redesigned |
| 2026-12-23 | Leaning on the decision model is fine when it gets the data for the decision, and results must be neither fragile nor flaky | A question to the model took the place of a rule, and each design was judged several times ([page calls](../page-calls/README.md)) |
| 2026-12-23 | "Split it off", after review pass 6 found that a right answer could confirm a safe page | Values that are set earlier stay in Review, the question moved to [issue 593](https://github.com/zazzcode/zazzles/issues/593) |
| 2026-12-23 | "Flip the rule and retest", after review pass 7 broke the list of the ways to replace a value | The scanner lists the ways in which a value surely arrives, and holds everything else ([page calls](../page-calls/README.md)) |
| 2026-12-24 | "Lean toward elegant and simple", no language-specific cases, after review pass 8 broke the flipped list | The scanner counts mentions of a map and does not read what a line does ([page calls](../page-calls/README.md)) |

Older rules of the owner that this work leaned on: finding a weakness matters more than suppressing a false one, Review is fine and
missed is not, no question may make the model guess, and no framework name in Go rules
([how far to trace](../../standards/tracing.md#how-far-to-trace),
[the general rule first](../../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first)).

## Test sets

- **A closed set proves one build, once.** Step 1 needed five sets, step 2 used its closed set on the first build, and every later
  build was unproven. Plan a set for each build that will be measured, and keep the last one for the final build.
- **Measure the build before the change on the same closed set.** The redirect goal of 80 % was fixed before anyone knew that the
  old build reached 4 of 12 on such a set. Run old and new on the set in the same hour. That also shows what the step itself lost.
- **A new author for each set.** One agent wrote sets one and two of step 1. The lead noted that habits can carry over. From set
  three on each set had a new agent, which was told to use other subjects and other forms of code.
- **An author agent is not fully blind.** The session put the repository's agent rules and the titles of the last commits into the
  context of each author. Two titles named redirects. The authors reported it. Say so beside the result.
- **The author reports counts and hashes only.** The lead asked for no description of single cases, checked the hash without opening
  the labels, and committed the build before the set was opened.
- **Uneven groups hide a weak part.** In set four the six unrelated calls were all weak, and eleven of the eighteen safe records were
  package calls. Report each group, as the [contract](../../specifications/scan/unread-helper-functions.md#5-results) does.
- **Label before sending, also outside the sets.** Three findings of an outside application were sent without labels. They could
  not count as proof.
- **Count twice.** The lead counted 8 weak and 7 safe helper records in set one. A second reader counted 9 and 6 from the score file.
  One sample was reported with 8 newly Confirmed findings and had 7.

## Measurements

- **Know which build ran.** A script that edited the code stopped on an assertion and changed nothing, so one round measured the
  build before it again. Another time the library was built in place of the program, and the paid scan stopped at the start. A
  scan of a sample through a link without a closing slash gave an empty report that looked like "no findings". A background script
  ended with code 0 although a step in it had failed. Record the hash of the binary with each run, and read the output.
- **One line can carry many records.** One line of DVWA was asked for 24 entries and got 18 times "unknown", 4 times "vulnerable" and
  2 times "protected". In a later comparison of two builds 8 of its records went up and 8 down. Count places beside records, and do
  not read a change on such a line as an effect.
- **One record that changes between builds moves a small set by 7 %.** Two safe places of the first page set are one record.
- **A split that is made after the answers is weaker.** In the first experiment the list of records with missing code was corrected
  after the answers were seen. It gives 3 of 55 safe records Confirmed where the code was visible. The list from before gives 12 of 71.
- **A stub is not the model.** The reviewers set fixed answers to show which page our code accepts. That proves a way to a wrong
  result, not how often it happens.
- **Paid requests.** 128 in the first experiment. Step 1 had sent 1,444 after its first two measurements. The log has no total after that.

## Reviews

- **Sample applications could not see what small projects saw.** At every head after the fixes of pass 1 the comparison showed no
  lost finding: 19 applications by the lead, and 16, 8, 33 and 33 by the reviewers of passes 2 to 5. In the same passes small
  projects written for one rule found 2 boulders and 17 rocks on PR 512.
- **Remove each condition and see a test fail.** This found conditions without a test in every pass where it was done: 8 and then
  none of 31 on PR 509; 6, then 8 found by the lead, then 1 on PR 512. One condition could never matter and was removed.
- **When reviews keep finding new forms of one error, remove the choice that causes it.** See
  [which page a call means](which-page-a-call-means.md) and the
  [warning sign](../../standards/tracing.md#how-far-to-trace) of the tracing standard.
- **Do not leave a known medium finding for the reviewer.** The text patterns in the judge were listed as a medium finding by the
  design review of step 1. The independent review then made them a rock, and the fix moved about 1,000 lines.
- **An extra fix is new code.** In the fixes for pass 5 the lead added one condition that no finding asked for, with a pattern over the text. Two of
  the three findings of pass 6 were about it. A review that covers only the fixes is worth its time for this reason.
- **Run every suite before the push.** The suite of the second reader was not run before the first push of PR 512. Two of its pinned
  tests failed in CI.
- **Which model reviews.** The [PR process](../../standards/pr-process.md#review-passes-run-in-series) asked for Fable in every independent
  pass at that time (owner, 2026-12-17). Both passes of PR 509 and passes 1 to 3 of PR 512 ran on Opus 5.6, the model that wrote the code, because
  another rule of the owner allows Fable only on request. Passes 4 and 5 ran on Fable. Pass 3 on Opus asked for a change of
  approach, and it proposed the rule that was kept. Pass 4 on Fable named the remaining guess. This is one case and no comparison of the models.
- **Scope.** The lead named two causes of the long step 1 to the owner: text patterns in shared code that had to be rebuilt, and
  redirects taken into the same step although their causes were older.

## Leads that nobody has followed

Each is a lead and not a plan. Numbers are from the sources named on the other pages.

**Helpers and redirects**

- The JavaScript reader records an unread helper for few handlers and the PHP reader for none. Safe checks in such code are still
  not named to the model.
- Show one more level: the functions that a shown helper calls.
- A Python validator that gets the operation in a `lambda`, stands on the same line or in the condition of a `while` is not recorded.
- FastAPI: a value that a dependency provides is read as a query value (two false alarms in one application). The simple fix loses
  true findings where the dependency passes a query value on.
- Any `eval` or `exec` in a Python file removes the helper code of that file. A second mark for these two was proposed and not built.
- Redirects: record that `request.path` of Django is a path; record the value that stands directly after the fixed text (the designer
  estimated two more attacks of 44, not measured); record the full address of the request in JavaScript and PHP; read registrations
  of middleware; split the answer `path_only`.

**Pages**

- [Page calls](../page-calls/noticing-page-calls.md), with the closed set, and the idea to let other render calls show the template folder.
- A weak link stayed in Review because the scanner recorded text as the place of the output and the model answered a link.
- The JSON response of DVWA that is taken for a page.

**The gate**

- Stored values (step 3): 9 of 17 safe records were Confirmed in the first experiment, all from one cause, a session value whose
  only write was not in the request. Collect the writes, then measure. No weak record of this kind was in the experiment.
- `php_value_unresolved` and `query_structure_unresolved` stay held back. The proposal is that the scanner reads the configuration
  value itself.
- Six records could not be sent at all, because no question exists for a call whose library is not verified.
- Kinds with fewer than ten records gave no verdict: a work limit, command arguments, a transfer limit and three Python forms.
- SQL had no weak record that could be sent, so nothing is known about held-back SQL injection.
- From the strategy paper behind the experiment: send a backward slice of the code as the request and compare it on the same records.
