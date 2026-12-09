# Phase 04: Major: marked

## Goal

`marked` moves from 4.3.0 to 14.1.0 and the two call sites are adapted, which clears two copies.

## Depends on

Phase 03.

## Audit rows and copies

| Row or group | Copies | Class | Cleared here or open |
| --- | ---: | --- | --- |
| `dep:package.json:marked` (#5) | 2 | `major` | cleared |

## Steps

### Step 1: Move marked

Working directory: `.`

```text
npm install marked@14.1.0
```

Expected result: `package.json` declares `"marked": "^14.1.0"`; the lockfile holds `marked` 14.1.0.
Evidence: digest row 5 (flags `code-change`; crosses lines 5 to 14); [dry run](../../evidence/dry-run/dry-run-04.txt).

### Step 2: Adapt the import in `lib/render.js`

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

### Step 3: Adapt the call in `routes/preview.js`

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

## Verify

Dry run: passed, see [output](../../evidence/dry-run/dry-run-04.txt).

| Check | Command | Expected result |
| --- | --- | --- |
| Version | `npm ls marked` | one entry, 14.1.0 |
| Build | `npm run build` | exit 0 |
| Unit tests | `npm test` | same as baseline: 148 passing |
| Render test | `npm test -- --grep "render markdown"` | 6 passing |

Audit result after this phase: rows cleared #5; copies open 3.

## If a step fails

If step 1 or a Verify check fails, stop and report. Do not edit other files; a refactor beyond the
four edits above is a plan change.

## Undo

Run after the phase commit; before it, `git checkout -- .` does the same. Either leaves the previous phase commit in place.

```text
git reset --hard HEAD~1
```

## Checkpoint

Branch: `zazzles/2026-12-09-1`. Commit message: Move marked to 14.1.0 and adapt its two call sites.
The pull request or saved checkpoint description states: the four edits, the Verify results and 3
copies open.
