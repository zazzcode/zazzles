# Discovery, projects and scope

[Dependency Audit](../../README.md) · [Rules index](../../rules.md)

[Where findings come from](#where-findings-come-from) · [Repository layout](#repository-layout) · [Projects and workspaces](#projects-and-workspaces) · [Projects and lockfiles](#projects-and-lockfiles) · [Bun projects](#bun-projects) · [Production and development](#production-and-development)

## Where findings come from

Audit uses installed tools for npm, pnpm, Yarn, Python, Composer-based PHP and Maven coverage. Bun
projects are found but [not audited yet](#bun-projects).

| Ecosystem | Detection tool | Advisory source | Role of OSV-Scanner | OSV API role |
|---|---|---|---|---|
| npm | `npm audit` | GitHub Advisory Database through the npm registry | None | Enrich advisories and unresolved fixes |
| pnpm | `pnpm audit` | GitHub Advisory Database through the npm registry | None | Enrich advisories and unresolved fixes |
| Python requirements | `pip-audit` | PyPA advisory data through the PyPI JSON API | None | Enrich advisories and supply severity |
| Python lockfiles | OSV-Scanner | OSV | Detect vulnerabilities and report fix minimums | Enrich advisories |
| PHP | `composer audit` | Packagist advisories from GitHub and FriendsOfPHP | None | Enrich advisories and supply fix targets |
| Yarn | OSV-Scanner | OSV | Detect vulnerabilities in every package of `yarn.lock` | Enrich advisories |
| Maven | OSV-Scanner | OSV | Detect vulnerabilities in every package that the `pom.xml` files resolve to | Enrich advisories; the fix targets stay as OSV-Scanner's output gives them |
| Gradle | OSV-Scanner | OSV | Detect vulnerabilities in every Maven package of the supplied inventory | As for Maven |
| Bun | None yet ([issue 398](https://github.com/zazzcode/zazzles/issues/398)) | None | None | None |

Each advisory has a [source and identifiers](../../findings-schema.md#advisories-and-fixes).
For npm and pnpm, enrichment can add aliases, affected and fixed versions, CVSS and fixing
commits when OSV provides applicable evidence. OSV-Scanner reads supported Python lockfiles
and `yarn.lock` for vulnerability detection. For Yarn, Audit also reads `yarn.lock` itself and
checks that OSV-Scanner examined every registry package it holds; see the
[Yarn rules](ecosystems.md#yarn).

**What we recommend.** Check which system supplied the advisories before comparing results with another scanner.

**Why.** Tools can use different advisory sources and have different rules for grouping packages and fixes.

## Repository layout

Discovery lists projects by directory and ecosystem, including unsupported and excluded projects.
It classifies the [layout and ecosystems](../../findings-schema.md#findings-schema) as empty, single,
workspace or monorepo. The overview links each project to its details.

**What we recommend.** Point audit at the repository root and start with the overview. Set `--ecosystems` for deliberate
scope exclusions.

**Why.** The overview makes mixed-language coverage visible. Discovery errors keep the result incomplete.

## Projects and workspaces

Each lockfile owns one project and its workspace members. Workspace claims come from npm's
`workspaces`, pnpm's lockfile importers, the `workspaces` of a Yarn 1 project's root
`package.json`, or the `@workspace:` entries of a Yarn 2 or later `yarn.lock`. Nested independently locked projects can be separate.
A Maven project is a
`pom.xml` with the [modules it lists](ecosystems.md#maven-projects-and-modules).
A Gradle project is a directory with a Gradle build file and a
[supplied inventory](ecosystems.md#inventory-that-the-build-wrote).
Competing Node lockfiles in one directory or ambiguous membership fail the project. A claimed
member that keeps a lockfile of its own is audited through its owner's lockfile, the one the
package manager resolves it from; the member's own lockfile is not audited and the run
conditions name it, for example `. (npm): workspace member api keeps its own lockfile
api/package-lock.json; it is not audited`, so the run is incomplete. The run records the lock's
size and digest and the member's declarations it lacks, and the [run evidence](evidence.md#run-evidence)
shows it beside the totals it does not change. If the workspace root has
no lockfile, the member's lockfile is the only resolution and the root fails.
A local package whose dependencies the owner's lockfile records is part of the owner's project,
as a member is, and is not a project of its own: a Yarn `file:` or `portal:` directory the
lockfile [follows](ecosystems.md#yarn-local-git-and-url-packages), at the path the lockfile
records from its own directory, and a directory an npm v2 or v3 `package-lock.json` links to and
records with a package entry of its own. A Yarn `link:` package, whose dependencies Yarn does not
install, a directory the lockfile does not record, a local package that keeps a lockfile of its
own and the local packages of an owner that is not audited stay projects of their own. The
Remediation Agent's inventory claims these directories with the same shared rule, so its projects
match the run's. Discovery skips
symlinked directories, marks relevant symlinked inputs unsupported, and ignores package markers
without dependency fields and generated directories such as `.next` and `node_modules`. It also
skips `.zazzles`, where Zazzles keeps its run records and previews.
[Project fields](../../findings-schema.md#projects)

A repeatable `--member <dir>` on `audit run` limits the decision view for each selected
workspace. Audit uses target-relative directories and reports a usage error before the
audit if a directory has no unique workspace owner or member attribution is unavailable.
The selection includes copies reached by a requested member, including shared copies.
Rows keep their whole-project order and numbers. Audit retains actions that clear selected
copies, their prerequisites and their joint-group peers. If clearing a copy requires multiple
removals, the credited row lists the earlier removals as prerequisites. Kept rows show
any members outside the closure those actions affect. Other projects retain their whole views. The native audit,
findings, companion and threshold result keep whole-lockfile coverage.

**What we recommend.** Commit one lockfile per service or workspace root and keep tracked workspace boundaries explicit.

**Why.** A shared lockfile lets the package manager audit the workspace together and preserves the member
associated with each path.

Audit reads the project document of a two-document pnpm lockfile and hashes the entire file.
The run conditions identify the package-manager document and count any advisories exclusive to
its own packages. Non-empty `configDependencies` or ambiguous document structure fail project
discovery. For a workspace member with no lockfile of its own, use the workspace root as
`--target`. Audit reports the owning root before invoking the package manager.

For supported npm, pnpm and Yarn workspace graphs, the reports count affected copies by member,
severity and scope. A member reaches dependencies through its own production, optional and
development declarations, then follows production and optional dependencies through linked
workspace libraries. A production or optional root edge makes the copy production for that
member. A copy is exclusive if only the member and its linked libraries reach it, ignoring
the workspace root when the root is outside that closure. The root remains listed on each
copy it reaches. If the lockfile omits workspace links or the graph cannot identify a
member's root edges, the run conditions explain why member attribution is unavailable.

## Projects and lockfiles

A supported project missing an auditable input appears as `no_lockfile`. A directory with
`yarn.lock` is a Yarn project. Without `yarn.lock`, a regular `.yarnrc.yml` file makes a Yarn
project with `no_lockfile`, and so does a `packageManager` pin such as `yarn@4.19.0` in a
`package.json` that declares dependencies or workspaces (the rule for any Node project). The
reason names the command to create the lockfile. A [Bun project](#bun-projects) is
`unsupported`. In an interactive terminal, audit can offer npm and pnpm lockfile generation with
verified settings; it does not offer it for Yarn, which it never runs. It shows the command and expected writes and
requires `y` or `yes` for each project. CI, `--no-input` and nonterminals skip prompts. Failed
generation advises checking the checkout. [Project status and lockfile](../../findings-schema.md#projects)

**What we recommend.** Use the [lockfile commands](../../install-tools.md#create-a-lockfile) in a trusted checkout, or approve
the displayed operation, then review and commit the changes.

**Why.** Generation resolves versions available today. A committed lockfile preserves the versions that
the next audit will examine.

## Bun projects

Audit does not audit Bun projects yet ([issue 398](https://github.com/zazzcode/zazzles/issues/398)).
A directory whose only Node lockfile is Bun's `bun.lock` or its older binary `bun.lockb`, or whose
`package.json` declares dependencies or workspaces and pins `bun` in `packageManager` with no
lockfile, is a `bun` project
with status `unsupported` and the reason `Bun is not supported yet`. It has no findings, copies,
recommendations or SBOM components, and it keeps the run incomplete (exit 3). Leaving `bun` out of
`--ecosystems` marks it `excluded`, which no longer counts against the run; a run with no audited
project still exits 3.

- **`bun.lockb`.** Audit recognizes Bun's binary lockfile (Bun before 1.2) by its name only and
  never parses its content; a member's Bun lockfile is recorded by size and digest only.
  `bun.lock` and `bun.lockb` together, as a Bun 1.2 migration leaves them, are one Bun project,
  not competing lockfiles. A Bun project is never offered an npm or pnpm lockfile.
- **A Bun lockfile beside another lockfile.** `bun.lock` or `bun.lockb` with `package-lock.json`,
  `pnpm-lock.yaml` or `yarn.lock` in the same directory is a competing lockfile: the project is
  `failed` with the reason `competing Node lockfiles: ...`, under the ecosystem of the other
  lockfile, and its Node dependencies are not audited. A `bun` pin beside another manager's
  lockfile, or another manager's pin beside a Bun lockfile, fails as
  `packageManager conflicts with ...`.
- **A Bun lockfile in a workspace member.** A claimed member that keeps a `bun.lock` or `bun.lockb`
  is handled like any [member lockfile](#projects-and-workspaces): the owner is audited from its own
  lockfile (an owner with no lockfile fails instead) and the member's Bun lockfile is named as not
  audited, which keeps the run incomplete.

**What we recommend.** Keep one manager's lockfile in each directory, and do not create an npm or
pnpm lockfile for a Bun project.

**Why.** A lockfile written by another manager can resolve versions Bun does not install, so its
findings would not describe the project.

## Production and development

The default `all` and the `dev` scope compare an all-dependencies pass with a production pass
against the same lockfile. Audit matches the package name, known version and advisory IDs.
A version installed at both production and development locations is labeled production.
A production result missing from all, a scope flag contradiction, or a match prevented by
missing evidence fails coverage. `prod` uses only the production pass. Effective settings that
could change scope are rejected when audit cannot neutralize them. Counts and the gate follow
the selected [scope](../../findings-schema.md#libraries-and-paths). A Yarn project has one
OSV-Scanner pass over every package whatever the scope, and Audit computes each package's scope
from the members' `package.json` declarations and the lockfile graph
([Yarn scope](ecosystems.md#yarn-scope)).

**What we recommend.** Fix production exposures first. Track development-only flaws alongside build and developer tooling.

**Why.** Build tools still execute on developer machines and in CI. A missing production pass could
otherwise mislabel a production issue as development-only.
