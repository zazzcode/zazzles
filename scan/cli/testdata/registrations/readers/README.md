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

`blocks/` is the fixture of the block of a function (07.16), in JavaScript, TypeScript, Python
and PHP: middleware, a shared helper and a method with problems in their callbacks, functions
that a setup function returns or hands over, and a class that is handed over. It is scanned into
`../capture/blocks/findings.json`, which `TestRule5BlockCards` and `TestRule5BlockRepair` read.

`pages/` has a PHP file that one page includes and that a request can open directly. Its method
is handed over too, so its own function entry reaches the operation beside the page's two: the
method has a card and the page does not own it. It is scanned into
`../capture/pages/findings.json`, which `TestSharedCodeRegistrations` and the Agent's
`TestRule5Corpus` read.

`handed/` proves the rule that no registration gives an entry to a card
([contract 07](../../../../../.zazz/specifications/report-shared-code-middleware/07-middleware-report.md#4-decisions)):
functions handed over, the results of calls, marks, a base class, their helpers and functions
that run for no request, in Python, JavaScript and PHP. It is scanned into
`../capture/handed/findings.json`, which `TestRule5HandedOver` reads.

`routes/` has forms of a route line in Express and Laravel: two routes with an optional part
(`?`) on one line, which are two entries, one route on two lines, which is two as well, and one
route with a handler on each side of a check, for which the check's row says nothing about the
first. It also has a function that two routes call and that no line registers, with a problem
in each of two callbacks that a line does register. `node/chain.js` has routes with two entries
on one line, of which a line names one, and `health/` has one route on the same line number of
two files. It is scanned into `../capture/routes/findings.json`, which `TestRegistrationViewCorpus` and the
Agent's `TestRegistrationContextCorpus` and `TestPacketV2RegistrationsOfCaptures` read.
