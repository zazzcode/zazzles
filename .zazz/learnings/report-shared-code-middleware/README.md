# Learnings: weaknesses in middleware and shared code

Much of a web application is code that many routes share. This topic says how Code Scan shows a weakness in such code, why it does not say which
routes a middleware runs for, and what we tried before we decided that.

**The decision (2026-12-23).** The report names the weak function, shows the line that hands it over if it was saved, and says "Routes: not established". There is
no route finder. [How we chose](how-we-chose.md) tells the way there, and [the tradeoffs](tradeoffs.md) what it costs.

**How firm it is.** The wrong routes of the rules are firm: each is a small program that was run. The model test is one model (`gemini-decision-1`) and 154
rows. The counts come from 19 applications that we used during development, many of them built to be vulnerable, and only one has real middleware
with a weakness on a saved line. Nobody has measured whether people repair faster with these reports.

## The problem

There are two kinds of such code:

```js
function archive(name) { exec('tar cf files.tar ' + name) }                   // shared helper
app.get('/photos', (req, res) => { archive(req.query.name); res.end() })      // the project calls it

function audit(req, res, next) { exec('logger ' + req.query.user); next() }   // middleware
app.use(audit)                                                                // the project only hands it over
```

A scanner that follows one route at a time meets the weakness in `archive` again for each route. `audit` is on no route's path at all: only
the last line leads to it.

**Why it is hard.** A middleware is wired up in one line. After that the framework's own code decides when it runs, and the scanner never reads
that code. So the line proves that a function was handed over, not that it runs for a route. Every attempt to list the routes broke at this
point: rules over the code and a saved fact about which function runs gave about 15 kinds of wrong routes, from four causes, and the decision model
failed two paid tests.

Shared code is different. The project calls the function itself, so the scan can follow the call. That part is solved, as far as the scan can
read the calls.

**What gets a middleware repaired** is the weakness and the name of the function. The repair is made once, there, and a list of routes does not
say what to repair. So the search for routes ended, and the work goes into finding the weakness. A gap from the same day shows the difference: HTML that a
middleware returns [can be missed](../../../docs/scan/how-it-works/middleware-by-language.md#html-that-is-missed). In Python and PHP the cause is
two conditions in our own code. A fix was tried on the same day and stopped, because it was one more rule for forms of code
([why](../tried-and-dropped.md#finding-the-weak-code)). So the gap is open. Its cause is in our own rules, and a list of
routes in the report would not change them.

## Verdicts

A **card** is the one place in the report for a function that several entries reach. An **entry** is a place where data comes in, such as a route.
A **saved line** hands a function over, and the scan kept it. **Review** means that a person has to look, **Confirmed** that the report calls it a real
weakness.

| Design | Accept | Why |
|---|---|---|
| One card for each function, with all its weak lines | **Yes** | On 331 folders of small test programs the same 15,825 findings before and after; no weak line hides behind another ([one card](one-card-per-function.md)) |
| Give a middleware the routes that its line names | **No** | About 15 kinds of wrong routes from four causes, with those of the next row ([no route from a line](registration-gives-no-route.md)) |
| Save which function the line really runs | **No** | 863 generated programs were clean, then a reviewer found three more forms ([the attempt](registration-gives-no-route.md#the-attempt-to-prove-it)) |
| Ask the model which routes a middleware runs for | **No** | In 100 new cases 2 wrong answers, where the limit was none. Together they named 15 routes, all wrong ([two tests](asking-the-model-for-routes.md)) |
| A route finder of any kind | **No** | By our reading of four real functions, the weak line can run for 2 to 4 of 287 entries, the function for nearly all ([the weak line](the-weak-line.md)) |
| Show the line as a fact, without a conclusion | **Yes** | After three false sentences were removed or corrected ([facts, not promises](facts-not-promises.md)) |
| Accept only the steps that were read, instead of listing dangerous forms | **Yes** | The list of dangerous forms met a new one in each of three reviews ([what was read](say-what-was-read.md)) |
| Recognize a handler by words such as `view` or `endpoint` | **No** | It lost real Flask routes. Of 41 programs written to break it, the smallest rule had 26 right, the rule before 22, a larger one 16 ([the rule](say-what-was-read.md#python-and-php-which-function-is-the-handler)) |

## Index, in reading order

| Page | Read it for |
|---|---|
| [How we chose](how-we-chose.md) | The journey in five stops, with what broke each belief, and the decision |
| [The tradeoffs](tradeoffs.md) | What we accepted, what we refused, what each costs a user, and when to look again |
| [Before and after](before-and-after.md) | One small program and OWASP Juice Shop in the report, then and now |
| [One card for each function](one-card-per-function.md) | Why the unit is the function and not the line |
| [No route from a line](registration-gives-no-route.md) | The four causes of wrong routes. Read it before writing a rule about middleware |
| [Asking the model](asking-the-model-for-routes.md) | The question, the two tests and their marks |
| [The weak line, not the function](the-weak-line.md) | Why even a right list would mislead, and what later steps must correct |
| [Facts, not promises](facts-not-promises.md) | Three sentences that were false although the saved data was right |
| [Say what was read](say-what-was-read.md) | Closed lists instead of exceptions, in three languages |
| [What the scans showed](what-the-scans-showed.md) | Six applications: what was found, which lines get lost, functions that the framework calls, and shared code in an answer key |
| [How the work was checked](how-it-was-checked.md) | Reviews, costs, our own mistakes, and the list of pull requests |

For users: [shared code](../../../docs/scan/how-it-works/shared-code.md), [middleware](../../../docs/scan/how-it-works/middleware.md) and
[its routes](../../../docs/scan/how-it-works/middleware-routes.md). The plan and the owner's decisions are in the
[specification series](../../specifications/report-shared-code-middleware/README.md). A different question to the model, about weak checks inside
a middleware, has [its own page](../detection-generalization/middleware-behavior-questions.md).
