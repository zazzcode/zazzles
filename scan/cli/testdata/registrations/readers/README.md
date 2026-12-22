# Fixtures of the readers of the last phase (06.6)

`express/` and `next/` are scanned by `TestRegistrationCapture` into
`../capture/express/findings.json` and `../capture/next/findings.json`. Their rows carry the
placements and the row of the site kind `reader` that `scan/internal/langjs/registrations_readers.go`
passes on from the existing Express and Next.js readers. `TestSharedCodeRegistrations` and the
Agent's reader test read both captures and mutate them.
