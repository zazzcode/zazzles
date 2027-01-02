# Python

Read the [supervised trial rules](supervised-trials.md) first.

Run the [strict coverage checks](supervised-trials.md#check-both-scopes) on both saved Python scopes.

Compare compiler output bytes with `projects[].passes[].raw_sources` in each
scope. Match the repository-relative `path` and `sha256` for every observed
input, including shared includes. Keep missing or conflicting observations
open. For requirements, `snapshot_sha256` describes normalized detector input.
Check `inputs[].sha256` separately for committed bytes. A matching output
digest cannot authenticate a compiler. A result from generated pins stays
[unsigned](supervised-trials.md) until a trusted issuer binds the committed inputs, compiler, options, environment,
outputs and scopes.

After the [tests work](../tests.md), take the steps in this order: remove what nothing uses, make the plan's updates, upgrade the
Python version, make the updates that need it, and write down the full installed list. Packages that only the list names
are upgraded on it. The plan's updates come before the Python version, because they were chosen for today's version. **Without a
plan,** upgrade the Python version and write down the list first, and then upgrade packages. If the new Python version is held, write
the list down on today's version. The sections below explain the steps.

## Find what nothing uses

[Find out whether anything uses a package](../dependencies.md#find-out-whether-anything-uses-a-package).
Look in four places:

1. Imports, by module name. It can differ from the package name, as `yaml` for PyYAML.
2. Commands in configuration, CI, Dockerfiles and documents.
3. What the used packages need: `Requires-Dist` in their metadata.
4. What is loaded when the application runs its main requests: compare `sys.modules`.

An optional package that changes behavior is used although no code names it. For
example, Flask reads `.env` files only when python-dotenv is installed.

## Upgrade the Python version

Do this only when the [runtime card](../runtimes.md) asks for an upgrade.

1. Install the old packages on the new Python version first. Start the application
   [safely](../behavior.md#run-the-application-safely) and run the tests.
2. Move only the packages that fail there, and record why for each.
3. If the old packages cannot be installed there at all, record that. Move just those
   that fail together with the runtime.
4. [Capture Audit](supervised-trials.md#prove-a-fix) on the new version before the next package change.

## Write down the full installed list

Do this when Audit says that only listed packages were audited. The packages that they
bring in are then unchecked. Audit says this for every requirements file, also for a
complete one.

1. Take each list on its own: production, and development if the project has a list for
   it. Install the list in a clean, throwaway container on the target Python version. It
   holds no passwords or keys. Save the result of `pip freeze`.
   - If the project's list already names every package in the result, each with an exact
     version, that list is complete and needs no new file. Go on with the next list.
   - Otherwise the result is the full list. Put `dev` in the name of the file for
     development, such as `requirements-dev.lock.txt`: Audit reads the scope from the name.
   Before the first change, install each list once in the same way on the old Python
   version, and save its `pip freeze` with the run records. If that version can no longer be
   installed, say so. The first Audit run counted only the listed packages: write that in
   the overview, with the number of packages that the full list added.
2. Audit each full list before and after the upgrades. Audit reads exact versions from a
   file such as `requirements.txt` or `requirements.lock.txt`. It does not check a file
   that is only named with `-c`.
3. Commit each full list, with exact versions, as a separate generated file. The team's
   own list stays as it is and stays readable. The full lists get a draft of their own,
   after the runtime draft, and the package upgrades build on it. With a plan,
   [one rule](../stack.md#what-a-draft-stands-on) says where it stands, because each update changes what it must name. Follow the project's own lockfile tool if
   it has one.
4. Say at the top of the generated file and in the PR how it is made and used. Let the
   image and CI install from it, so that Audit checks what is installed.

## Audit, change and verify

### See which other pins have to move

Before you change a pin in a requirements file or `Pipfile.lock`, read the section "Python pins that
have to move with a recommended release" in `digest.md`. All entries are in
`projects[].requires_moves` of `findings.json`. Audit writes them only with `--remediation-facts`.

- `moves` without a `reason`: change that pin in the same step, to a version inside `range`. Compare
  the range with the pin's own recommended version too: it can be outside. Then take the lowest safe
  version that satisfies both.
- `moves` with a `reason`, or `status` `partial` or `unknown`: Audit could not decide. Read the
  requirements of the release yourself, for the project's Python version and platform.
- Nothing listed at all: it was not collected, or the project has another lockfile. That does not mean
  that nothing has to move.

The list is what PyPI states for the release. It does not find an installed package whose own
requirements exclude the new version, and it does not name packages that the file does not list. Only a
clean install and `python -m pip check` show both.

### Steps

1. Inventory interpreters, platforms, indexes, active markers, extras, groups,
   constraints, includes, hashes and lock producer. Use Audit with
   `--ecosystems python`. Supported locks take precedence over requirements.
   Track skipped companions. OSV-Scanner reads uv.lock, poetry.lock,
   Pipfile.lock, pdm.lock and pylock.toml. TOML development scope is unresolved
   and reported as production. Pipfile develop-only entries are distinguishable.
   Without a supported lock, pip-audit covers listed active exact pins. If Audit
   does not audit a line, or stops at it,
   [look up that package](../dependencies.md#look-up-a-package-that-audit-does-not-check).
   If the file's entry in `projects[].python_inputs[]` of `findings.json` has no
   `output`, or that output lists no package, Audit checked no package of that file,
   also when its summary shows 0 findings: look up every package in the file.
   Do not remove the line to get a clean result.
   [Pin a package from Git](../dependencies.md#pin-a-package-from-git-to-a-commit).
2. For a trusted, already isolated installed environment, preview
   [`pip-audit --fix --dry-run`](https://github.com/pypa/pip-audit).
   Preserve its proposal. Change the owning input and regenerate compiled
   requirements with the repository's compiler and hash policy. Never infer
   a committed fix from a change to a virtual environment.
3. For [uv](https://docs.astral.sh/uv/concepts/projects/sync/), try
   `uv lock --upgrade-package NAME` in a separate trial and verify with
   `uv sync --locked` using the intended groups. For
   [Poetry](https://python-poetry.org/docs/cli/), preview
   `poetry update NAME --dry-run`. Use the original manager for Pipenv,
   PDM and standardized locks. Hold an unknown producer or untrusted origin.
4. Install clean runtime and development environments. Check the resolved
   distribution and every relevant transitive path against the lock. Run
   `python -m pip check` where pip is installed or use the manager's equivalent.
   Run the repository suite, for example `python -m pytest`, and exercise
   imports, startup and changed callers. Re-audit the committed inputs for
   each supported environment, and [prove each fix](supervised-trials.md#prove-a-fix).
   Keep untested marker branches open.
