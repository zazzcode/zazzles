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

One record is about one value: **one name, given by one line**. The request shows that line, every line between it and the page call that names the object, and the page call. One closed question asks whether the value is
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
4. **The lines in between** are all statements that name the variable of the object. One that gives the same name again is marked. They are facts: the scanner draws no conclusion from them.
5. **Held in Review, without a question**, because the request would not hold the data for an answer:
   - a name inside of other data next to a text that names no page: `set('user', { q })` and `ctx.state = { q }`. Whether the page gets `q` or `user.q` differs between libraries. `user` itself is asked about;
   - the object itself is used as a value before the page is shown: it can have a second name then, `const s = ctx.state || {}`, `{ view }`, `w = view.set('q', q)`. One use is allowed: as the argument of a call before the line that gives the value, `prepare(view)`;
   - a function that the handler writes before or after these lines names the object: it can run in between;
   - more than 40 statements in between, or more than 30 such values at one page call;
   - whatever rule 14 of page calls holds: a map that was changed before it was given, and an object made for the page when more follows.
6. **The question** `resolve_page_value` (`page-value-v1`): `arrives`, `replaced`, `not_this_page`, `cannot_tell`. The question about the output, `resolve_render_output`, is asked about this one value and not about the least protected one of the page.
7. **Status.** An unsafe output stands only together with `arrives`. Every other answer, and none, gives Review. Nothing is closed and nothing is Protected by this question.
8. **An output that gets the result of the page call** (rule 5 of page calls) stays as it was, without the page, and the record of the value stands beside it: the output can have several values, and the question is about one.
9. **A render that a reader knows** gets such values too: `res.locals.q = q; res.render('list')`.
10. **Requests of other records keep their bytes.**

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
| 2 | Each case of rule 5 is held (same tests), and each condition is removed once and a test fails |
| 3 | The question, each answer with its status, replay, a saved report, and hand-built records with files of Java and Go (`judge/page_value_test.go`) |
| 4 | The sample applications lose no record, and all other requests keep their bytes (free comparison) |
| 5 | The pass rule above, then sealed set C |

## 4. Results

**The pass rule for known programs is met.** The build does what the experiments did:

| Programs | Weak Confirmed | Needed | Safe Confirmed | Allowed |
| --- | --- | --- | --- | --- |
| Three applications of traps | 54 of 54 (0 before) | 49 | 0 of 54 | 3 |
| The Smarty and Koa places of set A | 4 of 4 (0 before) | 4 | 0 of 6 | 0 |
| 31 programs of a second author | 13 of 15 | 10 | 1 of 17 | 2 |
| 85 programs of the author of the design, no pass rule | 35 of 37 | | 5 of 75 | |

- Set A as a whole went from 14 to 18 of 24 weak places. Its 6 of 31 safe ones Confirmed are those of `stage`, counted by name. The unchanged scorer counts 9, because three safe values share a page call with a weak one.
- The safe names that were Confirmed: `ctx.session` taken for data of the page; a made-up template language in which `{{ name }}` may or may not escape (3); a value that both branches of an `if` replace; and `ctx.state.q = ctx.state.q.replace(...)`, which is held now, because the object is used as a value there.
- Sample applications without a model: 6,733 records, none lost. Two records with the gap became four that are asked about, and 13 have the new wording of the gap. Every other request has the same bytes.
- Paid requests: 492 for the design and 305 for this table.

Sealed set C is not opened yet. It is measured with the final build, after the reviews.
