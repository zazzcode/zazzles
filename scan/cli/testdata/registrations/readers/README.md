# Fixtures of the readers of the last phase (06.6)

`express/` and `next/` are scanned by `TestRegistrationCapture` into
`../capture/express/findings.json` and `../capture/next/findings.json`. Their rows carry the
placements and the row of the site kind `reader` that `scan/internal/langjs/registrations_readers.go`
passes on from the existing Express and Next.js readers. `TestSharedCodeRegistrations` and the
Agent's reader test read both captures and mutate them.

`functions/` is the fixture of one card per function (step 07, 07.15), with a made-up package:
a registered function with two problems and a helper that only it calls, a registered method,
the function that a registered factory returns, a helper whose two problems two routes reach
one each, and a helper that one route reaches. It is scanned into
`../capture/functions/findings.json`, which `TestRule5FunctionCards` reads.

`inline/` is the same for functions without a name, written in the call that registers them
([contract 02](../../../../../.zazz/specifications/report-shared-code-middleware/02-functions.md#4-decisions)):
one with two problems in JavaScript, TypeScript, Python and PHP, the Python one inside a named
function that has none of its problems, and two functions on one line in JavaScript. The
JavaScript and TypeScript ones end some requests early, since the Express reader places only a
middleware that can. It is scanned into `../capture/inline/findings.json`, which
`TestRule5InlineFunctionCards` reads.

`handed/` has one place for each row of the table "Who gets the entries of a registration" in
[contract 07](../../../../../.zazz/specifications/report-shared-code-middleware/07-middleware-report.md#who-gets-the-entries-of-a-registration):
functions handed over, the results of calls, marks, a base class and their helpers, in Python,
JavaScript and PHP. It is scanned into `../capture/handed/findings.json`, which
`TestRule5HandedOver` reads.
