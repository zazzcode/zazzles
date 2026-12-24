# Asking about an operation when tracing stops

Offline research for #605 on the scan-astra-research branch. The scope is the seven
operation families and registration evidence measured by TestWrittenWays.

* Preserve traced claims and all original warnings. Collect a candidate only with
  source evidence of a possible request input, a variable operand and an operation.
  Do not infer reach from the name of a route or the shape of HTML.
* When the trace is incomplete, show the relevant source. Ask one closed question
  about the actual operation and the input's effect. A negative or uncertain answer
  cannot establish protection. Keep decisions that lack the necessary source blocked.
* Record handovers as source locations. Do not infer affected routes.
* Keep the supplied programs and test unchanged. Compare both generated lists to
  20283d752. Accept zero gaps, at most 90 harmless requests, none for fixed text.
  Compare against the independently written examples and run gofmt, go vet and
  go test for the scanner. Record unsuccessful experiments in the local research log.

Model accuracy, cost on applications and unseen programs still need independent
evaluation before release. No paid calls, merge or release in this experiment.
