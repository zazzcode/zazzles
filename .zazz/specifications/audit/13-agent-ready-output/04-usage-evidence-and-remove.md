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
- Code to trace: `audit/internal/run/detect.go` (project discovery and skipped directories);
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
  the ladder gives it without rule 1 and carries the usage note.
- The scan reads files inside the project directory, follows no symlink out of it, executes
  nothing and contacts nothing.
- The scan result is captured into `raw/` so replay reproduces the digest without the target.
- No file content is stored: only `path:line` locations, category names and counts.

## 3. Scope

| Path | New or modified | Reason |
| --- | --- | --- |
| `audit/internal/usage/scan.go` | New | File walk, limits, surface classification |
| `audit/internal/usage/javascript.go` | New | Reference categories for npm and pnpm projects |
| `audit/internal/usage/guards.go` | New | Guards that make a result inconclusive |
| `audit/internal/usage/types.go` | New | `Result`, `Surface`, `Location` |
| `audit/internal/parse/npm/lockfile.go`, `audit/internal/parse/pnpm` | Modified | Parse `bin` and `hasInstallScript` (npm); `hasBin` and `requiresBuild` (pnpm) |
| `audit/cli/usage_evidence.go` | New | Run the scan, write `raw/projects/<n>/usage.json`, restore on replay |
| `audit/cli/run.go`, `ingest.go`, `manifest.go` | Modified | `--usage-scan` flag; manifest reference and digest for the usage file |
| `audit/internal/digest/build.go`, `markdown.go` | Modified | Fill `usage`; apply ladder rule 1; removal reachability; `Used` column |
| `audit/schema/zazzles.audit.usage.v1.schema.json`, the run schema, and their `docs/audit/schema/` copies | New, modified | The usage file; `usage_evidence` reference |
| `docs/audit/rules.md`, `docs/audit/README.md`, `docs/audit/findings-schema.md` | Modified | What the hint is and is not; the flag |
| `audit/testdata/usage/` | New | Small invented project trees |

### Flag

`--usage-scan=auto|off` on `run`. Default `auto`: scan every audited npm and pnpm project.
`off`: `usage.status` is `not-assessed`. `ingest` of supplied tool JSON has no target tree and
records `not-assessed`; `ingest --raw` restores the saved result.

### Files and surfaces

Files considered: regular files under the project directory that Git tracks when the target is
a Git checkout (read from the index through the existing revision helper), else every regular
file not under a directory the discovery walk already skips. Dependency install directories,
the lockfile and `--out` are never scanned. Limits: 20,000 files, 2 MiB a file, 256 MiB in
total. Exceeding the file or total limit, or skipping any text file over the size limit, makes
the scan `complete: false`.

Every considered file is assigned to exactly one surface, first match wins. The last surface
exists so that no text file is left unread:

| Surface | Files |
| --- | --- |
| `ci` | `.github/workflows/*`, `.gitlab-ci.yml`, `.circleci/*`, `azure-pipelines.yml`, `Jenkinsfile`, `Procfile`, `Dockerfile*`, `docker-compose*.y*ml`, `compose*.y*ml`, `Makefile`, `*.mk` |
| `scripts` | The `scripts` object of each `package.json` in the project; files under `scripts/` or `bin/` with a shell or JavaScript extension or a shebang |
| `config` | Base names matching `*.config.*`, `*.conf.js`, `*.conf.cjs`, `*.conf.mjs`, `*.conf.ts`, `.*rc`, `.*rc.*`, `Gruntfile.*`, `gulpfile.*`, `tsconfig*.json`, `jsconfig*.json`; every other `*.json`, `*.json5`, `*.yml`, `*.yaml` and `*.toml` file in the project; and the fields of `package.json` other than `scripts` and the dependency sections |
| `code` | Extensions `js`, `cjs`, `mjs`, `jsx`, `ts`, `cts`, `mts`, `tsx`, `vue`, `svelte`, `coffee` |
| `markup` | Extensions `html`, `htm`, `ejs`, `pug`, `jade`, `hbs`, `handlebars`, `mustache`, `njk`, `swig`, `twig`, `css`, `scss`, `sass`, `less`, `styl` |
| `other` | Every remaining file that is valid UTF-8 text, including Markdown and files with no extension |

### Reference categories

A dependency named `N` is checked in every category. `B` is the set of its bin names: from the
npm lock entry's `bin` map; for pnpm, where the lockfile gives none, from the installed
`node_modules/N/package.json` `bin` field when that file exists, read without following links
out of the project. A match in categories 1 to 6 makes the dependency `referenced` and is
reported with its surface and `path:line`.

| # | Category | Match | Surfaces |
| ---: | --- | --- | --- |
| 1 | `import` | A module specifier equal to `N` or starting with `N/` in `require(...)`, `import ... from`, `import(...)`, `export ... from`, `require.resolve(...)`, a TypeScript `import x = require(...)`, or a `/// <reference types="N" />` directive | `code`, `config`, `scripts` files |
| 2 | `loader` | A string literal equal to `N`, or to `N` minus a conventional prefix the host strips, as an argument of a call whose callee name contains `load`, `plugin`, `preset`, `use` or `register`, or as an element or key under a key named `plugins`, `presets`, `extends`, `reporters`, `transform`, `setupFiles`, `setupFilesAfterEach`, `require`, `loader`, `loaders`, `parser`, `processor`, `environment`, `types` or `typeRoots` | `config`, `code` |
| 3 | `bin` | A command word equal to a member of `B`; or `npx N`, `pnpm exec N`, `pnpm dlx N`, `npm exec N`, `yarn N`, each also with a member of `B` in place of `N` | `scripts`, `ci`, and `run:` or `script:` lines in `config` |
| 4 | `argument` | `N`, or `N/` followed by a subpath, as a whole word delimited by whitespace, `=`, a quote or a comma anywhere on a command line: for example after `--require`, `-r`, `--reporter`, `--loader`, `--import`, `--preset`, `--extension`, `-t`, `--transform`, `--plugin`, `--config`, or bare | `scripts`, `ci`, `config` command lines |
| 5 | `path` | The text `node_modules/N/` or `node_modules/N` followed by a quote; the adjacent string literals `node_modules` and `N` as consecutive arguments of one call; or `~N/` and `~N` followed by a quote | every surface |
| 6 | `config-key` | The key `N` in a `package.json` object other than the dependency sections, or as a top-level key of a `config` file | `config` |
| 7 | `mention` | `N` as a whole word anywhere in a `markup` or `other` file, or in a `config` file outside the forms above | `markup`, `other`, `config` |

Category 7 never makes a dependency `referenced`; it is too weak to prove use. It makes a
no-match dependency `inconclusive` with guard `mention_only` and reports up to three locations,
so the planner knows where to look.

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
| `dynamic_load` | Any `code` or `config` file calls `require`, `import()`, `require.resolve`, or a callee whose name contains `load` or `plugin`, with an argument that is not a string literal; or reads a directory and passes entries to such a call. Applies to production and development dependencies alike |
| `peer_provider` | Another installed package declares `N` as a peer dependency, required or optional |
| `convention_loaded` | `N` matches a name pattern that another declared dependency loads by convention, and that host is declared. The table is data in `guards.go`: host, pattern. Initial rows: `load-grunt-tasks`, `matchdep` and `jit-grunt` with `grunt-*` and `@*/grunt-*`; `gulp-load-plugins` with `gulp-*`; `eslint` with `eslint-plugin-*`, `eslint-config-*`, `@*/eslint-plugin*`, `@*/eslint-config*`, `*eslint-parser*`; `@babel/core` and `babel-core` with `@babel/preset-*`, `@babel/plugin-*`, `babel-plugin-*`, `babel-preset-*`; `prettier` with `prettier-plugin-*`, `@*/prettier-plugin-*`; `jest` with `jest-environment-*`, `jest-*`, `ts-jest`, `babel-jest`; `mocha` with `mocha-*`; `karma` with `karma-*`; `postcss` with `postcss-*`; `webpack` with `*-loader`, `*-webpack-plugin`; `rollup` with `rollup-plugin-*`, `@rollup/plugin-*`; `vite` with `vite-plugin-*`, `@vitejs/*`; `stylelint` with `stylelint-*`; `typescript` with `tslib`, `@tsconfig/*`; `nyc` with `@istanbuljs/*`; `express` and `koa` with view-engine names resolved through `app.set("view engine", ...)` when any such call exists |
| `types_package` | `N` starts with `@types/` |
| `has_install_script` | The lock entry for `N` has `hasInstallScript` (npm) or `requiresBuild` (pnpm) |
| `workspace_sibling` | `N` is a workspace member of the same repository, or is referenced by a sibling member's manifest |
| `opaque_declaration` | The declaration is a git, URL or path source |
| `category_unscanned` | A category could not be evaluated for this project, for example no file of a surface could be decoded |

### Result shape

`raw/projects/<n>/usage.json`, and the `usage` object of each dependency record:

```json
{"schema":"zazzles.audit.usage/v1","complete":true,"files":212,"skipped":0,
 "categories":["import","loader","bin","argument","path","config-key","mention"],
 "dependencies":{"helmet":{"status":"not-found"},
  "express":{"status":"referenced","surfaces":{"code":{"count":5,"files":4,"where":["server.js:3","app/routes/index.js:1","test/e2e/support.js:2"],"categories":["import"]}}},
  "grunt-contrib-watch":{"status":"inconclusive","guards":["convention_loaded"]}}}
```

`status` is `referenced`, `not-found`, `inconclusive` or `not-assessed`. `categories` at the top
lists the categories the scan evaluated; a dependency is `not-found` only when all seven are
listed. `where` holds at most three `path:line` strings per surface, in path order; `count` is
the total number of matches and `files` the number of distinct files matched, which is what a
planner sizes a refactor from; `categories` names what matched. The list is not lengthened: the
planner has the checkout and runs its own search for the full set.

### Digest changes

- `Used` column: the first surface with a match in the order `code`, `script`, `ci`, `config`,
  `markup`; `no` for `not-found`; `?` for `inconclusive`; `n/a` for `not-assessed`. The record
  surface key for scripts is `scripts`; the column word is `script`.
- Class ladder rule 1 applies only at `not-found`: the row gets `remove-unused`, no target,
  `basis: usage`, and the tool's remove command.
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
6. **Git-tracked files when available.** Build output and vendored trees are not evidence of use.

## 6. Acceptance criteria

| ID | Criterion | Verification |
| --- | --- | --- |
| AC1 | Each of categories 1 to 6 is found on its surfaces and reported with the right surface, category and `path:line`; a name that merely contains `N` does not match. | `TestUsageCategories` in `audit/internal/usage` (table over files in `audit/testdata/usage/categories/`) |
| AC2 | A reference only inside a line comment, a block comment, an HTML comment, or a commented YAML or shell line is not a match in categories 1 to 6; the same text inside a string or template literal that is a real specifier is. | `TestUsageIgnoresComments` (table) |
| AC3 | Each guard turns a no-match dependency `inconclusive` with its code (one row per guard); without any guard, with a complete scan and all seven categories evaluated, it is `not-found`. Each referenced surface reports `count` and `files`, with `files` at most `count`. | `TestUsageGuards` |
| AC4 | The review's false-negative forms are each `referenced` or `inconclusive`, never `not-found`: a pnpm tool with `hasBin`, no readable bin names and no other reference (`bin_unknown`); a name after `--require`, `-r`, `--reporter` or `--preset` in a script (`argument`); a `<script src>` or stylesheet `@import` naming `node_modules/N/` (`path`); a name in an unlisted JSON config or a `*.conf.js` (`loader`, `config-key` or `mention_only`); `path.join(__dirname, "node_modules", "N")` (`path`); a Gruntfile that loads tasks from a computed list (`dynamic_load`) for a development dependency; a plugin loaded by name convention (`convention_loaded`). | `TestUsageNoFalseNotFound` (one row per form) |
| AC5 | Limits: a scan over the file or byte limit is `complete: false` and no dependency is `not-found`; symlinks leaving the project are not followed; untracked and ignored files are not read in a Git checkout. | `TestUsageLimitsAndBoundaries` |
| AC6 | In the digest, a `not-found` dependency is `remove-unused` with the remove command and `basis: usage`; an `inconclusive` one keeps its upgrade class and carries `usage_inconclusive` and its guards; copies reachable only through removed declarations are cleared by the removal row; a copy also reachable from a kept declaration is not; later rows' `clears` exclude what removals claimed; totals balance. | `TestDigestRemoveUnused` in `audit/internal/digest` (golden `audit/testdata/digest/remove-unused/`) |
| AC7 | `raw/projects/<n>/usage.json` validates against its schema, holds no file content, and `ingest --raw` reproduces `digest.md` and `dependencies.jsonl` byte for byte without the target tree. | `TestUsageEvidenceReplay` in `audit/cli` |
| AC8 | `--usage-scan=off` and `ingest` of supplied tool JSON yield `not-assessed`, `n/a` in the column and no `remove-unused` row. | `TestUsageScanOff` |
| AC9 | Bounded work: on the synthetic tree of 2,000 files and 30 declared dependencies, each file is opened once and read once whatever the number of dependencies. | `TestUsageScanReadsEachFileOnce` (counting file-system double); the measured scan time is recorded in the pull request, not asserted |
| AC10 | The scan leaves the target tree byte-identical and opens no network connection. | `TestUsageScanReadOnly` (existing safety-test pattern in `audit/cli/safety_test.go`) |
| AC11 | Removal experiment, fixtures: for each tree under `audit/testdata/usage/removal/` (three invented applications built to contain every form of AC4 plus genuinely unused declarations), removing every `not-found` dependency from the manifest leaves the tree's own check script (a Go test that resolves every reference form the fixture declares) passing; zero breakages. | `TestUsageRemovalBreaksNothing` |
| AC12 | Removal experiment, real applications, owner-run: in disposable copies of the three trial applications (vulnerable-node, vuln-nextjs, NodeGoat), uninstall every `not-found` dependency, then run each application's install, build and tests. Zero breakages are required. Any breakage is recorded with the reference form that was missed, a guard or category is added for it, and this criterion is run again. | Owner-run check recorded in the run log; not automated, because it installs packages from a registry |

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
6. A repository with 50,000 tracked files: `incomplete`, no removal rows.

No automated test in this specification is skipped by default. AC12 is the one check that is not
automated.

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
- [ ] AC12 has been run by the owner or under the owner's direction, and its result is recorded.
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
