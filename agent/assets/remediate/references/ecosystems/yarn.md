# Yarn

## Which projects are admitted

Intake admits a Yarn project when its committed files show a Yarn line whose
commands real Yarn confirmed and an ordinary install layout:

- the line from `yarn.lock` and the `packageManager` pin is Yarn 1 or Yarn 4;
- any `yarnPath` in the nearest `.yarnrc.yml`, and any `yarn-path` in the
  nearest `.yarnrc`, names a committed release file of that same major inside
  the repository;
- nothing is committed where Yarn keeps install state: no `.pnp.cjs`, and
  nothing at the `cacheFolder`, `pnpDataPath`, `pnpUnpluggedFolder` or
  `virtualFolder` a `.yarnrc.yml` sets, or at their defaults (`.yarn/cache`,
  `.pnp.data.json`, `.yarn/unplugged`, `.yarn/__virtual__`); no such setting
  points outside the repository; and no `.yarnrc` or `.npmrc` sets
  `yarn-offline-mirror`.

Settings count from the project directory, its parent directories and each
workspace member's own directory: a hold from any of them holds the project.

An admitted project's evidence is read as an npm project's: its
recommendations, plan and strategy candidates are available, and a plan may
change its `yarn.lock` and `package.json` without a design. `propose` reads
the admitted projects again from the signed baseline and refuses a plan
without a design that changes any other `yarn.lock`. Follow the
[Yarn steps](#apply-and-verify-yarn-work) to apply and verify
its work.

Any other Yarn project is bound and held. Its evidence is `unsupported` with
recovery `review_capability`, the first reason `yarn_commands_unverified`,
then a second reason, then the assessment's own:

| Second reason | Meaning |
|---|---|
| `yarn_line_unconfirmed` | The Yarn that runs is not known or has no confirmed commands: the lockfile and pin disagree or name Yarn 2, 3 or 5 and later, a `yarnPath` or `yarn-path` names another major, no version or no committed file, a manifest or Yarn settings file cannot be read, or `inspect` ran without the repository |
| `yarn_zero_installs` | The project installs from committed archives, an offline mirror or generated Plug'n'Play code, which a plan may not change without a design |

A held project carries no recommendation and no plan, and its candidates stay
out of the strategy. Record it as a capability hold, plan the other projects
and follow the `edits` of its steps in `audit query plan`, without their
`commands`. Changes to
`.yarnrc.yml`, `.yarnrc`, `.pnp.cjs`, `.pnp.loader.mjs` or anything under
`.yarn/` need a reviewed design.

Held or admitted, a Yarn project's affected copies stay among the original
associations. `init` needs a path grant for each of them, and `finish` is
refused while any Yarn association remains, so a run with a held, affected
Yarn project cannot reach `finish` or an `observed_zero` outcome. The outcome
lists its associations among the current ones; report them as open, never as
cleared.

## Overrides

Write `resolutions` in the root `package.json`, refresh the lock, then
[prove the override](../dependencies.md#prove-an-override).

## Measure a native fix

There is no native fix step for Yarn. Skip that trial and record it.

## Apply and verify Yarn work

Do this only for a Yarn project that inspect admitted (see
[Yarn projects](#which-projects-are-admitted)); a held one gets no plan.

1. In the trial checkout, run `yarn --version` in the project directory. Its
   major must equal the line in the project's `Commands: Yarn <n>` sentence of
   `digest.md`. Enable Corepack first so the `packageManager` pin selects that
   line; without it every Yarn row is held. If the major still differs, run
   nothing: record the mismatch and hold the row.
2. Run the row's commands exactly as printed, from the row's `cwd`, with
   `YARN_ENABLE_SCRIPTS=0` and `YARN_ENABLE_IMMUTABLE_INSTALLS=false` in the
   environment and stdin closed. Add `--non-interactive` to any Yarn 1 command
   you run yourself. The printed commands already keep scripts off.
3. A Yarn 1 refresh row has no command. Delete from `yarn.lock` each entry
   block whose key descriptors all name the package: every descriptor's name,
   the text before its last `@`, equals it. Never delete a block with any
   alias descriptor. Then run `yarn install --ignore-scripts --non-interactive`.
   This is the procedure Audit's harness confirmed (`refresh-entry-delete`).
4. From the Yarn commands, commit only `package.json` and `yarn.lock` files. Tests,
   changed callers and corrected documents go into commits of their own. Leave any other changed
   file, such as `.yarn/install-state.gz`, out of the trial commit. A plan that
   changes `.yarnrc.yml`, `.yarnrc`, `.pnp.cjs`, `.pnp.loader.mjs` or anything
   under `.yarn/`, or the `yarn.lock` of a held project, needs a reviewed
   design; `propose` refuses it otherwise.
5. Verify as for npm: capture Audit on the trial commit, run `outcome` on both
   inventory requests, reconcile with `audit compare` and check that only the
   row's package moved. Check the landed version against the row's target and
   the [cooldown period](../cooldown.md), as for an npm refresh row. Audit saves one
   detector pass for a Yarn project, with scope `all`; intake and the comparison
   accept it for both scopes.
6. With a frozen feed, `verify` and, when every association is cleared,
   `finish`. A real capture has no frozen feed: stop at the
   [unsigned path](../dependencies.md#signed-steps-and-a-real-capture).
