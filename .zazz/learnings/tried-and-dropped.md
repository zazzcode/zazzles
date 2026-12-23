# What we tried and dropped, and why

[Learnings](README.md)

Read this before you propose a new way to find, judge or repair something. Each row is an attempt that ended, with the reason and the page that
has the numbers. "Look again when" is our reading and no plan. An attempt can come back when the reason no longer holds: then say in the
proposal what is different now.

**In short.** Most attempts failed in one of three ways:

1. **A rule that lists forms of code is never complete.** Each review found one more form. This happened with the results of functions, the intent
   of a query, the routes of a middleware and the place of a page.
2. **More text for the model also moves answers that it was not meant for.** Source code that is missing is worth sending. A fact about the code
   helps only sometimes, and only a paid test shows it.
3. **Asking again does not repair a weak answer.** A second question, a second wording or a vote lost real findings, or gained nothing.

## Finding the weak code

| Tried | Why we dropped it | Look again when |
|---|---|---|
| Prove what the result of a function contains, to know more about its value | Three review passes each found lost records, and the third version took exponential time. Kept instead: enter the function and record what is inside ([following calls](detection-generalization/following-calls.md#what-happened)) | A tool resolves values for us, with a proof that no record is lost |
| Read from the syntax what a query is meant to reach | Three pull requests, each with open findings after three reviews, always from a form that no rule listed ([intent from syntax](detection-generalization/false-confirmations.md#extracting-intent-from-syntax)) | Not as rules. A question to the model failed too, see below |
| A list of the forms that a database driver uses | 0 of 30 found on code that the list was not written for ([the MongoDB request](detection-generalization/document-operation-request.md#strategies-what-works-what-shows-promise-what-does-not)) | Never as a list: the [general rule](../standards/general-detection.md#frameworks-and-libraries-the-general-rule-first) forbids it |
| Let text patterns find the code of a called function | Seven forms showed the code of another function. The reader of the language records it now ([helpers](held-back-findings/unread-helpers-and-redirects.md)) | No reason to |
| Guess which of two files a page call means, by where the files are | Four designs, and each showed a wrong page in review ([designs in order](held-back-findings/which-page-a-call-means.md#designs-in-order)) | No reason to: exactly one file may have the name, or the call stays open |
| Move Mongoose and MarsDB to the general request | On Juice Shop 6 of 7 found became 4 of 7 ([the four variants](detection-generalization/request-wording-and-agreement.md#baseline-and-the-four-variants)) | The general request carries the evidence that the special one computes |

## Giving the model more

| Tried | Why we dropped it | Look again when |
|---|---|---|
| Facts about a value, paths and conditions, as text in the request | They fixed a few answers and changed others, on both models. Four other kinds of fact were kept, each after its own paid test ([every attempt](detection-generalization/facts-in-requests.md#every-attempt)) | One kind of fact, with a paid test of the whole set |
| A sentence in an answer choice that explains escaping outside a quoted text | The case it was written for did not move, and two similar ones that were Confirmed fell to Review ([round 2](detection-generalization/sql-request-without-contract.md#round-2-one-fix-kept-one-reverted)) | A new wording gets the same test |
| Every method with the right name, as candidates for the model | Rejected before it was built: the model would choose the class ([helpers](held-back-findings/unread-helpers-and-redirects.md)) | The scanner can say which class it is |
| Settings of another file, used by the scanner to decide | A raw finding became Protected ([pages](held-back-findings/asking-about-a-page.md#the-shortcut-that-caused-both-boulders)) | No reason to: the scanner shows them and the model reads them |

## Asking in another way

| Tried | Why we dropped it | Look again when |
|---|---|---|
| Ask a second question about weak answers | On `gpt-6-luna` it moved 25 % of the false findings and 40 % of the true ones. On Gemini it did no more than a neutral sentence ([result](detection-generalization/false-confirmations.md#result-of-lead-1-the-second-question-2026-12-15)) | The second question gets code that the first one did not have |
| Confirm only when two wordings agree | Four true findings lost, for 93.5 % right instead of 92.5 % ([why agreement failed](detection-generalization/request-wording-and-agreement.md#why-agreement-failed)) | No reason to |
| Vote over several wordings with one model | No gain ([the MongoDB request](detection-generalization/document-operation-request.md#strategies-what-works-what-shows-promise-what-does-not)) | No reason to |
| Use two models, and make a disagreement Review | They differed on 22 routes, and where both confirmed, 5 safe ones remained. It was replaced by one judge for each scan, also because it doubles the cost ([the same page](detection-generalization/document-operation-request.md#strategies-what-works-what-shows-promise-what-does-not)) | **Maybe now.** Since 2026-12-23 being right comes before the cost of calls (owner). [One judge per scan](../standards/scan-design.md#one-judge-per-scan) has other reasons too, so this is the owner's decision |
| Use the probability of an answer as a limit | True and false findings have the same values ([helpers](held-back-findings/unread-helpers-and-redirects.md), [the MongoDB request](detection-generalization/document-operation-request.md#strategies-what-works-what-shows-promise-what-does-not)) | Another model separates them in a test |
| Ask in one general question which records a request can reach | 16 of 32 found on `gpt-6-luna`, 20 of 32 on Gemini. The rule asked for 80 % ([record reach](detection-generalization/record-reach.md)) | The question is split, or a new model passes the same test |
| Ask about every finding that our code holds back | 13 of 34 weak ones Confirmed, and 13 of 88 safe ones too ([verdicts](held-back-findings/README.md#verdicts)) | Not for all at once. One question for each reason works |

## Middleware and its routes

| Tried | Why we dropped it | Look again when |
|---|---|---|
| Give a middleware the routes that its line names | About 15 kinds of wrong routes, together with the next row ([no route from a line](report-shared-code-middleware/registration-gives-no-route.md)) | No route finder (owner, 2026-12-23) |
| Prove which function the line really runs | 863 generated programs were right, then a reviewer found three more forms ([the attempt](report-shared-code-middleware/registration-gives-no-route.md#the-attempt-to-prove-it)) | The same |
| Ask the model for the routes | 2 wrong answers in 100 new cases, where the limit was none. They named 15 wrong routes ([the tests](report-shared-code-middleware/asking-the-model-for-routes.md#the-two-tests)) | The same |
| Recognize a handler by words such as `view` or `endpoint` | It lost real Flask routes ([the rule](report-shared-code-middleware/say-what-was-read.md#python-and-php-which-function-is-the-handler)) | No reason to |

## Repairs

| Tried | Why we dropped it | Look again when |
|---|---|---|
| Close gaps in the access to records by guidance alone | 7 of 59 repairs incomplete in the first run, 9 of 65 in the second ([outcomes](remediation-framework/repair-outcomes-2026-12.md)) | It comes with a check of the repair |
| New fact readers for one language, for better advice | Four pull requests used three reviews each and were not accepted ([where things stand](remediation-framework/README.md#where-things-stand-2026-12-15)) | The advice comes from the model's own answer |

## Tested, not built

These did not fail as a whole. They wait for a need or for a better result.

| Idea | State |
|---|---|
| Let the model judge a whole log line | It cleared about two thirds of the harmless lines and none of 57 others. No line in 13 applications needed it ([the test](detection-generalization/log-line-question.md)) |
| Ask what a middleware does, then whether that is weak | 19 of 21 weaknesses found, but 8 of 39 functions had a wrong claim, where the limit was 10 % ([the test](detection-generalization/middleware-behavior-questions.md)) |

## Not tried yet

The owner asked for these on 2026-12-23. The aim: the same weakness, written in another ordinary way, gives the same result.

| Idea | What has to be shown first |
|---|---|
| Give the model larger blocks of code and let it name the weak lines. The scanner checks each line that it names | How many known weaknesses it finds and misses, how many of its lines are wrong, and whether two runs agree |
| Let another tool find out which function a name means, or trace the value. Tree-sitter, which we use, only parses | That it works without installing or building the application, that we may ship it, and which known misses it closes |
| Rewrite a program in harmless ways and count the records that change, on every change of the scanner | A first number for each language |
