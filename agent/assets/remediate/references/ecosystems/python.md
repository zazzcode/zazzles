# Python

Read the [supervised trial rules](supervised-trials.md) first.

Run the [strict coverage checks](supervised-trials.md#check-both-scopes) on both saved Python scopes.

Compare compiler output bytes with `projects[].passes[].raw_sources` in each
scope. Match the repository-relative `path` and `sha256` for every observed
input, including shared includes. Keep missing or conflicting observations
open. For requirements, `snapshot_sha256` describes normalized detector input.
Check `inputs[].sha256` separately for committed bytes. A matching output
digest cannot authenticate a compiler. Keep generated pins held until a
trusted issuer binds the committed inputs, compiler, options, environment,
outputs and scopes.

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
