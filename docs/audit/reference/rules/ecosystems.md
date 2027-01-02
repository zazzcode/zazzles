# Python, PHP, Yarn, Maven and Gradle rules

[Dependency Audit](../../README.md) · [Rules index](../../rules.md)

[Python](#python) · [PHP](#php) · [Yarn](#yarn) · [Maven](#maven) · [Gradle](#gradle)

## Python

### Pinned requirements

Audit accepts exact `==` pins with optional extras, environment markers, and hashes. It checks
local `-r` and `-c` includes before passing a flattened snapshot of exact pins and markers to
pip-audit. It retains the original files, including hashes, in raw evidence. Wildcards, ranges, direct
URLs, editable installs, and unsafe includes leave coverage incomplete: Audit still checks the exact pins, never
passes the other lines to pip-audit, and lists each with its file and line in `python_inputs[].not_audited`. Constraints alone add no packages.

Each requirements file that Audit finds is audited, also when another one names it with `-c`. Example:
`requirements-dev.txt` starts with `-c requirements.txt`. That limits what the development file installs, and
says nothing about production, so Audit checks both. The exception is a file with the word `constraint` or
`constraints` in its path inside the project, such as `requirements/constraints.txt` or
`requirements/constraints/shared.txt`. When others name it only with `-c`, Audit leaves it out.

The run limits name each file that serves only as constraints of an audited file, also a `constraints.txt`
beside `requirements.txt`. They leave out a file that the same run audits for another project, and with
`--scope prod` a file that only development files use. A package that such a file lists and no requirements file does can still be installed,
because another package needs it. A result without advisories names the first such file as not checked.

Example: line 47 of `requirements.txt` installs `flask-sockets` from GitHub. Audit checks the other packages,
and the report says: "1 requirements line not audited: requirements.txt line 47 (flask-sockets, installed from a
source repository on github.com)". The run exits 3, also when the other packages have no advisory.

**What we recommend.** Commit a fully pinned file from `pip-compile`, `uv pip compile`, or `pip freeze`. For a package from a
source repository, read the advisories of that project.

**Why.** A snapshot of known versions keeps the tool from resolving dependencies or executing build code. One
line that Audit cannot check must not hide the advisories of the others, and must not look checked.

### Listed packages

pip-audit checks the packages listed in the requirements snapshot for the active Python marker
environment. A fully compiled file can include transitive pins. Flattened inputs leave directness
unknown.

**What we recommend.** Lock transitive dependencies too. Start upgrade planning from declared dependency groups in
`pyproject.toml` or the maintained requirements input.

**Why.** A top-level-only file leaves transitive packages outside coverage. Fixing one can require updating a
declared parent or refreshing the lock within existing constraints.

### Requirements scope

File names and directory segments with the words `dev`, `test`, `tests`, `lint`, `docs`, or `ci`
identify development inputs. A package version also found through a production file stays production.
The project records its scope rule.

**What we recommend.** Use these names for development dependencies, and include the base file with `-r`.

**Why.** Python projects use different layouts. A recorded scope rule makes the assignment inspectable.

### Lockfile precedence

Audit uses OSV-Scanner on each `uv.lock`, `poetry.lock`, `Pipfile.lock`, `pdm.lock`, or
`pylock.toml`. It lists requirements files alongside a lockfile as skipped.

**What we recommend.** Commit the lockfile your project tool produces.

**Why.** A lockfile records exact transitive package versions. Auditing exports alongside the lockfile can
repeat the same findings.

### Lockfile scope

Audit labels packages that appear only in `Pipfile.lock`'s `develop` group as development.
TOML lockfiles report all packages as production and include a scope limit.

**What we recommend.** For TOML lockfiles, check project dependency groups when triaging development tools.

**Why.** OSV-Scanner's advisory groups describe aliases. The audit JSON does not identify development
dependency groups.

### Projects without an auditable input

Audit reports `no_lockfile` and prints the command for the detected project tool when it finds only
Python project metadata.

**What we recommend.** Run `uv lock`, `poetry lock`, `pipenv lock`, or `pdm lock` in a trusted checkout. Review and commit
the result.

**Why.** Lockfile creation can resolve packages and execute build code. Audit leaves that operation with
the maintainer.

### Advisory lookups

pip-audit queries the PyPI advisory service for listed names and versions. OSV-Scanner queries OSV
from one lockfile at a time with resolution off. Local `osv-scanner.toml` can suppress findings.
Audit includes the config path in the report limits.

**What we recommend.** Review the package names and project scanner config before running against an unfamiliar project.
Review raw evidence before sharing it.

**Why.** The services use package identities to return matching advisories. Raw evidence retains the
original input and response bytes.

### Python severity

Audit records the severity the tool supplies and uses `unknown` when no severity is available.

**What we recommend.** Use advisory enrichment for the additional evidence from OSV and NVD.

**Why.** An advisory ID or available fix alone provides no severity score.

### Python upgrade targets

Audit orders Python versions by PEP 440, finds the applicable fixed version for each advisory,
and checks the combined candidate against known affected intervals. The candidate can leave
unresolved advisories. An advisory without a fixed release can still be settled by its
[last affected version](advisories.md#last-affected-version).

**What we recommend.** Read `fix.unresolved` before adopting a candidate and rerun the audit after updating the lockfile.

**Why.** An advisory can reappear in a later release line. An upgrade supported for one advisory can leave
another affected.

See the [findings schema](../../findings-schema.md#python-inputs) for the Python evidence fields.

### Pins that have to move

A recommended release can require newer versions of packages that the same file pins. With
`--remediation-facts`, Audit names those pins. Example: a file pins `flask==1.0` and `blinker==1.4`,
and the recommended Flask 3.1.3 requires `blinker>=1.9.0`. `digest.md`, `summary.md` and `findings.json` then list
`blinker`, that range and the pinned version. This is information and changes no recommended version.

- **Files:** requirements files and `Pipfile.lock`. Audit compares the pins of one file, with its `-r`
  includes and `-c` constraints. For `uv.lock`, `poetry.lock`, `pdm.lock` and `pylock.toml` it lists
  nothing, because the project's own tool resolves those versions together.
- **Requirements:** the list PyPI states for the release. Audit asks
  `https://pypi.org/pypi/<name>/<version>/json` once for each recommended release, after all
  recommendations are made. It saves the answer with the evidence, and a replay uses the saved one.
- **Limits:** at most 100 of these requests in one run, and two minutes for all of them together. A
  release beyond a limit is `unknown`.
- **Only public packages:** Audit asks only when every requirements file of the project shows that the
  package comes from the public PyPI. An option for another index, an include that was not read or a
  line continued with a backslash prevents that. The release is then `unknown`.
- **Conditions:** a requirement such as `importlib-metadata>=3.6.0; python_version < "3.10"` is decided
  on the project's Python, not on the one that ran the audit. It comes from a version file such as
  `.python-version`, or else from the lockfile. Audit does not use a Dockerfile or a range such as
  `>=3.10` for this. The report names the Python version it used: check that it is the one you run. The
  pin is listed as unknown when the version file and the lockfile differ, when neither names one
  version or line, or when a condition needs the platform. The extras a pin requests count.
- **Lines without an exact version:** a line such as `blinker<2` is listed as unknown when the release
  requires that package in a certain range. Audit does not evaluate a condition on such a line.
- **Unknown is not free:** a failed or missing answer, or one that cannot be read, is `unknown`. PyPI
  gives the same empty answer for a release without requirements and for one whose files do not state
  them, so that is `unknown` too.

Audit does not find an installed package whose own requirements exclude the recommended release. It
also does not name required packages that the file does not list. Check the changed file with a clean
install and `python -m pip check`.

[Fields in `findings.json`](../../findings-schema.md#pins-that-have-to-move)

### One set of versions for a requirements file

A requirements file does not say which package needs which, so a fix can break another pin. With
`--remediation-facts`, Audit looks for one complete set of versions: it takes every fix that Audit
names, and every release in it accepts the others. Example: Flask 3.1.3 needs `itsdangerous>=2.2.0`
and the file pins 2.1.2. The set then has both changes, and says why `itsdangerous` moves. This is
information and changes no recommended version. Audit installs nothing and starts no program for it.

- **Files:** all requirements files of the project together, with their includes and constraints. A
  `Pipfile.lock` and the other lockfiles get no set. When the files pin one package at two versions, pip cannot
  install them together. Then each file that no other one includes with `-r` has to fit by itself, with its
  includes and constraints. A line that several of them include gets one version that fits all of them. Each file that can
  take a fix gets it, and one that refuses it keeps its version. The package counts as fixed only when no file
  keeps a version with a known advisory. A file in which nothing changes is not checked. The names of the
  files do not matter. A line that is continued with a backslash, as tools write hashes, is not read yet: the
  answer is then `not_known`.
- **What moves:** as little as possible in a fixed order. A pin keeps its version while that fits.
  Otherwise the nearest later release is taken, never an older one. The result is near to today's
  versions, but not proven to be the smallest change. In rare cases a pin of a constraints file moves
  although an older release of a package that no file lists would let it stay.
- **Which releases:** a pin moves only to a release that is not withdrawn, is old enough for
  `--min-release-age`, allows the project's Python, has a wheel for it and has no known advisory. It is
  a stable release, unless today's version is not.
- **The fix is compared too:** a release that closes today's advisories can have others. Django 5.2.19 has
  some, so the set takes 5.2.20. When each later release has one, the fix is left out with the problem
  `known_advisory`. When Audit cannot compare the fix, the set can keep it, and its change says
  `"clear": false` with the reason. The plan does not count such a package as fixed.
- **When no set is found with a fix:** it is left out with the reason, and the others stay. Audit adds the
  fixes one by one, the most severe first. "Left out" does not mean that no release helps: for a pin with
  a fix, Audit tries today's version, the fix and later releases. It does not try a release between today's
  and the fix, which would close only some of the advisories. If the project's Python is due and only the
  recommended newer line has a set, the set is for that line.
- **When Audit does not know whether a fix fits:** a limit or a missing answer costs only the fix that met
  it. It is left out with the reason, such as `set_tries`, and the others can still be found. The same
  holds for a package that another line installs from an address.
- **Conditions:** they are decided on the project's Python. One that Audit cannot decide, such as one
  on the platform, counts as true.
- **Not checked:** a line that installs from an address or a path stays as it is. Audit does not know what the
  package needs, and lists it. The same holds for a pin without a wheel when its
  [source archive](#needs-from-a-source-archive) does not tell. pip can refuse the whole set because of it.
- **To build:** a pin whose version has no wheel for the project's Python keeps it while it fits. Audit reads what
  it needs and uses that. pip has to build it, which can fail, so it is in the same list with a reason of its own.
- **Lines without an exact version:** the line stays, and its range counts. Its name alone is not sent to
  PyPI, because Audit has no proof that the package is public. When no pin and no release that Audit read
  names the package, the line is listed as not checked.
- **Packages that no file lists:** the search picks the newest release that fits, to see whether one
  exists. It is not among the changes, because pip chooses it on the day of the install. Audit did not check
  these packages for advisories.
- **"None" is said only after a complete search.** When a missing answer or a limit leaves
  no fix, the answer is `not_known` with the reason. An unknown Python, a line that cannot be read or a
  possible other package index always gives `not_known`.
- **Requests:** `https://pypi.org/pypi/<name>/<version>/json` for a release,
  `https://pypi.org/simple/<name>/` for the list of releases, `https://api.osv.dev/v1/query` for the
  advisories of a pin that has to move, unless the run has them already, and the small metadata file beside a wheel on
  `files.pythonhosted.org` when PyPI does not state what the release needs. For a release without any wheel it is the source archive on the same server.
  Each file counts only with the SHA-256 that PyPI gives for it. The rule for public packages above holds.
- **Limits:** for each fix that Audit adds, 5,000 tries and 400 releases or indexes that it did not read
  before. When files are not installed together, a try counts for each file that has the package, and 20,000
  of these are the limit. For the run, two minutes of requests.

Install the set in a clean environment and run the tests before you rely on it.

[Fields in `findings.json`](../../findings-schema.md#one-set-of-versions-for-the-pins)

### Needs from a source archive

`flask-graphql-auth` 1.3.3 has no wheel. Its source archive says that it needs `PyJWT==2.0.1`, so a set with
that pin and a later `pyjwt` does not work. Audit reads this for each release without a wheel that the search looks at.

- **What it reads:** one text file, `requires.txt` in the folder `<name>.egg-info` at the top of the package or one
  folder below, such as `src`. It has the same needs, extras and conditions as a wheel. Audit unpacks the archive
  in memory. It runs no code of it, installs nothing and writes no file of it to disk.
- **What it says:** what held when the publisher built the release. A build on your machine can need something
  else, so the package stays under "What can stop the install".
- **When the needs stay unknown:** the file is missing, it is of another package, or a second folder has the same
  name, for example in the tests. "Missing" never means "needs nothing". An archive with a link, a path that
  leaves it or has more than 1,024 characters, or a line that Audit cannot read is refused. So is one from
  another server or with another SHA-256.
- **Limits:** a `.tar.gz` or `.zip` file of at most 1 MB, with at most 32 MB and 5,000 files and folders unpacked. Its
  request and the time to fetch and unpack it count within the limits of the search.
- **Asked once:** what a released file states does not change, so the [shared cache](../../advisory-sources.md#shared-cache)
  keeps it without an age limit.

## PHP

See [PHP setup](../../install-tools.md#php-and-composer), the [Composer workflow](../../how-it-works.md#php-audits),
and the [findings schema](../../findings-schema.md#composer-inputs).

### Locked audits

Audit checks the resolved versions in `composer.lock`, using a private snapshot of the lockfile and
`composer.json`. It disables Composer scripts and plugins. Missing lockfiles, unverified
repository or policy settings, unversioned branches, and failed or conflicting passes leave
coverage incomplete.

**What we recommend.** Commit `composer.lock` and review project coverage before interpreting the findings.

**Why.** The lockfile records the versions Composer resolved. The vulnerability check excludes plugin behavior, CMS components outside Composer and source-level reachability. See [runtime lifecycle](lifecycle.md) for PHP support.

### Production and development scope

Audit labels `packages` as production and `packages-dev` as development. It cross-checks the
all-packages and production results when both passes are requested.

**What we recommend.** Declare development tools under `require-dev` so the resolved lockfile identifies them as
development-only.

**Why.** Scope reflects the dependencies selected for a production install and helps prioritize findings.

### Vulnerability scope and upgrades

Audit reports advisories for direct and transitive packages in the Composer lockfile, by project
directory and requested scope.

**What we recommend.** Review constraints under `require` and `require-dev` in `composer.json`. For a transitive
advisory, review the direct dependency that brings in the affected package and verify the
resulting version in `composer.lock`.

**Why.** Direct dependency declarations control which versions Composer can resolve for the project.

### Abandoned packages

Audit shows **Abandoned** as publisher status, with the replacement when Composer names one.
Abandonment-only records appear separately from advisory counts and the CI gate.

Composer reads the status from `composer.lock`. An entry there is as old as its last update. With
remediation facts, Audit therefore also reads the current status of each locked public package from
Packagist. Example: a package was abandoned last month, and its lock entry is two years old. Audit
lists it, and the report says "Abandoned on Packagist. composer.lock does not say so". If there is
no answer, for example because a request fails or the run is offline, the status is `unknown`, never "not abandoned": the report says that the mark comes from
`composer.lock`, and a limit names how many packages have no answer. This takes one request per
locked public package, and an answer is reused for up to 24 hours. The requests
of one project stop after two minutes.

**What we recommend.** Plan a replacement. Consider the publisher's suggested package when one is available.

**Why.** An abandoned package may no longer receive security fixes. See the
[shared maintenance terminology](maintenance.md#shared-maintenance-terminology).

### Composer severity

Audit keeps the severity supplied by Composer or uses `unknown` when it is absent.

**What we recommend.** Enable [advisory enrichment](advisories.md#advisory-enrichment) so OSV and NVD can supply scoring evidence.

**Why.** Scoring coverage varies across advisories and sources.

### Composer fix targets

Audit records each Composer advisory as unresolved. A precise OSV fixed event for the matching
Packagist package and affected release can supply a target.

**What we recommend.** Enable advisory enrichment and review which advisory and release line support the target.

**Why.** Composer's affected range describes vulnerable versions. A fix requires separate evidence of a
safe release.

## Yarn

See [Yarn setup](../../install-tools.md#yarn) and [OSV-Scanner setup](../../install-tools.md#osv-scanner).
Audit runs neither Yarn nor any script of the project.

### Yarn lockfiles

Audit reads `yarn.lock` in both formats: Yarn 1 and Yarn 2 or later. A lockfile it cannot read
fails the project. OSV-Scanner reads a private copy of the lockfile with
`--all-packages`, and Audit saves the lockfile, the output and the declarations it read, so
`audit ingest --raw` rebuilds the result without the checkout. A `packageManager` pin whose Yarn
line writes the other format, for example `yarn@1.22.22` beside a Yarn 2 lockfile, adds a limit
and does not fail the project, because the lockfile is what is audited. A `yarn@` pin whose major
version cannot be read, such as `yarn@^4`, adds
`packageManager pins Yarn without an exact version; the Yarn line is not known`.

**What we recommend.** Commit `yarn.lock` with the `package.json` files that produced it, and keep
the `packageManager` pin on the Yarn line that writes it.

**Why.** The lockfile records the versions Yarn installs; a pin of another line may rewrite it on
the next install.

### Yarn scope

Neither Yarn format marks development packages, so Audit computes scope. Each workspace member's
`dependencies` and `optionalDependencies` are production roots and its `devDependencies`
development roots; a member's own `peerDependencies` are not roots. A package any production
root reaches is production, also when another member declares it for development. The project
records `scope_rule` `manifest roots and lockfile graph`. A locked package no declared root
reaches, usually a peer the package manager installed, stays production with the limit
`N locked packages are reached from no declared root, likely installed peers; their scope is not known and they are reported as production`.
The HTML report flags this rule as a **Note** in each Yarn project's sections: its
package section and its member and selected-copy tables. npm,
pnpm, Python and PHP projects carry no such note.

**What we recommend.** Treat an unreached package as production until you have checked why it is
locked.

**Why.** Calling it development would hide it from `--scope prod` on no evidence.

### Yarn registries and other entries

For a Yarn project only, Audit reads Yarn's registry settings without saving them: `.yarnrc`
(`registry`, `@scope:registry`) and `.yarnrc.yml` (`npmRegistryServer`, `npmScopes`) in the
project, its parent directories and the home directory, and `YARN_` variables that name a
registry. npm and pnpm projects do not read them. A setting that
names another host, or a file that cannot be read, marks the project's packages as not from the
public registry; the run saves only that fact, never a URL. A package from a private registry or
an offline mirror is still examined and counted. Entries that are not registry copies are treated as
[Yarn local, git and URL packages](#yarn-local-git-and-url-packages) says. A Yarn 2 or later `patch:` entry counts as
the copy it patches, with the limit `N patched copies: advisories are matched on the unpatched version`
when the project patches it itself. A `defaultProtocol` other than `npm:` adds a limit, because
ranges without a protocol are then not resolved. Audit reads it as Yarn does: from
`YARN_DEFAULT_PROTOCOL`, else from the nearest `.yarnrc.yml` that sets it, in the project, its
parent directories or the home directory. If a `.yarnrc.yml` cannot be read, the limit is
`.yarnrc.yml could not be read; defaultProtocol is not known` and those ranges are not resolved
either.

**What we recommend.** Keep private packages on a registry, and review patched copies by hand.

**Why.** A registry name and version is what an advisory names. A patch can change the code an
advisory describes.

### Yarn local, git and URL packages

Audit reads these packages from `yarn.lock` only. It opens no file in a local package's
directory and fetches, clones or builds no git or URL source.

- **`file:` and `portal:` directories** are followed: the dependencies `yarn.lock` records for
  them are walked, so the registry packages they bring in get the scope, paths and members of
  whoever declares the local package. A local package is located `name@protocol:path`, for
  example `zz-lib@file:vendor/zz-lib`. In Yarn 2 or later the path is joined to the directory of
  the member or local package that declares it, so `link:../../shared` from `packages/a` is
  `shared@link:shared`; a path that leaves the project after the join is not followed. Yarn 1
  writes the path from the lockfile's directory, whichever `package.json` declares it, so the
  path is the recorded one, cleaned; a `..` leaves that directory and is not followed. A bare
  `./` range counts as `file:`. Yarn 1 declarations are matched to their keys after Yarn's own
  path rewrite, so `file:../shared` in `packages/a` is `file:packages/shared`, and a local
  package's own `file:` or `link:` dependency, which Yarn 1 records relative to its cache copy,
  is the one local package of that name (a gap when there are several). A local package is not
  public, gets no candidate and is not in the SBOM, as a workspace member is not. Discovery does
  not list its directory as a [project of its own](discovery.md#projects-and-workspaces) unless
  it keeps its own lockfile.
- **`link:` packages** are followed with no dependencies, because Yarn installs none for them,
  and have no version.
- **Git and URL packages** are listed in the SBOM by name and version with their origin and, for
  git, their commit, but with no package URL and no URL. A git package is a git protocol, a
  hosted shorthand, a `.git` or `#commit=` URL, a GitHub, GitLab or Bitbucket repository URL, or
  the GitHub codeload tarball Yarn 1 writes for a shorthand; any other URL is a URL package.
  OSV-Scanner matches a URL tarball by name and version and a git package by commit when it can,
  and a match is recorded with the scope and paths of whoever declares the package (production
  with unknown paths when no declared root reaches it). Their own dependencies are not walked,
  each edge to one is `unsupported_resolution`, and the project gets the limit
  `N locked packages come from git or a URL; their own dependencies are not followed`.
  GitHub Packages and GitLab package-registry tarballs are URL packages for now, because their
  layouts are not recognized as registry releases.
- **Not read:** `exec:`, a `file:` tarball (`.tgz`, `.tar.gz`, `.tar`), a local path that is
  absolute, is `.` itself, or has a backslash, a colon, a control character or a leading `~`; a
  Yarn 1 lockfile key whose path still has a `..` segment after Yarn's rewrite, because it then
  leaves the project; a Yarn 2 or later path that leaves the project once joined, or whose declarer is no
  workspace or followed local package of the lockfile; any other protocol; and a patch whose
  base entry is absent. They have no node, each edge to one is
  `unsupported_resolution`, and the project gets the limit
  `N locked packages are not read (exec:, a file: tarball, a local path Audit does not follow, another protocol or a patch without its base); they are not in the inventory`.

**What we recommend.** Keep local packages inside the project, and replace git and URL
dependencies of production code with registry releases where you can.

**Why.** A path Audit can check from the lockfile alone gives the same result on replay, with no
checkout. A git or URL package's own dependencies are not in a registry release Audit could read.

### Yarn cross-check

Audit compares OSV-Scanner's output with its own reading of `yarn.lock`. If OSV-Scanner lists no
row for a registry package the lockfile holds, the project is `failed` with
`OSV-Scanner did not examine N locked packages`, and the vulnerable packages it did report are
kept. An `osv-scanner.toml` beside `yarn.lock` is used by OSV-Scanner and named in the limits; if
it removes a package from the output, the reason ends `; osv-scanner.toml may exclude them`.
OSV-Scanner exit code 128 is a clean result only when the lockfile holds no registry package.

**What we recommend.** Fix the reason and run again before reading a failed Yarn project as clean.

**Why.** A scanner can skip an entry it does not parse and still exit successfully; the
cross-check turns that into a stated failure.

### Yarn drift and resolutions

A `package.json` declaration that `yarn.lock` does not hold is listed in `manifest_drift` and adds
the limit `N package.json declarations are not in yarn.lock`; the project stays audited from the
lockfile. `resolutions` are read from the root `package.json` only, as Yarn reads them. A
member's `resolutions` add the limit `resolutions in a workspace member are not applied by Yarn`.
A dependency key that is not a package name, such as a URL or a path, is not read or saved and
adds the limit `N package.json dependency names are not package names; they are not read`.

**What we recommend.** Run the [Yarn command](../../install-tools.md#create-a-lockfile) and commit the
updated lockfile when drift is reported.

**Why.** The drifted declaration is not what Yarn installed, so Audit cannot say what it would
reach.

### Yarn copies

A Yarn project's installed copies are its locked resolutions: one copy per package name and
version, located as `name@version` in `remediation.json`, whatever the number of ranges that
resolve to it. Two versions of one package are two copies, and only the version an advisory
affects is `affected`. A copy is public when it comes from the public registry; a project patch
is one copy that is not public. Each copy names the workspace members that reach it and their
scope. A copy no declared root reaches names no member and is production, as in
[Yarn scope](#yarn-scope).

The copy graph follows each member's declarations through `yarn.lock` as Yarn resolves them,
with the root `resolutions` that name a package. A `file:`, `link:`, `portal:` or relative
`patch:` range is followed to the entry Yarn wrote for the member or package that declares it,
so two members that declare the same relative range each reach their own entry, and a followed
local package is a node of its own. An edge Audit cannot follow is a gap and makes
the assessment `partial` with its reason: `unsupported_resolution` for a git or URL package or an
entry that is not read ([Yarn local, git and URL packages](#yarn-local-git-and-url-packages)); `missing_snapshot` for a declaration
`yarn.lock` does not resolve, such as drift or a range left unresolved by `defaultProtocol`; and
`overrides_incompletely_captured` instead when a `resolutions` entry Audit does not apply, such as
`parent/child`, may be what resolves it. An optional peer that is not installed is not a gap.
Yarn's built-in patches change nothing.

**What we recommend.** Read a `partial` assessment's reasons before relying on its copy counts,
and replace git and URL dependencies of production code with registry releases where you
can.

**Why.** A copy is what is installed and what a fix changes. An entry Audit cannot follow is
stated, so no copy is counted as cleared or safe on a guess.

The [usage scan](../../guides/recommendations.md#usage-scan) reads a package's commands and install
scripts from the installed `package.json` under `node_modules`, of the member and then of the project
root; a `preinstall`, `install` or `postinstall` script adds `has_install_script`. When no installed
package can be read, the lockfile decides:

- **Yarn 4 or later:** `yarn.lock` has a `bin:` block for each package with commands. No block means
  no command. Example: `node-serialize` has no `bin:` block and nothing references it, so it is
  `not-found`, and the plan can say `remove-unused`.
- **Yarn 1 to 3:** the lockfile is not used for this. A dependency with no reference is
  `inconclusive` with `bin_unknown`.

No `yarn.lock` records install scripts. If the package is not installed, its `remove-unused` row
therefore carries the note `install_script_unknown` in `dependencies.jsonl`. Read `scripts` in the
published `package.json` before you remove it.

### Yarn candidates and runtime

A Yarn project gets candidates, recommendations and a plan as an npm project does, from the
npm registry and only for public copies; with a private registry configured, no package name is
sent and the candidates are held with `registry_ineligible`. The root `resolutions` act as
[overrides](candidates.md#yarn-resolutions), and `npmMinimalAgeGate`, or Yarn's default when
Yarn 4.15 or later is known to install the project, sets the project's
[release age](candidates.md#release-age). Commands are written for Yarn 1 and Yarn 4 only where
a recorded run of real Yarn confirmed them, for the line digest.md names; any other action keeps
its target with a `command_reason`, as in [Yarn commands](planning.md#yarn-commands). A copy no declared root reaches stays affected and
unplanned with `selectors_unavailable`, because no change Audit can name reaches it. Runtime
lifecycle rows have runtime `node`, locked database drivers are inventoried from `yarn.lock`, and
`--package-freshness` checks the packages the members declare. `yarn.lock` records no `engines`,
so a target's Node requirement is read from the registry, not from the lockfile.

**What we recommend.** Check that `yarn --version` in the project gives the line digest.md
names, run the commands of the plan in a trusted checkout (or apply the target by hand where there is
none), then run Audit again on the new lockfile.

**Why.** The targets and routes are the same for every Node package manager; only the command
differs, and Audit writes a command only for a template a recorded run confirmed on that line.

## Maven

See [Maven setup](../../install-tools.md#maven) and [OSV-Scanner setup](../../install-tools.md#osv-scanner).
Audit runs neither Maven nor any code of the project, and writes nothing into it.

### Maven projects and modules

A `pom.xml` that no other `pom.xml` lists as a module is a project. The files that it lists, also in a
profile, are its members, named by their directory. A module that a profile lists and that has no file
is named in the limits. Audit follows no link, and it reads no file over 64 MiB, without read permission or with a name that is too long.
A limit counts the parents and modules that it could not read for such a reason, and the parent is then looked for among the project's modules and on Maven Central. A `pom.xml` or a parent file over 8 MiB that Audit does read makes the project `failed`; the reason names the file and the bound. A `pom.xml` below a directory named `target` is a copy that a build wrote and is
ignored. In a directory with a `pom.xml` and Gradle files, the Maven project is audited. A directory with
Gradle files only is `unsupported` without a [supplied inventory](#inventory-that-the-build-wrote).

The project is `failed` when a listed module has no file or is a link, when a module is outside the project's
directory, when two listed files are in one directory, or when files list each other. The reason names
the module. It is also `failed` when a `pom.xml` of the project cannot be read as a project, for example for a
closing tag too many. The reason names the file. Audit does not check whether Maven would build the file. It
reads every `pom.xml` that is one XML project, also one that Maven itself would refuse: it reports what the file
declares and names each declaration that it could not read, for example a dependency in a misspelt list. The
project is then `failed`, with the packages that could be read.

**What we recommend.** Audit the directory of the topmost `pom.xml`, so that every module and parent is
in the target.

**Why.** Maven builds the modules together, and a module can take its versions from a parent beside it.

### Maven packages and versions

Audit works out the packages of each module as Maven does: parents, `dependencyManagement`, imported
BOMs, properties, exclusions, optional dependencies, scopes, version ranges and relocations. It reads
the `pom.xml` files of the target and Maven Central, and no other repository. Two modules can use two
versions of one package; both are reported.

- **Development** is a package that has the scope `test` in every module that holds it.
- **`provided` and `system`** count as production, and a limit counts them.
- **Profiles.** Audit applies the profiles that are active by default, and those for a JDK, with the Java
  level that the project states. A limit counts the others. Another limit counts the profiles in the
  POMs of dependencies that depend on the computer that builds, its Java version or a property.
- **A package with a POM that Maven cannot use** is listed without its dependencies, as Maven installs
  it. A limit counts these packages, also one that was read and then lost to another version.
- **A module that another one requires with a range.** Audit takes the version from the project's own
  versions only and does not ask Maven Central which versions the range could mean. A limit counts these modules.
- **What Maven Central is asked about your own names.** The rule: Audit asks Maven Central about every package
  that a file needs and that is not a module of the same project at the version the project holds. A module
  that your files refer to at its own version is not asked for, with the one exception below. For a package
  that is asked for, the request is one of two kinds:
  - **its POM**, when the file names one version. The path of the request holds the group, the artifact and the
    version;
  - **the list of its versions**, when the file names a range, `LATEST` or `RELEASE`, also for a parent. The
    path holds the group and the artifact.

  So these names of yours are asked for:
  - another version of one of your modules, of your parent or of an imported BOM;
  - a BOM that lies in the target and is no module of the project that imports it;
  - a parent that the child names with other coordinates than the file at its `relativePath` has, or that is
    not at that place. A parent that is at its `relativePath` with the coordinates the child names is read
    from the target and not asked for, also when it is no module;
  - a package that is another project of the same target.

  A parent that is a module of the project is found among the modules, also when it does not lie at the
  child's `relativePath`. **One case is left:** when that parent writes its own `artifactId` with a property,
  it is not found so, and Audit asks Maven Central for it. The project is `failed` when Maven Central does not
  hold it.

  For each vulnerable package Audit also reads the list of its releases, to find a fix target. If one of your
  own modules has the group and artifact of a package with a public advisory, that list is read for its name.
  The scanner sends more: see [what leaves the machine](../../how-it-works.md#what-leaves-the-machine).
  OSV-Scanner sends the name and version of every listed package to OSV, and a module of the project that
  another module needs is among them.
- **Missing packages.** When a declaration cannot be read, or Maven Central does not hold a package,
  the project is `failed` and the reason names them. The other packages and their advisories are kept.
- **No inventory.** When a parent or a BOM is nowhere, or Maven Central cannot be read, the project is
  `failed` without packages.

Audit compares OSV-Scanner's output with the packages, as for [Yarn](#yarn-cross-check): a package that
OSV-Scanner leaves out fails the project and keeps the records found. An `osv-scanner.toml` beside the
root `pom.xml` is used by OSV-Scanner, saved with the run and named in the limits.

**What we recommend.** Read the limits first. Where a build uses a profile or a private repository,
compare with the output of `mvn dependency:tree`.
Build plugins and their dependencies are not audited, because they are not packages of the project; check
them with another tool.

**Why.** A `pom.xml` is no lockfile: the build's settings, properties and repositories can change what
is installed, and Audit sees only the files.

### Maven fix targets

The **fix target** of a package is a version that you can install: the lowest release on Maven Central that
clears its advisories with a fixed version. Audit finds it in three steps:

1. **Releases that may follow the installed one.** They are higher in Maven's order of versions, are stable
   and are of the same kind. `-jre` follows `-jre` and not `-android`; a release without such a word, or
   with one that Maven ignores such as `.RELEASE`, may always follow. A version numbered by date, such as
   `20231013`, follows only another one.
2. **Advisories that decide.** An advisory decides when the affected range that holds the installed version
   ends in a fixed version. When no release of step 1 is outside its ranges, it is set aside.
3. **The target** is the lowest release of step 1 that is outside all ranges of the advisories that decide.

The releases that are [too young](#age-of-a-fix-target) are left out of step 1, so they do not change the target among the others.

The other advisories are listed as unresolved, so a target can leave most advisories of a package open. One of them that names only a last affected version for the installed
version's range does not move the target, also when it names a fixed version for a later range of versions. When the target is above that version, advisory detail can settle it.

Every vulnerable package is counted in one of four limits:

| Limit | What it counts |
|---|---|
| "fix targets were checked only against the advisories of the installed versions" | Packages with a target. OSV-Scanner gives the advisories of the installed version only, so **a target can have advisories of its own**. Audit the project again after the change |
| "an advisory names a fixed version, and Maven Central lists no later stable release of the installed version's kind that clears all such advisories" | Packages without a target that have a named fix. The package can have moved to a new name before the fix (`log4j:log4j`), or the fix has another kind: `guava` 20.0 has no such word, and its later releases have `-jre` or `-android` |
| "for each a release that clears at least one of its advisories is younger than the minimum release age" | Packages without a target that have a release that clears some or all advisories and is [too young](#age-of-a-fix-target). The reports name it |
| "their advisories name no fixed version in the range that holds the installed version, though some can name a fix for a later range of versions" | Packages without a target whose advisories give a last affected version or no end for that range. `report.html` counts each case |

When a target leaves advisories open, or when there is no target, `report.html` names at most one later release beside the package. A **line**
is all releases with the same major number. Audit starts with the line of the target, or of the installed version without one, and goes up. It takes the
first line whose newest release of step 1 is outside the ranges of every advisory listed for the installed version, and names that release. The page also
says when it is a new major version. When no line has such a release, the page names none and says why.

Such a release is no fix target:

- It was compared only with the advisories listed for the installed version, by the ranges that they state. **A later version can have advisories of its
  own**, which this audit did not ask for. Audit the project again after the change.
- Audit does not read when it was published. The page says so when the release can be younger than the minimum release age.
- An advisory that ends in a last affected version does not say that the next release is fixed.

When the page says that no later release clears an advisory, or all of them together, it has asked the saved list of releases, with
those that are too young. Without `raw/` the page has no list of releases and names none. Beside a release that is too young it then
says only how many open advisories name a fixed version.

Each target is worked out for one package alone, so the targets of one project need not fit together. A
plan that fits together is the work of the recommendations, which Audit does not yet make for Maven.

The run saves the release lists and the times that it read, so a replay gives the same targets without the network.

The run knows a new name only when the old package's own file points to it; Maven then installs the new package, and the
limit "moved by its publisher" counts it. `log4j:log4j` has no such pointer, so the reports cannot name its successor.

Audit does not yet count installed copies, look for candidate releases, write an upgrade plan or look up
support dates for Maven, and it does not ask the publishers of the packages. The reports say so and leave the
advisories open. `report.html` gives each package its fix target, or the reason why it has none, and says why a target
leaves advisories unresolved. `digest.md` and `summary.md` count the targets and what they leave open. No flag of `audit ingest` supplies saved scanner output for a Maven project; `audit ingest
--raw` replays a saved run.

**What we recommend.** For a package with a path of one step, change its version in the module that the
path names. For another, look for a newer release of the first package of the path, or set the version in
`dependencyManagement`. Then build, test and run Audit again.

**Why.** An advisory can name a fixed version that was never published under that name. One without a fix for
your release line would otherwise move the package to another major version, which can bring new advisories.

### Age of a fix target

A release of the last hours can be harmful, and nobody has noticed yet. So a release younger than the
[minimum release age](candidates.md#release-age) is not the fix target: 24 hours, or what `--min-release-age` says. It is never
left out without a word, because it can be the only fix for a weakness that attackers already use.

| The case | What the reports show |
|---|---|
| An older release clears the same advisories | The older one is the target. The young one is named with its publish time, the time from which it can be installed, and what it clears |
| An older release clears only some | The older one is the target. The report also names the advisories that the target leaves open and the young one clears |
| Only young releases clear | There is no target. The report says so and names each that clears an advisory more. To take it at once, check it and accept the risk |
| The publish time is not known | The release stays the target, and the report says that it can be too young. Look the time up. When there is no target because of such a release, the report says that an older one can be the target |

`digest.md`, `summary.md` and the run conditions of `report.html` list them under "Fixes too new to install" and "Fix targets of
unknown age", five rows each. They also give the size of both steps: the young release can be a minor step where the target is a major one, and then waiting a day can be the better choice. `report.html` also has the text beside each package, and `findings.json` has all of them in
[`fix.too_new` and `fix.age_reason`](../../findings-schema.md#advisories-and-fixes).

**How Audit reads the time.** Maven Central's list of releases has no time for a single one. Audit uses two times that are never before the publication:

1. When the list of the package last changed. When that is longer ago than the minimum, no release in it is too young, and Audit asks nothing more.
2. Otherwise, when the page of the release's folder was written, such as `.../activemq-client/6.4.1/`. Audit asks only for the releases on which the target depends, for at most ten
   releases of a package. Beyond that, the time is not known. After a read that fails, or takes longer than 30 seconds, the run asks for no other release.

The time that a report gives is mostly minutes, and up to about two hours, after the publication. Maven Central can write the page of an old release again. For as long as the minimum, such a release then looks too young. Audit
does not use the time of the release's POM file: many publishers upload a release days before they publish it, so a new release would look old.

Age is measured against the time of the run, which the run saves, so a replay gives the same answer. The minimum is that of `audit run`: `--min-release-age` of `audit enrich` changes no fix target of a Maven or Gradle project. With `--min-release-age 0` Audit reads no
time and says nothing about age. The check is about the target only, and not about new packages that it brings in. A run saved before Audit had this check also says nothing about age.

### Limits of a Maven or Gradle project

The reports list these limits in the run conditions. Most have a count; the limits on the supplied file, the Java level
and the scopes of the supplied inventory say one thing about the whole project instead. The names behind a count are in the saved
inventory, `raw/projects/<n>/inventory.json`, under `limits[].subjects`, and the run conditions give the path. The packages
behind the counts of fix targets are in `findings.json`. No `audit query` shows them. When an audit finds nothing, the first one that
applies is named after "Not checked:", with the number of the others.

| What was not checked | What you can do |
|---|---|
| Packages that the supplied inventory does not name with one version | Write the inventory again with a current version of the build's plugin |
| What declarations in packages of Maven Central bring in, which Audit could not read | Compare with `mvn dependency:tree` |
| What profiles of `pom.xml` bring in that were not active | If your build activates one, compare with `mvn dependency:tree -P <profile>` |
| What profiles in the POMs of dependencies bring in, which depend on the build | Run `mvn dependency:tree` on the computer that builds |
| What profiles for a JDK bring in, when `pom.xml` states no Java level | State the level in `maven.compiler.release` |
| What profiles bring in whose conditions Audit could not read | Compare with `mvn dependency:tree` |
| Modules that only a profile lists and that have no file | Check out the modules, or remove them from the profile |
| Parents or modules at whose place a link or no regular file is | Put the file itself there; Audit follows no link |
| Whether Maven Central holds a higher version of a module that the project requires with a range | Require the module with `${project.version}` |
| Repositories that `pom.xml` names, because Audit reads Maven Central only | Supply an [inventory of the build](#inventory-that-the-build-wrote) |
| Components of the supplied inventory without a Maven package URL | Audit them with the tool of their ecosystem |
| Whether the supplied inventory belongs to the audited revision | Write it in the same job, from a clean checkout |

The other limits leave nothing unchecked. They say how packages are counted, such as `provided` and moved packages, which Java
level was used, or what is known about [fix targets](#maven-fix-targets). In `report.html` a vulnerable package with the
scope `provided` or `system` has that word beside its scope, and "in part" when another module needs it with another scope. A
replay reads the same inventory and shows the same mark. `audit report` on a folder without `raw/` cannot, and the page says so.

The run conditions also name the source of the packages: "resolved by Audit from `pom.xml`" or
"from the supplied inventory". For a project that failed they say "read by Audit from `pom.xml`".

## Gradle

Audit runs neither Gradle nor any code of the project, and does not read its build files for packages. It reads
`build.gradle` or `build.gradle.kts` for one thing only, [the Java line](lifecycle.md#the-java-line). It audits a
Gradle project from an inventory that the build wrote. The [fix targets](#maven-fix-targets) and their
limits are those of Maven, because the packages come from the same registry.

### Inventory that the build wrote

`audit run --java-inventory <dir>=<file>` audits the project in `<dir>` from a CycloneDX JSON file of version
1.4 to 1.7. A directory with `build.gradle` or `build.gradle.kts` is then a `gradle` project. One with a
`pom.xml` is a `maven` project, and its packages come from the file: its `pom.xml` is not resolved for them. A
module that only such a `pom.xml` lists becomes a project of its own. A directory without such a file, or one
named twice, ends the command before anything is audited.

A flag holds for its own directory only. Three rules follow for a Maven build of several modules:

1. A directory with a flag is audited from its file. A file that names no Maven package with a version makes it
   `failed`; a root that only lists modules has such a file.
2. A root without a flag is resolved with all its modules, also those that have a flag. Such a module is in both
   projects: once from its file, and once as a module of the root. When Audit cannot read one parent or one
   dependency of the root or of a module, the whole root is `failed` and the run is not clean. With a missing
   parent no package of the root is reported, so a module without a flag is not audited. With a missing
   dependency the packages that Audit could read are still reported. The projects with a flag are audited
   either way.
3. Below a root with a flag, each module without a flag is a project of its own, resolved from its own `pom.xml`.

A Gradle directory without a flag is `unsupported`, whatever its root is. The guide has
[what follows for the root](../../guides/running.md#maven).

- **Packages.** Every component with a `pkg:maven/` package URL is one, also inside another component or inside
  the project. One limit counts the components without such a URL. Another counts the Maven packages whose URL
  names no usable version: they are **not audited**, and a clean result says so.
- **What the file leaves out is not audited.** With the Gradle configuration of the
  [guide](../../guides/running.md#gradle), that is each package that is only on a compile classpath, such as one
  declared with `compileOnly`.
- **Development** is a package that the build marked: its component has the property `cdx:maven:package:test`
  with the value `true`. The Gradle plugin of CycloneDX writes it. Only the exact values `true` and `false` on a
  Maven package are a mark, and a package with different values is production. When at least one Maven package
  has a mark, all other packages are production, and a limit says where the split comes from. When none has one,
  as in Maven's own file, all packages are production and a limit says so. An audit with `--scope dev` then finds
  nothing and says what it did not check. The field `scope` of CycloneDX is not read.
- **Paths.** They come from the dependencies of the file. A path can lead through a component that is no Maven
  package, or the file can name no dependency of the project. A limit counts the packages that the project does
  not reach. They have no path, and `directness_unknown` is set for them. In an audit with
  `--scope prod`, a path leads through production packages where there is such a path, and else through the
  development packages that bring the package in.
- **Source.** Audit cannot tell whether the file belongs to the audited revision. A limit gives the name of the
  file and its SHA-256, and the SBOM names it as the source of the packages. No package comes from a build file.
  For a Maven project, discovery still reads the `pom.xml` to find modules and parents.
- **Failures.** A file that is missing, [too large](../../guides/running.md#the-flag-and-its-limits), or no
  CycloneDX JSON, or one without a Maven package that has a version, makes the project `failed` without packages.

The run saves the packages and their dependencies, the name of the file and the names of up to 1,000 components of
each kind that was left out. It does not save the file. A replay needs neither the file nor the target.

**What we recommend.** [Write the inventory](../../guides/running.md#java-inventory-from-the-build) from a clean
checkout of the revision that you audit, in the same job. Include only the classpaths of the application and
its tests: Audit reports what the file lists, also the tools of the build.

**Why.** Only the build knows what a Gradle script resolves to, and running it runs the project's code. That
stays your decision, in an environment that you trust.
