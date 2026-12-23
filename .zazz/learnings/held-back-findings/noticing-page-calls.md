# Noticing page calls

**Finding (2026-12-22).** The scanner misses more weak pages because it does not know the call than because it holds the finding
back. A rule without framework names found those calls in a prototype: every weak place of the two opened sets then had a record with
its page. It is not proven, and it is not in the scanner.

**How firm it is.** A prototype by Fable 5.2 as overlay files on the state of
[PR 512](https://github.com/zazzcode/zazzles/pull/512) after review pass 1, later moved to a newer state by the lead. Judged with `gemini-decision-1`, one
run for each build. **Both sets were open while it was built, and three of its rules were changed on what the samples and existing
tests showed, so this is no proof.** A third set of 24 weak and 32 safe places is closed. It is for the final build, once, and a place that the scanner does
not notice counts there as missed. The prototype and its report are kept
with the scan results, outside the repository, in `checks/pagecalls-prototype-20261223`.

## The rule of the prototype

A code place is a page call when all of these hold:

1. **It names one page.** A text argument of a call, or of a decorator of the handler, names exactly one page file of the project.
2. **It hands request values over.** They are arguments of the call, values set earlier on the same object, or what the handler returns.
3. **No other record has the value.**

The record gets two closed questions in one request: does this code render that file with these values, and what does the page do
with the value. The first is one more entry of the existing question for an operation that is known only by name
(`resolve_named_operation`, see [operations known by name](../detection-generalization/operations-known-by-name.md)). The second is the
question of [step 2](asking-about-a-page.md). Only a clearly unsafe answer gives Confirmed, and nothing becomes Protected.

The shared part names no language. A text can name a page when it is a relative path of words; a text with a slash at the start or
with a scheme is an address. A page file must have markup or a template tag outside of code. The calling file is never its own page.
A value that is handed over under a name that no shown part of the page uses gives no record.

## Three designs were compared

| | A. At the call, with the flow of the value (chosen) | B. At the handler, page first | C. By the origin of the package |
| --- | --- | --- | --- |
| Rule | A call or decorator names one page, and the reader's flow shows request values handed to it | A handler that names a page file and reads request input gives a record. The model decides which values reach the page | Every package call with a text and a request value is asked whether it renders |
| Noise in 31 other applications | 10 new records | Up to 248 code places name a page | Every `db.get('k', v)` and `log.info('m', v)` |
| Weakness | Each form needs a small binding in the reader | "A request value reaches the page" is not established, so a fact of the record would not be true of its lines | No page source to send |

A fourth idea, to follow the project's own render function down to the call of the engine, covers only that one form. It is not needed:
the place that calls the project function already names the page. One idea of B went into A as a filter: the page must use the name.

## Numbers

Without a model, a place counts when an XSS record names its line and the request would show the page:

| Set | Weak with record and page, before | Prototype | Safe with a record, before | Prototype |
| --- | --- | --- | --- | --- |
| First | 17 of 23 | 23 of 23 | 19 of 29 | 26 of 29 |
| Second | 8 of 23 | 23 of 23 | 7 of 29 | 26 of 29 |

Judged. Goals: at least 60 % of the weak places Confirmed, at most 10 % of the safe ones.

| Build | First set, weak | First set, safe | Second set, weak | Second set, safe |
| --- | --- | --- | --- | --- |
| Without page calls (PR 512) | 14 of 23 | 2 of 29 | 7 of 23 | 1 of 29 |
| Prototype | 19 of 23 | 0 of 29 | 21 of 23 | 1 of 29 |
| Prototype moved to a later state of PR 512 | 19 of 23 | 2 of 29 | 21 of 23 | 1 of 29 |

- **The safe counts rest on a counting rule.** A finding of a page call can name the call and not the line in the page. When one call
  writes weak and safe values, the finding covers the whole call. That is so for 14 safe places of the first set and 18 of the
  second. They were not counted as false alarms. A stricter count was not made.
- **The two safe places of the last row** are the one record that changes between builds, as in step 2.
- **Other applications.** Over 33 scanned applications none of 5,978 existing records was lost or changed. The 31 applications
  outside the two sets got 10 new records. The designer read all ten: each call does render the page, and in 7 a request value is
  data of the page. The others hand over stored data, or the page only compares the value.
- **In the two sets** the prototype added 20 records. 19 are real renders. One is a collision: in `assign('cake', value)` the name
  of the value is also the name of the page `cake.tpl`.

## What was tuned on the samples

The first two were changed after a look at sample applications that are also counted above, the third after existing tests:

- **Functions of the language and its standard library are no page calls.** `strpos(value, "info.php")` and `path.join(…, file)` gave
  false records, because a text in them matched a file.
- **For a render that the reader already knows, only a request value itself is asked again**, not the result of a query. The first
  version gave 38 records for query results in one sample. Stored values are step 3.
- **A record that the return of the handler already makes wins** over the record of the page call.

## What the build and its reviews taught

The prototype became `parse/page_calls.go` and one reader for each language ([contract](../../specifications/scan/page-calls.md)). Five reviews found 13 rocks. None was about the idea or the
questions. All were about what stands around the call:

- **A name says "this page", not "this is a render".** Loggers, caches, queues, routes and modules have the names of pages too. `require('./user')` even has the path of one. What helped were signs that need no list of
  packages: a key with a colon is no file, a value without a name has no place in a page, and a file without a place for a value is no answer to a name without an extension.
- **"Set earlier on the object" mixes pages, and no rule of the scanner settled it.** `end('mail', ['q' => $q])` and `assign('user', ['name' => $name])` look the same. Five of the 13 rocks came from here, one or more in each pass:
  each fix chose for one form and broke another. Asking the model ended it, see below.
- **A weak sign must not use up a limit.** A scan reads at most 2,000 functions without a route. Functions that only name a page took the places of functions with an SQL query, in all three languages. The review saw it in PHP only.
  They are read last now. A new reason to read a function needs a test at the limit.
- **A fix can take away what the scanner knew.** One fix changed the protection of an output that was right before. Three of the fixes of the second review broke something, so the third round took code back.
- **One value, one record, needs one place that decides.** Each reader first had its own rule for a page call inside of an output, and each missed other forms. Now `settlePageCalls` reads the finished records.
- **Guess less around the call.** A rule that told `this.view` from `this.jobs` was written for one review and taken out for the next, because it lost real renders. The question about the operation tells them apart.
- **A search for each call makes a scan slow.** 4,000 calls on one object took 85 s. What made an object is now looked up once per scope, and the values that were set are listed only for a call that names a page.

## Let the model choose the call, not judge the rule

After the fifth review the scanner stopped to choose which value a page gets. What each try did, on three small applications of traps (54 weak and 54 safe places; `gemini-decision-1`):

| Try | Result |
| --- | --- |
| The question of the page alone | It saw a value that was handed to an error page (0 of 8 Confirmed), and not one that a later call replaced |
| One more step and one more answer inside that question | Better for a value that the showing call replaces, no better for one that an earlier call replaces |
| The same with a list of the calls in the request | No better: 10 of 36 safe places Confirmed, 8 before the list |
| A question of its own, whose answers are the calls | 3 of 36 safe places Confirmed, all 36 weak ones kept |
| The same on a third application | 6 of 18 safe places. The question did not say which name it was about |
| With the names that the page writes | 6 of 54 safe places, 53 of 54 weak ones |

- **One question that has two parts gets the answer of one part.** The model said how the page writes the name and not whose value it is. This is the rule "a request for one purpose" seen from the other side.
- **Offer the lines as answers.** "Which of these calls gave the value?" is answered better than "is the request value still there?". The scanner then adds what it knows for certain: whether that call hands over a request value.
- **Name the subject.** The names were known to the scanner and not in the request.
- **Wrong answers were steady.** Five designs were judged two to four times each, and no status changed between the runs. A repeated run says nothing about right or wrong.
- **What is left:** a data object that is replaced by another one (`put('row', …)` two times), and a page that is named in a variable.

## Open questions

- **Should "this code does not render the page" close the record?** The other named operations close as Not applicable at a floor of
  probability. Then a confident wrong answer hides a real render. `redirect('login', next=v)` and `url_for('index', q=v)` give a
  record that only this answer removes, so this is the main cost of the design. The proposal is to keep the rule and to count the
  false closures on the closed set.
- **A name with a slash at the start is left out.** That removes `redirect('/login')`, and it loses pages that are named with a full
  path. How many was not measured.
- **Where the record of a decorator stands.** Now on the return, which fits the labels.
- **The record of the return has no page source.** It wins over the page call, so the model does not see the page for it.
- **A handler without a known route** is searched from a text that names a page in Python only.

## What the change still has to do

- The record says that the response is a page, as every reader writes it. Only the question establishes that.
- The model needs to see what is called. The import line or the project function is added in JavaScript and Python, not in PHP. The
  PHP reader does not add the source of a page at all yet.
- A Smarty `{include file='top.tpl'}` is not found as a part of the page.
- Shortcuts of the prototype: values are read twice, the page test reads files that are then not in the list of inputs (see the
  failed scan in [which page a call means](which-page-a-call-means.md#what-it-teaches)), and renders that a reader knows get the new
  contract where they should keep their own.
- The second reader of saved reports was not run on a report with the new contract.
- Not covered, by the same rule: a class attribute that names the page, a value that is set as a property or in another function, a
  plain PHP `include` of a page, and a name in a return, as in Java.
- Older than the prototype: for some pages that the JavaScript reader reads itself it records nothing, such as an EJS include or
  `locals.q`, a Pug `p!= q`, and loops. For a render that the reader reads itself, the prototype records the request values that no
  read output wrote. Whether that covers these forms was not measured.
