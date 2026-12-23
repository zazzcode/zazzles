# OpenGrep cheat sheet (local comparison runs)

How to install and run OpenGrep on a sample. OpenGrep is a fork of Semgrep CE that reads the same rules and adds free
cross-function and cross-file taint analysis. The commands are those of the
[2026-12-22 runs](scanner-runs-20261222.md). See also the [Semgrep CE](semgrep-ce-cheat-sheet.md) and
[Bearer](bearer-cheat-sheet.md) sheets, and the [OpenGrep wiki](https://github.com/opengrep/opengrep/wiki).

Samples are read-only: keep all output under `_test-findings`
([reference policy](../../docs/samples/reference-policy.md)).

## Install

Download the release binary and check its hash. This edits no shell profile.

```bash
T="$HOME/Dev/zazzcode/zazzles/_test-findings"
mkdir -p "$T/bin" && cd "$T/bin"
curl -fsSL -o opengrep https://github.com/opengrep/opengrep/releases/download/v2.2.0/opengrep_osx_arm64
echo "d7883ca87e3f6370cf3c86719ac478c688bbc91a6a959b52ed513b4e55f26618  opengrep" | shasum -a 256 -c && chmod +x opengrep
./opengrep --version
```

The hash is for v2.2.0 on Apple silicon. For another version, take the digest from the GitHub release. `install.sh`
only warns when `cosign` is missing.

## Choose the rules

Use a Semgrep rule snapshot, not [OpenGrep's own rules](https://github.com/opengrep/opengrep-rules): those were last changed
on 2025-01-26 and [scored lower](scanner-test-configuration.md#opengrep).

| Rules | Use |
|---|---|
| The [28 Semgrep packs](semgrep-ce-cheat-sheet.md#snapshot-rules-once) | The same rules in both tools show what the engine changes |
| The [wide set](scanner-test-configuration.md#the-wide-rule-set) | More rules, with cross-file analysis turned on in every taint rule |

**Cross-file analysis is set in each rule.** `--enable-interfile` does nothing for a rule without `interfile: true` or
`taint_interfile: true` under `options`. A rule must not have both: OpenGrep then rejects it. Rule files must end in `.yaml` or `.yml`.

## Scan

Run from `_test-findings` with a relative `--config`, because rule IDs include that path.

```bash
cd "$T"
APP=juice-shop
TARGET="$HOME/Dev/$APP"
OUT="$APP/opengrep-$(date +%Y%m%d)-1"
mkdir -p "$OUT"
bin/opengrep scan --config semgrep-rules/20261222-wide-interfile \
  --taint-intrafile --enable-interfile --dataflow-traces --timeout 30 --jobs 4 --max-target-bytes 0 \
  --x-ignore-semgrepignore-files \
  --exclude node_modules --exclude vendor --exclude .github --exclude dist --exclude build --exclude var \
  --exclude .next --exclude test-results --exclude '*.min.js' --exclude frontend/src/assets/private/three.js \
  --verbose --no-force-color \
  --json-output="$OUT/results.json" --sarif-output="$OUT/results.sarif" --text-output="$OUT/results.txt" \
  "$TARGET"
git -C "$TARGET" rev-parse HEAD > "$OUT/target-revision.txt"
git -C "$TARGET" status --porcelain --ignored   # must print nothing
```

| Option | Why |
|---|---|
| `--taint-intrafile` | Follows values between functions of one file, for every taint rule |
| `--enable-interfile` | Follows values between files, only for rules with `interfile: true` or `taint_interfile: true` |
| `--x-ignore-semgrepignore-files` | Test directories are skipped by default. This option is internal, so check it after an upgrade |

There is no `--metrics` option. Do not use `--config auto`: it sends the project URL to the Semgrep registry.

## Read the results

The JSON has Semgrep's format, so the [Semgrep commands](semgrep-ce-cheat-sheet.md#reading-results) work.

- **Exit status 0 does not mean full coverage.** Read `.errors` in the JSON.
- `--enable-interfile` skips its rules on files that the project's `tsconfig.json` excludes, so it can lose results.
  Compare with a run without it.
- In the 28 packs, no Python or PHP rule asks for cross-file analysis.
