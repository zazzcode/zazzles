# Bearer CLI cheat sheet (local comparison runs)

How to build and run the open-source Bearer CLI on a sample. The commands are those of the
[2026-12-22 runs](scanner-runs-20261222.md). See also the [Semgrep CE](semgrep-ce-cheat-sheet.md) and
[OpenGrep](opengrep-cheat-sheet.md) sheets, and [Bearer's documentation](https://docs.bearer.com/).

Samples are read-only: keep all output under `_test-findings`
([reference policy](../../docs/samples/reference-policy.md)).

## Build

```bash
T="$HOME/Dev/zazzcode/zazzles/_test-findings"
mkdir -p "$T/bin"
cd "$HOME/Dev/scanners/bearer"
CGO_ENABLED=1 go build -mod=readonly -o "$T/bin/bearer" ./cmd/bearer
git rev-parse HEAD
```

A source build reports version `dev`, so record the commit.

## Pin the rules

By default Bearer downloads its rules. For a repeatable run, clone them once and record the commit:

```bash
RULES="$T/bearer-rules/$(date +%Y%m%d)"
git clone https://github.com/Bearer/bearer-rules "$RULES"
git -C "$RULES" rev-parse HEAD
mkdir -p "$T/bearer-rules/empty"
touch "$T/bearer-rules/empty/bearer.yml" "$T/bearer-rules/empty/bearer.ignore"
```

### Rules with more frameworks

The official rules do not know the input of Flask, FastAPI or Next.js. The comparison used a copy with
[rules added for them](scanner-test-configuration.md#bearer). It is in `$T/bearer-rules/20261222-extended`, not in this
repository. To use it, check it and point `RULES` at it:

```bash
RULES="$T/bearer-rules/20261222-extended"
(cd "$RULES" && shasum -a 256 -c SHA256SUMS --quiet)
```

`CHANGES.md` in that folder lists each change and its limits.

## Scan

```bash
APP=juice-shop
TARGET="$HOME/Dev/$APP"
OUT="$T/$APP/bearer-$(date +%Y%m%d)-1"
mkdir -p "$OUT/tmp" "$OUT/home"
env -i PATH=/usr/bin:/bin TMPDIR="$OUT/tmp" HOME="$OUT/home" "$T/bin/bearer" scan \
  --scanner sast --report security --format json --output "$OUT/results.json" \
  --disable-default-rules --external-rule-dir "$RULES/rules" \
  --config-file "$T/bearer-rules/empty/bearer.yml" --ignore-file "$T/bearer-rules/empty/bearer.ignore" \
  --skip-test=false --skip-git-ignore --ignore-git --force --parallel 4 \
  --disable-version-check --disable-domain-resolution=true --hide-progress-bar --no-color \
  --skip-path "node_modules,vendor,.github,dist,build,var,.next,test-results,*.min.js,frontend/src/assets/private/three.js" \
  "$TARGET"
git -C "$TARGET" rev-parse HEAD > "$OUT/target-revision.txt"
git -C "$TARGET" status --porcelain --ignored   # must print nothing
```

For SARIF, run it again with `--format sarif --output "$OUT/results.sarif"`.

| Option | Why |
|---|---|
| `--skip-test=false` | Test files are skipped by default |
| `--skip-git-ignore` | Tracked files that match `.gitignore` are skipped by default |
| `--ignore-git` | Without it, paths that contain `..` are dropped, such as Next.js `[...path]` routes. It is not in `--help`. It reads the disk, so use it on a clean checkout |
| `--force` | Ignores the cache |

## Read the results

```bash
jq '[.[] | length] | add' "$OUT/results.json"
jq -r 'to_entries[] | .key as $s | .value[] | [$s, .id, .filename, .line_number] | @tsv' "$OUT/results.json"
grep -h '"type":"error"' "$OUT"/tmp/bearer*-completed.jsonl
```

- **Exit status 1 means findings**, not failure. Pass `--exit-code 0` in a script.
- **Always run the last command.** A file that fails is missing from the report, the exit status and stderr. On
  Python, a file can fail with `query returned more than one result`.
- `javascript_lang_logger_leak` and `javascript_lang_hardcoded_secret` can be most of the results on a JavaScript
  application. Read counts by rule.

## Limits

- The official Python rules cover Django, not Flask or FastAPI, and there are no official Next.js or Prisma rules.
- The added rules cover input and SQL calls. They add no rules for Flask templates, redirects or `send_file`.
- Twig, HTML, Pug and Handlebars files are not analyzed.
- Upstream reserves cross-file analysis for Bearer Pro.
