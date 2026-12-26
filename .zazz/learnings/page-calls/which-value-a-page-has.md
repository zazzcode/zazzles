# Experiments: which binding reaches the template

**Finding (2026-12-23).** For a view object that is filled before it renders, neither a static rule nor a question with per-call facts decides safely which value the template has. The findings are capped at Review.
The [overview](README.md) has the argument. This page has the material behind it: the options, the wording, the errors of each design, and how to repeat the runs.

**How firm it is.** `gemini-decision-1`, three synthetic applications by the author of the change, two of them open while the wording was made. Use the numbers to compare designs.

## The benchmark

| Property | Value |
| --- | --- |
| Applications | Three, each with JavaScript, Python and PHP |
| Sinks | 108: 54 weak, 54 safe. 12 cases for each application, each case in every language |
| Weak cases | Bind and render, a map under one key, a value that is named like a template, a binding in a branch, a fixed value overwritten by request data, an early return with another template |
| Safe cases | Overwritten by a later call, by the call that renders, or with a map; bound for another template, on another object or under another name; an error page with an early return |
| Labels | Written before the runs, kept outside the application, never changed |
| Packages | Made up, so neither the scanner nor the model can know the API |
| Kept in | `checks/pagevalue-made-up-20261223`, with the scan results outside the repository |

**What it does not have:** a call that overwrites one name and passes request data under another one. Review 6 found that class, see [the join](#the-join-that-failed).

## The rules and their reviews

The [overview](README.md#five-rules-five-counterexamples) has the five rules. Each review is public, with the program that broke the rule:

| Rule | Broken by |
| --- | --- |
| 1 | [Pass 1](https://github.com/zazzcode/zazzles/pull/536#issuecomment-7995843184), no. 3 |
| 2 | [Pass 2](https://github.com/zazzcode/zazzles/pull/536#issuecomment-7996387852), no. 1 |
| 3 | [Pass 3](https://github.com/zazzcode/zazzles/pull/536#issuecomment-7998160249), no. 2 |
| 4 | [Pass 4](https://github.com/zazzcode/zazzles/pull/536#issuecomment-7999620604), no. 1 |
| 5 | [Pass 5](https://github.com/zazzcode/zazzles/pull/536#issuecomment-8000201119), no. 1 |

## The choice after the fifth review

By the rule of the project, a serious finding after pass 5 stops the work and goes to the owner. Three options were measured on the first two applications:

| Option | True positives | False positives | Assessment |
| --- | --- | --- | --- |
| Keep rule 5 | 36/36 | 11/36 | One more counterexample was only a matter of time |
| Drop earlier values when a call names a template | 30/36 | 8/36 | Recommended by the lead first, withdrawn after this run |
| Bind under every name, let the model decide | 36/36 | 13/36, with the old question | Chosen: no true positive lost, and the question could still be improved |

The owner's criterion was that a result must be neither fragile nor flaky, and that the model gets the data for its decision.

## The designs of the question

All designs share one analyzer output: the value is bound under the literal of the call and under each key of the map.

| Design | What the model saw | Dominant error |
| --- | --- | --- |
| Output question only | Handler, template, "how does the template write this value" | Overwritten values. Values that went to an error page were seen (0 of 8 confirmed) |
| Plus one step and one answer, "another value" | The same question, longer | Overwritten by an *earlier* call. Only an overwrite by the rendering call improved |
| Plus the ordered calls as facts | Calls with a flag for request data | The same. Context did not change what the model attended to |
| Separate question, `resolve_page_value` | The same facts, and the calls as the answers | Nested values, such as `put('row', { n })` two times |
| Plus the names that the template reads | "The page writes the name `q`" | Replaced maps, a template named in a variable, two templates with an early return |

The counts are in the [overview](README.md#moving-the-decision-to-the-model).

### The final request

For `set('q', req.query.q); set('q', 'all'); show('list')` the request had this block, shortened:

```json
{
  "names": ["q"],
  "entries": [
    { "entry": "call_1",    "at": "app.js:12", "code": "view.set('q', req.query.q)", "hands_over_request_value": true },
    { "entry": "call_2",    "at": "app.js:13", "code": "view.set('q', 'all')",       "hands_over_request_value": false },
    { "entry": "operation", "at": "app.js:14", "code": "view.show('list')",          "hands_over_request_value": false }
  ]
}
```

The answers were `call_1`, `call_2`, `operation`, `none` and `cannot_tell`. Policy: an unsafe template is Confirmed only when the chosen entry has the flag. Everything else, and no answer, is Review. The wording, version `page-value-v1`, is
in commit `d3b6916b`, `scan/internal/analysispacks/page_value.go`.

### The join that failed

The flag is a fact about a program point. The question is about a name at that point. The two agree only while each call binds one name:

| Program | Right answer | Flag | Result | Truth |
| --- | --- | --- | --- | --- |
| `set('q', q); set({ q: 'fixed', sort: s }); show('list')` | `call_2` | true, for `sort` | Confirmed | safe |
| `set('q', q); set('sort', s); set('q', 'fixed'); show('list')` | one answer for two names | true, for `sort` | Confirmed | safe |
| `show('error', { m: q })`, return; `show('form', { error: null, name: n })` | `operation` | true, for `name` | Confirmed | safe |

`q` and `error` are written raw, `sort` and `name` escaped. Each form was judged in JavaScript (three runs) and PHP (two runs), and each run confirmed all of them. In the first form the model also chose `call_1` in JavaScript, which is wrong
by itself.

As a control, the third form *without* an earlier value was judged in all three languages. None of four safe sinks was confirmed, and the weak one beside them was. So the error is in the join and not in the question about the output.

## What the code did after that

*State of 2026-12-24. Since 2026-12-25 a value of an earlier line has a record and a question of its own, about one name that one line gives: [values of earlier lines](values-of-earlier-lines.md). `ByCertainty` is now `PageRecords`. What this
section says about maps still holds.*

`parse.PageSets.Before` marks each value from an earlier call as unsettled. For what the call itself hands over, `parse.PageMaps` counts mentions: `Settle` marks every value of a map that the code names more than twice, and `Last` marks
all values of a call when something can follow on the object of the page. The count goes over the function that owns the variable, with its callbacks: the first version of it counted a part of the request, `req.body`, only in the
function around the call, and review 9 changed `req.body` before a callback that shows the page. `ByCertainty` then makes two records of one call when it has both kinds, so that one uncertain value does not hold back a certain one.

A record with an unsettled value has the gap `page_value_unresolved`, and `analysis.NothingToAsk` keeps it from the model: no answer could change its status, so a request would cost money for nothing.

The reader of a language supplies a `MapCode` of about 100 lines, which says what a variable, a function and a map look like, and nothing about what a line does. The rule is number 14 of the
[contract](../../specifications/scan/page-calls.md).

### Before you add a case

Two earlier versions read what each line does, and both failed in review for the same reason: a form that nobody had thought of. If too many real findings are held, this is the order to try:

1. Measure on applications which form costs findings. Our guess is the map that is filled line by line.
2. Add it as something that can be *counted* for every language, for example "each key is written once, and nothing else names the map".
3. Add it to the lists of `TestEveryChange` in each reader first, so that it is tested together with every way to replace a value.

A list of harmless functions, methods or operators is the version that failed.

### What the rule holds although it is weak

- A map that is filled line by line, copied, logged, or handed to another function first. The rule does not look at what the line does, so a harmless one counts too.
- A map that a helper returns, `show('list', context(q))`.
- A whole part of the request that something else in its owner names too. An imported `request` in Python and `$_GET` in PHP belong to the file, so `show('list', request.form)` is held when another route of the file uses `request.form`. `req.body` in JavaScript belongs to the handler, so a callback that hands
  it over is held when the handler reads `req.body.id` first.
- `{ ...req.query, n: 'all' }` with a template that uses `n`: which of the names the request has is not known.

An application whose render calls all look like this gives Review findings and no Confirmed ones. The remaining forms are in [issue 544](https://github.com/zazzcode/zazzles/issues/544), the values of earlier calls in
[issue 593](https://github.com/zazzcode/zazzles/issues/593).

## Cost

| Runs | Paid requests |
| --- | --- |
| Five designs, each judged two to four times | 1,652 |
| The small programs for this page, review 6 and the control | 49 |
| The second open set on the build after the split | 24 |
| Safe programs with a replaced value that the first version of the split still asked about | 6 |
| The 127 programs with maps, two runs for Python and PHP | 145 |
| Safe programs of review 8, to see whether a wrong question becomes a wrong result | 14 |

Three runs of the final wording gave the same status for 248 records. Repeating a run therefore told us that a design is stable, and nothing about its accuracy. New programs told us more than more runs.

## What it teaches

- **Join facts on the subject of the question.** A fact about a line and an answer about a name do not combine, even when both are right.
- **One decision for each question.** A second decision inside a question is answered at the cost of the first, or not at all.
- **Prefer program points over judgments as answers.** The analyzer can check a program point.
- **Name the subject.** If the analyzer knows which variable matters, the question must say so.
- **Write a control for each counterexample.** It showed which part of the pipeline was wrong before anything was changed.
