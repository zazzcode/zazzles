# A page is found when its name does not stand in the call

Held-back findings · follows [page calls](page-calls.md) · contract 2026-12-24 · [issue 291](https://github.com/zazzcode/zazzles/issues/291), forms from [issue 544](https://github.com/zazzcode/zazzles/issues/544).
The project owner is the deliverable owner and approved both steps on 2026-12-24. One draft pull request to `stage` for each step. Human merge only.

## 0. Capability

### Why we need this

The [sealed set of page calls](page-calls.md#4-results) was missed with 11 of 24 weak places Confirmed. Eight of the thirteen misses have one cause in common: the scanner knows the page and the call, and does not
connect them.

```js
const show = compile(viewFile('list.pug'));     // the name stands where the function is made
res.send(show({ q: req.query.q }));             // this call names no page
```

```python
class Search(Page):
    page = 'list.html'                          # the class names the page
    def values(self):
        data = super().values()
        data['q'] = request.args.get('q')       # the map is filled line by line
        return data
```

And a page can have marks that no known engine has:

```html
<p>[[q]]</p>
```

Small projects with made-up packages show the first form in JavaScript, Python and PHP, and the second in Python and PHP. So it is no matter of one framework or of one language.

### What changes

| Step | What | Weak places of the opened set |
| --- | --- | --- |
| 1 | The name of a page is followed back to the one place that gives it. A page is recognized by its HTML also without tags, and by the names of the values also without known marks | 5 |
| 2 | A class can name the page of its methods. A map that is filled line by line counts as certain when it can be counted | 3 |

### The five questions

1. **Which pattern?** A page and the values that it gets are named in two places.
2. **Which rule, and which three cases?** A name is followed when the code gives it exactly once: a made function, a name in a constant, a name inside of another call. What the calls on the way do is a question to the model.
3. **Every language?** Yes. The rules are in `parse/page_names.go`, `page_calls.go` and `page_maps.go`. A reader only says what a text, a call and a class look like. In Go,
   `template.Must(template.ParseFiles("list.html"))` followed by `Execute` is the usual form, so the rule is needed there too.
4. **What is the simplest version?** Step 1 alone. It loses the pages that a class names. A list of compile functions (`compileFile`, `get_template`) would be shorter and would miss the next package.
5. **How does it fail?** Nothing is connected, and the finding is as before. A wrong page needs a name that exactly one file has, and the model is asked whether the code renders that file. When the name went through a call, it is also asked whether the same name comes out.

### Not in this contract

A function that another file makes and exports, a page function on an object (`this.show = compile(…)`), values that an earlier call set ([issue 593](https://github.com/zazzcode/zazzles/issues/593)), and a page whose source the code changes
itself, as in `html.replace('[[q]]', q)`.

## 1. Rules of step 1

The rules of [page calls](page-calls.md#1-rules) stay. These are added:

1. **The texts of the call come first.** Only when they name no page, a name is followed, and after that the options of the call count (`{ layout: 'main' }`). An argument that carries a value of the request is not followed: `'q'` in `request.args.get('q')` is a key.
   Only one that falls back to a file with its extension is: `request.args.get('view') or 'list.html'`. It comes after the plain texts too, so a default in another argument does not take the place of the page.
2. **A variable is followed when the code gives it exactly one value**, in the function that owns it and the functions inside. A parameter has none, and a variable of another function is another variable. With two values nobody can say which page is meant, so none is.
   A function, a class or an import of the same name is another meaning. So is `name += 'x'`, and so is a PHP variable that stands alone in the arguments of another call, because the function can take it by reference: `choose($page)`. A field of a Python class is no variable.
   A name that also has a value around the function that owns the variable is not followed. In JavaScript a block can own a variable, and the call can stand outside of that block: `if (x) { const page = 'mail.pug' } show(page, …)` shows the page of the outer `page`.
   A value counts as the one that it falls back to: `name || 'list.pug'` and `??`, `or` in Python, `??` and `?:` in PHP. That page is shown on one path, and a weakness on one path is one.
3. **Of another call on the way, all fixed texts count**, as if they stood in the page call itself, and exactly one may name a page. `replace('list', 'mail', page)` gives nothing when both are pages. A call that is not of the language and gets any other value is left alone:
   `show('list.html', data)` in the arguments of another call shows a page of its own.
4. **The model sees the way, and the scanner does not judge it.** What a function does with a name is not decided by a list of harmless functions, because such a list has no end. Each value on the way is in the request with the kind `page_call`, each call that gets the name with the kind `page_name_call`, and each function of the project among them with its code.
   To show this is not enough. With the helper in the request and no word about it, the model answered "renders this page" for `themed('list.html')`, which picks another page. So these requests, and only these, also say: follow the name through the calls first. When another name comes out, or the text is only a key, the answer is
   `unknown` and the record is Review.
   Each text keeps its own way, so a call in the arguments that does not lead to the page adds no question.
5. **A function that a variable holds** gets its page from the call that made it. Each call of it makes a new page, so nothing that stands elsewhere can change its values, and the function may be called as often as the code likes. An object keeps what is set on it, so rule 14 of page calls stays for it.
6. **A page without tags** is a file in which one element of HTML stands inside of another: a line that starts with an element, and directly below it one that is further in, as in Pug, Haml and Slim. The elements are those of the HTML standard. Settings, messages and lists have such words too, and not inside of each other. A style sheet or a program can still look like one. So a page without tags, and one with marks of its own (rule 7), count only when the call names no other page. What was found without these two rules stays found.
7. **Marks of its own.** When a call leaves out the extension, the page needs a place that writes a value. Such a place is also the name of a handed value between marks: `[[q]]`, `<<q>>`, `%q%`, `$q$`, `#q#`, `@q@`. Nothing stands between the mark and the name but a sign, as in `[[+q]]`, and no letter outside.
8. **A function without a route** is read when it uses the name of a page, or what such a call made for the whole file, after all others, as in rule 12 of page calls. This holds for a name in a constant or in a variable of the function too. Only Python needs it for what the file made: the JavaScript reader reads every function, and a PHP function does not see the variables of its file.

### Known limits of step 1

- Code that gives a variable a value without naming it: `extract`, `$$name` and `include` in PHP, `from names import *`, `globals()` and `setattr` in Python, as for [the values](page-calls.md#1-rules).
- A function that uses the name of an outer variable for a page of its own: `const page = 'a.pug'` in the file and `const page = 'b.pug'` in the handler. The rule for blocks holds it back in every language, also where a block owns nothing.
- PHP: a name in a variable that another call gets, before or after the page call, as in `log($page); show($page, …)`. Three reviews found three ways to take a variable by reference (a function, a closure, a function of the language), so the scanner no longer looks for them.
- PHP: a function that uses a variable of its file without `global` gets the page of that variable. Such code runs with a warning only.
- A key of an object whose type the reader does not know, as in `settings.lookup('theme')` when the project has a page `theme`. The added question tells it.
- A function on the way that is not shown, because a package has it, or it is a method of an object, or it is called by the shown one. The model goes by its name.
- `res.render(page, { q })` of Express with the name in a constant, or `res.render(name || 'list.ejs', { q })`: the reader of known renders records it, without the page. That reader has rules of its own.
- An indented page where no element stands directly below another one and further in: `p!= q` alone, classes in place of elements (`.row`), or a loop, a condition or a comment between the two. Layouts are recognized more often than small pages.
- `[[title]]` counts as a place for a value `title`, and it can be a link of a wiki.
- A call that makes something else out of a page, such as a schema or a logger, and is then called with a value: the first question to the model tells it.

## 2. Rules of step 2

Written before step 2 is built, and refined in its pull request.

1. **A field of the class names the page** when its fixed text names exactly one. It stands for the methods of this class, like a decorator for its function. Two fields that name two pages name none.
2. **The values are what a method returns** as a map, and rule 14 of page calls decides whether they are certain.
3. **A map that is filled line by line is certain** when every mention is one of these: the one place that gives the variable its map, lines that write one fixed key each, no key twice, and the one place that hands it over. Any other mention holds it, as before.

## 3. Goals, fixed before the measurement

As for page calls: at least 60 % of the weak places Confirmed, at most 10 % of the safe places Confirmed, no weak place Protected. Each step has a sealed set of its own, written on 2026-12-24 by an author (Claude Opus) who did not see the scanner and
before any code of this contract was measured: `pagecalls-unseen-a-20261224` for step 1 and `pagecalls-unseen-b-20261224` for step 2, each with 24 weak places. Each set is opened once, for the final build of its step, and `stage` is measured beside it.
A place counts by the rules of [the first sealed set](page-calls.md#2-goals-fixed-before-the-first-measurement-of-a-test-set), with two additions. They were fixed here before either set was opened, and hold for weak and safe places alike.
When no finding stands at the page or at the call, a finding counts

1. at the statement that hands the values over (column `values`), because a decorator or a class only names the page, or
2. in the file of the call, when it shows the page of the place. In `const html = show({ q }); res.send(html)` the finding stands at `send`.

The script that counts has the SHA-256 `ceec3730854d146a26a7d99e61d143ac10ab42b439684e5d2087e7cdf98bc420`.

| Set | Weak | Safe | SHA-256 of the labels | SHA-256 of the code |
| --- | --- | --- | --- | --- |
| A, step 1 | 24 | 31 | `46350c3f892805281812097f3ea345b2b6fee4d563bfcbc598a7dce411c7394a` | `d72c44be0ea532716564161ab7f0844346059b88d21faf2b41808df283a77a86` |
| B, step 2 | 24 | 30 | `2b0ec9e0491698b531b63a04ef1958e9b874a390bcfdb96f97d0a5cdfb8386af` | `b94e301b97ccac1fcd2b5dcf437fb9d9d1a4d3c1888b9fb2490992b7d37adf0d` |

The author has a small doubt about one label of set A (A32). It is recorded here before the measurement, and the label stays.

The three open sets show that nothing broke: no fewer weak places Confirmed than before, no more safe ones.

All paid requests use `gemini-decision-1`, one scan at a time, and are counted.

## 4. Acceptance

| # | Proof |
| --- | --- |
| 1 | What is followed and what is not, and what a page is (`parse/page_names_test.go`, `page_calls_test.go`) |
| 2 | Each form in each reader, on three packages, one of them made up |
| 3 | The sample applications lose no record, and the requests of the other records keep their bytes (free comparison) |
| 4 | Step 2: the ways to replace a value (`TestEveryChange`) stay held together with a map that is filled line by line |
| 5 | Each condition is removed once and a test fails |
| 6 | The cases of each review are tests |

## 5. Results

### Step 1, open test sets

These sets were known while the rules were built, so they show that nothing broke, and not how the scanner does on other code. One run with `gemini-decision-1`, 71 paid requests. The run was repeated after the first and the second review, with the same numbers. The answers to the third and the fourth review changed no request of these sets, so it was not repeated.

| Set | Weak places Confirmed | Safe places Confirmed | Before this step |
| --- | --- | --- | --- |
| First (`template-first-app`) | 19 of 23 | 2 of 29 | the same |
| Second (`template-second-app`) | 19 of 23 | 1 of 29 | the same |
| Opened sealed set of page calls | 18 of 24 | 0 of 32 | 13 of 24, 0 of 32 |

The opened set is counted here by the two additions above. By its own rules it is 14 of 24, and 11 before. Of the six that are left, three are the Django classes of step 2, two are values that an earlier call set, and one is an answer of the model that was not sure enough.

### Step 1, a name that goes through a function

Small programs in JavaScript, Python and PHP, written for this question, with a package that does not exist. In a weak one the function keeps the page, and in a safe one it gives another page back. A safe program that is Confirmed is a wrong page.

| Programs | Request | Weak Confirmed | Safe Confirmed |
| --- | --- | --- | --- |
| First ten | shows the function, asks nothing about it | 4 of 5 | 4 of 5 |
| First ten | asks what comes out of the call | 5 of 5 | 1 of 5 |
| Ten more, with other functions (a table, a new ending, a cleaned path, a file that is read) | asks what comes out of the call | 3 of 6 | 0 of 4 |

- The safe program that is still Confirmed names a page that does not exist (`with_name('text-only.pt')`), so it cannot run.
- The wording was written with the first ten programs known, and the other ten were written after it. The second review added that a text can be only a key. All twenty were judged again with the final words, and the numbers are the same.
- The three weak ones that are missed are the JavaScript ones. Without a function on the way, 4 of 5 of those outputs are missed too: the model says that the page writes the value raw, and `unknown` for the protection on all paths. That is an older rule of the judge, and not of this contract.

Every other request keeps its words. The numbers of the three sets above are the same with and without the added question.

### Step 1, sample applications without the model

| 34 sample applications, against the merged build | |
| --- | --- |
| Records before | 6,167 |
| Lost or changed | 0 |
| New | 13, all in one Django project that keeps the names of its pages in constants (`render(request, ENTRY, {...})`) |
| New and held in Review, not sent | 8 |
| Requests of the other records | the same bytes |

### Step 1, sealed set A

**Both goals for Confirmed are missed, and this step Confirms nothing more on this set than `stage`.** Judged once, on 2026-12-24, with commit `44a4c1595`. The hashes of the labels, the code and the script were checked before.

| | Goal | `stage` | This step |
| --- | --- | --- | --- |
| Weak places Confirmed | at least 60 % | 14 of 24 (58 %) | 14 of 24 (58 %) |
| Safe places Confirmed | at most 10 % | 6 of 31 (19 %) | 6 of 31 (19 %) |
| Weak places Protected | none | 0 | 0 |
| Weak places without a finding that counts for them | no goal | 4 | 2 |
| Safe places without a finding that counts for them | no goal | 5 | 3 |

8 more safe places share their call with a weak one. The finding on that call is right, and by the rules it is not counted against them.

**What the step did.** One of the ten applications has its form: `const labelPage = doT.template(fs.readFileSync(…))` at the top of the file. Its four outputs had a finding before, without the page, and the model answered "unknown" to the question whether the value is a danger. Now each has the right
page, and the model answers "vulnerable". All four stay in Review, because it was not sure whether something protects the value. Two of the four write only a safe value, so a lower limit for its answers would Confirm those too.

**Why ten weak places are missed:**

| Cause | Places |
| --- | --- |
| The model was asked and was not sure enough | 5 (A04, A41, A45, A46, A48) |
| An earlier call or line set the value: `$smarty->assign('tag', $tag)`, `ctx.state.notes = …` ([issue 593](https://github.com/zazzcode/zazzles/issues/593)) | 4 (A15, A17, A51, A53) |
| The record was held before the model was asked | 1 (A23) |

No miss has a form of step 2.

**The six safe places Confirmed are three findings**, and `stage` has the same three. No weak place shares their calls. In `departures.html` the code compares the value with a list of fixed words, and `json_encode` writes the other one. In `plants/index.blade.php` `{{ $term }}` and `@json` escape. In `member.tpl` the
escaped value stands behind a fixed path. The model said "written raw" for the first two and "escaped, and not enough" for the third. The scanner had shown it the right page each time.

The doubt about label A32 changes no conclusion: without it, 5 of 30 safe places are Confirmed.

Paid requests: 31 for each build, 62 in all.
