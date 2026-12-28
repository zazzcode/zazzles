# Decision model: questions, answers and results

[How Code Scan works](../how-it-works.md) · [Following values](following-values.md) · Next: [Settings and
configuration](settings-and-configuration.md)

This page shows what the decision model is asked and how its answers become a result. Providers, keys and cost are in
[decision models](../decision-models.md).

## How it works

### What the decision model is asked

The model gets the code of one record: the entry, the dangerous call, the functions on the way and the checks, with comments masked. It gets
the facts that the scanner established, and questions with a fixed list of answers. For a command, one question is "Can text from outside
change the shell syntax of this command?", with the answers `vulnerable`, `protected`, `not_applicable` and `unknown`. The model never names
a result. It cannot answer outside the list, and an answer that contradicts the facts gives Review ([how a status is
decided](../../../.zazz/architecture/decisions.md)).

When the scanner cannot read a form, the first choice is to send the code and ask a closed question, not to add a rule for one framework.
That is why a route of an unknown framework, a function that nobody calls and an operation known by its name still get a record.

### When nothing is asked

The model is not asked when no answer could settle the finding. An example is a value that is set first and shown later:

```js
view.set('q', req.query.q)
view.set('q', 'all')
view.show('list')
```

Whether the page `list` shows `q` or `all` depends on the library, and the scanner does not decide it. It makes one finding for each value that one line gives, shows all code from that line to the page call, and asks the model whether this value is still there when the page is shown. Only then can the finding be Confirmed. Here the
answer is `replaced`, and the finding stays Review. The same holds for a field, as in `ctx.state.q = q; ctx.render('list')`.

Nothing is asked when the program cannot get from the line to the page call, because the line stands in a branch that has ended, or when the code does not show enough. A function such as `rows.forEach((row) => { … })` runs again, so an ended branch in it is asked about when the object comes from outside of it.

The code does not show enough when:

- other code gets the object in between, `prepare(view)`, or the scanner cannot follow the object to a variable, `load(id).view`;
- there is too much code between the two lines, or more than 30 such values reach one page call;
- the name stands inside of other data, `set('user', { q })`;
- a map is mentioned more than twice, as in `data = { q }; fill(data); view.show('list', data)`.

Then the finding is Review with the gap `page_value_unresolved`. An earlier question about the whole call confirmed safe
code even where the answer was right, because the other questions were about one name ([what we tried and why it failed](../../../.zazz/learnings/page-calls/README.md)).

### The results

| Result | When |
|---|---|
| Confirmed vulnerability | A value from outside reaches the dangerous call, the answers say that nothing stops it, and they agree with the code |
| Confirmed data exposure | Sensitive data reaches a log, an output or a response that should not have it, from the answers or, for a credential of the request in a log, from a scanner rule ([when a result is Exposed](../interpreting-results.md#confirmed-data-exposure)) |
| Poor practice | A weak construction, from a scanner rule or from the answers, such as SQL text built from a request value |
| Review | Something stays open: the model could not tell, the answers contradict each other or the code, the evidence was too large, or no model ran |
| Protected | The answers name a protection, the scanner has the evidence for it, and everything between the entry and the call was read |
| Not applicable | The question does not arise here, for example because only the operator sets the value |

A question that stays open becomes Review, never a safe result. Real weaknesses can be in Review ([what Review means for
you](../interpreting-results.md#what-review-means-for-you)).

### Why a gap means never Protected

Protected says that every way from the entry to the call is safe. A gap says that part of that way was not read: the code before the handler
of an unknown framework (`framework_unknown`), a wrapper around it (`unresolved_wrapper`), the caller of a function
(`function_origin_unread`), the inside of a package (`operation_from_name`) or, in Python, which of two imports of a called function applies,
or what a name stands for that the file gives another value (`import_uncertain`). A login, a check or a change of the value could be there, or
be missing. So such a record is sent to the model, an unsafe answer can be a Confirmed vulnerability because the model saw the unsafe code, and a safe
answer gives Review.

## What it does well

- **It can judge a check that is on no list,** because it sees the code of the check and the place where the value is used.
- **Its answers can be checked.** Each is one of a fixed list, and one that contradicts the code gives Review.
- **It cannot make missing code safe.** With a gap, a safe answer gives Review.
- **Text in your source is data, not an instruction.** Comments are blanked out before anything is sent
  ([what is sent](../decision-models.md#scope-a-live-run)).

## Limits and nuances

- **It judges only what the scanner recorded.** A call without a record is never asked about.
- **A model can be wrong and sure.** Confidence is shown and decides almost nothing: only two rules read a probability
  ([which ones](../interpreting-results.md#how-a-result-is-decided)).
- **Answers can differ between runs and between models.**
- **A large record is not sent** and stays in Review ([bounds](bounds-and-gaps.md#time-and-memory-stay-bounded)).
- **A missing business rule stays open.** A field called `email` does not say which addresses are allowed, and the model must not invent it.
- **Without a model** only what the scanner's own rules settle has a result ([what a decision model
  does](../decision-models.md#what-a-decision-model-does)).

## Known cases in the samples

- **Two models on the same 602 requests** from 11 sample applications gave the same result for five of six
  ([the comparison](../decision-models.md#credentials-and-local-environment)).
- **A wrong Protected that is still open:** a check of a file ending that a null byte gets around
  ([issue 274](https://github.com/zazzcode/zazzles/issues/274)).
- **DVWA:** four confirmed false positives with Gemini and nine with `gpt-6-luna` ([scanner comparison](../scanner-comparison.md#earlier-runs-with-code-scan)).

## Read more

- [How Code Scan decides a result](../interpreting-results.md#how-a-result-is-decided), with a database call as the example.
- [The model's answer in a report](../interpreting-results.md#model-answers) and
  [model-resolved records](../interpreting-results.md#model-resolved-records).
- [Analysis rules](../analysis/README.md): the questions of each weakness.
- [How a status is decided](../../../.zazz/architecture/decisions.md): the complete rules and their code.
