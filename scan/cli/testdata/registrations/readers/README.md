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
