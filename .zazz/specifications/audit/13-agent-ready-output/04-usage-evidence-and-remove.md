# Audit 13.04 — Usage evidence and the remove class

**Drafted:** 2026-12-07; revised 2026-12-08 after independent review. **State:** draft for owner
review. **Branch:** `audit-13-04-usage`, on `audit-13-03-digest`. **Size:** medium.
**Evaluator change:** none.

## 0. Capability

Each declared direct dependency in the digest says whether project files reference it, and
where, at one of three levels: `referenced`, `not-found` or `inconclusive`. A dependency at
`not-found` is recommended for removal, with the copies its removal clears.

This is the highest-risk item of the initiative, because the owner made removal of an unused
dependency automatic. The design therefore errs toward `inconclusive`: the audit emits
`remove-unused` only when every reference category was scanned and none matched, and the removal
is still verified twice outside the audit, by the framework's own usage pass and by the build and
tests of the removal work item.

## 1. Required reading

- [Initiative plan and contract](README.md), sections 4 to 7 and 11.
- [Specification 03](03-per-dependency-digest.md), builder rules, order and class ladder.
- `docs/audit/rules.md`, the statement that Audit does not assess source-code reachability.
- The framework's `guides/usage-inventory.md` under
  `agent/assets/skills/zazzles-dependency-remediation/`, for the planner-side pass this does not
  replace.
- Code to trace: `audit/internal/run/detect.go` (project discovery and its skip list
  `skippedDirs`);
  `packageEntry` in `audit/internal/parse/npm/lockfile.go`, which today parses neither `bin` nor
  `hasInstallScript`; `audit/internal/parse/pnpm` (pnpm lock entries carry `hasBin: true` and no
  bin names); `captureCopyDeclarations` in `audit/cli/copy_evidence.go` (how a file is captured
  into `raw/`); `audit/internal/digest/build.go` from 03.

**Evidence.** In the NodeGoat prototype plan, removing declared dependencies that nothing
references cleared 118 of 189 affected copies. Audit planned a major upgrade with a refactor
specification for a dependency whose only `require` line is commented out. `scope` records the
manifest section, not use. Planners in all three trials derived every usage fact by reading
source. The saved vuln-nextjs lockfile has 23 `hasBin` entries and no bin names.

## 2. Invariants

- The signal is a hint about references to a declared dependency. It says nothing about whether
  vulnerable code is reached, and every output labels it `confidence: hint`.
- `not-found` means: every reference category in section 3 was scanned for this dependency, the
  scan was complete, no category matched and no guard applied. Anything less is `inconclusive`.
- The audit emits `remove-unused` only at `not-found`. At `inconclusive` the row keeps the class
  the ladder gives it without rule 1 and carries the usage note. A `remove-unused` record also
  carries that class as `fallback`, so a planner whose own pass finds a reference has the route.
- The scan reads files inside the repository, never outside it, follows no symlink out of it,
  executes nothing and contacts nothing.
- The scan result is captured into `raw/` so replay reproduces the digest without the target.
- No file content is stored: only `path:line` locations, category names and counts.

## 3. Scope

| Path | New or modified | Reason |
| --- | --- | --- |
| `audit/internal/usage/scan.go` | New | File walk, limits, surface classification |
| `audit/internal/run/detect.go` | Unchanged | The usage walk has its own skip rule (see the rules added after review) |
| `audit/internal/usage/javascript.go` | New | Reference categories for npm and pnpm projects |
| `audit/internal/usage/guards.go` | New | Guards that make a result inconclusive |
| `audit/internal/usage/types.go` | New | `Result`, `Surface`, `Location` |
| `audit/internal/parse/npm/lockfile.go`, `audit/internal/parse/pnpm` | Modified | Parse `bin` and `hasInstallScript` (npm); `hasBin` and `requiresBuild` (pnpm) |
| `audit/cli/usage_evidence.go` | New | Run the scan, write `raw/projects/<n>/usage.json`, restore on replay |
| `audit/cli/run.go`, `ingest.go`, `manifest.go` | Modified | `--usage-scan` flag; manifest reference and digest for the usage file |
| `audit/internal/digest/build.go`, `markdown.go` | Modified | Fill `usage`; apply ladder rule 1 and write `fallback`; removal reachability; `Used` column |
| `audit/schema/zazzles.audit.usage.v1.schema.json`, the run schema, `zazzles.audit.dependency.v1.schema.json`, and their `docs/audit/schema/` copies | New, modified | The usage file; `usage_evidence` reference; `usage.mentions` on the record (02's schemas reject unknown properties) |
| `docs/audit/rules.md`, `docs/audit/README.md`, `docs/audit/findings-schema.md` | Modified | What the hint is and is not; the flag |
| `audit/testdata/usage/` | New | Small invented project trees |

### Flag

`--usage-scan=auto|off` on `run`. Default `auto`: scan every audited npm and pnpm project.
`off`: `usage.status` is `not-assessed`. `ingest` of supplied tool JSON has no target tree and
records `not-assessed`; `ingest --raw` restores the saved result.

### Files and surfaces

**Scan root.** The workspace root when the project belongs to a workspace, else the project
directory; plus the `ci` surface files at the repository root (`.github/workflows/*` and the
other `ci` patterns below), so a tool a project in a subdirectory uses only from a root
workflow is seen. A dependency declared by one workspace member is matched in the files of
every member, because a sibling may import it.

**Dependencies scanned.** Every declared direct dependency of the project that has a digest
row, keyed by name per project in `usage.json`.

Files considered: every regular file under the scan root that is not under an always-skipped
directory (the skip rule below, plus `--out` and `.zazzles/ephemeral`). No Git index is read: the audit has no index reader, and scanning more
files only errs toward `referenced`. Dependency install directories, the lockfile and `--out`
are never scanned. Limits: 20,000 files, 2 MiB a file, 256 MiB in total. Exceeding the file or
total limit, or skipping any text file over the size limit, makes the scan `complete: false`.

Every considered file is assigned to exactly one surface, first match wins, with one
exception: `package.json` is one file on surface `config`, and its `scripts` object is matched
as `scripts` lines. The last surface exists so that no text file is left unread:

| Surface | Files |
| --- | --- |
| `ci` | `.github/workflows/*`, `.gitlab-ci.yml`, `.circleci/*`, `azure-pipelines.yml`, `Jenkinsfile`, `Procfile`, `Dockerfile*`, `docker-compose*.y*ml`, `compose*.y*ml`, `Makefile`, `*.mk` |
| `scripts` | The `scripts` object of each `package.json` in the project; files under `scripts/` or `bin/` with a shell or JavaScript extension or a shebang |
| `config` | Base names matching `*.config.*`, `*.conf.js`, `*.conf.cjs`, `*.conf.mjs`, `*.conf.ts`, `.*rc`, `.*rc.*`, `Gruntfile.*`, `gulpfile.*`, `tsconfig*.json`, `jsconfig*.json`; every other `*.json`, `*.json5`, `*.yml`, `*.yaml` and `*.toml` file in the project; and the fields of `package.json` other than `scripts` and the dependency sections (`dependencies`, `devDependencies`, `optionalDependencies`, `peerDependencies`, `bundledDependencies`, `bundleDependencies`, `overrides`, `resolutions`, `pnpm`) |
| `code` | Extensions `js`, `cjs`, `mjs`, `jsx`, `ts`, `cts`, `mts`, `tsx`, `vue`, `svelte`, `coffee` |
| `markup` | Extensions `html`, `htm`, `ejs`, `pug`, `jade`, `hbs`, `handlebars`, `mustache`, `njk`, `swig`, `twig`, `css`, `scss`, `sass`, `less`, `styl` |
| `other` | Every remaining file that is valid UTF-8 text, including Markdown and files with no extension |

### Reference categories

A dependency named `N` is checked in every category. `B` is the set of its bin names: from the
npm lock entry's `bin` map; for pnpm, where the lockfile gives none, from the installed
`node_modules/N/package.json` `bin` field when that file exists, read without following links
out of the repository. A match in categories 1 to 6 makes the dependency `referenced` and is
reported with its surface and `path:line`.

| # | Category | Match | Surfaces |
| ---: | --- | --- | --- |
| 1 | `import` | A module specifier equal to `N` or starting with `N/` in `require(...)`, `import ... from`, `import(...)`, `export ... from`, `require.resolve(...)`, a TypeScript `import x = require(...)`, or a `/// <reference types="N" />` directive | `code`, `config`, `scripts` files |
| 2 | `loader` | A string literal equal to `N`, or to `N` minus a conventional prefix the host strips, as an argument of a call whose callee name contains `load`, `plugin`, `preset`, `use` or `register`, or as an element or key under a key named `plugins`, `presets`, `extends`, `reporters`, `transform`, `setupFiles`, `setupFilesAfterEnv`, `preset`, `require`, `loader`, `loaders`, `parser`, `processor`, `environment`, `types` or `typeRoots` | `config`, `code` |
| 3 | `bin` | A command word equal to a member of `B`; or `npx N`, `pnpm exec N`, `pnpm dlx N`, `npm exec N`, `yarn N`, each also with a member of `B` in place of `N` | `scripts`, `ci`, and `run:` or `script:` lines in `config` |
| 4 | `argument` | `N`, or `N/` followed by a subpath, as a whole word delimited by whitespace, `=`, a quote or a comma anywhere on a command line: for example after `--require`, `-r`, `--reporter`, `--loader`, `--import`, `--preset`, `--extension`, `-t`, `--transform`, `--plugin`, `--config`, or bare | `scripts`, `ci`, `config` command lines |
| 5 | `path` | The text `node_modules/N/` or `node_modules/N` followed by a quote; the adjacent string literals `node_modules` and `N` as consecutive arguments of one call; or `~N/` and `~N` followed by a quote | every surface |
| 6 | `config-key` | The key `N` in a `package.json` object other than the dependency sections, or as a top-level key of a `config` file | `config` |
| 7 | `mention` | `N` as a whole word anywhere in a `markup` or `other` file, or in a `config` file outside the forms above; or `N` or a member of `B` as a whole word inside a string literal of a `code` file outside the forms above (for example `execSync("prisma generate")`) | `markup`, `other`, `config`, `code` |

Category 7 never makes a dependency `referenced`; it is too weak to prove use. It makes a
no-match dependency `inconclusive` with guard `mention_only` and reports up to three locations
in `mentions` (`path:line` strings, path order), so the planner knows where to look.

Comments are excluded in categories 1 to 6: in JavaScript-family files, text after `//` to the
end of the line and between `/*` and `*/`, tracked with a small state machine that also tracks
string and template literals; in YAML, shell, Makefile and Dockerfile, text after an unquoted
`#`; in HTML-family markup, text between the comment delimiters. Matching is exact on `N`; a
longer name that merely contains `N` (`N-extra`, `my-N`) is not a match in any category.

### Guards

A dependency with no match in categories 1 to 6 is `inconclusive`, with every applicable guard
code in `usage.guards`, when any of these holds. With none, and a complete scan, it is
`not-found`.

| Code | Condition |
| --- | --- |
| `scan_incomplete` | The scan hit a limit, skipped a text file over the size limit, or could not read a considered file |
| `mention_only` | Category 7 matched |
| `bin_unknown` | `N` has a bin (`hasBin`, or a `bin` entry) and its bin names could not be read |
| `dynamic_load` | Any `code` or `config` file calls `require`, `import()`, `require.resolve`, or a callee whose name contains `load` or `plugin`, with an argument that is not a string literal; or reads a directory and passes entries to such a call. An argument anchored to a file location does not raise it: one that starts with `__dirname`, `__filename`, `import.meta.url` or `import.meta.dirname`; a call to `path.join`, `path.resolve`, `join`, `resolve`, `new URL` or `fileURLToPath` whose first argument is one of those; or a literal, template or concatenation whose first piece is a string starting with `./`, `../` or `/`. An argument whose text contains `node_modules` is never exempt, and variables are not followed. Applies to production and development dependencies alike |
| `peer_provider` | Another installed package declares `N` as a peer dependency, required or optional |
| `convention_loaded` | `N` matches a name pattern that another declared dependency loads by convention, and that host is declared. The table is data in `guards.go`: host, pattern. Initial rows: `load-grunt-tasks`, `matchdep` and `jit-grunt` with `grunt-*` and `@*/grunt-*`; `gulp-load-plugins` with `gulp-*`; `eslint` with `eslint-plugin-*`, `eslint-config-*`, `@*/eslint-plugin*`, `@*/eslint-config*`, `*eslint-parser*`; `@babel/core` and `babel-core` with `@babel/preset-*`, `@babel/plugin-*`, `babel-plugin-*`, `babel-preset-*`; `prettier` with `prettier-plugin-*`, `@*/prettier-plugin-*`; `jest` with `jest-environment-*`, `jest-*`, `ts-jest`, `babel-jest`; `mocha` with `mocha-*`; `karma` with `karma-*`; `postcss` with `postcss-*`; `webpack` with `*-loader`, `*-webpack-plugin`; `rollup` with `rollup-plugin-*`, `@rollup/plugin-*`; `vite` with `vite-plugin-*`, `@vitejs/*`, `sass`, `less`, `terser`; `next` with `typescript`, `sass`, `sharp`, `eslint-config-next`; `stylelint` with `stylelint-*`; `typescript` with `tslib`, `@tsconfig/*`; `nyc` with `@istanbuljs/*`; `express` and `koa` with view-engine names resolved through `app.set("view engine", ...)` when any such call exists |
| `types_package` | `N` starts with `@types/` |
| `has_install_script` | The lock entry for `N` has `hasInstallScript` (npm) or `requiresBuild` (pnpm) |
| `workspace_sibling` | `N` is a workspace member of the same repository, or is referenced by a sibling member's manifest |
| `opaque_declaration` | The declaration is a git, URL or path source |
| `category_unscanned` | A category could not be evaluated for this project, for example no file of a surface could be decoded |

### Rules added after the pull request review

These refine the surfaces, categories and guards above; where they differ, these hold.

- **Skip rule.** The usage walk has its own skip rule, not the discovery list. It never enters
  `node_modules`, `.git`, `.hg`, `.svn`, `.zazzles`, `--out`, `.venv`, `venv`, `site-packages`,
  `__pycache__`, `.next`, `.nuxt`, `.svelte-kit`, `.turbo`, `.cache`, `.parcel-cache`,
  `coverage`, `.nyc_output`, `.pnpm-store` or `.yarn`, and walks every other directory,
  `build`, `out`, `dist`, `vendor`, `bin`, `target` and `tmp` included. The file and byte
  limits make a large bundle incomplete, not wrong. The discovery skip list is unchanged.
  The files it never reads at any level (lockfiles, Yarn's generated install files, install
  logs) are listed in [the maintenance rules](../../../../docs/audit/reference/rules/maintenance.md).
- **Symlinks.** A symlink whose target lies inside the scan root and outside an always-skipped
  directory is skipped, because its target is walked on its own path. Any other symlink makes
  the scan `complete: false` with limit `symlink`. No link is followed.
- **Comments and single-file components.** An unterminated `/*`, or a `/*` right after a word
  or `>`, is not a comment. In `.vue`, `.svelte` and `.astro` files only `<script>` blocks and
  Astro frontmatter are lexed as code; the rest is markup.
- **Shell and bin names.** Files in shell syntax anywhere (`.sh`, `.bash`, `.zsh`, `.ksh`,
  `.fish`, everything under `.husky/`, extensionless files with a shell `#!`) are on the
  `scripts` surface, every line a command line. A leading `#!` line of any file is a command
  line. On the `config`, `other` and `markup` surfaces a bin name of the dependency in
  command-word position is a mention.
- **Loader strings.** A webpack loader string is split at `!` and `?`, and each piece is
  matched with and without the `-loader` suffix.
- **`dynamic_load` by reference.** The guard also applies when `require`, `require.resolve`, or
  an identifier or member whose last name contains `load` or `plugin` is used as a value: not
  called, declared, a parameter, a property key being defined, an assignment target or an
  import or export binding.
- **Anchored arguments.** The exemption in the guard table holds only when, with adjacent
  literal pieces joined, no literal text contains `node_modules`, and the literal text after
  the anchor and before the first non-literal piece contains a path segment that is not
  empty, `.` or `..`. An argument whose pieces after the anchor are all literal needs only the
  `node_modules` test.
- **Minified files.** A file whose name contains `.min.` or that has a line longer than 5,000
  bytes is minified. The name-based parts of `dynamic_load` (a `load` or `plugin` callee, and
  the by-reference rule for such names) do not apply in it, because minified names carry no
  signal. `require`, `import()`, `require.resolve` and `require` passed as a value still apply.
- **Replay.** A stored `not-found` is trusted only from a complete scan of all seven
  categories with no guards; otherwise it is read as `inconclusive` with `scan_incomplete` or
  `category_unscanned`.
- **Undecodable text.** A file with a scanned text extension that contains a NUL byte is
  decoded as UTF-16 when it starts with a byte-order mark; otherwise it is skipped and sets
  `category_unscanned`. Other files with a NUL byte are binary and ignored.

### Result shape

`raw/projects/<n>/usage.json`, and the `usage` object of each dependency record:

```json
{"schema":"zazzles.audit.usage/v1","complete":true,"files":212,"skipped":0,
 "categories":["import","loader","bin","argument","path","config-key","mention"],
 "dependencies":{"helmet":{"status":"not-found"},
  "express":{"status":"referenced","surfaces":{"code":{"count":5,"files":4,"where":["server.js:3","app/routes/index.js:1","test/e2e/support.js:2"],"categories":["import"]}}},
  "grunt-contrib-watch":{"status":"inconclusive","guards":["convention_loaded"]},
  "prisma":{"status":"inconclusive","guards":["mention_only"],"mentions":["README.md:12"]}}}
```

`status` is `referenced`, `not-found`, `inconclusive` or `not-assessed`. `categories` at the top
lists the categories the scan evaluated; a dependency is `not-found` only when all seven are
listed. `where` holds at most three `path:line` strings per surface, in path order; `count` is
the total number of matches and `files` the number of distinct files matched, which is what a
planner sizes a refactor from; `categories` names what matched. The list is not lengthened: the
planner has the checkout and runs its own search for the full set. In the dependency record,
03's cap applies: `where` keeps 3 strings for the first surface in the `Used` order and 1 for
each further surface. `mentions` holds at most three `path:line` strings of category 7
matches and is written only with guard `mention_only`.

### Digest changes

- `Used` column: the first surface with a match in the order `code`, `script`, `ci`, `config`,
  `markup`, `other`; `no` for `not-found`; `?` for `inconclusive`; `n/a` for `not-assessed`.
  The record surface key for scripts is `scripts`; the column word is `script`.
- Class ladder rule 1 applies only at `not-found`: the row gets `remove-unused`, no target,
  `basis: usage`, and the tool's remove command.
- A `remove-unused` record carries `fallback`, an action object (`class`, `target`, `change`,
  `commands`, `command_reason`) holding what the ladder gives without rule 1, so a planner whose
  own usage pass finds a reference has the route without a re-audit. `fallback` affects no
  count and no order.
- At `inconclusive` the row keeps its other class, and its record carries `usage.guards` and the
  note code `usage_inconclusive`. The Commands and notes entry names the guards.
- `standalone_clears` and `clears` of a removal: an affected copy is cleared when every one of
  its `paths[]` starts at a removed declaration (for `standalone_clears`, at this declaration
  alone). A copy whose paths were cut by the route budget (`route_limit` in the project's
  reasons) is not counted as cleared.
- Removal rows come second in the canonical order, so later rows claim only what removals leave.
- A `referenced` dependency whose only matches are in `ci` or `scripts` gets the note code
  `referenced_by_tooling_only`.
- Run conditions gain `Usage scan: complete, n files, 7 categories` or `incomplete: <limit>`.

### What still verifies a removal

The audit's `remove-unused` is a recommendation with `basis: usage`. Two checks outside the
audit stand between it and a merged removal, and this specification relies on both:

1. The framework's planner runs its own usage pass and confirms or reclassifies the row.
2. The removal work item runs the project's build and tests after the uninstall command.

## 4. Out of scope

- Reachability of vulnerable functions; call graphs; type-aware resolution.
- Scanners for Python and PHP. The package, result shape, statuses and guard codes are neutral;
  `javascript.go` is the only language file. Those ecosystems report `not-assessed`.
- Removing anything. Audit reads.
- Declared dependencies with no affected copy beneath them. They have no digest row.

## 5. Decisions

1. **In the audit, not only in the planner.** Without it the digest cannot say what a removal
   clears, and the position and counts of every later row depend on that.
2. **Three levels, and removal only at the strictest.** A false `not-found` breaks a build in an
   unattended run; a false `inconclusive` costs the planner one look.
3. **A catch-all surface and a weak `mention` category.** A name that appears anywhere in a text
   file the scanner does not understand blocks `not-found`.
4. **`dynamic_load` applies to development dependencies too.** Task runners load plugins by
   computed path. The earlier draft limited it to production dependencies; the review showed
   that leaves the commonest false negative open.
5. **Lexical matching with comment removal, no parser.** `audit/` uses the standard library
   only, and specifiers are string literals in the cases that matter.
6. **The discovery skip list, no Git index.** Files are taken by walking the tree with the
   skip list the discovery walk already uses. The audit has no Git index reader, and scanning
   untracked files only errs toward `referenced`, the safe direction. Rejected: writing an
   index reader for this specification.
7. **Guards stay conservative; their yield is measured.** AC12 and AC13 record `not-found`
   counts and each guard per application. Narrowing a guard is an owner decision made from that
   table, not an implementer's.

## 6. Acceptance criteria

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | Each of categories 1 to 6 is found on its surfaces and reported with the right surface, category and `path:line`; a name that merely contains `N` does not match. | `TestUsageCategories` in `audit/internal/usage` (table over files in `audit/testdata/usage/categories/`) |
| AC2 | A reference only inside a line comment, a block comment, an HTML comment, or a commented YAML or shell line is not a match in categories 1 to 6; the same text inside a string or template literal that is a real specifier is. | `TestUsageIgnoresComments` (table) |
| AC3 | Each guard turns a no-match dependency `inconclusive` with its code (one row per guard); without any guard, with a complete scan and all seven categories evaluated, it is `not-found`. Each referenced surface reports `count` and `files`, with `files` at most `count`. | `TestUsageGuards` |
| AC4 | The review's false-negative forms are each `referenced` or `inconclusive`, never `not-found`: a pnpm tool with `hasBin`, no readable bin names and no other reference (`bin_unknown`); a name after `--require`, `-r`, `--reporter` or `--preset` in a script (`argument`); a `<script src>` or stylesheet `@import` naming `node_modules/N/` (`path`); a name in an unlisted JSON config or a `*.conf.js` (`loader`, `config-key` or `mention_only`); `path.join(__dirname, "node_modules", "N")` (`path`); a Gruntfile that loads tasks from a computed list (`dynamic_load`) for a development dependency; a plugin loaded by name convention (`convention_loaded`), including `sharp` under `next` and `terser` under `vite`; a tool used only from a repository-root workflow file by a project in a subdirectory (`bin` or `argument`); a dependency declared in one workspace member and imported only from a sibling member (`import`); a tool named only in a `code` string literal such as `execSync("prisma generate")` (`mention_only`, with the location in `mentions`); a name under `setupFilesAfterEnv` or `preset` in a Jest configuration (`loader`). | `TestUsageNoFalseNotFound` (one row per form) |
| AC5 | Limits: a scan over the file or byte limit is `complete: false` and no dependency is `not-found`; symlinks leaving the repository are not followed; no file under an always-skipped directory, `--out` or `.zazzles/ephemeral` is read; a symlink out of the scan root gives `complete: false`; the scan root is the workspace root for a workspace member and the project directory otherwise, and repository-root `ci` files are read for a project in a subdirectory; `package.json` is read once, its `scripts` object matched as `scripts` lines and its dependency sections never matched. | `TestUsageLimitsAndBoundaries` |
| AC6 | In the digest, a `not-found` dependency is `remove-unused` with the remove command and `basis: usage`; an `inconclusive` one keeps its upgrade class and carries `usage_inconclusive` and its guards; copies reachable only through removed declarations are cleared by the removal row; a copy also reachable from a kept declaration is not; a copy whose paths were cut by `route_limit` is not cleared by a removal; later rows' `clears` exclude what removals claimed; the `remove-unused` record's `fallback` holds the class, target and commands the ladder gives without rule 1 and changes no count; a `referenced` dependency matched only in `ci` or `scripts` carries `referenced_by_tooling_only`; the `Used` column follows the order `code`, `script`, `ci`, `config`, `markup`, `other`; totals balance. | `TestDigestRemoveUnused` in `audit/internal/digest` (golden `audit/testdata/digest/remove-unused/`) |
| AC7 | `raw/projects/<n>/usage.json` validates against its schema, holds no file content, is at most 20 KB for the synthetic tree of AC9, and `ingest --raw` reproduces `digest.md` and `dependencies.jsonl` byte for byte without the target tree; the digest's run conditions carry `Usage scan: complete, n files, 7 categories`, or `Usage scan: incomplete: <limit>` for a scan over a limit. | `TestUsageEvidenceReplay` in `audit/cli` |
| AC8 | `--usage-scan=off` and `ingest` of supplied tool JSON yield `not-assessed`, `n/a` in the column and no `remove-unused` row. | `TestUsageScanOff` |
| AC9 | Bounded work: on the synthetic tree of 2,000 files and 30 declared dependencies, each file is opened once and read once whatever the number of dependencies. | `TestUsageScanReadsEachFileOnce` (counting file-system double); the measured scan time is recorded in the pull request, not asserted |
| AC10 | The scan leaves the target tree byte-identical and opens no network connection. | `TestUsageScanReadOnly` (existing safety-test pattern in `audit/cli/safety_test.go`) |
| AC11 | Removal experiment, fixtures: for each tree under `audit/testdata/usage/removal/` (three invented applications built to contain every form of AC4 plus genuinely unused declarations), removing every `not-found` dependency from the manifest leaves the tree's own check script (a Go test that resolves every reference form the fixture declares) passing; zero breakages. | `TestUsageRemovalBreaksNothing` |
| AC12 | Removal experiment, real applications, owner-run: in disposable copies of the three trial applications (vulnerable-node, vuln-nextjs, NodeGoat), uninstall every `not-found` dependency, then run each application's install, build and tests. Zero breakages are required. Any breakage is recorded with the reference form that was missed, a guard or category is added for it, and this criterion is run again. The record also states, per application, the number of `not-found` rows and each `inconclusive` row with its guards; a run with zero `not-found` rows is reported as "no evidence", not as passed. | Owner-run check recorded in the run log; not automated, because it installs packages from a registry |
| AC13 | Yield, lead-run and offline: the scan runs on local checkouts of the three trial applications (no install, no network), and the run log records per application the `not-found` rows, each `inconclusive` row with its guards, and how each compares with the removal items of that application's prototype plan (found, held by a guard, or not a dependency row). Nothing is asserted beyond a complete scan; the table is the input to any owner decision to narrow a guard. | `TestUsageTrialYield` in `audit/cli`, skipped unless `ZAZZLES_AUDIT_TRIAL_CHECKOUTS` names the checkouts; run by the lead of the implementing session, and the pull request states the result or "not run" |

The saved bundles hold no source tree, so no offline replay target exists for AC12. It is the
evidence the initiative's critique names for this design, and the specification is not done
until it has been run once and its result recorded.

## 7. Verification scenarios

1. A declared dependency whose only import is commented out: `not-found`, removal row.
2. A development tool invoked only from a `package.json` script: `referenced`, `Used` `script`.
3. A task plugin loaded through a convention loader: `inconclusive`, guard `convention_loaded`;
   the row keeps its upgrade class.
4. A dependency used only through a subpath import: `referenced`.
5. A front-end library served from its install directory by a template: `referenced`, `markup`.
6. A repository with 50,000 files outside the skipped directories: `incomplete`, no removal
   rows.

AC13 is the one automated test in this specification that is skipped by default, because the
trial checkouts are not in the repository. AC12 is the one check that is not automated.

## 8. Backward compatibility and migration

- Additive: one new raw file, one new schema, filled `usage` fields, a class no earlier digest
  used. `zazzles.audit/v1` and `zazzles.audit.remediation/v1` are untouched.
- Framework: its planner still runs its own usage pass and confirms `remove-unused` before
  acting; a disagreement is recorded on the framework side. Installed skills ignore the field.
- `docs/audit/rules.md` keeps "does not assess source-code reachability" and adds the hint, its
  three levels and the statement that a removal is verified by build and tests.

## 9. What the implementer must not change

`recommendationEvaluator`; the evaluator and the companion; the meaning of `scope`; the
discovery walk's skip list; the rule that `remove-unused` needs `not-found`; anything under
`agent/` or `scan/` (the scanner here shares no code with Code Scan, by the series rule that
`audit/` imports nothing from `scan/`).

## 10. Implementation rules, sequence and definition of done

Start with AC4 as failing tests, one per form, so the false-negative cases drive the design.
Then categories, comments, guards, limits, capture and replay, then the digest changes and the
fixture removal experiment. Fixtures use invented package names. Run
`go test -count=1 ./audit/...`, `go vet ./audit/...`, `CGO_ENABLED=0 go build ./audit/...` and
the Markdown lint.

- [ ] AC1 to AC11 pass.
- [ ] AC12 has been run by the owner or under the owner's direction, and its result is recorded
      with the `not-found` and guard counts per application.
- [ ] AC13 has been run by the lead of the implementing session, or the pull request says
      "not run"; its yield table is in the run log.
- [ ] `docs/audit/` pages updated in the same pull request.

## 11. Open questions

| Question | Decision owner | Default |
| --- | --- | --- |
| Should the framework auto-apply `remove-unused` before AC12 has passed on the three applications? | Project owner, in the framework initiative | No; until then the framework treats the class as advisory and relies on its own pass. Decided by the owner on 2026-12-08: the gate stays |
| Extend AC12 to ten public repositories, as the review proposed? | Project owner | Three trial applications first; widen if any breakage appears |

## 12. Implementation prompt

Implement the usage scan with its seven reference categories, its guards, the captured evidence
file and the `remove-unused` digest rule from this specification. The scan is read-only, bounded
and offline. Report `not-found` only when every category was evaluated and nothing matched;
otherwise report `inconclusive` with the guards. Build the fixture removal experiment and
prepare the owner-run one.

## 13. Implementation and review change log

- 2026-12-08, owner direction: added `files` per surface as sizing evidence; AC3's fixture rows
  assert it.
- 2026-12-08: revised after independent review. Added reference categories for arguments, path
  strings, markup and a catch-all surface; added guards `bin_unknown`, `mention_only`,
  `category_unscanned`; widened `dynamic_load` to development dependencies; added lockfile parser
  changes to scope; added the removal experiments; moved ahead of `audit query` in the sequence.
- 2026-12-08, third review (independent read and bundle sampling): S32 applied — AC13 lead-run
  offline yield table, AC12 records `not-found` and guard counts and reports zero as "no
  evidence", decision 7; S33 — `remove-unused` records carry `fallback`, asserted in AC6; S34 —
  `package.json` as one `config` file with `scripts` lines, the dependency-section list, the
  dependencies scanned and their key, `mentions`, `setupFilesAfterEnv` and `preset`, AC6 and AC7
  additions; S35 — files from the `skippedDirs` walk with no Git index reader, AC5 and decision
  6 rewritten; S36 — scan root is the workspace root plus repository-root `ci` files, the
  invariant reads "inside the repository", AC4 additions; S37 — `mention` covers `code` string
  literals and new `convention_loaded` rows for `next` and `vite`, AC4 additions; S11 — `Used`
  order includes `other`.
- 2026-12-08, implementation (lead decisions on points the documents left open):
  - AC13 yield, measured offline on the three trial applications at their audited revisions.
    First run: no `not-found` row anywhere. NodeGoat's `csurf` and `dont-sniff-mimetype`, whose
    only requires are commented out, were held by `dynamic_load`, raised by one call,
    `require(path.resolve(__dirname + "/../config/env/" + …))`. The anchored-path exemption
    was added for that form. Second run: vulnerable-node 8 declared, 8 referenced; vuln-nextjs
    12 declared, 11 referenced, `react-dom` inconclusive (`dynamic_load`, `peer_provider`,
    `workspace_sibling`); NodeGoat 36 declared, 32 referenced, 2 `not-found` (`csurf`,
    `dont-sniff-mimetype`), `helmet` inconclusive (`mention_only`), `mocha` inconclusive
    (`peer_provider`).
  - Known false trigger, left as is because it only withholds a removal: JSX text such as
    `payload (blocked)` reads as a call whose name contains `load`.
  - AC12 is owner-run and has not been run. In a disposable copy of each application, run the
    audit, uninstall every `remove-unused` row, then run install, build and tests.
  - The scan runs after the companion exists and covers the declared names that start an
    affected copy's path. `usage.json` also records `confidence: "hint"` and, for an incomplete
    scan, `limit`.
  - The companion marks `route_limit` per project, so in a project with that reason a removal
    counts no copy as cleared. A copy the removed dependency's own upgrade would have cleared,
    still reached by a kept declaration, stays left with reason `own_action_removed`.
  - A removal row has `code_change` `unlikely` with reason `removal`, no alternatives, and is
    never in the decision set.
  - Toward `referenced` or `inconclusive` only: `mention` also applies on the `ci` and
    `scripts` surfaces; other `package.json` strings are read as command lines; loader keys
    gain `use` and `testEnvironment`; a file with a NUL byte is ignored as binary; an npm v1
    lockfile or a missing lock entry gives `bin_unknown`; an unparseable `package.json` gives
    `category_unscanned`; `workspace_sibling` holds when two or more manifests declare the name.
  - pnpm bin names are read from `node_modules/<name>/package.json`, outside the walk.
  - The remove template is confirmed on npm 12.2.0 and pnpm 12.23.0 against a local registry
    stub. Measured on the synthetic tree of AC9: scan about 45 ms, `usage.json` 4,978 bytes.
  - Fixed while testing: in npm a declared name with no installed entry resolved to the
    lockfile's root entry; it now has unknown bins.
- 2026-12-08, independent review of the pull request (5 rocks, 5 pebbles, each a false
  `not-found` reproduced on a small tree), all fixed; the rules are in "Rules added after the
  pull request review":
  - R1 source under `build/` was skipped; R2 `/*` in JSX or Vue text hid the rest of a file;
    R3 bin names in hooks, shell files and tool configs were not matched; R4 a load function
    passed by reference escaped `dynamic_load`; R5 symlinks were skipped with the scan still
    complete; R6 shebang lines; R7 webpack loader shorthand; R8 a stored `not-found` trusted
    on replay; R9 the anchored-path exemption could be fooled; R10 files with a NUL byte.
  - Walking `vendor/` brought NodeGoat's minified browser libraries into the scan, where
    `this.$element.load(url)` raised `dynamic_load` and the yield fell back to zero. The
    minified-file rule answers that; `require` and `import()` forms still apply there.
    `createRequire(...)(x)` with a non-literal argument was added as a guard in every file.
  - Yield after the fixes is the same as before the review: NodeGoat `csurf` and
    `dont-sniff-mimetype` `not-found`; no other application has a `not-found` row.
