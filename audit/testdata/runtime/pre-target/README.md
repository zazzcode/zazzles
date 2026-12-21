# Runtime bundles captured before adaptive targeting

The Node.js and Python bundles are exact copies of the corresponding Agent intake
fixtures at the parent commit that preceded adaptive targeting. They preserve the
original findings, companion and saved inputs for validation and offline replay.

The two captures in `expired/` use the same parent build and pinned schedule at
2034-01-01 UTC. At that instant every listed line is end-of-life. They record the
original empty recommendation while the current evaluator records why it has no target.

Their `digest.md` files follow the current Markdown wording, with `raw/run.json` recording the
new digest SHA-256, so a plain replay still compares byte for byte.
