# What we tried and dropped, and why

[Learnings](README.md)

Read this before you propose a new way to find, judge or repair something. Each row is an attempt that ended, with the reason and the page that
has the numbers. "Look again when" is our reading and no plan. An attempt can come back when the reason no longer holds: then say in the
proposal what is different now.

**Words.** A **record** is a place in the code that the scanner saved for judging. **Confirmed**: the report calls it a real weakness. **Review**: a person has
to look. **Protected**: the report says that the code is safe, so a wrong Protected hides a weakness and is the worst error. `gpt-6-luna` and
**Gemini** (`gemini-decision-1`, the standard since 2026-12-16) are the models that judge. A wording that works on one need not work on the other.
Juice Shop is a sample application, the **lab** is one of our own. Mongoose and MarsDB are database libraries.

**In short.** Most attempts failed in one of four ways:

1. **A rule that lists forms of code is never complete.** Each review found one more form. This happened with the results of functions, the intent
   of a query, the routes of a middleware and the place of a page.
2. **More text for the model also moves answers that it was not meant for.** Source code that is missing is worth sending. A fact about the code
   helps only sometimes, and only a paid test shows it.
3. **Asking again does not repair a weak answer.** A second question, a second wording or a vote lost real findings, or gained nothing.
4. **What our own code picks or concludes wrongly can hide a weakness.** A wrong page, a wrong function or a setting of another file made weak code
   look safe, or showed the model the wrong code.

## Finding the weak code

| Tried | Why we dropped it | Look again when |
|---|---|---|
| Prove what the result of a function contains, to know more about its value | Three review passes each found lost records, and the third version took exponential time. Kept instead: enter the function and record what is inside ([following calls](detection-generalization/following-calls.md#what-happened)) | A tool resolves values for us, with a proof that no record is lost |
| In JavaScript, read from the syntax which stored data a query can reach, where a value lands and which protection fits | Three slices of work, each with open findings after three reviews, always from a form that no rule listed ([intent from syntax](detection-generalization/false-confirmations.md#extracting-intent-from-syntax)) | Not as rules. One general question to the model failed too, see below. For SQL text one narrow form was kept: whether the value stands inside quotes |
| A list of the forms that a database driver uses | 0 of 30 found on code that the list was not written for ([the MongoDB request](detection-generalization/document-operation-request.md#strategies-what-works-what-shows-promise-what-does-not)) | Never as a list: the [general rule](../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first) forbids it |
| Follow each way in which code hands a Node server on, with a list of the uses that add nothing | Review 2 found six more serious errors after those of review 1 were fixed, and each lost routes without a word ([what was tried](detection-generalization/finding-routes-of-node-servers.md#what-was-tried)). Kept instead: read each call that looks like a route, and let the model decide | No reason to |
| In JavaScript, confirm a finding unless a listed kind of unread code stands between | Three reviews, each with one more kind ([what was read](report-shared-code-middleware/say-what-was-read.md#javascript-when-may-a-finding-be-confirmed)). Kept instead: a closed list of the steps that are read | No reason to |
| Confirm a command behind a check that reads only a part of the text, such as "starts with" | Three ways. With a text for the model, 3 of 6 safe programs were Confirmed too. A rule that proves that nothing else protects the value took unknown code for harmless in three reviews in a row ([the three ways](detection-generalization/partial-text-checks.md#the-three-ways)). Such a finding stays in Review | The scanner reads the code that runs before a handler, and the rule would cover commands in real applications: today 0 of 45 |
| A graph of all entries, registrations and functions in memory | Built and taken out before it was committed. It held no values and no calls, so it could not change one finding, and the time was spent elsewhere. Kept instead: an index of the source, with which a scan of Juice Shop went from 64 to 10 seconds ([the attempt](../architecture/repository-graph.md#graph-data-model-attempted-and-abandoned)) | A graph that has values and calls is another idea, see "Not tried yet" |
| Let text patterns find the code of a called function | Seven forms showed the code of another function. The reader of the language records it now ([helpers](held-back-findings/unread-helpers-and-redirects.md)) | No reason to |
| Guess which of two files a page call means, by where the files are | Four designs, and each showed a wrong page in review ([designs in order](held-back-findings/which-page-a-call-means.md#designs-in-order)) | No reason to: exactly one file may have the name, or the call stays open |
| Decide by a rule which value a page gets, when one call sets it and a later call shows the page | Five rules, and a review found a counterexample to each: whether `view.set` or `view.show` keeps a value depends on the library, which is not in the scanned code ([the five rules](page-calls/README.md#five-rules-five-counterexamples)). Such a value stays in Review | Taint is kept for each name and not for each call ([issue 593](https://github.com/zazzcode/zazzles/issues/593)) |
| List what code can do to a map before a page gets it: first the lines that replace a value, then the lines that keep it | The first list got 68 of 127 programs wrong. The second had 1,737 lines, and 7 of 9 safe programs of the next review were Confirmed ([one level down](page-calls/README.md#the-same-mistake-once-more-one-level-down)). Kept instead: count how often the code mentions the map | Not as a list. A form that costs many findings may be added if it can be counted in every language |
| Decide by guards whether a function on the way keeps the name of a page: same extension, no text before the name, no text without an ending | A review found a way around each: `basename(…).replace(…)`, `swap('safe', 'list')`, a function of the project that returns another page. To show the function to the model without a question about it did not help either: 4 of 5 safe programs were Confirmed. Kept instead: [the request asks what comes out of the call](../specifications/scan/pages-named-elsewhere.md#step-1-a-name-that-goes-through-a-function) | No reason to |
| Recognize HTML that a function returns, when no route calls the function, by the shape of the text | The first review found ten points to fix, among them: a route hid a real weakness, ordinary error pages were missed, and harmless Django and WordPress code was flagged. No new record on 19 applications, for 866 added lines ([PR 600](https://github.com/zazzcode/zazzles/pull/600), stopped by the owner). Such HTML [can still be missed](../../docs/scan/how-it-works/middleware-by-language.md#html-that-is-missed) | Not as a rule for forms. [A general way that was proposed](detection-generalization/same-weakness-same-result.md#what-was-proposed) might cover it later. It was not tested on this case |
| Move Mongoose and MarsDB to the request that all database packages share | On Juice Shop 6 of 7 found became 4 of 7, on Gemini ([the four variants](detection-generalization/request-wording-and-agreement.md#baseline-and-the-four-variants)) | The shared request carries the evidence that the special one computes |

## Giving the model more

| Tried | Why we dropped it | Look again when |
|---|---|---|
| Facts about a value, paths and conditions, as text in the request | They fixed a few answers and changed others, on both models. Four other kinds of fact were kept, each after its own paid test ([every attempt](detection-generalization/facts-in-requests.md#every-attempt)) | One kind of fact, with a paid test of the whole set |
| A sentence in an answer choice that explains escaping outside a quoted text | The case it was written for did not move, and two similar ones that were Confirmed fell to Review ([round 2](detection-generalization/sql-request-without-contract.md#round-2-one-fix-kept-one-reverted)) | No reason to: the scanner now sends where the value stands in the text, and on Gemini that confirmed 8 of 8 ([placement](detection-generalization/facts-in-requests.md#where-the-value-lands-in-sql-text-2026-11-26-kept)) |
| Every method with the right name, as candidates for the model | Rejected before it was built: the model would choose the class ([helpers](held-back-findings/unread-helpers-and-redirects.md)) | The scanner can say which class it is |
| Settings of another file, used by the scanner to decide | A real weakness was reported as Protected ([pages](held-back-findings/asking-about-a-page.md#the-shortcut-that-caused-both-boulders)) | No reason to: the scanner shows them and the model reads them |
| Make whole requests shorter by leaving out kinds of evidence | On `gpt-6-luna` 52 of 256 true findings lost ([size](detection-generalization/judge-requests.md#size)). A small request built for one question is something else, and works better than a large one | No reason to |

## Asking in another way

| Tried | Why we dropped it | Look again when |
|---|---|---|
| Ask a second question about weak answers | On `gpt-6-luna` it moved 25 % of the false findings and 40 % of the true ones. On Gemini it did no more than a neutral sentence ([result](detection-generalization/false-confirmations.md#result-of-lead-1-the-second-question-2026-12-15)) | The second question gets code that the first one did not have |
| Confirm only when two wordings agree | On Gemini four true findings lost, for 93.5 % right instead of 92.5 % ([why agreement failed](detection-generalization/request-wording-and-agreement.md#why-agreement-failed)) | No reason to |
| Vote over several wordings with one model | No gain on `gpt-6-luna`. Never measured on Gemini ([the MongoDB request](detection-generalization/document-operation-request.md#strategies-what-works-what-shows-promise-what-does-not)) | A reason to expect more on Gemini. Two wordings did not help there |
| Ask several small questions and compute the verdict from the parts | On `gpt-6-luna` it cleared 20 weak routes ([what the experiments showed](detection-generalization/document-operation-request.md#judging-what-the-experiments-showed)) | No reason to for a verdict. A question that settles one open point is in use |
| Confirm only what two models confirm | On the lab Gemini alone confirmed 52 weak routes and 4 safe ones. Both together confirmed 45 weak ones and the same 4 safe ones ([the comparison](detection-generalization/judge-model-comparison.md#other-differences-that-matter-for-the-work)). As a second opinion on the weak answers of `gpt-6-luna`, Gemini moved 17 of 20 false findings to Review, and 3 of 21 true ones outside the lab too ([result](detection-generalization/false-confirmations.md#result-of-lead-1-the-second-question-2026-12-15)) | Not. The owner decided on 2026-12-23 against a way with two models, because it makes the product more complex. [One judge per scan](../standards/scan-design.md#one-judge-per-scan) stays |
| Drop or lower a finding when the probability of its answer is low | The values overlap. On `gpt-6-luna` a limit of 0.65 would drop 25 true findings to remove 4 false ones ([certainty](detection-generalization/judge-requests.md#certainty)) | The owner changes the rule that [no cut-off is added](../standards/scan-design.md#recall-first-confidence-informs) |
| Ask which of the earlier calls gave the page its value | On Gemini 53 of 54 weak places Confirmed and 6 of 54 safe ones, and then a right answer confirmed safe code: the question was about a name, and our fact about a whole call ([why](page-calls/README.md#why-a-correct-answer-was-not-enough)) | The fact is kept for each name ([issue 593](https://github.com/zazzcode/zazzles/issues/593)) |
| Show the model the lines that name an object and tell it that these are all | It took the list for complete and missed code in the same request that reaches the object by a second name: 3 of 8 safe programs Confirmed ([five versions](page-calls/values-of-earlier-lines.md#what-each-version-did)) | Never a selection that claims to be complete. Show all code, and add pointers that are true as text |
| Ask the model whether a value reaches the page when its line stands in a branch that has ended | It answered `arrives` for 39 of 51 such lines, all wrong, with the `return` or `break` in the request; 7 safe values were Confirmed ([numbers](page-calls/values-of-earlier-lines.md#a-branch-that-has-ended)) | The scanner decides it from the code. Only what it cannot decide is asked |
| Ask in one general question which stored data a request can reach | 16 of 32 found on `gpt-6-luna`, 20 of 32 on Gemini. The rule asked for 80 % ([record reach](detection-generalization/record-reach.md)) | With a request that has only the statement, the code that builds it and the checks around it ([next attempt](detection-generalization/record-reach.md#next-attempt)) |
| Accept every answer "vulnerable" that our evidence rules held back | Counted on saved answers of Gemini, not built: 9 more known weaknesses detected, and 19 more false positives ([the count](detection-generalization/overruled-answers.md#the-count)) | Not for all at once. The scanner gets the fact that was missing, for one kind of record |
| Ask about every finding that our code holds back | On Gemini 13 of 34 weak ones Confirmed, and 13 of 88 safe ones too ([verdicts](held-back-findings/README.md#verdicts)) | Not for all at once. One question for each reason worked for helper functions, and only partly for redirects and pages |

## Middleware and its routes

The owner decided on 2026-12-23 to build no route finder. Even a right list would mislead: by our reading of four real functions, the weak line can run
for 2 to 4 of 287 entries, and the function for nearly all ([the weak line](report-shared-code-middleware/the-weak-line.md)). So a better model or a better rule is no reason to
start again. What would be one is on [the page about the tradeoffs](report-shared-code-middleware/tradeoffs.md#when-to-look-at-this-again).

| Tried | Why we dropped it | Look again when |
|---|---|---|
| Give a middleware the routes that its line names | About 15 kinds of wrong routes, together with the next row ([no route from a line](report-shared-code-middleware/registration-gives-no-route.md)) | See above |
| Prove which function the line really runs | 863 generated programs were right, then a reviewer found three more forms ([the attempt](report-shared-code-middleware/registration-gives-no-route.md#the-attempt-to-prove-it)) | See above |
| Ask the model for the routes | 2 wrong answers in 100 new cases, where the limit was none. They named 15 wrong routes ([the tests](report-shared-code-middleware/asking-the-model-for-routes.md#the-two-tests)) | See above |
| Follow the code of the framework, show possible routes as unproven, or let the project state its routes | Refused on paper: it needs the installed packages; for one guard all 13 routes would be wrong; a saved format to keep for good, for very few lines ([other ways](report-shared-code-middleware/the-weak-line.md#other-ways-that-were-rejected)) | See above |
| Ask the model for the role of each function, with 643 requests | Refused before the test: nobody acts on the answer, and two earlier tests hold most of it ([the reasons](report-shared-code-middleware/what-the-scans-showed.md#asking-the-model-what-role-a-function-has)) | A decision depends on the role |
| Recognize a handler by words such as `view` or `endpoint` | It lost real Flask routes ([the rule](report-shared-code-middleware/say-what-was-read.md#python-and-php-which-function-is-the-handler)) | No reason to |

## Repairs and dependency updates

| Tried | Why we dropped it | Look again when |
|---|---|---|
| Close gaps in the access to stored data by guidance alone | 7 of 59 repairs incomplete in the first run, 9 of 65 in the second ([outcomes](remediation-framework/repair-outcomes-2026-12.md)) | It comes with a check of the repair |
| New fact readers for one language, for better advice | Four slices of work used three reviews each and were not accepted. Three of them are the row above on what a query can reach ([where things stand](remediation-framework/README.md#where-things-stand-2026-12-15)). Kept instead: the advice follows the model's own answer, right for 69 of 72 routes | No reason to |
| Audit: a guard for each case in which a printed pnpm command is wrong | Five reviews, each with a new case ([PR 507](https://github.com/zazzcode/zazzles/pull/507)). A second attempt, one rule with five conditions and a check with the real pnpm, met new forms in three reviews. Now no command is printed for pnpm ([slice 1](../specifications/audit/25-first-run-gaps.md#5-slice-1)) | Audit saves what the rule needs, such as the peers of each release, and the check passes for each pnpm version ([what a later rule needs](../specifications/audit/25-first-run-gaps.md#what-a-later-rule-needs)) |

## Tested, not built

These did not fail as a whole. They wait for a need or for a better result.

| Idea | State |
|---|---|
| Move the runner list into a separate file | The fourth runner needed five production files instead of four with the same 13 edit sites. Revisit if a change removes repeated selection work ([adding a language](scan-adding-new-language/README.md#test-the-name-separately-from-the-work)) |
| Share the receiver and span index through a language callback | Saved eight more control sites than a direct function but no extra edits on the rehearsed changes. Revisit if file grouping or sort order needs to change across readers ([argument containment](argument-use-containment/README.md)) |
| Let the model judge a whole log line | It cleared about two thirds of the harmless lines and none of 57 others. No line in 13 applications needed it ([the test](detection-generalization/log-line-question.md)) |
| Let another tool trace the values | OpenGrep found 571 of 583 small weak programs, where we have 515. On 19 applications it added two real misses, and missed 255 places that we trace, partly because its rules were short. In the product it would be a second engine with its own lists ([the numbers](detection-generalization/same-weakness-same-result.md#another-tool-as-a-yardstick)) |
| Ask what a middleware does, then whether that is weak | 19 of 21 weaknesses found, but 8 of 39 functions had a wrong claim, where the limit was 10 % ([the test](detection-generalization/middleware-behavior-questions.md)) |

## Not tried yet

The aim: the same weakness, written in another ordinary way, gives the same result (owner, 2026-12-23). The first two ideas are the owner's.

| Idea | What we know already | What has to be shown first |
|---|---|---|
| Give the model larger blocks of code and let it name the weak lines. The scanner checks each line that it names | **For:** with the page and one question about it 12 of 15 weak records were Confirmed, and none before. On code that nobody had read, 15 of 23 weak places had no record at all ([pages](held-back-findings/asking-about-a-page.md)). A wider look might find such places. So might a better rule: a prototype for [page calls](page-calls/noticing-page-calls.md) recorded all of them, but it was tuned on that set. **Against:** a small request for one question did better than a large general one ([size](detection-generalization/judge-requests.md#size)), though much of the large one was our own text. Open questions repeat less well than closed ones ([strategy paper, H2](../evaluation/detection-generalization-strategy.md#h2-could-the-model-judge-a-bounded-entry-summary-for-missing-controls)). **A related plan:** option F in [the same paper](../evaluation/detection-generalization-strategy.md#4-options) sends a summary of one entry and looks for missing checks, with 90 requests and rules when to stop. It is deferred until the owner decides. **A test is written,** not run: 300 requests ([what was proposed](detection-generalization/same-weakness-same-result.md#what-was-proposed)) | How many known weaknesses it finds and misses, how many of its lines are wrong, and whether repeated runs agree |
| Let another tool find out which function a name means. Tree-sitter, which we use, only parses | One was tested on 2026-12-25: the public SCIP indexers found 24 of 24 repository calls in capital, but 0 of 9 handlers behind a star import in pygoat and 0 of 35 methods set with `this.x =` in NodeGoat. Their result depends on Node, pip and the `tsconfig.json` on the machine, so we do not add them ([the test](../proposals/shared-symbol-index.md#considered-and-rejected)). CodeQL was not tested for this. It resolves names and values, but it [cannot analyze PHP](../../docs/scan/scanner-comparison.md). As a whole scanner it found 74 of 365 known weaknesses and 94 after tuning, which also depends on its rules ([the scanners](competitor-scanners/README.md#the-scanners-at-a-glance)). None of our samples has its packages installed | That it works without installing or building the application, that we may ship it, and which known misses it closes |
| Rewrite a program in harmless ways and count the records that change, on every change of the scanner | A first number exists: 515 of 583 weak programs have a record ([the number](detection-generalization/same-weakness-same-result.md#the-number)). For one change, a test compares 142 generated cases ([following calls](detection-generalization/following-calls.md#how-firm-it-is)). Records are made without the model. If results are counted too: on Gemini 128 requests sent twice gave 128 equal answers ([the models](detection-generalization/judge-model-comparison.md#other-differences-that-matter-for-the-work)) | That it runs as a test on each change, and that forms which others wrote give a similar number |
