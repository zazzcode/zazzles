# Usage and dependency maintenance

[Dependency Audit](../../README.md) · [Rules index](../../rules.md)

[Usage evidence](#usage-evidence) · [Dependency maintenance](#dependency-maintenance) · [Support dates](#support-dates)

## Usage evidence

`run` scans the files of each npm, pnpm and Yarn project with affected copies for references to the
declared direct dependencies those copies are reached from, and captures the result in
`raw/projects/<n>/usage.json`. The scan root is the project directory, which for a workspace
is the workspace root, so a dependency one member declares is matched in every member's files
and each count and status is for the whole project; the repository-root CI files are read too.
A dependency declared in a manifest below the project root lists its sample locations (the
`Used at` locations of its row) under that manifest's directory first, then the rest; a
root-manifest declaration that a nested manifest also declares lists the locations outside every
nested declaring directory first. Each group keeps path order, and counts and status do not
change. The walk has its own skip rule, not the discovery
list: it never enters `node_modules`, `.git`, `.hg`, `.svn`, `.zazzles`, `--out`, `.venv`,
`venv`, `site-packages`, the agent tool folders `.agents`, `.claude`, `.codex` and `.cursor` at the
repository root, `__pycache__`, `.next`, `.nuxt`, `.svelte-kit`, `.turbo`, `.cache`,
`.parcel-cache`, `coverage`, `.nyc_output`, `.pnpm-store` or `.yarn`, and it walks directories
with ambiguous names such as `build`, `out`, `dist`, `vendor`, `bin`, `target` and `tmp`, where
hand-written source also lives. At any level it never reads lockfiles, the files Yarn
Plug'n'Play generates on install under their default names (`.pnp.cjs`, `.pnp.js`,
`.pnp.loader.mjs` and `.pnp.data.json`; Audit does not read linker settings, so a data file
renamed with `pnpDataPath` is read), or the logs a failed install or command leaves
(`yarn-error.log`, `yarn-debug.log`, `npm-debug.log`, `pnpm-debug.log`, `.pnpm-debug.log` and
`lerna-debug.log`).
It reads regular files only and follows no symlink: a link whose
target is inside the scan root is skipped because the target is read on its own path, and any
other link (out of the scan root, into a skipped directory, dangling) makes the scan incomplete
with the limit `symlink`.

The walk stops at 20,000 files, 2 MiB per file or 256 MiB in total.
If a limit makes the scan incomplete, no dependency can receive `not-found`.

Each file goes to one surface (`ci`, `scripts`, `config`, `code`, `markup`, or `other` for any
other text file). Shell files anywhere (`.sh`, `.bash`, `.zsh`, extensionless files with a shell
`#!` line, everything under `.husky/`) are `scripts`, every line a command line, and a leading
`#!` line in any file is a command line. `package.json` is one `config` file whose `scripts` are
matched as `scripts` lines and whose dependency sections are never matched. In `.vue`, `.svelte`
and `.astro` files only the `<script>` blocks and Astro frontmatter are read as code; the rest
is read as markup. Seven categories are checked: `import` (a module specifier), `loader` (a
name passed to a loading call or listed under a key such as `plugins` or `preset`, including
each piece of a webpack loader string such as `style!css`, with or without `-loader`), `bin` (a
command word naming one of the package's commands, or `npx`, `pnpm exec` and `yarn` forms),
`argument` (the name as a whole word on a command line), `path` (`node_modules/<name>/`,
adjacent `"node_modules", "<name>"` literals, `~<name>/`), `config-key` (the name as a
configuration key) and `mention` (the name as a word anywhere else, a code string literal, or
one of the package's commands as a command word in a `config`, `other` or `markup` file).
Matching is lexical, exact on the name and blind to comments in the first six categories; an
unterminated `/*`, or one right after a word or a `>` (JSX text), is not a comment. A text file
with a NUL byte is decoded as UTF-16 when it has a byte-order mark, and otherwise leaves a
category unscanned.

The agent tool folders hold installed skills and rules, not application code, so a reference
there is not application usage: a dependency named only there is `not-found` when nothing else
refers to it. That makes it a `remove-unused` candidate, which the usage scan only suggests;
confirm it with your own search before removing it. The same names below the repository root
are ordinary directories and are scanned.

A match in the first six makes the dependency `referenced`. A dependency is `not-found` only
when the scan was complete, all seven categories were evaluated, nothing matched and no guard
applied; a stored `not-found` that fails this on replay is read as `inconclusive`. Otherwise it
is `inconclusive` with its guards: a mention only, unknown bin names, a dynamic load anywhere, a
peer of another package, a name a declared host loads by convention, a `@types/` package, an
install script, a workspace sibling, a git, URL or path declaration, an unscanned category, or
an incomplete scan. A dynamic load is a `require`, `import()` or loading call (a callee whose
name contains `load` or `plugin`) with an argument that is not a string literal, or such a
function used as a value instead of called (`list.forEach(grunt.loadNpmTasks)`,
`names.map(require)`). In a minified file (`.min.` in its name, or a line longer than 5,000
bytes) the name-based parts do not apply: a call or value whose name contains `load` or
`plugin` is ignored there, while `require`, `require.resolve`, `import()`,
`createRequire(...)(x)` and `require` passed as a value still count, because minified code has mangled or library-internal names (`this.$element.load(url)` in a browser
bundle) that carry no signal, while a real module loader call keeps its meaning. A non-literal argument does not count when it is anchored to a file
location and names a directory: it starts with `__dirname`, `__filename`, `import.meta.url` or
`import.meta.dirname`, with a `path.join`, `path.resolve`, `join`, `resolve`, `new URL` or
`fileURLToPath` call whose first argument starts with one of those, or with a string or
template literal beginning `./`, `../` or `/`; and the literal text after that start, before the
first expression, holds a named directory (`__dirname + "/../config/env/" + name`,
`path.join(__dirname, "config", name)`), while no literal text, adjacent pieces joined, contains
`node_modules`.
[Usage fields](../records.md#usage-evidence) · [Yarn bin names and install scripts](ecosystems.md#yarn-copies)

**What we recommend.** Treat `remove-unused` as a recommendation. Confirm it with your own usage search, uninstall,
then run the project's install, build and tests before merging. Read an `inconclusive` row's
guards and mentions: they say where to look. Use `--usage-scan=off` when the files must not be
read.

**Why.** A false `not-found` breaks a build when the removal is applied unattended, while a false
`inconclusive` costs one look. The scan therefore errs toward `inconclusive`, and a removal is
still verified twice outside the audit, by a usage pass and by the build and tests.

## Dependency maintenance

Vulnerability auditing checks resolved direct and transitive versions in the selected lockfile
scope. With `--package-freshness`, Audit uses the direct declarations recorded in the npm or pnpm
lockfile, or in a Yarn project's `package.json` files, to select maintenance rows. The exact locked version is the baseline for release age,
publisher deprecation and stable updates. An explicit `--package-freshness-include NAME` adds
a locked transitive package when present in scope. Audit flags a locked version at least
365 days old even when no newer stable version is available. It separately flags a package with
no known npm release in 365 days, counting prereleases as activity. This measures publishing
cadence. Maintainers may still support a package between releases. An update is overdue when a newer stable,
non-deprecated release has been available for at least 365 days. Audit evaluates declared
ranges for direct dependencies. The table shows the locked publication date and lists the
latest package publication under maintenance evidence.
It checks runtime declarations against the pinned release schedule saved with the bundle:
Node.js minima, version files, `Dockerfile` stages and workflow setup steps of npm, pnpm and Yarn
projects, and the same files of Python and PHP projects (`requires-python`, `require.php`,
`config.platform.php`, `.python-version`, `.php-version`, `setup-python`, `setup-php`). It
records missing minima, unknown evidence, lines whose support ends within twelve months
(`ending`) and EOL release lines. Python and PHP projects get runtime rows only; package rows
stay npm, pnpm and Yarn, so they send no request.

**What we recommend.** Review deprecation and EOL findings first. For an overdue update, check the range and the
package's other compatibility requirements before selecting a target. For a transitive advisory,
follow the dependency path to the direct package you can upgrade and verify the new resolution.

**Why.** A release date captures age, and deprecation and EOL have separately sourced meanings. A
version can remain useful for years. Keeping the date, status and version evidence visible
lets you make a maintenance decision without treating it as a CVE or changing `--fail-on`.
See the [findings schema](../../findings-schema.md#runtime-and-package-maintenance).

### Shared maintenance terminology

Use the same report labels for equivalent evidence across npm, pnpm, PyPI, and Composer.
Package dates and version comparisons use the source registry's metadata and ecosystem rules.

| Report label | Meaning |
| --- | --- |
| **Locked version**, **Locked publish date**, **Release age** | The exact resolved version, its observed publication date, and its age at the report date. |
| **Last published** | The most recent observed release, including prereleases. |
| **Available update**, **Update overdue** | A newer stable release and whether it has been available long enough to exceed the update threshold. Show compatibility evidence when available. |
| **No recent release** | No publication was observed in the stated period. This measures publication cadence. |
| **Publisher status** | Show the source's exact status and what it applies to. Examples include an npm version marked deprecated, an archived PyPI project, and a Composer package marked abandoned. |
| **Replacement** | A package explicitly named by the publisher as a replacement. Leave the replacement unknown when the source gives none. |
| **Known advisories** | The advisory findings for the audited version and scope. Zero applies when vulnerability coverage completed. Incomplete coverage has its own status. |

A yanked PyPI file is evidence about the affected release. The package's support status needs
separate evidence. An old locked version can coexist with recent upstream releases.
Package freshness currently covers npm, pnpm and Yarn. Composer package abandonment uses these labels
today ([abandoned packages](ecosystems.md#abandoned-packages)); PyPI maintenance will use them where it has
equivalent evidence.

## Support dates

A library or framework often maintains several version lines at once, such as 15.x and 16.x. Each
line gets security fixes until some day. After that day a new vulnerability in it is not fixed.

**What Audit shows.** For each direct dependency, Audit shows until when the line of the installed
version gets security fixes. When Audit proposes a version or an alternative, `summary.md` shows the same for
that version. `report.html` shows no proposal. A "Fix target" is the version that an advisory's record names as the fix; Audit recommends
it only when `summary.md` says "Proposed". When the newest release is on another line than the proposed version, or than the
installed one if nothing is proposed, Audit names it with its date. For npm packages this release
must be old enough for your [release age](candidates.md#release-age) setting. Audit knows it only
when the run used `--remediation-facts` and read the package's list of releases. Otherwise the report
says "Newest release: not known".

Audit warns when the fixes end within twelve months or have ended. An example from `summary.md`:

> `next` `13.4.19`: warning, security fixes ended on 2024-12-21. Proposed `15.5.31`: warning,
> security fixes end on 2027-01-31, within twelve months. Newest release, on another line:
> `16.4.6`: …

Here the proposed version repairs the known vulnerabilities, but its line ends soon. You can take it
now and plan the step to the next line, or take that step at once.

**The dates change nothing else.** They do not change a recommended version, the order of the plan,
a count or the exit code.

**Where a date comes from.** The dates are part of the Audit program, so a run sends no request for
them. The publisher's own statement comes first. When Audit has none, it uses
[endoflife.date](https://endoflife.date). The report says on which day the dates were read, and
warns when that is more than 90 days ago. The address of the source is in `findings.json`.

**What "unknown" means.** Audit has no date. It does **not** mean that the version is supported. The
report gives the reason where it lists the package: for example, no source has a date for it, the
publisher states no end, or the package does not come from the public registry. Look at the
publisher's own page before you rely on such a version. A line of a requirements file that Audit could
not check, such as one without an exact version, has no date either; the report counts these lines.

**Where to find it.** `digest.md` lists the warnings and names the unknown packages that matter for
the plan. `summary.md` and `report.html` have a "Support dates" section.
See the [findings schema](../../findings-schema.md#support-dates) for the fields. A bundle from an
older Audit version says that support dates were not recorded.

**Limits.** Audit looks at direct dependencies, not at the packages they bring along. In some
projects it cannot tell which packages are direct; it then lists all of them and says so. It does
not know about paid support. Runtimes such as Node.js have [their own dates](lifecycle.md#runtime-lifecycle).
