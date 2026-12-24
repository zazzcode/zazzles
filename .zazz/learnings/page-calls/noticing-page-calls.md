# Detection: finding a render by the template that it names

**Finding (2026-12-22, built 2026-12-23).** More weak templates are missed because the scanner does not know the call than because it holds a finding back. A rule without framework names closes that gap: with it, every weak sink of two open
sets has a record that carries its template.

**How firm it is.** The numbers of this page come from a prototype (Claude Fable, as an overlay on [PR 512](https://github.com/zazzcode/zazzles/pull/512)), one run for each build with `gemini-decision-1`. **Both sets were open while it was
built**, and three of its rules were tuned on what they showed. The build in the scanner is [PR 536](https://github.com/zazzcode/zazzles/pull/536); its numbers are in the [contract](../../specifications/scan/page-calls.md). On a
sealed set it recorded fewer of the weak sinks, see [the result](README.md#the-sealed-set).

## The rule

A code place is a candidate render when all of these hold:

1. **It names one template.** A string literal of a call, or of a decorator of the handler, resolves to exactly one template file of the project.
2. **It passes request data.** As arguments, as values bound earlier on the same object, or as what the handler returns.
3. **No other record has the value.**

The record gets two closed questions in one request: does this code render that file with these values (`resolve_named_operation`, see
[operations known by name](../detection-generalization/operations-known-by-name.md)), and what does the template do with the value (`resolve_render_output`, see [asking about a page](../held-back-findings/asking-about-a-page.md)). Only a clearly
unsafe answer confirms, and nothing becomes Protected. Values that were bound earlier are [capped at Review](which-value-a-page-has.md).

The part that resolves names is shared and knows no language. A relative path of words can name a template. A text with a leading slash or a scheme is an address. A template needs markup or a tag outside of code, and the calling file is never
its own template. A name that no shown part of the template reads gives no record.

## Three designs

| | A. At the call, with taint (chosen) | B. At the handler, template first | C. By the origin of the package |
| --- | --- | --- | --- |
| Rule | A call or decorator names one template, and request data flows into it | A handler that names a template and reads request input is a record. The model decides which values arrive | Each package call with a literal and request data is asked whether it renders |
| Noise in 31 other applications | 10 new records | Up to 248 places name a template | Every `db.get('k', v)` and `log.info('m', v)` |
| Weakness | Each form of a call needs a small binding in the reader | "Request data reaches the template" is not established, so a fact of the record would be false for its lines | There is no template source to send |

Following the project's own render function down to the engine was a fourth idea. It covers one form only, and the call of that function already names the template. One idea of B went into A: the template must read the name.

## Numbers

Recording, without a model. A sink counts when a record names its line and the request would carry the template:

| Set | Weak, before | Weak, prototype | Safe, before | Safe, prototype |
| --- | --- | --- | --- | --- |
| First | 17 of 23 | 23 of 23 | 19 of 29 | 26 of 29 |
| Second | 8 of 23 | 23 of 23 | 7 of 29 | 26 of 29 |

Judged. The goals were at least 60 % of the weak and at most 10 % of the safe sinks Confirmed:

| Build | First set, weak | First set, safe | Second set, weak | Second set, safe |
| --- | --- | --- | --- | --- |
| Without page calls (PR 512) | 14 of 23 | 2 of 29 | 7 of 23 | 1 of 29 |
| Prototype | 19 of 23 | 0 of 29 | 21 of 23 | 1 of 29 |
| Prototype on a later state of PR 512 | 19 of 23 | 2 of 29 | 21 of 23 | 1 of 29 |
| The scanner after the split, second set only | | | 19 of 23 | 1 of 29 |

- **The safe counts rest on a counting rule.** A finding can name the call and not the line in the template. When one call writes weak and safe values, the finding covers the whole call: 14 safe sinks of the first set, 18 of the second. They
  were not counted as false positives, and a stricter count was not made.
- **No regression.** Over 33 applications none of 5,978 existing records was lost or changed. The 31 applications outside the sets got 10 new records. Each of them is a real render; in 7, request data is a value of the template.
- **Precision of the 20 new records in the sets:** 19 real renders, and one collision, `assign('cake', value)` beside `cake.tpl`. That collision was the first sign of
  [the problem that took six reviews](README.md#the-problem).

## What was tuned

- **Functions of the language and its standard library are excluded.** `strpos(value, "info.php")` and `path.join(…, file)` matched a file by accident.
- **For a render that the reader knows, only request data itself is asked again,** and not the result of a query. The first version gave 38 records for query results in one sample.
- **A record at the return of a handler wins** over the record of the call.

The first two came from sample applications that are also counted above, the third from existing tests.

## What the reviews taught about detection

Five reviews of the build found 13 serious defects, and none was about the idea. All were about what stands around the call. Five of them are the [stateful view objects](README.md). The others:

- **A name identifies a template, not a render.** Loggers, caches, queues, routes and modules carry the same names, and `require('./user')` even has the path. Useful signs need no list of packages: a key with a colon is no file, a value
  without a name has no place in a template, and a file without a place for a value cannot be meant by a name without an extension.
- **A weak signal must not compete for a budget with a strong one.** A scan reads at most 2,000 functions without a route. Functions that only name a template displaced functions with an SQL query, in all three languages. They are read last now.
  A new reason to read code needs a test at the limit.
- **A fix can remove knowledge.** One fix changed the protection of an output that had been right. The third round took code back.
- **One value, one record needs one owner.** Each reader first had its own rule for a render inside of an output, and each missed other forms. `settlePageCalls` now decides on the finished records.
- **Guess less around the call.** A rule that told `this.view` from `this.jobs` was added for one review and removed for the next, because it lost real renders. The question tells them apart.
- **A lookup for each call is quadratic.** 4,000 calls on one object took 85 s. The maker of an object is now found once per scope.

## Open

- **A confident "not a render" closes the record.** `redirect('login', next=v)` and `url_for('index', q=v)` need that answer, and a wrong one would hide a real render. The sealed set had none.
- **A literal with a leading slash is no template.** That excludes `redirect('/login')` and loses templates with an absolute path. The number was not measured.
- **The model can take an escape for a raw write** when the engine is unknown: `{{ message }}` or `<%= m %>` of a made-up library was confirmed in two small programs.
- **Forms that are not recorded** are in [issue 544](https://github.com/zazzcode/zazzles/issues/544).
