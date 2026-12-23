# Semgrep CE cheat sheet (local comparison runs)

Semgrep Community Edition (CE) is a local comparison scanner, alongside
[Bearer](bearer-cheat-sheet.md) and [OpenGrep](opengrep-cheat-sheet.md). Use it to compare Zazzles results on
the same pinned sample apps. Official docs:
[Semgrep CE quickstart](https://docs.semgrep.dev/getting-started/quickstart-ce) ·
[CLI reference](https://semgrep.dev/docs/cli-reference) ·
[rule registry](https://semgrep.dev/explore).

Locally installed with Homebrew at `/opt/homebrew/bin/semgrep` (1.183.0 when this sheet was written).
Check before each comparison and record the version with the results:

```bash
semgrep --version
```

## Ground rules

- Sample apps are **read-only scan targets** (see the [sample reference policy](../../docs/samples/reference-policy.md)).
  Do not create `.semgrepignore`, rule files or output inside a target checkout; pass exclusions on
  the command line and write output under `_test-findings`.
- Always pass `--metrics=off`. With the default `auto`, Semgrep sends usage metrics whenever rules come
  from the Semgrep server. `--config auto` needs metrics and is not used for comparisons.
- Registry packs (`p/...`) are downloaded from semgrep.dev at run time and change over time. For a
  reproducible comparison, snapshot the pack to a YAML file first and scan with that file.
- Registry rules are covered by the Semgrep Rules License; the CE engine is LGPL-2.1. Use them to run
  comparisons; do not copy registry rules into Zazzles' source or detection logic.
- Results report absolute target paths. Make them target-relative before committing a curated copy.
- Do not use `semgrep login`, `semgrep ci` or `--pro`; those are the AppSec Platform and Pro Engine,
  not CE.

## Layout

```text
<DEV_ROOT>/zazzcode/zazzles/_test-findings/
  semgrep-rules/<YYYYMMDD>/          shared rule snapshot: *.yaml, SHA256SUMS, SEMGREP_VERSION
  <app>/semgrep-<YYYYMMDD>-<n>/      results.json, results.sarif, results.txt, target-revision.txt
```

Curated baselines are copied into `docs/samples/<app>/semgrep/<YYYYMMDD>-baseline-<n>/` with a
`metadata.json`; the current one is described in the
[Semgrep results](semgrep-results.md).

## Snapshot rules once

```bash
cd "$HOME/Dev/zazzcode/zazzles/_test-findings"
RULES="semgrep-rules/$(date +%Y%m%d)"
mkdir -p "$RULES"
for pack in default security-audit owasp-top-ten cwe-top-25 secrets xss sql-injection command-injection \
  javascript typescript nodejs expressjs react nodejsscan php phpcs-security-audit \
  python flask fastapi django bandit jwt docker dockerfile nginx insecure-transport trailofbits r2c-security-audit; do
  curl -fsSL "https://semgrep.dev/c/p/$pack" -o "$RULES/$pack.yaml"
done
shasum -a 256 "$RULES"/*.yaml > "$RULES/SHA256SUMS"
semgrep --version > "$RULES/SEMGREP_VERSION"
semgrep scan --metrics=off --validate --config "$RULES"
```

Some packs arrive as JSON; Semgrep reads them as YAML. The 2026-12-22 snapshot of these 28 packs
holds 1,460 unique rules. `p/nextjs` is empty; `p/symfony`, `p/jinja` and `p/sqlalchemy` do not exist.

### The wider rule set

The published comparison uses 1,592 community rules instead of these packs: Semgrep's whole public registry, filtered by
language and purpose, and four other collections. [build-wide-rules.py](build-wide-rules.py) builds it, and the
[test configuration](scanner-test-configuration.md#the-wide-rule-set) lists the sources.

## Scan an app

Run from the `_test-findings` root with a relative `--config`. Semgrep prefixes local rule IDs with the
config path, so this keeps the prefix neutral (`semgrep-rules.<date>.`) instead of a home-directory path.

```bash
cd "$HOME/Dev/zazzcode/zazzles/_test-findings"
APP=nodejs-goof                       # or juice-shop, vulnerable-typescript-app
OUT="$APP/semgrep-$(date +%Y%m%d)-1"
mkdir -p "$OUT"
semgrep scan --metrics=off --oss-only --disable-version-check --config "$RULES" \
  --x-ignore-semgrepignore-files --timeout-threshold 0 --max-target-bytes 0 \
  --exclude node_modules --exclude .github --exclude exploits --exclude dist --exclude build \
  --exclude '*.min.js' --exclude 'public/js/bundle.js' --exclude 'frontend/src/assets/private/three.js' \
  --timeout 30 --dataflow-traces \
  --json-output "$OUT/results.json" \
  --sarif-output "$OUT/results.sarif" \
  --text-output "$OUT/results.txt" \
  "$HOME/Dev/$APP"
git -C "$HOME/Dev/$APP" rev-parse HEAD > "$OUT/target-revision.txt"
git -C "$HOME/Dev/$APP" status --porcelain --ignored   # must print nothing
```

Yes, Semgrep writes SARIF 2.1.0 (`--sarif-output`). It embeds every rule definition, so expect about
1 MB even for a few results. The exclusions match the Zazzles source scope, so file sets are comparable.

**Test directories are skipped by default.** `--x-ignore-semgrepignore-files` turns that off without writing a
`.semgrepignore` in the sample. It is an internal option, so check it after an upgrade. Without it, 51 of the 184
Juice Shop results of 2026-12-22 would be missing. Runs before that date did not use it.

**Exit status 0 does not mean full coverage.** Always read `.errors`. Taint traces appear only in the text output.

## Useful options

| Need | Option |
|---|---|
| One pack directly (not reproducible) | `--config p/xss` |
| Local rule file or directory | `--config path/to/rules.yaml` (repeatable) |
| Only some files | `--include 'routes/**' --include 'views/**'` |
| Skip a noisy rule | `--exclude-rule <rule-id>` |
| Severity filter | `--severity ERROR` (repeatable: `INFO`, `WARNING`, `ERROR`) |
| Show taint paths in output | `--dataflow-traces` |
| Exit 1 when findings exist | `--error` |
| Larger files / slow rules | `--max-target-bytes 0`, `--timeout 30` |
| Per-rule timing | `--time` |
| Validate or test custom rules | `semgrep scan --validate --config rules.yaml`; `semgrep --test rules/` |

## Reading results

```bash
jq '.results | length' "$OUT/results.json"
jq -r '.results[] | [.check_id, .path, .start.line, .extra.severity] | @tsv' "$OUT/results.json"
jq -r '.results[] | select(.check_id | test("xss"; "i")) | "\(.path):\(.start.line) \(.check_id)"' "$OUT/results.json"
jq '.errors' "$OUT/results.json"     # parse errors and timeouts reduce coverage
```

## Comparing with Zazzles

- Compare against each app's independent answer key (for example the
  [Goof XSS key](../../docs/samples/nodejs-goof/xss-answer-key.md)), case by case. Raw finding counts are
  not accuracy.
- CE taint analysis is intraprocedural and single-file; cross-file and interprocedural tracking require
  Semgrep Pro. Expect stored, cross-tier and helper-mediated flows to be absent or only matched as patterns.
  Record that as a capability difference, not a Zazzles win on its own.
- Keep comparator outputs out of Zazzles' detection inputs and model bundles.
- Save curated comparison summaries in `.zazz/evaluation/`, next to the
  [Bearer results](bearer-results.md); keep raw outputs in `_test-findings`.
