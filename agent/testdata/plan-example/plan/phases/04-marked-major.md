# Phase 04: Major: marked

## Goal

`marked` moves from 4.3.0 to 14.1.0 and the two call sites are adapted, which clears two copies.

## Depends on

Phase 00.

## Audit rows and copies

| Row or group | Copies | Class | Cleared here or open |
| --- | ---: | --- | --- |
| `dep:package.json:marked` (#5) | 2 | `major` | cleared |

## Steps

### Step 1: Check the preconditions

Working directory: `.`

```text
git rev-parse --abbrev-ref HEAD
git status --short
git log -1 --format=%h
```

Expected result: `zazzles/2026-12-09-1`, no output, and `5f2a9b0`. Expected results assume phases 00 to 03 applied. This step changes nothing.
Evidence: planner check, [dry run](../../evidence/dry-run/dry-run-04.txt).

### Step 2: Move marked

Working directory: `.`

```text
npm install marked@14.1.0
```

Expected result: `package.json` declares `"marked": "^14.1.0"`; the lockfile holds `marked` 14.1.0.
Evidence: digest row 5 (flags `code-change`; crosses lines 5 to 14); [dry run](../../evidence/dry-run/dry-run-04.txt).

### Step 3: Adapt the import in `lib/render.js`

Working directory: `.`

```text
file: lib/render.js
before: const marked = require('marked');
after:  const { marked } = require('marked');
before: return marked(source);
after:  return marked.parse(source);
```

Expected result: `node -e "require('./lib/render')"` exits 0.
Evidence: usage `where` `lib/render.js:3` in the record; planner check in [dry run](../../evidence/dry-run/dry-run-04.txt).

### Step 4: Adapt the call in `routes/preview.js`

Working directory: `.`

```text
file: routes/preview.js
before: const marked = require('marked');
after:  const { marked } = require('marked');
before: res.send(marked(req.body.text));
after:  res.send(marked.parse(req.body.text));
```

Expected result: `node -e "require('./routes/preview')"` exits 0.
Evidence: usage `where` `routes/preview.js:5` in the record; planner check in [dry run](../../evidence/dry-run/dry-run-04.txt).

### Step 5: Commit the phase's files

Working directory: `.`

```text
git add package.json package-lock.json lib/render.js routes/preview.js
git commit -m "Move marked to 14.1.0 and adapt its two call sites"
git log -1 --format=%s
```

Expected result: the last command prints `Move marked to 14.1.0 and adapt its two call sites`.
Evidence: planner check, [dry run](../../evidence/dry-run/dry-run-04.txt).

## Verify

Dry run: passed, see [output](../../evidence/dry-run/dry-run-04.txt).

| Check | Command | Expected result |
| --- | --- | --- |
| Version | `npm ls marked` | one entry, 14.1.0 |
| Build | `npm run build` | exit 0 |
| Unit tests | `npm test` | same as baseline: 148 passing |
| Render test | `npm test -- --grep "render markdown"` | 6 passing |
| Key present | `test -n "$NVD_API_KEY" && echo set` | `set` |
| Audit run | `audit run --target . --scope all --package-freshness --remediation-facts --no-input --out .zazzles/ephemeral/2026-12-09-1/audit-04-attempt-1` | exit 0 |
| Audit of this commit | `grep -v -e ' · generated ' -e '^- Scope ' -e '^- Limits' .zazzles/ephemeral/2026-12-09-1/audit-04-attempt-1/digest.md > .zazzles/ephemeral/2026-12-09-1/audit-04-attempt-1/compare.txt && diff .zazzles/ephemeral/2026-12-09-1/audit-04-attempt-1/compare.txt .zazzles/runs/2026-12-09-1/evidence/dry-run/digest-04.md` | no output |

Audit result after this phase: rows cleared #5; copies open 3.

## If a step fails

Step 1 changes nothing: a mismatch means stop and report, never Undo. If step 2 or a Verify check fails, stop and report. Do not edit other files; a refactor beyond the
four edits above is a plan change. The checkout has changed from the first changing step on; if Verify fails after the commit, run Undo, then stop and report.

## Undo

Check that the changes are the phase's own before the destructive command:

```text
git status --short
git diff --name-only HEAD~1 HEAD
```

Expected result: no output, then exactly `package.json`, `package-lock.json`, `lib/render.js`, `routes/preview.js`, one per line; otherwise stop and report. Then:

```text
git reset --hard HEAD~1
if git rev-parse -q --verify refs/tags/zazzles/2026-12-09-1/04 >/dev/null; then git tag -d zazzles/2026-12-09-1/04; fi
git log -1 --format=%h
```

Expected result: the last command prints `5f2a9b0`, the previous phase's commit.

## Checkpoint

Tag: `zazzles/2026-12-09-1/04`. Pull request branch `zazzles/2026-12-09-1-04-marked-major`, base `main`; expectations: the alone-run, `evidence/dry-run/alone-04/`. The saved description states: the four edits, the Verify results and 3
copies open.
