# Does the value of an earlier line reach the page?

2026-12-25, `gemini-decision-1`, [issue 593](https://github.com/zazzcode/zazzles/issues/593), [contract](../../specifications/scan/page-values-set-earlier.md). Follows [which value a page has](which-value-a-page-has.md).

`view.set('q', q); view.show('list')`: whether the page still has `q` depends on the code in between and on the library. The scanner does not decide it. It makes one record for one name that one line gives, and asks a closed question.

**In short.** Give the model the whole code, and pointers into it that are true as plain text. Do not give it a selection and call that complete. The question works, but on applications of another author only 9 of 39 weak places got it ([sealed set C](#the-third-sealed-set-the-question-works-and-is-asked-too-seldom)). What to do next, in order: [issue 733](https://github.com/zazzcode/zazzles/issues/733).

## Asking about one name is what works

The [earlier design](which-value-a-page-has.md#the-join-that-failed) asked about a whole call and joined the answer with a question about one name. Now the record, both questions and all facts are about the same name of the same line. On the three trap
applications that gave 54 of 54 weak and 0 of 54 safe places Confirmed, against 0 weak before.

## The selection that misled the model

The first version showed the statements that name the variable of the object and said: "they are all lines between the two that name the object". It held a record when the object had a second name, by a rule about how the code uses the variable. A
review broke it with ordinary code:

```php
$data = $smarty->assign('n', 1);     // $data is $smarty
$smarty->assign('q', $_GET['q']);
$data->assign('q', 'all');           // not in the list: the line does not name $smarty
$smarty->display('list.tpl');
```

The whole function was in the same request, in another part of it. The model still answered `arrives`, because the list claimed to be complete. More holds would have been a longer list of forms: `const { path } = ctx` and `const s = ctx.state` look alike to the
parser, and one is harmless.

## What each version did

Weak and safe programs Confirmed. The second names are 50 programs in pairs: the same shape, once with code that reaches the object and once without.

| Facts beside the question | Traps (54, 54) | Second author (15, 17) | Mine (37, 75) | Second names (25, 25) |
| --- | --- | --- | --- | --- |
| 1. Lines that name the object, those that give the name again marked, second names held | 54, 0 | 13, 1 | 35, 5 | first half only: 11, 3 of 12, 12 |
| 2. All code from the value to the page call | | | | 23, 6 |
| 3. And the code of the function before it, and the called project functions | 53, 2 | 14, 3 | 33, 3 | 24, 4 |
| 4. And the lines that say the name again | | 14, 3 | | 24, 2 |
| 5. And the lines that name the variable of the object | 54, 2 | 14, 2 | 34, 1 | 24, 2 |

- **One step away is too far.** In version 2 the body of `resetView()` was in the request, and the model did not look it up. Beside the question it was used more often, though not always.
- **Pointers help even when the code is there.** Without them the model missed plain lines such as `page.put({ q: 'all' })` and `$renderer->setAttributes([])`.
- **A pointer can be plain text.** The lines are found by the name and the variable as words. No grammar and no list of calls is needed, and it is the same in Java and Go.
- One run for each version, so differences of one or two programs mean nothing. Versions 2 to 5 were made with these programs in view.

## A branch that has ended

```php
case 'a': $smarty->assign('q', $_GET['q']); $smarty->display('a.tpl'); break;
case 'b': $smarty->display('b.tpl'); break;      // {$q} of b.tpl is empty here
```

Two functions in each of three languages, each with a page in six branches (6 programs, 36 page calls), 93 paid requests:

| The line that gives the value | Asked | Answer `arrives` | Confirmed |
| --- | --- | --- | --- |
| In the branch of the page call | 42 | right in all | 15 weak places, no safe one |
| In a branch that has ended | 51 | 39, all wrong | 9 weak places a second time, 7 safe values |

- **The model does not follow the end of a branch.** The `return` or `break` was in the code that it got. It looks for a line that replaces the value, and there is none.
- **Asking only about the last line of a name is no repair.** Where the own branch gives nothing, the last line is that of an ended branch.
- **It is a fact, so no question is needed.** `parse/page_reach.go` decides it for all languages. Each language has a table that says how the program goes through about 15 kinds of statements.
- **Looking for signs of an ended branch was fragile.** The first version went up from the line and looked for a statement that leaves. Three reviews in a row each found an ordinary form that it decided wrongly: a `try` with `finally`,
  a `try` that had ended before a `break`, and `if (x) { break; }` before a `return`. The first and the last one held a value that arrives.
- **Now it goes the other way.** One pass from the end of the function to its start marks each part from which the program can still get to the page call. For each part it knows where the program goes on: behind it, after `break`, after `continue`,
  and after an error. Every doubt is a way: a condition can have any value, each line of a `try` can fail, and a jump to a label or an unknown statement with lines in it can lead anywhere.
- **So a gap costs a question and hides nothing.** With any one kind of statement taken out of a table, no value that arrives is held. Only `break`, `continue` and `goto` must be there, because without them the program seems to go on with the next line.
- **Checked with every small program, really run** ([how, and what it leaves out](../../evaluation/page-reach/README.md)). All programs with one compound statement (`if`, `else if`, loops, `switch` or `match`, `try`, `with`), with up to two lines in each block, also empty ones, and a condition that gives the value or shows the page.
  Each one alone, in a loop, and in JavaScript and PHP with jumps to an outer place. Beside them random programs that are nested up to five deep. Each ran on all its ways, up to nine decisions, and the result was compared with the answer of `Reaches`.

  | 714,184 programs | JavaScript | PHP | Python |
  | --- | --- | --- | --- |
  | A run brings the value to the page: asked | 218,554 | 120,397 | 119,419 |
  | A run brings the value to the page: held | 0 | 0 | 0 |
  | Both lines run, but no run brings the value to the page: held | 14,184 | 13,741 | 12,674 |
  | Both lines run, but no run brings the value to the page: asked | 13,401 | 9,728 | 4,351 |

- **Random programs were not enough.** 7,500 of ours in each language showed nothing wrong. 112,000 of the reviewer showed a `break` in the `else` of a Python loop, and 48,000 more with empty blocks an empty `try { }`. The set of all small programs finds both in a few minutes,
  and a third one that no review had seen: `out: { try { break out; } finally { view.set('q', q); } return; } view.show('list')`.
- **All programs are not enough either when the list of statements comes from memory.** Python's `with suppress(KeyError):` ends an error, so the program goes on behind it. The table took `with` for plain lines, and so did the program that ran them. List the statements from the grammar.
- **Values that arrive without any record are another matter:** 2 % in random programs of JavaScript, 8 % in PHP and 30 % in Python, there mostly because nothing uses the result of the page call ([issue 665](https://github.com/zazzcode/zazzles/issues/665)).
- **The walk is about one run of a function.** `rows.forEach((row) => { if (!row.ok) { view.set('q', q); return; } view.show('list'); })` shows the value in the next run. So the walk decides nothing in a function inside another one when the object comes from outside.
  A handler inside `module.exports = (app) => { … }` gets its object as a parameter and keeps the rule.
  The price: a function that runs only once, such as a PHP route `function () use ($view) { … }` inside another function, is asked about its ended branches too. 12 branches with two values each give 156 records there and 35 elsewhere.

## The third sealed set: the question works and is asked too seldom

Ten applications of an author who did not know the scanner, 39 weak and 63 safe places, opened once after the last review. The goals were 60 % and 10 %.

| | `stage` | This change |
| --- | --- | --- |
| Weak places Confirmed | 7 of 39 (18 %) | 13 of 39 (33 %) |
| Safe places Confirmed | 7 of 63 (11 %) | 10 of 63 (16 %) |
| Weak places with a question about their own value | | 9, of which 7 Confirmed |

- **We measured the answer and not the coverage.** All known programs had the form `view.set('q', q); view.show('list')`, because the design is about it. 54 of 54 said that the question is good. Nothing said how often code has this form.
- **The most frequent form is the one we hold back.** 14 of 26 misses fill an array or a dictionary first: `$data['ref'] = $ref; render('show.twig', $data)`. For this scanner that is another case, because the page call gets the data and not the object. For the author it was the same thing. The facts that the question needs
  (all code from the line to the call, who else gets the object) are the same.
- **Count forms before you build.** Free scans of a few foreign applications would have shown the 14 on the first day. Ask of each weak place "is it asked about at all?" before the first paid request.
- **A sealed set also finds defects that ten reviews did not.** `res.locals.q = q; res.render('list', { n: q })` lost its finding, because one input gets one record. The reviews looked at the new code. The loss was in an older rule that the new record passes through, and three copies of it had drifted apart.
- **A review finds what a rule does wrong, and not what the rule is not asked about.** After pass 4 the reviews were mostly about `Reaches`, which now holds back none of 458,370 values that arrive. None of the 26 misses on set C comes from it.
- **Ask a reviewer for the lost record.** Pass 11 got the question "where does a value disappear without any record?" and found three more places in one pass, two of them older than the change.

- **One question for one kind of value.** A value of an earlier line had a shorter request when the reader knows the render. The model then confirmed `int(q)` and a counter, which it judged right with the longer one. No free check shows this: the records were right, and only the answers were not. Judge a few safe programs after each change of what is asked.

## What it does not do

- It is not sure of a value that a function of the project replaces. `defaults()` with `ctx.state.q = 'all'` inside was answered wrongly in versions 2 to 5.
- It takes `ctx.session.q` for data of the page now and then.
- The certainty of an answer does not separate these cases: wrong answers reach 0.92 (`ctx.session`), right ones start at 0.44. So there is [no cut-off](../../standards/scan-design.md#recall-first-confidence-informs).

## Cost

2,007 paid requests: 492 for the design, 326 for the first version, 883 for versions 2 to 5, 93 for the branches, 120 for sealed set C, 93 for the repairs after it.
