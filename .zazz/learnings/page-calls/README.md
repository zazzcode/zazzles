# Stateful view APIs: where static taint tracking stopped

**Verdict (2026-12-23).** Code Scan detects template XSS without a framework list: a call that names a template file of the project and passes request data is a candidate sink, and a decision model judges it. That holds when one call
does both. It breaks when state is set on a view object first and rendered later, because which value survives depends on library semantics that are not in the scanned code.

We tried to settle that case with five static rules and then with a closed question to the model. An independent review broke each of them. The question looked good on our own benchmark (recall 53/54, false positives down from 24/54 to
6/54), until a review showed that a *correct* model answer could confirm a safe sink. We split it off. **Values set earlier are now reported as Review and never as Confirmed**, and
[issue 593](https://github.com/zazzcode/zazzles/issues/593) has the next design.

| Design | Accepted | Why |
| --- | --- | --- |
| Find a render by the template that it names, not by its API | **Yes** | 23 of 23 weak sinks of an open set recorded, 8 before ([numbers](noticing-page-calls.md#numbers)) |
| Ask the model whether the call renders that template | **Yes** | Loggers, caches and route names collide with template names. Rules that told them apart lost real renders |
| A static rule for the value that survives | **No** | Five rules, five counterexamples |
| Drop earlier values when a call names a template | **No** | Stable, and it lost 6 of 36 true positives |
| Ask the model which call supplied the value | **Not yet** | Right idea, wrong granularity of the facts: per call, where it has to be per name |
| Record the flow, cap it at Review, say why | **Yes, for now** | No flow is lost silently, and a value from an earlier call is never confirmed |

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
| 1 | `efd7320c` | Earlier bindings reach the next render. A literal that names a template is a render | `assign('cake', v)` with a template `cake.tpl`: taken for the sink, and the real render lost its taint |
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

PR 536 ships the part that held, and caps the rest:

- A call that passes its own values to a template that it names can be Confirmed.
- A value that an earlier call bound is followed to the render under every plausible name. The finding gets the gap `page_value_unresolved`, stays in Review, and is not sent to the model, because no answer could change its status.
- A map or an array that is filled line by line (`data['q'] = q`) counts as certain: the *language* defines that write. Only a key that a later line overwrites with a
  fixed value, or removes, has the gap, and so has a copy with a fixed element.

One form still gets past the cap: a function or a method that merges, replaces or removes an element, such as `Object.assign(data, { q: 'x' })`, `array_merge` or `data.pop('q')`. It is in
[issue 544](https://github.com/zazzcode/zazzles/issues/544). We first listed chains and copies there, too. Six paid requests changed that: four of the six safe programs were Confirmed.

The cost is small in what we can measure: in 33 sample applications 2 findings have this form, both in an application that was written for the tests.

The next design keeps the split of work and records taint per name: each program point states the names under which it carries request data, and an unsafe template is confirmed only when every name that it writes raw resolves to a tainted binding.
[Issue 593](https://github.com/zazzcode/zazzles/issues/593) has the counterexamples as acceptance tests.

## Threats to validity

- **The benchmark is ours.** The author of the change wrote all three applications and tuned the wording on two. The sixth review found a class of errors that they do not contain.
- **One model**, `gemini-decision-1`, in one version. The numbers rank designs. They are no estimate of accuracy on real code.
- **Repeatability is not correctness.** The wrong answers were as stable as the right ones.
- **A sealed set** of 24 weak and 32 safe sinks, never opened, is measured once on the final build. *Its result is added here.*

## What we would do again, and what we would not

- **Oscillation is a diagnosis.** When a fix re-opens the counterexample before it, the analysis lacks an input. Look for the input, not for the next condition.
- **Let the analyzer prove and the model interpret, and check that both speak about the same subject.** The contract between them needs the same care as an API: the join was the bug.
- **Over-approximate in recording, be strict in confirming.** That order made it cheap to cap the feature: the split removed a question and kept every record.
- **Measure the simple option before recommending it.** Dropping earlier values looked like the safe choice, and it cost one true positive in six.
- **The separate adversarial review found what our own checks could not.** Each pull request gets one from a model that did not write the code (here Fable, where Opus built). All six designs passed our tests, the check that removes each condition,
  and 33 sample applications. Each time the reviewer broke the design with a program of a few lines, written for that purpose.
- **Watch the filter as well as the result.** While we split the question off, a new test failed for a while without notice: the script that ran the page tests chose them by an old name pattern. The check that removes one condition at
  a time reported success for the same reason, because a test that always fails "catches" everything. Programs that ran through the real scanner showed it.
- **Fix the exit in advance.** The rule "a serious finding after the fifth review stops the work" turned an open loop into a decision by the owner, twice.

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
| Evening | Review 6 finds the wrong join. The owner chooses to split it off | [Review 6](https://github.com/zazzcode/zazzles/pull/536#issuecomment-8008106652), [issue 593](https://github.com/zazzcode/zazzles/issues/593) |

Built and measured by Claude Opus, reviewed by Claude Fable, decided and merged by the project owner. What the code does now is in the [contract](../../specifications/scan/page-calls.md). The wider topic is
[held-back findings](../held-back-findings/README.md), [issue 291](https://github.com/zazzcode/zazzles/issues/291).
