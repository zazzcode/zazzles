# Python and PHP rules

[Dependency Audit](../../README.md) · [Rules index](../../rules.md)

[Python](#python) · [PHP](#php)

## Python

### Pinned requirements

Audit accepts exact `==` pins with optional extras, environment markers, and hashes. It checks
local `-r` and `-c` includes before passing a flattened snapshot of exact pins and markers to
pip-audit. It retains the original files, including hashes, in raw evidence. Wildcards, ranges, direct
URLs, editable installs, and unsafe includes leave coverage incomplete. Constraints alone add no packages.

**What we recommend.** Commit a fully pinned file from `pip-compile`, `uv pip compile`, or `pip freeze`.

**Why.** A snapshot of known versions keeps the tool from resolving dependencies or executing build code.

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
unresolved advisories.

**What we recommend.** Read `fix.unresolved` before adopting a candidate and rerun the audit after updating the lockfile.

**Why.** An advisory can reappear in a later release line. An upgrade supported for one advisory can leave
another affected.

See the [findings schema](../../findings-schema.md#python-inputs) for the Python evidence fields.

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
