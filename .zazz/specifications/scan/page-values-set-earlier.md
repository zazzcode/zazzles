# A value that an earlier line gave a page is asked about by itself

Held-back findings · follows [page calls](page-calls.md) and [pages named elsewhere](pages-named-elsewhere.md) · contract 2026-12-25 · [issue 593](https://github.com/zazzcode/zazzles/issues/593).
The project owner is the deliverable owner and approved the design on 2026-12-25. One draft pull request to `stage`. Human merge only.

## 0. Capability

### Why we need this

Much code gives a page its values on one line and shows the page on another:

```php
$this->smarty->assign('tag', $_GET['tag']);
$this->smarty->display('sites.tpl');
```

```js
ctx.state.notes = form.notes
await ctx.render('tastings/preview')
```

A line in between can replace the value, and each library has its own rule for that. The first form is a finding in Review about which nothing is asked. The second has no finding at all. Together
they were 4 of the 10 missed weak places of [sealed set A](pages-named-elsewhere.md#step-1-sealed-set-a).

An earlier question to the model joined a fact about a whole call ("it hands over a request value") with an answer about one name, so that a right answer
[confirmed safe code](../../learnings/page-calls/which-value-a-page-has.md).

### What changes

One record is about one value: **one name, given by one line**. The request shows all code from that line to the page call. One closed question asks whether the value is
still there when the page is shown. The finding is Confirmed only when it is, and when the page writes it unsafely.

### The five questions

1. **Which pattern?** A page gets a value on one line and is shown on another.
2. **Which rule, and which three cases?** The rule is above. A call on an object (`assign('q', q)`), a write to a field of it (`$view->q = $q`), and a write to a field further in (`ctx.state.q = q`).
3. **Every language?** Yes. A reader says what an object, a field and the names in a call look like. In Java the object is the parameter `model`, also when the handler shows the page with `return "list"`; in Go it is the map that the call
   gets. Neither needs another rule, and neither is built or tested here.
4. **What is the simplest version?** Calls only, without field writes. It loses the form of Koa, Express and Zend.
5. **How does it fail?** The model takes a replaced value for one that is still there, and a safe page is Confirmed. A record that is held or doubtful is a visible Review.

### Not in this contract

Values that another function or a middleware set. An object that shares no variable with the page call, such as `c.q = q; render('list')`. A map that is filled line by line and then handed over, which stays with
[rule 14 of page calls](page-calls.md#1-rules). Values given to an object that was made for the page, `$v = view('list'); $v->with('q', $q)`, when more follows: the same rule holds them.

## 1. Rules

The rules of page calls stay, except where one is changed here.

1. **What belongs to the page.** The object that gets the value and the object that shows the page are the same, or one is a part of the other: `ctx.state` and `ctx`, `$this->view` and `$this`. `this.log` and `this.view` share a
   variable only and are not connected. Both stand in the same function, and the variable did not get a new object in between.
2. **What gives a value.** A call on the object (`SetBy` in `parse/page_calls.go`), a write to a field of it, or to a key that is a fixed text. No library is named.
3. **One record for one value.** Each value that a line gave gets its own record, with the name, the line, and the lines in between. Values that the page call itself hands over keep their record.
4. **All code from the line to the page call** is in the request, as it stands, with the code of the function before it (the last 8,000 bytes, with a mark when it is cut) and the project functions that the handler calls, whole. Such a function stands beside the question and in the other part of the request;
   when both do not fit, the question points to the other one. When the request is still too large, the finding stays in Review. Next to the code are the lines that say the name again or name the variable of the object.
   They are found as text and only point: the question says that other lines can matter too. The scanner draws no conclusion from any of it.
5. **Held in Review, without a question**, because the answer is known or the request would not hold the data for it:
   - the program cannot get from the line to the page call in one run of the function: its branch returns, throws or breaks first, or the page call stands in another arm of the same `if` or `match`. `parse/page_reach.go` follows every way
     through branches, loops, `switch` and `try`. What it cannot decide counts as a way, and the model is asked: each condition can have any value, each line of a `try` can fail, and a jump to a label or an unknown statement can lead anywhere;
   - not so in a function inside another one that uses an object from outside, as in `rows.forEach((row) => { … view.show('list') })`: its next run can show the value, so the model is asked. Such an object in a function that stands in no other one,
     `this.view` or a variable of the file, stays in Review;
   - a name inside of other data next to a text that names no page: `set('user', { q })` and `ctx.state = { q }`. Whether the page gets `q` or `user.q` differs between libraries. `user` itself is asked about;
   - the code between the two lines uses the object itself and does not only call it or write to it: `prepare(view)`, `w = view`, `[view]`;
   - an object that the scanner cannot follow to a variable, and so knows by its text only: `load(id).view`, `views[0]`, `new View()`, `(await x)`, `$$name`;
   - more than 8,000 bytes of code, or more than 30 such values at one page call;
   - whatever rule 14 of page calls holds: a map that was changed before it was given, and an object made for the page when more follows.
6. **The question** `resolve_page_value` (`page-value-v2`): `arrives`, `replaced`, `not_this_page`, `cannot_tell`. The question about the output, `resolve_render_output`, is asked about this one value and not about the least protected one of the page.
7. **Status.** An unsafe output stands only together with `arrives`. Every other answer, and none, gives Review, also when a reader knows the output. Nothing is closed and nothing is Protected by this question.
8. **An output that gets the result of the page call** (rule 5 of page calls) stays as it was, without the page, and the record of the value stands beside it: the output can have several values, and the question is about one.
9. **A render that a reader knows** gets such values too: `res.locals.q = q; res.render('list')`. The reader read no output for them, so what holds for the values of the call does not hold here: a value has its record also when an output of the page has
   the same input, and when it is the result of a call, `res.locals.q = req.query.q.trim()`. Only a value that the call hands over under the same name, with the same input, takes its place.
   The model gets the same questions as for a render that no reader knows. With the shorter request of a known render it confirmed `int(q)` and a counter of the project (4 of 7 safe programs, against 2 of 7; 4 of 4 weak ones both times).
10. **Requests of other records keep their bytes.**

**Changed after review pass 1, 2026-12-25.** The first version chose the lines that name the object, told the model that these are all, and held a record when the object had a second name. The review found six ordinary forms that this list of names missed,
such as `const w = keep(v)` and a function that clears a module variable. The request now has the whole code, and rule 5 lost its cases for second names and for functions written elsewhere in the handler.
[What each version did](../../learnings/page-calls/values-of-earlier-lines.md).

**Changed after review pass 2, 2026-12-25.** A finding of `stage` was lost when a call gives the object of the page; it is held again. The called functions beside the question had a limit of their own, and one that was cut did not stop a Confirmed. The limit is gone. No request of the known programs changed.

**Changed after review pass 3, 2026-12-25.**
- In a function with many page calls, the records of the first ones used up the budget of evidence that JavaScript has for a function, and later page calls had no record. A page call without a record now gets room from one that has several.
- `v.view.set('q', q); if (b) { v = load() } v.view.show('list')` had lost its finding of `stage`. It is asked about now.
- The first repair of the many records asked only about the last lines of a name. A test with a page in each branch showed the real cause: the lines of ended branches were asked about, and the model answered `arrives` for 39 of 51.
  Whether a program gets from one line to another is a fact of the code, so the scanner decides it, and no limit for a name is needed ([numbers](../../learnings/page-calls/values-of-earlier-lines.md#a-branch-that-has-ended)).

**Changed after review pass 4, 2026-12-25.**
- In a very large JavaScript function, 70 of 150 page calls had a record and 78 on `stage`: the text of the code around the value was charged to the budget a second time. It is not charged now.
- The gap of that budget counted the values as dangerous calls. It counts the page calls that have no record.
- A function that runs for each row was taken for one that runs once, so a value of the row before was held. It is asked about now (rule 5).
- Smaller: of more than 30 values the nearest are asked about, and a value given in the condition of an `elif` or under a `try` with `finally` is asked about.

**Changed after review pass 5, 2026-12-25.** The repair for a `try` with `finally` also asked about a value in a `try` that had ended before the `break` of its case. Only a `try` around the `break` counts now.

**Changed after review pass 6, 2026-12-25.** For the third time a review found a form that `parse/page_reach.go` decided wrongly: a `break` in a condition between the value and a `return`. The code looked for signs that a branch has ended.
The owner decided to replace it with a full analysis of how a function runs. It starts from the page call and marks from where the program can still get there, so a form that was forgotten costs a question and hides nothing
([how it works and how it was checked](../../learnings/page-calls/values-of-earlier-lines.md#a-branch-that-has-ended)).

**Changed after review pass 7, 2026-12-25.** The review compared 112,000 random programs with real runs and called the approach sound. It found one value that arrives and was held: a `break` in the `else` of a Python loop leaves the loop around it. Repaired, and with it:
a `catch` or `finally` that is missing in the table of a language now costs a question too, a function with two page calls has a test, and `die('x')` of PHP ends a branch as `exit` does.

**Changed after review pass 8, 2026-12-25.** The review found a second value that arrives and was held: an empty `try { }` vanished, so its `catch` was taken for the body. Now an empty part keeps its place. Reviews and random programs had each time found one more form, so the check itself changed:
all programs with one compound statement and up to two lines in each block, alone, in a loop and in a labelled one, were really run in three languages. This found one more, a `break out` in a `try` whose `finally` gives the value. After its repair none of 422,542 values that arrive is held.

**Changed after review pass 9, 2026-12-25.** The review found a third value that arrives and was held: a Python `with` can end an error, as `contextlib.suppress` does, and the table took it for plain lines. It is read as a `try` with an `except` that does nothing now. The review also went through
every statement of the three grammars that can hold lines or end an error, and found no second one. The check is part of the repository now ([page-reach](../../evaluation/page-reach/README.md)), with a `with` that ends errors. None of 458,370 values that arrive is held.

## 2. Goals and pass rules, fixed before the build

**Goals** on sealed set C: at least 60 % of the weak places Confirmed, at most 10 % of the safe ones, none that is weak Protected. The set was written on 2026-12-25 by an author (Claude Opus) who did not see the scanner, and nobody
who builds or reviews reads it before it is measured. It is measured once, with the final build and with `stage` before this change beside it. Places are counted by the scorer of
[sealed set A](pages-named-elsewhere.md), with one change that is described below.

Set C has 39 weak places (33 of them with a value from an earlier line) and 63 safe ones (61 so) in 10 applications: 4 in JavaScript or TypeScript, 4 in PHP, 2 in Python. It was sealed on 2026-12-25, before any build was
measured. A folder has one SHA-256: that of the sorted list of the SHA-256 of its files (`find . -type f -print0 | LC_ALL=C sort -z | xargs -0 shasum -a 256 | shasum -a 256`).

| Sealed | SHA-256 |
| --- | --- |
| Applications | `cc37187df5d4881ef1964db4795425d7c6ec778f7b4b1f3b57b6ff412ee28fc2` |
| Labels and README | `220b43ab84344eaeacfbe5285c84d966f6669236db0a96de8a39ff7d9c2ce077` |
| Scorer of set A | `ceec3730854d146a26a7d99e61d143ac10ab42b439684e5d2087e7cdf98bc420` |
| Scorer by name | `0242bb7fa155933c5520904e2b001c7cedb61e5555d1444affb6fa82dee72a78` |

**Changed on 2026-12-25, after the known programs were measured and before set C was opened.** The scorer of set A asks whether any finding at a page call is Confirmed. One call now has a finding for each value, so it counted the safe `visitor` as Confirmed because of the weak `review` next to it
(three places of set A). The scorer by name adds one rule: a finding about one value counts only for a place with that name, weak or safe. The goals are judged by it. The number of the unchanged scorer is reported next to it.

**Pass rule for known programs.** They only show that the build does what the experiments did:

| Programs | Weak Confirmed, at least | Safe Confirmed, at most |
| --- | --- | --- |
| Three applications of traps (54 weak, 54 safe) | 49 | 3 |
| The Smarty and Koa places of set A (4 weak) | 4 | 0 |
| 31 programs of a second author (15 weak and 17 safe names) | 10 | 2 |

Paid requests go to `gemini-decision-1` only. Each run is announced with the number of a free run and counted in the results.

## 3. Acceptance

| # | Proof |
| --- | --- |
| 1 | The three safe forms of the issue, and the weak ones, in each reader: a call, a field, a field further in (`TestValueSetEarlier` in `langjs`, `langpy`, `langphp`) |
| 2 | Each case of rule 5 is held (same tests), and each condition is removed once and a test fails. A statement that is missing in the table of a language costs a question and holds nothing back (`TestValueSetEarlierUnknownStep`) |
| 3 | The question, each answer with its status, replay, a saved report, and hand-built records with files of Java and Go (`judge/page_value_test.go`) |
| 4 | The sample applications lose no record, and all other requests keep their bytes (free comparison) |
| 5 | The pass rule above, then sealed set C |

## 4. Results

**The pass rule for known programs is met.** The build does what the experiments did:

| Programs | Weak Confirmed | Needed | Safe Confirmed | Allowed |
| --- | --- | --- | --- | --- |
| Three applications of traps | 54 of 54 (0 before) | 49 | 2 of 54 | 3 |
| The Smarty and Koa places of set A | 4 of 4 (0 before) | 4 | 0 of 6 | 0 |
| 31 programs of a second author | 14 of 15 | 10 | 2 of 17 | 2 |
| 85 programs of the author of the design, no pass rule | 34 of 37 | | 1 of 75 | |
| 50 programs in which the object has a second name or a function changes it, no pass rule | 24 of 25 | | 2 of 25 | |

- This is one run. The second author's safe programs are at the limit, and a difference of one or two programs means nothing.
- The wording was changed three times with these programs in view, so they say little about other code. Sealed set C does.
- Set A as a whole went from 14 to 18 of 24 weak places. Its 6 of 31 safe ones Confirmed are those of `stage`, counted by name. The unchanged scorer counts 9, because three safe values share a page call with a weak one.
- Six functions that each show a page in six branches were not in the plan. In the judged run before the repair, 15 of 15 weak places were Confirmed, and also 7 safe ones, all from a line of an ended branch. The repair holds those lines, and all other requests kept their bytes.
  It also holds 13 lines of the programs above; all are safe and were in Review.
- What stays wrong: a function of the handler or the class that replaces the value, now and then; `ctx.session` taken for data of the page; a value made safe before it is given, when the output is judged wrongly.
- Sample applications without a model: 6,733 records, none lost. Two records with the gap became four that are asked about, and 13 have the new wording of the gap. Every other request has the same bytes. Juice Shop (381 records) and VCX-nestjs (50) are among
  them as larger TypeScript applications. No line of either gives a page a value in this form, so they show that nothing broke and not that the change helps.
- Paid requests: 2,007. 492 for the design, 326 for the first version, 883 for the second, 93 for the branches, 120 for sealed set C, 93 for the repairs after it.

**Sealed set C: the goals are missed.** It was opened once on 2026-12-25, after review pass 10 found nothing to change, and judged with commit `c5d211718` and with `stage` (`282e13725`) beside it. All four digests matched. 46 paid requests.

| | Goal | This change | `stage` |
| --- | --- | --- | --- |
| Weak places Confirmed | at least 60 % | 13 of 39 (33 %) | 7 of 39 (18 %) |
| Safe places Confirmed | at most 10 % | 10 of 63 (16 %) | 7 of 63 (11 %) |
| Weak places Protected | 0 | 0 | 0 |
| The same with the unchanged scorer of set A | | 15 of 39, 18 of 63 | 7 of 39, 7 of 63 |

**The question works, and it is asked too seldom.** Of the 39 weak places, 9 got a question about their own value, and 7 of these are Confirmed. Why the other 26 are not:

| Weak places | Reason | Example |
| --- | --- | --- |
| 14 | The value is put into an array, dictionary or object of the function, and the page call gets that. Left out on purpose (section 0, rule 14 of page calls): held, nothing is asked | `$data['ref'] = $ref; render('show.twig', $data)` |
| 5 | The object of the page is written in a way that is not read | `const { state } = ctx; state.q = q`, `Object.assign(res.locals, { q })`, `reply.locals = { q }`, `$this->viewBuilder()->setVar('q', $q)` |
| 3 | The page object is returned and not shown by a call | `$view = view('search'); $view->with('q', $q); return $view` |
| 2 | Asked. The page writes the value once raw and once made safe, and the answers contradict each other | `h($search)` and `$search` in one page |
| 1 | The name is a variable | `$smarty->assign($field, $_GET[$field])` |
| 1 | A defect of this change, repaired below | `res.locals.notice = 'no ' + to; res.render('list', { rows: find(to) })` |

- **Of the 10 safe places, 7 are Confirmed on `stage` too.** They come from a finding about a whole call. The three new ones are wrong answers of the model: a value from a fixed list, a Pug `=` taken for raw output, and `setVars($data, false)`, which replaces all values.
- **The known programs promised too much.** They contain the forms that the design is about. In applications of an author who does not know the design, the most frequent form is the one that this change holds back.

**Repaired after set C was opened.** Looking for the reason of the last row and review pass 11 showed four defects in every program of that kind, not only in set C. The numbers above are those before the repair, and only a new sealed set can give new ones:

- A value of an earlier line got no record when an output of the page had the same input, as in `res.locals.q = q; res.render('list', { n: q })`. The rule was in three copies that had drifted apart. It is in one place now (`PageValue.Skipped`), and it does not count for a value that an earlier line gave.
- The same rule left out a value that a call had changed, when the reader knows the render: `res.locals.q = req.query.q.trim()`.
- Python: when the scanner reads the page itself, as for `v.put('q', q); return v.show('a.html', n=1)`, the values of earlier lines were left out.
- The first repair of that found the page only by a text in the call, and not for `page = 'a.html'; return v.show(page, n=1)`. It also gave a value a second record when the call hands the same one over: `v.put('q', q); return v.show('a.html', q=q)`.

Review pass 12 found an older defect in the same file, which is repaired with it: in Python the inputs of a record had another order in each run, and so its id and its request changed.

**What the repair costs.** A result of a query that an earlier line gives a known render, `res.locals.user = await User.findById(id)`, is asked about now, as it was for other renders. In an ordinary Express handler with eleven such lines, 7 records are asked instead of 2.
**What stays wrong:** `view.put('q', escape(q))` with `escape` from a package is Confirmed on a page that writes it raw. The request does not show the import of a function that is called inside of the value. It is the same when the call hands the value over, also on `stage`.

The opened set gives 14 of 39 and 10 of 63 with the repairs, judged twice (74 paid requests). That only shows that the repair works.
