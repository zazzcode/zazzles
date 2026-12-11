# Offline npm batch checkpoint

From the repository root, run this against built host binaries and the locally
provisioned linux/arm64 image `zazzles-framework11-node:frozen-fixture`.

```sh
python3 agent/testdata/native-candidate/batch/replay.py \
  /absolute/path/to/audit /absolute/path/to/native-candidate /absolute/path/to/new-output
```

The driver uses genuine npm against the inherited synthetic registry on loopback
inside Docker with networking disabled. The full Audit start imports the actual
npm all-scope and production reports through the saved-output adapter and exports
a pinned advisory snapshot using the same Audit binary used for local matching.
The in-range lock refresh clears the alpha advisory while holding the unrelated
development advisory. Fast checks inspect npm's lock inventory. Full checks also
install the exact lock in disposable scratch and verify installed versions.

The verifier checks the retained postimage against a separate direct npm
resolution, checks its receipt and residual plan, then reapplies only that
postimage to a fresh copy. It compares the independently audited copy using
the public whole-workspace gate and saves the decision stream as
`independent-gate.jsonl` in the output directory.

A second run omits the approved image setting and verifies that the controller
retains both baseline findings without offering a checkpoint.
