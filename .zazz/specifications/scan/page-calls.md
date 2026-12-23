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
$page->assign('cake', $_GET['cake']); $page->display('cake.tpl');           // set first, displayed later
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

1. **One rule for every language.** What can name a page, which file it names and whether the page uses a name live in `scan/internal/parse/page_calls.go`. The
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

14. **A value that an earlier line set stays in Review.** Whether the page still has it depends on the library, and the code does not say it. So the value is recorded under every name that counts (rule 4), the record gets the gap
    `page_value_unresolved` (`analysis.PageValueGap`), and nothing is asked about it: no answer could change its status. It is never Confirmed. An output that such a call feeds (rule 5) is judged as it was without the page. A write into a map or
    an array, `data['q'] = q`, is certain, because the language defines it; when the last line for that key writes a fixed value or removes it (`delete data.q`, `del data['q']`, `unset($data['q'])`), the record has the gap (`PageSets.Settle`). A copy with a fixed element, `{ ...data, q: 'all' }`, has it when the
    names of the copied values are not known, also when another element is the fixed one. In a chain, `view('list')->with('q', $q)->with('q', 'all')`, a value has it when a later call has its name again (`SetAgain`).
    A function that merges, or a method that replaces or removes an element, is not followed, and such a value is still asked about ([issue 544](https://github.com/zazzcode/zazzles/issues/544)).
    Five rules of the scanner and a question to the model were tried before ([why they failed](../../learnings/page-calls/README.md)). The work goes on in [issue 593](https://github.com/zazzcode/zazzles/issues/593).

### What a reader of Java or Go has to do

1. Give `parse.PageTemplates.Called` the fixed texts of a call, of an annotation, or of a `return` that names the view. Let `NamesPage` choose functions without a route to read, after all others (rule 12).
2. Give the values with their names: `model.addAttribute("q", q)` is a value that is set first, `c.HTML(200, "index.tmpl", data)` hands it over.
3. Make the record as the other readers do: sink kind `analysis.TemplateRender`, content type `unknown`, contract `PageCallContract`, the gap
   `analysis.OperationFromNameGap`, the page source, and the import or the code of what is called. The ID gets the suffix `:page`, because another record can have the same place. The question, the gate and the policy need no change.
4. Leave out what other records have with `parse.PageRecorded` and `parse.ValueOrigins`, keep in `parse.PageSets` what each call on an object can set (`SetBy`), also a call that names a page, give the call that shows a page the values of `Before`, and those of `Elements` for a map that was filled line by line, pass each handed value through `Settle` and those of a chain through `SetAgain`, add `analysis.PageValueGap` to the record when one that is `Unsettled` counts, ask `CalledPage.Writes` when an object was made for a page and a call on it has the name of another page, and ask `parse.ScopeValues` for what made an object. Mark a value
   that the call gets by itself with `Alone`. Give each value that goes through a call a transfer with the place of the call: that links the call to the output that writes its result.
5. List the language in the XSS family (`analysispacks/families.go`) with its guidance. Every record of a new language needs that, not only this one.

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
| Closed set, the final build once and the build before this change once | counted by a free run when the build is final, and added here before the paid run |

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
| 7 | A value that an earlier line set has the gap in each reader, is held back, and leaves an output as it was (`TestValueSetEarlier`, `TestElements`, `TestSettlePageCalls`, `TestUnreadPageNeedsARequestValueAndAPage`) |

## 4. Results

**Without the model** (33 sample applications, the sealed set left out). Of 5,978 records of the build before this change none is lost and none is changed, and all 5,978 requests keep their bytes. Two findings
about a file path (`juice-shop`) get a link to the new record of the same call. 31 records are new: 19 in the two open sets and 12 in the 31 other applications, two of them error pages in functions without a route (`NodeGoat`, `vulnerable-node`). All of them are real renders. In the open sets every weak place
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

**A value that an earlier line set** (rule 14). The question to the model that rule 14 replaced, its numbers and its flaw are in the [learnings](../../learnings/page-calls/which-value-a-page-has.md). On the three applications that were
written for it, all 54 weak places have a record in Review, and none of the 54 safe ones can be Confirmed. The second open set, judged once more with `gemini-decision-1`: 19 of 23 weak and 1 of 29 safe places Confirmed, in 24 paid requests. The work on this contract has taken 1,812 paid requests so far.

**The closed set** is measured when the review is finished.
