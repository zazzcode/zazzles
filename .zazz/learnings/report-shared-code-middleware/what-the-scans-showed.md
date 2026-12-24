# What the scans of six applications showed

[Middleware and shared code](README.md) · Before: [Say what was read](say-what-was-read.md) · Next: [How the work was checked](how-it-was-checked.md)

**Finding (2026-12-23).** Weak middleware is found, and no scan claimed a route or a protection for it. Three things are still wrong: a function with a weakness can
lose the line that hands it over, the input of a function that the framework calls is not trusted, and a weakness in shared code is counted as missed when an answer
key names the caller.

**How firm it is.** Six applications, each scanned once without the model and once with it ([the runs](../../evaluation/code-scan-runs-20261223.md)). Only one of them,
our own Django lab, has weak middleware. We used it during development.

## The middleware of the Django lab

| Function | Weakness recorded | Line that hands it over |
|---|---|---|
| Four middleware functions of the settings list | Yes | Listed for all four, with "Routes: not established" and no protection claimed |
| A request limit named in a settings dictionary | Yes | **Missing** |
| Two interceptors of a gRPC server | Yes | **Missing** for both |

## A function with a weakness can lose its line

An agent looked for the cause, and the lead found both places in the code. They were still there on 2026-12-24 (`3bbd01713`).

1. **A rule is stricter for a function that has a finding.** `keepUntied` in `scan/internal/parse/registrations.go` then keeps a line only when it names an object. A name in a settings
   list names none. So the harmless function keeps its line and the weak one loses it, which is the wrong way round.
2. **A list of names decides.** `sensitiveMiddlewareCallees` in `scan/internal/langjs/path_chain.go` holds `query`, `exec`, `json` and others. An Express middleware that calls one
   of them can become a second entry of the route, and then its line is dropped. This also hit a real login check. It is
   [a list of forms](../tried-and-dropped.md) again.

Not repaired on `stage`. By the count of that agent, always saving the line of a function that has a finding would list 91 of its 115 weak test programs, where 70 are listed today. The
91 is an estimate, and nobody has repeated the count. It would change the owner's rule of 2026-12-21 on which lines are saved.

## Functions that the framework calls

Three real weaknesses were found, sent and answered "vulnerable", and still not confirmed: one in a Django signal, one in a middleware and one in a gRPC interceptor. The only reason was that
the scan saw nobody call the function. Nobody in the project does: the framework calls it.

- **Saying who calls it is not the way.** That is [the route finder](the-weak-line.md) again.
- **The question that is open:** does the parameter bring data from outside? For a request object or a gRPC message the language or the entry kind can tell. For a saved object in a signal the
  answer is in the code that saved it.
- **Accepting all such answers is wrong.** With this reason among others, 3 places are real and 4 are false ([the count](../detection-generalization/overruled-answers.md#what-does-not-separate-right-from-wrong)).

## Shared code and the answer key

12 known weaknesses are confirmed, but in the shared function or the page where the dangerous call stands. The key names the line of the caller, so our counting rule calls them missed. For somebody who
repairs the code the report is right: [one card for each function](one-card-per-function.md) is where the repair is made.

- **When comparing scanners,** keep the strict rule and say the number beside it, as [the results page](../../evaluation/code-scan-runs-20261223.md#why-226-known-weaknesses-are-missed) does.
- **When writing a key,** name both lines: where the value is built and where it is used.

## Asking the model what role a function has

A proposal was to ask the model for each function whether it runs for requests, and to test that with 643 requests. **We did not run it.** Two reasons:

- **No decision changes with the answer.** A person opens the weak line, and then the line that hands the function over. The word "middleware" repairs nothing.
- **Most of it is known.** The answers of [the two earlier tests](asking-the-model-for-routes.md) hold the role too. Counted again for the role alone, on the new rows of the second test: 35 of 36 real middleware
  named, and 3 of 43 other functions wrongly named. All three wrong answers were sure ones, 0.78 to 0.91.

**Look at it again when** a decision depends on the role. Then only one point is open: does the same function, handed over in another way, get the same answer? The agent that examined the proposal
estimated 96 requests for that.
