# Stateful view APIs: where static taint tracking stopped

**Verdict (2026-12-23).** Code Scan detects template XSS without a framework list: a call that names a template file of the project and passes request data is a candidate sink, and a decision model judges it. That holds when one call
does both. It breaks when state is set on a view object first and rendered later, because which value survives depends on library semantics that are not in the scanned code.

We tried to settle that case with five static rules and then with a closed question to the model. An independent review broke each of them, and then two more rules for plain maps. The question looked good on our own benchmark (recall 53/54, false positives down from 24/54 to
6/54), until a review showed that a *correct* model answer could confirm a safe sink. We split it off. **A value is now judged only when the analyzer can show that it reaches the template. Every other value stays in Review**, and
[issue 593](https://github.com/zazzcode/zazzles/issues/593) has the next design for values that an earlier call set.

**On applications that nobody had tuned for, recall went from 2 to 11 of 24 weak sinks, and none of 32 safe ones was confirmed.** The goal was 60 %, so it was missed: [the sealed set](#the-sealed-set). A follow-up gave the model better evidence and gained nothing on [a second set](#the-second-sealed-set-better-evidence-the-same-recall).

| Design | Accepted | Why |
| --- | --- | --- |
| Find a render by the template that it names, not by its API | **Yes** | 23 of 23 weak sinks of an open set recorded, 8 before ([numbers](noticing-page-calls.md#numbers)) |
| Ask the model whether the call renders that template | **Yes** | Loggers, caches and route names collide with template names. Rules that told them apart lost real renders |
| A static rule for the value that survives | **No** | Five rules, five counterexamples |
| Drop earlier values when a call names a template | **No** | Stable, and it lost 6 of 36 true positives |
| Ask the model which call supplied the value | **Not yet** | Right idea, wrong granularity of the facts: per call, where it has to be per name |
| List the ways in which code can replace a value | **No** | 68 of 127 forms wrong. The list has no end |
| List the lines that surely leave a value alone, hold the rest | **No** | It held for our 127 forms. The next review broke it, and 7 of 9 safe programs were Confirmed |
| Do not read the lines, count how often a map is mentioned | **Yes** | One rule for all languages, a third of the code. It holds more weak forms back |
| Record the flow, cap it at Review, say why | **Yes, for now** | No flow is lost silently |

## Setting

Code Scan has two stages. A static analyzer follows request data to sinks in JavaScript, TypeScript, Python and PHP. A decision model then gets the code of one flow and answers questions with closed answers, and a fixed policy maps the
answers to a status. *Confirmed* is a reported vulnerability. *Review* is a finding whose question stays open. A wrong Confirmed costs trust, and a silent miss costs more, so an unresolved flow becomes Review and is never dropped.

One rule of the project shaped everything here: **no framework names in the analyzer**. A model of each template API does not scale, and it misses in-house wrappers. Java and Go are planned, so a rule must not lean on the semantics of one
language either.

## The problem

With a direct call the analyzer has all it needs. The template name, the data and the binding stand in one expression:

```js
await page(ctx, 'lessons/list.mst', { instrument: ctx.query.instrument })
```

Many view APIs are stateful instead:

```js
view.set('q', req.query.q)
view.show('list')            // list: <p>Results for {{{ q }}}</p>
```

The taint now goes through a mutable object whose class is in a package that we do not read. To carry it, the analyzer has to know what `set` does to later calls. These two calls show why it cannot:

```js
view.assign('user', { name: q })     // binds `user`; the template reads user.name
view.show('error', { message: q })   // renders the template `error`; binds `message`
```

They have the same shape: a receiver, a string literal, an object literal with tainted data. When the project has a template called `user`, both literals resolve to a file. One call mutates the binding environment of a *later* render, the
other renders *now*. What tells them apart is the library, and the library is not in the input.

The two errors are not symmetric. Under-tainting drops a real XSS without a trace. Over-tainting moves a value to a template that never gets it, and the model then judges a flow that does not exist.

## Five rules, five counterexamples

Each rule passed its tests, and each condition was proven by removing it. An independent reviewer (another model, which had not written the code) then looked for a counterexample with small programs.

| # | Commit | Hypothesis | Counterexample |
| --- | --- | --- | --- |
| 1 | `efd7320c` | Earlier bindings reach the next render. A literal that names a template is a render | `assign('name', v)` with a template `name.tpl`: taken for the sink, and the real render lost its taint |
| 2 | `3b8a1c9a` | One literal and one scalar is always a binding | `show('error', { m }); show('user', { m: 'ok' })`: the taint leaks into the second template |
| 3 | `7a202740` | What a call passes to a template stays with that template | `assign('user', { name }); display('profile')` with a template `user`: under-tainted |
| 4 | `5fb305c2` | It reaches every *other* template of the object | The leak of rule 2 is back |
| 5 | `de5a627f` | The literal is the key of the binding, the inner names never are. One shared rule in place of three | `render('error', { message }); render('form', { error: null })`: `form` reads `error` and gets the message |

Rules 1 and 3 under-taint, 2 and 4 over-taint. The sequence oscillates because the hypothesis space has no point that is right for both libraries. **The missing input is an API contract, and no condition on the call site can stand in for
it.** The signal was there after rule 3. We needed two more rounds to act on it.

## Moving the decision to the model

A model has priors about library conventions that the analyzer lacks. The owner agreed to rely on them on one condition: the request must contain the data for the decision. So the analyzer over-approximated on purpose. It bound the value under
every name that the call could mean, and the model picked. The benchmark is three synthetic applications, 54 weak and 54 safe sinks in three languages:

| Design | Weak confirmed | Safe confirmed |
| --- | --- | --- |
| Rule 5 (first two applications) | 36/36 | 11/36 |
| Drop earlier values (first two) | 30/36 | 8/36 |
| Over-approximate, existing question about the output (first two) | 36/36 | 13/36 |
| The same with the ordered calls as extra facts (first two) | 36/36 | 10/36 |
| **A separate question, whose answers are the calls** (first two) | 36/36 | 3/36 |
| That question on the third application | 18/18 | 6/18 |
| Final wording, which names the variables that the template reads (all three) | 53/54 | 6/54 |

What moved the numbers:

- **A question of its own, not more context.** Added to the question "how does the template write this value", the call list changed little. The model answered how the value is escaped, and passed over whose value it is.
- **Program points as answers.** The model chose among `call_1 … call_n`, `operation`, `none` and `cannot_tell`. The analyzer joined the answer with a fact that it had proven: whether that call carries request data. The model never asserted taint.
- **The variable has to be in the question.** On the third application the question did not say which name it was about, and a third of the safe sinks were confirmed. With the
  names in it, 6 of 54 were left over all three.

Three runs gave the same status for all 248 records.

## Why a correct answer was not enough

The sixth review found the flaw in the join and not in the model:

```js
v.set('q', req.query.q)
v.set({ q: 'fixed', sort: req.query.sort })
v.show('list')               // q raw, sort escaped
```

Which call supplied `q`? The second one, and that is right. Does the second call carry request data? Yes, in `sort`. So the policy confirmed a safe sink. The taint fact was kept **per call**, and the question was **per name**. The product of
two correct statements about different subjects is not a statement about either.

We judged three such forms in JavaScript and PHP: all six were wrongly Confirmed, in every run. Our benchmark had no call that replaces one name and taints another, so 6/54 was a number about the benchmark's blind spot too.

## Where it stands

PR 536 shipped the part that held, and capped the rest. The second point changed on 2026-12-25: such a value is now asked about by itself, and [this page](values-of-earlier-lines.md) says what that took.

- A call that passes its own values to a template that it names can be Confirmed.
- A value that an earlier call bound is followed to the render under every plausible name. The finding gets the gap `page_value_unresolved`, stays in Review, and is not sent to the model, because no answer could change its status.
- A map that code fills before the call, `data['q'] = q`, is asked about only when the analyzer can show that the value is still there. The next section is about that condition, which needed three attempts.

## The same mistake once more, one level down

After the split we thought that plain maps were easy: the *language* defines what `data['q'] = q` does, not a library. So the first version called such a value certain and listed the exceptions: a later fixed value, a `delete`, a copy with a
fixed element, a chain that sets a name twice. A merge by a function, `Object.assign(data, { q: 'fixed' })`, was already a known gap. The seventh review found more with small programs, for example:

```python
data = {'q': request.args['q']}
del data['q']                                # in the list, but only for a map that is handed over as `data`
return page('list.pt', **data)               # safe, and still a candidate for Confirmed
```

We then wrote 127 short programs in three languages, 58 weak and 69 safe, each filling, copying, sharing or changing a map in another way. The list of exceptions got 68 of them wrong. **A list of the ways to change a map is as open as
a list of frameworks**, and an omission in it can become a wrong Confirmed.

So the rule was turned around. It named the few cases in which a value is *certain*, and held everything else. On our 127 programs that was nearly perfect: no safe form was asked about, and 8 of 58 weak ones were held. It was
also 1,737 lines, because "certain" needed a model of what each line does to a map: a read, a write of one fixed key, a second assignment, a chained call, a helper with one `return`.

The eighth review broke it with programs of the same size as before:

```js
req.body.q = 'fixed'                          // no variable holds the map, so no line of the list looked at it
page(res, 'list', req.body)

return view('list', { q }).with('q', 'fixed') // the later call was checked for values that a call sets, not for this one
```

We had nine safe programs of that kind judged, and seven were Confirmed. **The list of harmless lines was still a list.** It was turned to the safe side for the lines that it read, and the places that it did not read were open.

### Counting instead of understanding

The rule that stayed does not know what a line does. A map in a variable has to be mentioned exactly twice in its function: where it is filled, and where the call hands it over. If nothing else names it, nothing else can have
changed it. A log line, a copy and an overwrite are all the same to this rule: a third mention.

The ninth review could not break that count. It broke the place where we counted. A part of the request that is handed over whole, `req.body`, was counted in the function around the call, and Express code renders in a callback:

```js
req.body.q = 'fixed'
db.find(1, () => page(res, 'list', req.body))   // one mention in this function, two in the handler that owns `req`
```

The fix was to count in the function that owns the variable, which the rule for maps did already. No condition was added. **That is the difference to the lists before it: the counterexample showed a wrong scope and not a missing case.**
It has a price in each language. A file owns the imported `request` of Python and the `$_GET` of PHP, so `request.form` in one route holds back another route that hands it over whole. In JavaScript the handler is the owner, and
a harmless `req.body.id` before the callback holds back the `req.body` in it.

| | List of exceptions | List of harmless lines | Counting mentions |
| --- | --- | --- | --- |
| The analyzer has to know | every way to replace a value | every line that keeps it | what a variable looks like |
| Our 69 safe forms, asked about | 54 | 0 | 0 |
| Our 58 weak forms, held or not seen | 14 | 8 | 39 |
| The reviewer's 381 safe forms, asked about | | 105 | 33 |
| The reviewer's 353 weak forms, asked about | | 206 | 55 |
| Code for each language | | about 350 lines | about 100 lines |

The price is in the third and the fifth row. `data = {}; data['q'] = q` is ordinary code, and it now ends in Review. The owner chose that: a rule that stays small when Java and Go come, and findings that a person can trust,
over more findings from a rule that every review breaks. What is held is listed in [issue 544](https://github.com/zazzcode/zazzles/issues/544).

In real applications the price was low so far: both open test sets send exactly the same requests as before, and in 33 sample applications 7 findings are held, 4 before. These sets have few maps that are filled line by line, so this
probably looks better than it is.

Counting has a blind spot of its own, and it can be named: code that changes a value without mentioning it under the name that we count. That is an included file or `extract` in PHP, `exec` in Python, a second name for `req.body`, or a nested object that the rule takes for a text. Of the reviewer's 33 safe forms that are still asked
about, ten are of this kind. Most of the others are no matter of this rule, for example a value that goes through `htmlspecialchars` in sight of the model.

The next design keeps the split of work and records taint per name: each program point states the names under which it carries request data, and an unsafe template is confirmed only when every name that it writes raw resolves to a tainted binding.
[Issue 593](https://github.com/zazzcode/zazzles/issues/593) has the counterexamples as acceptance tests.

## The sealed set

An author who had not seen the scanner wrote ten applications with 24 weak and 32 safe sinks and labelled them. The set stayed closed until the build was final, and was judged once.

| | Goal | Before | Final build |
| --- | --- | --- | --- |
| Weak sinks confirmed | at least 60 % | 2 of 24 (8 %) | 11 of 24 (46 %) |
| Safe sinks confirmed | at most 10 % | 0 of 32 | 0 of 32 |
| Weak sinks called Protected | none | 0 | 0 |

13 of the safe sinks share their render call with a weak one. The finding on that call is right, and it is not counted against them.

On both open sets the same rules gave 19 of 23 (83 %). **The distance from 83 % to 46 % is what tuning on known applications hides.** Precision carried over, recall did not.

The misses are mostly not about the topic of this page. Eight of 13 never got a record with the template: a class attribute names it (3), a compile step at the top of the file names it (3), or the template has a tag syntax that we do not recognize (2).
Two are the stateful view objects, held as designed. One is an undecided answer of the model. The last two were confirmed at another line than the label names, and the counting rule was fixed before the run, so they stay misses in the number.

A lesson for the next set: **decide before the run which lines may stand for one sink**, and try that rule on a framework that renders by itself. The table of causes is in the [contract](../../specifications/scan/page-calls.md#4-results).

## The second sealed set: better evidence, the same recall

The compile step was the obvious next target. The follow-up ([contract](../../specifications/scan/pages-named-elsewhere.md)) resolves a template name through constants, nested calls and factory functions, with one language-neutral rule: follow a variable only if it has exactly one definition.
On the opened set it moved recall from 13 to 18 of 24. That set had supplied the requirements, so the number is in-sample. A second sealed set by the same author, 24 weak and 31 safe sinks, was judged once with both builds:

| | Goal | Before | With the follow-up |
| --- | --- | --- | --- |
| Weak sinks confirmed | at least 60 % | 14 of 24 (58 %) | 14 of 24 (58 %) |
| Safe sinks confirmed | at most 10 % | 6 of 31 (19 %) | 6 of 31 (19 %) |

- **The evidence improved and the verdict did not.** One application has a compile step. Its four outputs now carry the right template, and the model's exposure answer moved from `unknown` to `vulnerable` on all four. It stayed unsure about protection, so all four are Review. Two of them write only safe values, so a lower threshold would buy recall with precision at one to one.
- **The bottleneck has moved.** Of ten misses, five are uncertain answers, four are values bound before the render ([issue 593](https://github.com/zazzcode/zazzles/issues/593)), and one was held before the model was asked. None is a template that we failed to find.
- **The false positives are model errors on the right evidence.** Three findings cover all six safe sinks, with and without the follow-up. The first sealed set had none in 32, which was partly luck of the sample.

**The baselines agree, and the gain did not generalize.** The percentages of the two sealed sets are not directly comparable, because the second one also counts a finding at the statement that hands over the values or sends the page. By those rules the merged build gets 13 of 24 on the first set (11 by its own) and 14 of 24 here. The five
sinks gained on the first set are the ones that we had looked at. **Choose the next target by how often its form occurs in several sets, not by the misses of one.**

## Threats to validity

- **The benchmark is ours.** The author of the change wrote all three applications and tuned the wording on two. The sixth review found a class of errors that they do not contain.
- **One model**, `gemini-decision-1`, in one version. The numbers rank designs. They are no estimate of accuracy on real code.
- **Repeatability is not correctness.** The wrong answers were as stable as the right ones.
- **The sealed set is small.** One sink is four percentage points, and ten applications of one author are no sample of real code.

## What we would do again, and what we would not

- **Oscillation is a diagnosis.** When a fix re-opens the counterexample before it, the analysis lacks an input. Look for the input, not for the next condition.
- **Let the analyzer prove and the model interpret, and check that both speak about the same subject.** The contract between them needs the same care as an API: the join was the bug.
- **Over-approximate in recording, be strict in confirming.** That order made it cheap to cap the feature: the split removed a question and kept every record.
- **Measure the simple option before recommending it.** Dropping earlier values looked like the safe choice, and it cost one true positive in six.
- **The separate adversarial review found what our own checks could not.** Each pull request gets one from a model that did not write the code (here Fable, where Opus built). All nine designs passed our tests, the check that removes each condition,
  and 33 sample applications. Each time the reviewer broke the design with a program of a few lines, written for that purpose.
- **Watch the filter as well as the result.** While we split the question off, a new test failed for a while without notice: the script that ran the page tests chose them by an old name pattern. The check that removes one condition at
  a time reported success for the same reason, because a test that always fails "catches" everything. Programs that ran through the real scanner showed it.
- **Prefer a rule that cannot be incomplete.** We first changed the side on which a list may miss something. That helped only for the code that the list looked at. Counting has no list. It can still count in the wrong place, and that is one thing to check and not an open set.
- **Test combinations, not examples.** Each review found a pair that no test had: this change with that way to hand the map over. The tests now build about 1,900 pairs from short lists. That takes seconds, and it is
  what the reviewers had been doing by hand.
- **Ask what a rule costs before you improve it.** In all our applications the careful version asked about two more places than the crude one. We built it first and measured that last.
- **Remove each condition once, also from a rule that looks finished.** That check found six conditions that nothing needed in the careful version, and about a third of all conditions in the first draft of the counting rule. One of them hid a hole.
- **Fix the exit in advance.** The rule "a serious finding after the fifth review stops the work" turned an open loop into a decision by the owner, four times.

## Questions for a later reader

- Did taint per name close the gap, or did the next review find another join that did not match?
- Did the facts carry over to Java (`model.addAttribute`) and Go (`map[string]any`) without a change to the rule?
- Would reading the package, or a small set of API summaries, now be cheaper than asking?

## Record

| When | What | Where |
| --- | --- | --- |
| 2026-12-22 | Prototype: find renders by the template name | [Noticing page calls](noticing-page-calls.md) |
| 2026-12-23, 08:17 to 11:18 | Rules 1 to 5, a review after each | Commits above; [PR 536](https://github.com/zazzcode/zazzles/pull/536) has the reviews |
| 11:26 | Review 5 finds a counterexample. The owner chooses the model | [The options with numbers](which-value-a-page-has.md#the-choice-after-the-fifth-review) |
| 15:11 | The question ships to the branch, after 1,652 paid requests | `d3b6916b` |
| 15:41 | Review 6 finds the wrong join. The owner chooses to split it off | [Review 6](https://github.com/zazzcode/zazzles/pull/536#issuecomment-8008106652), [issue 593](https://github.com/zazzcode/zazzles/issues/593) |
| Late afternoon | Review 7 breaks the rule for maps. The owner decides to turn it around | [Review 7](https://github.com/zazzcode/zazzles/pull/536#issuecomment-8010154697) |
| Evening | Review 8 breaks the list of harmless lines. The owner decides to simplify | [Review 8](https://github.com/zazzcode/zazzles/pull/536#issuecomment-8014041351) |
| 2026-12-24 | Review 9 finds that a request part is counted in the wrong function. The scope is changed, the rule stays | [Review 9](https://github.com/zazzcode/zazzles/pull/536#issuecomment-8034081785) |
| 2026-12-24 | Review 10 finds no new hole in the rule. Only texts are corrected | [Review 10](https://github.com/zazzcode/zazzles/pull/536#issuecomment-8037231234) |
| 2026-12-24 | The sealed set is judged once: 11 of 24 weak, 0 of 32 safe | [The sealed set](#the-sealed-set) |
| 2026-12-24 | The follow-up is judged once on a second set: 14 of 24 weak, 6 of 31 safe, the same as before it | [The second sealed set](#the-second-sealed-set-better-evidence-the-same-recall), [PR 632](https://github.com/zazzcode/zazzles/pull/632) |
| 2026-12-25 | Values of earlier lines are asked about one by one. Judged once on a third set: 13 of 39 weak, 10 of 63 safe, against 7 and 7 before | [The third sealed set](values-of-earlier-lines.md#the-third-sealed-set-the-question-works-and-is-asked-too-seldom), [PR 663](https://github.com/zazzcode/zazzles/pull/663) |

Built and measured by Claude Opus, reviewed by Claude Fable, decided and merged by the project owner. What the code does now is in the [contract](../../specifications/scan/page-calls.md). The wider topic is
[held-back findings](../held-back-findings/README.md), [issue 291](https://github.com/zazzcode/zazzles/issues/291).
