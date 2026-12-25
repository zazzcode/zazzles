# A call that names a page is recorded, and the decision model says whether it renders

Held-back findings · between step 2 and step 3 · contract 2026-12-23 · [issue 291](https://github.com/zazzcode/zazzles/issues/291).
The project owner is the deliverable owner and approved the design on 2026-12-23. One draft pull request to `stage`. Human merge only.

## 0. Capability

### Why we need this

The scanner records a page output only where it knows the call that renders. On the second test set of
[step 2](unread-page-output.md#4-results), 15 of 23 weak places had no record at all, because the call was one that no reader knows:

```js
await page(ctx, 'lessons/list.mst', { instrument: ctx.query.instrument })   // a function of the project gets the page
```

```python
@shown(route_name='slot', renderer='templates/slot.pt')                     # a decorator names the page
def slot(request):
    return {'remarks': request.GET.get('remarks', '')}
```

```php
$page->assign('name', $_GET['name']); $page->display('card.tpl');           // set first, displayed later
```

A list of the render calls of every framework would never end. All of these name a page file of the project, and that needs no list.

### What changes

1. **A page call is recorded.** A call, or a decorator of the handler, that names exactly one page file of the project and hands request values to it gives an
   XSS record with the source of the page.
2. **The model says what the call is.** One more entry of the existing question for operations known by name (`resolve_named_operation`) asks whether the code really
   renders that page. The existing question `resolve_render_output` asks what the page does with the value.
3. **It is Confirmed only on a clearly unsafe answer, and never Protected.**
4. **Every record of before stays**, with the same evidence or more. An output that a page call feeds can get another status, because the page is judged with it (rule 10).

### Not in this step

Stored values (step 3). Finding the template folder from the names in the other render calls. A page that a class setting names, a value that is set as a property
(`$view->q = $q`) or in another function. Forms of a page that the scanner's own page reader does not read. The known forms are in [issue 544](https://github.com/zazzcode/zazzles/issues/544).

## 1. Rules

1. **One rule for every language.** What can name a page, which file it names and whether the page uses a name live in `scan/internal/parse/page_calls.go`, and whether a value is certain to arrive in `page_maps.go`. The
   contract `named-page-call-v1` and its question live in `scan/internal/analysispacks`. None of them names a language, a framework or an engine.
2. **What names a page.** A fixed text that is a relative path of words, or the fixed parts of a path that code joins (`path.join(root, 'web', 'list.ejs')`). `pkg:a/b.pt` counts
   without its package, `./a/b.pt` without the dot, and `a.b` also as `a/b`. `user:profile` has no extension and is a key. A text with a slash at the start or with a scheme is an address and names none. The text is an argument of the call, or else a value in its options (`show({ page: 'list', q })`).
3. **One page or none.** Exactly one file of the application may have the name, by rule 4 of [step 2](unread-page-output.md#1-rules), with all its extensions (`songs/show` is
   `songs/show.blade.php`). The file needs markup or a template tag outside of code. When the text leaves out the
   extension, the file also needs a place that writes a value: `settings` is a key before it is the file `settings.xml`. Braces in a style sheet or a script are no such place. The calling file is never its own page. Two texts of one call that each name a page give none.
4. **Which values count.** A value whose name no shown part of the page uses gives no record, and the request object handed over as it is, is no value. By a name it is one, as every parameter of a function without a route:
   nobody says there what `request=request` is, and the page has to use the name. These count, under
   the name that the page gets where that is known:
   - the arguments of the call. A value that stands there by itself, without a name, does not count, unless it is a whole part of the request, such as `req.query`: `cache.set('list', q)` hands one
     value to a key, and a page gets its values by names;
   - what an earlier call on the same object handed over: `view.set('q', q); view.show('list')`. `assign('user', ['name' => $name])` and `show('error', ['message' => $m])` look the same, and every
     library has its own rule for them. So the scanner does not choose: the value counts under the text of the call (`user`) and under the names inside (`name`), also when the call names a page
     itself (`SetBy`), and rule 14 keeps such a finding in Review. Two things are certain and are left out: what was set before the variable got a new object, and what an earlier call handed
     to this same page, because that call has the record;
   - what is handed later to the object that the naming call made: `view('list')->with('q', $q)`, `t = load('list.pt'); t.fill(q=q)`. An object that two calls can have made has no page. When a call on that object has the name of another page as its one text, `view('profile')->with('user', $user)`, the page of the object counts if it writes that name, and else the other page. Where a later call shows that same page, the later call has the value. In PHP a statement that
     hands over only fixed values, such as `$view->cacheFor(60)`, shows nothing, and the value stays where it was set. `$view->render(true)` cannot be told from it;
   - what the handler returns, when a decorator or an attribute of it has the name.
5. **No second record.** A value that another record of the same call, or of an output of the same page, already has is left out. Two values are the same when they start at
   the same source and the same field of it: two fields of one request object are two values. When the result of the page call reaches an output that has its own record, as in
   `res.send(show('list', { q }))` or `body = show(...); return body`, the record of the output stands and gets the page (`settlePageCalls` in `parse/page_objects.go`, which reads the records alone and knows
   no language). It is asked both questions then. An output of several page calls gets the page of each. Where the result of a page call goes into another page and no output is recorded, each call keeps its record. A static call of PHP keeps
   its record too: the reader takes its result for its arguments, so the output has a protection of its own, and that stays. A call that the reader records or knows as another operation, such as a database query or a redirect, is no page call.
6. **What the request shows.** The page with its parts, the settings and helpers that the page uses, the import or the project code of what is called, and the code that names the
   page where that is other code (`page_named_by`). When a limit left out settings or helpers, the record says so and is not sent.
7. **What cannot render.** Functions of the language and of its standard library, and methods of the objects that they give (`log = logging.getLogger('list')`), are no page calls:
   what they do is fixed. Neither is the loading of a module: `require('./user')` is the file `user.js`. In JavaScript and Python a call whose result nobody uses counts only when it gets something of the
   handler: a parameter, another name or a part of one (`const { page } = res`), a callback, or anything of `this` or `self`. What `this.view` is cannot be seen, so `this.jobs.add('list', { q })` counts too, and
   `log.info('list', { q })` with a `log` of the file does not. A PHP function can print, so there every call counts that is not one of PHP itself.
8. **A render that a reader knows** keeps its own contract. Only request values that no output it read writes are recorded, and not the result of a query: that is step 3.
9. **The content type of a page call is `unknown`**, because only the question establishes that the response is a page. The gate accepts `unknown` for this contract and for no other.
10. **Status.** The rules of step 2 decide after `renders_page`. `not_this_operation` at the existing floor gives Not applicable for the record of a page call. For an output
    that a page call feeds it changes nothing: that output was asked about before, without a page. Only when the code sets no content type it is Review. Everything else is Review. Without a model the report says that the code may render the page.
11. **Requests of other records keep their bytes.** One exception is older than this rule: all records of a function without a route share one context, and each adds the conditions around it. A new record in the
    function, of any kind, can so change the ID and the request of another one.
12. **A function without a known route** is read when it holds a call that names a page, also one without a value, as in `$page->display('list.tpl')`. The number of functions that a scan reads is limited, so
    a function that is read only for the name of a page comes after all others. It never takes the place of one with a dangerous call. A function that stands in the handler of a known route is not: the
    route reads it too, and what a package gives such a function, as the rows of a query, is no request value.
13. **The run record stays whole.** The names of the files come from the walk that a scan with a run manifest records, so the search for pages adds no limit to it. Without a manifest the search
    lists the folders itself. Neither has a limit on the number of files.

14. **Only a value that is certain to arrive is asked about.** Between the request value and the page, code can replace it: a later line, a loop, a helper, a callback. Review after review found a form that a
    rule about such lines had missed. So `parse/page_maps.go` does not ask what a line does. It counts mentions, in the same way for every language. A value is certain in these cases:
    - the call writes the map itself: `show('list', { q })`, `{ ...defaults, q }`;
    - the map is in a variable that the code mentions exactly twice: where it gets the map, and where the call hands it over;
    - the call hands over a whole part of the request, such as `req.query`, and the code mentions that part nowhere else in the function that owns its variable. That is the handler for `req`, also when the call stands in a callback, and the whole file for
      `$_POST` or a `request` that is imported.

    For a value on the object of a page, `view('list').with('q', q)`, the object may be mentioned nowhere else, and only one call without arguments may follow, such as `render()`. A result that is put in
    a place that is no variable, `res.locals.page = view('list', { q })`, can be changed from anywhere, so it holds the value. A value in a map, the `q` in `{ q }`, may be mentioned as often as the code likes: a text cannot change, and the
    reader follows each new value of its variable. Only a variable that gets a map which the code writes, or a whole part of the request, is counted there too. Everything else holds the value: a map that is filled line by line, copied, logged, or made by
    a helper. A form that nobody thought of is then in Review, not reported wrongly. A value that an earlier line gave the object, `view.put('q', q); view.show('list')`, was held here too. It now has
    [a record and a question of its own](page-values-set-earlier.md).
    The held value gets a record of its own with the gap `page_value_unresolved` (`analysis.PageValueGap`). Nothing is asked about it, so it is never Confirmed on this question. The certain values of the same call are asked
    about in their own record (`PageRecords`). An output (rule 5) that gets a held value through any page call is judged as it was without the page, and there is then no second record with the gap.
    A whole part of the request next to names that the code writes, `{ ...req.query, n: 'all' }`, is held when the page uses one of these names, because the request value may be replaced there.
    **Known limit:** these safe forms are still asked about, because no mention shows the change:
    - code that changes a variable without naming it: a file that is included first, `extract`, `$$name`, `$GLOBALS` and a reference (`&$q`) in PHP, `exec`, `locals()` and `globals()` in Python, `eval`;
    - a part of the request under another name: `const { body } = req; body.q = 'x'`, `req['body'].q = 'x'`, `clean(req)`, or a call around the part, `show('list', array_filter($_POST))`;
    - an object or a list under a name when the code does not write it as a map: `const user = req.body.user; user.q = 'x'; show('user', { user })`. The rule takes it for a text;
    - the result of the call that names the page inside of a larger expression: `const v = ok ? view('list', { q }) : null; v.with('q', 'x')`,
      or a result that is assigned in another way than with `=`, or to two variables: `v ??= view('list', { q })`, `with view('list', q=q) as v`, `v = w = view('list', q=q)`;
    - a name that one call hands over twice, `show('list', { q }, { q: 'x' })`, or writes with an escape, `{ q, "\x71": 'x' }`.

    What the rule costs is in the results. Weak forms that it holds are in [issue 544](https://github.com/zazzcode/zazzles/issues/544). [How we came to this rule](../../learnings/page-calls/README.md).

### What a reader of Java or Go has to do

1. Give `parse.PageTemplates.Called` the fixed texts of a call, of an annotation, or of a `return` that names the view. Let `NamesPage` choose functions without a route to read, after all others (rule 12).
2. Give the values with their names: `model.addAttribute("q", q)` is a value that is set first, `c.HTML(200, "index.tmpl", data)` hands it over.
3. Make the record as the other readers do: sink kind `analysis.TemplateRender`, content type `unknown`, contract `PageCallContract`, the gap
   `analysis.OperationFromNameGap`, the page source, and the import or the code of what is called. The ID gets the suffix `:page`, because another record can have the same place. The question, the gate and the policy need no change.
4. Write a `parse.MapCode`: what a variable, a function, a map, and an object with its fields look like in the language, and which names a call gives. Say nothing about what a line does, and add no list of functions or methods: the rule is in `PageMaps` and counts mentions. A
   call belongs there only when it is how the language writes a map, such as `dict(q=q)` or `Map.of("q", q)`. A mention too many only holds a finding back; one that is missed asks about a safe page. The three readers have about 100 lines for it.
5. Pass what a call hands over through `Settle`, hold all of it when `Last` says that something can follow, and make the records of `PageRecords`, with the lines of `PageMaps.Between` and the evidence of `EarlierEvidence`. Keep in `parse.PageSets` what each call on an object and each write to a field can set (`SetBy`),
   also a call that names a page, and give the call that shows a page the values of `Before`, and those of `Elements` for a map that was filled line by line.
6. Leave out what other records have with `parse.PageRecorded` and `parse.ValueOrigins`. Mark a value that the call gets by itself with `Alone`. Give each value that goes through a call a transfer with the place of the call: that
   links the call to the output that writes its result.
7. List the language in the XSS family (`analysispacks/families.go`) with its guidance. Every record of a new language needs that, not only this one.

## 2. Goals, fixed before the measurement

At least 60 % of the weak places Confirmed, at most 10 % of the safe places Confirmed, none Protected that is weak. The closed set
`pagecalls-unseen-20261223` (24 weak and 32 safe places in ten applications, by an author who did not see the scanner) is measured once, when the build is final. A place
without a record counts as missed. Places are counted as in [step 2](unread-page-output.md#2-goals-fixed-before-the-first-measurement-of-a-test-set). Reported beside it, without a goal: weak places that
`not_this_operation` closed. The build of `stage` before this change is measured on the same set.

**Pass rule of the open sets**, fixed before the first paid request. The two sets of step 2, each with 23 weak and 29 safe places, are known to the author of the build, so they
only show that nothing broke. Each set by itself: at least 14 weak places Confirmed, at most 2 safe places Confirmed, no weak place Protected.

**Paid requests**, all with `gemini-decision-1`, one scan at a time. The number is what a free run of the same build says it will send:

| Run | Requests |
| --- | --- |
| First open set (`template-first-app`), once | 28 |
| Second open set (`template-second-app`), once | 25 |
| Closed set, the final build once and `stage` without this change once | 16 and 6, counted by a free run of the final build on 2026-12-24, before the paid run |

An open set is judged again only when a review changes its records or its requests; every such run is added to the count in the results.

After review pass 1 the first set keeps all of its requests. In the second set two requests of `bakery/www/cake.php` became one, so it is judged once more: 24 requests, and up to
3 more when an answer leaves something open. The pass rule stays. After review passes 2 and 3 all requests of both sets keep their bytes, so neither is judged again. Rule 14 holds back two records of the second set (`cake.php` and `plan.php` of `bakery`), so that set is judged once more.

## 3. Acceptance

| # | Proof |
| --- | --- |
| 1 | What names a page, one page or none, and the use of a name (`parse/page_calls_test.go`) |
| 2 | Each form in each reader, on at least three packages, one of them made up; no second record (`page_calls_test.go` of `langjs`, `langpy`, `langphp`) |
| 3 | Both questions in one request, each answer and its status, replay, and hand-built records with files of Java and Go (`judge/page_call_test.go`) |
| 4 | The sample applications lose no record, and the requests of all other records keep their bytes (free comparison) |
| 5 | A saved report with the new contract is read by both readers |
| 6 | Each condition is removed once and a test fails |
| 7 | Each way to replace a value, together with each way to hand it over and each way to put it out, is held back in each reader: about 1,900 combinations (`TestEveryChange`). Single forms, safe and weak, are in `TestCertainValues`. A held value has its own record next to an asked one (`TestHeldNextToAsked`, `TestPageRecords`, `TestOperationKey`), and leaves an output as it was (`TestValueSetEarlier`, `TestSettlePageCalls`, `TestUnreadPageNeedsARequestValueAndAPage`) |

## 4. Results

**Without the model** (33 sample applications, the sealed set left out). Of 5,978 records of the build before this change none is lost and none is changed, and all 5,978 requests keep their bytes. Two findings
about a file path (`juice-shop`) get a link to the new record of the same call. 32 records are new, 7 of them held by rule 14: 19 in the two open sets and 13 in the 31 other applications, two of them error pages in functions without a route (`NodeGoat`, `vulnerable-node`). All of them are real renders. In the open sets every weak place
now has a record that shows its page: 23 of 23 and 23 of 23, before 17 and 8.

**The open sets, judged** with `gemini-decision-1`, one run each. They were open while the build was made, so they show only that nothing broke:

| Set | Weak Confirmed | Safe Confirmed | Weak Protected | Before this change | Requests |
| --- | --- | --- | --- | --- | --- |
| First | 19 of 23 | 2 of 29 | 0 | 14 of 23 and 2 of 29 | 28 |
| Second | 21 of 23 | 1 of 29 | 0 | 7 of 23 and 1 of 29 | 27 |
| Second, again after review pass 1 | 20 of 23 | 1 of 29 | 0 | | 26 |

Both pass their rule. In the second run `cake` of `bakery/tpl/cake.tpl` is in Review: the model says that the page writes it raw, and does not say whether every path is protected.
That made 81 paid requests. The second set took 27 requests and not the 25 that were announced: the scanner asks a follow-up question when an answer leaves something open, and a free run
cannot know that. Of the safe places of the two sets, 14 and 18 share their call with a weak value; a finding that names only the call does not count against them.

**A value that an earlier call set** (rule 14). The question to the model that rule 14 replaced, its numbers and its flaw are in the [learnings](../../learnings/page-calls/which-value-a-page-has.md). On the three applications that were
written for it, all 54 weak places have a record in Review, and the model is asked about none of the 54 safe ones. The second open set, judged once more with `gemini-decision-1`: 19 of 23 weak and 1 of 29 safe places Confirmed, in 24 paid requests.

**A map that code changes before the call** (rule 14). 127 small programs in three languages, 58 weak and 69 safe, written by the author of the build and used while building:

| | List of ways to replace a value (pass 7) | List of ways to arrive (pass 8) | Counting mentions (now) |
| --- | --- | --- | --- |
| Safe programs that the model is asked about | 54 | 0 | 0 |
| Weak programs that are held or not seen | 14 | 8 | 39 |
| Lines of `page_maps.go`, the shared one and the three of the readers | no such file | 1,737 | 620 |

The reviewer of pass 8 wrote more programs, 734 labelled lines with a few of them twice, which the author of the build had not seen when the rule was chosen. The counting rule has not been tuned on them, except for two conditions (a key that is written twice, and a merge with a
part of the request):

| Reviewer's programs | List of ways to arrive (pass 8) | Counting mentions (now) |
| --- | --- | --- |
| Safe ones that the model is asked about | 105 of 381 | 33 of 381 |
| Weak ones that are asked about | 206 of 353 | 55 of 353 |

Of the 33 safe ones, most are no matter of this rule: a render that the reader knew before (`res.render`), or a call such as `htmlspecialchars` that the model sees and judges. Ten change a map without naming its variable (the known limit of rule 14).

The reviewer of pass 9 wrote 287 more against the counting rule itself. They found that a part of the request was counted only in the function around the call, and not in the one that owns it. Of 246 safe ones, 147 were asked about before
that was changed and 111 after it; of 41 weak ones, 34 and 29. What is left are the forms of the known limit, and programs in which another, unchanged value is asked about, which is right.
The programs of the reviewers were written to be unusual, so their share of weak ones that is held says little about real code.

**What the rule costs on applications:** both open sets send the same requests as before it, byte for byte, so they were not judged again. In the 33 sample applications 7 findings are held, before 4. Two of the three are new in Review, and the third is a second record beside one that is asked about.

Judged with `gemini-decision-1` on the build of pass 8: none of the 69 safe programs was Confirmed. For three of the five serious findings of that pass 9 safe programs were judged, and 7 were Confirmed, which is why the rule was replaced.
That took 159 paid requests. The counting rule asks about a part of the same programs, so it was not judged by itself.

The work on this contract has taken 1,995 paid requests, with the 24 for the closed set.

**The closed set, judged once** on 2026-12-24 with `gemini-decision-1`. **It misses the goal for weak places and meets the two others.** The final build is `6cadcbcc5`, the build before is `stage` at `a4ca0ec76`.

| | Goal | `stage` without this change | Final build |
| --- | --- | --- | --- |
| Weak places Confirmed | at least 60 % | 2 of 24 (8 %) | 11 of 24 (46 %) |
| Safe places Confirmed | at most 10 % | 0 of 32 | 0 of 32 |
| Weak places Protected | none | 0 | 0 |
| Weak places closed by `not_this_operation` | no goal | 0 | 0 |
| Paid requests | | 7 | 17 |

13 of the 32 safe places share their call with a weak value, and a finding on that call is not counted against them. Each run took one request more than announced, a follow-up question.

Why 13 weak places are not Confirmed. The causes were looked up after the measurement, and the build was not changed:

| Weak places | Cause | Where it is followed |
| --- | --- | --- |
| 3 | A Django class names the page in `template_name` | [Issue 544](https://github.com/zazzcode/zazzles/issues/544), left out of this step |
| 3 | The page is named where it is compiled, `const show = pug.compileFile(viewFile('x.pug'))`, and the call `show({ q })` names none | Issue 544, new |
| 2 | The page has tags of its own, `[[q]]`, which the scanner does not take for tags | Issue 544, new |
| 2 | Smarty: `assign('q', q)` first, `display('x.tpl')` later. Held in Review (rule 14) | [Issue 593](https://github.com/zazzcode/zazzles/issues/593) |
| 2 | Confirmed at the `return` of the handler, and the label names the line of the decorator | Not a miss of the scanner |
| 1 | The model says that the escape is not enough, and not whether every path is unprotected | Review |

With the two places of the decorator it is 13 of 24 (54 %), which misses the goal too. The rules for counting were fixed before the run, so 11 is the result. The set is open from now on and proves no later build.
