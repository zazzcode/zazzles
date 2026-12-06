# Phase timing

Record real timestamps with timezone offsets and link the evidence for each milestone.
Start the overall clock at the declared intake event. Start a wave's clock when its work begins.
Use `pending` for an unreached milestone. Times are observed times. A check that runs before
freezing records its result, and nothing is timestamped after the freeze.

| Wave | Start | First reviewable item | First verified fix | First draft | Phase disposition or closeout | Verified clearance | Executing and known waits | Remaining paths and advisory associations |
| --- | --- | --- | --- | --- | --- | --- | --- | --- |
| Overall objective | | | | | | | | |
| Compatible upgrades | | | | | | | | |
| Parent, runtime or service migrations | | | | | | | | |
| Replacements and refactors | | | | | | | | |

Record verification and publication timestamps from their actual results. Track active execution
and known time awaiting owner decisions, environment recovery or prerequisites separately.
Record the time spent resolving the candidate, installing dependencies, and running focused
behavior checks and broader suites when it affects the choice of a faster verification flow. Report
overlapping intervals as overlap when comparing clocks. Keep a disposition or partial closeout
milestone separate from verified clearance. For an all-findings objective, the overall clearance
clock ends when comparable audits verify that the required paths and advisory associations cleared
and no new findings were introduced. Count package-version records, installed paths, advisories
and CVE aliases in their respective units.
