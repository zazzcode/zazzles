# `remediate installed`: what an install really contains

## 1. Capability

A lockfile need not show every copy of a package that an install puts on disk. `remediate installed` lists the packages that
are really there. `remediate outcome` takes that list as optional input: it can then settle associations that Audit could not
pair, and it reports affected copies that the lockfile does not show.

The owner accepted this on 2026-12-23, together with
[the explanation of unpaired copies](outcome-several-copies.md), which stays the answer without a list.

### Evidence

Real installs with npm 11.21.3 and pnpm 11.25.0, from a local test registry, in a container without network:

| Case | In the lockfile | On disk |
|---|---|---|
| npm: folder renamed after locking | `other` | `dist/package.json` says `leaf` |
| pnpm: bundled package with its own bundled dependency | only the direct one, `mid` | `nested/node_modules/leaf` 1.5.0 |
| Archive with an undeclared inner copy | not in pnpm's lockfile | `undeclared/node_modules/leaf` 1.5.0 |
| Copy in a source folder of a package | not in either lockfile | `vendored/dist/vendor/leaf` 1.5.0 |

Reviews of the earlier approach also showed, with npm 12.2.0, that a declared bundled copy can be missing from the lockfile or
stand there with an old version, when the install that wrote it had left out the bundling package. Every one of these copies
has a `package.json` with name and version on disk.

## 2. Where it belongs

In `remediate`, not in `audit`. Audit reads committed files and installs nothing. Its evidence names `installed_inventory` as
something it does not observe, with the framework as owner, and
[Audit 18](../audit/18-reviewer-evidence.md#owner-decisions-2026-12-12), decision 1, keeps it there. Audit's output does not
change.

## 3. The list

`remediate installed REPOSITORY REVISION CHECKOUT INSTALL.json`

- `CHECKOUT` is the directory that was installed: a clean checkout of `REVISION` in a throwaway container, without secrets,
  with install scripts off where the project allows it. The command does not install. It runs no project code and no package
  manager, uses no network and writes nothing but its result to standard output.
- `INSTALL.json` says what the files cannot show: `project` (as `npm:.`), `platform`, `runtime`, `command`, `scripts`
  (`off` or `on`). These are copied to the result as `declared`.

### 3.1 Binding

The result names the commit, the project, the lockfile's SHA-256 and the declared values. The lockfile, the root manifest and
the members' manifests in `CHECKOUT` must equal the committed ones, or the command fails.

### 3.2 What is read

1. The walk starts at `node_modules` of the project and of each workspace member, and covers everything below, nested and
   bundled packages and pnpm's `.pnpm` directory included.
2. A link is followed only to a directory inside the project, and each real directory is read once. A link out of the project
   is not followed and makes the list incomplete.
3. Every `package.json` with a name is one entry: name, version, path and position. Position `installed` is a directory
   `node_modules/NAME` or `node_modules/@SCOPE/NAME`, or a linked directory; `inside` is any other place in a package.
4. A manifest without a name, such as `{"type":"module"}`, is no package. A manifest that cannot be read makes the list
   incomplete at position `installed`, and is only listed at position `inside`.
5. Limits: 1 MiB for a manifest, 200,000 entries, 2,000,000 files and directories. Beyond a limit the list is incomplete.

### 3.3 Complete

`complete` is true only when nothing in 3.2 made it incomplete and the install matches the lockfile:

- **npm:** each lockfile entry under `node_modules` is on disk at its path with its name and version.
- **pnpm:** each lockfile package is on disk with its name and version, in the virtual store or in a hoisted layout.
- An entry that is not on disk is listed in `not_installed`. It is allowed only when the lockfile marks it optional.
  A missing development package, as after `--omit=dev`, makes the list incomplete.
- An entry with another name or version on disk makes the list incomplete: the install is old, or the archive carries another
  name. The exception is a copy inside a package that declares bundled dependencies, because npm's lockfile can be wrong
  there. The disk counts, and the difference is listed.
- Yarn: no list. The command refuses the project, and `outcome` leaves it undecided.

`reasons` says in words what made the list incomplete.

## 4. Use in `outcome`

`remediate outcome REPOSITORY BEFORE.json AFTER.json [INSTALLED.json ...]`, one list for each project at most.

A list is used only when its commit is the after-commit and its project and lockfile hash are those of the after-capture.
Otherwise the command fails. For each project with a list:

### 4.1 Clearing an unpaired association

An association that step 1 explains counts as cleared only when all of these hold:

1. The list is complete.
2. The changed capture does not report the advisory, and Audit does not doubt its identity (`locked_copies_affected: none`).
3. Every range that either capture saved for the advisory, under any of its linked IDs, can be read.
4. Every entry of the package in the list, at either position, has a version outside all these ranges. A missing or
   unreadable version, or a prerelease, leaves it undecided.
5. No package in `not_installed` declares bundled dependencies: another platform could install a copy that nobody saw.

`cleared_by_installed` lists each such association with the versions, ranges and platform. `cleared`, the package rows and
`state` include them. Without a list, or when a condition fails, the result is that of step 1.

### 4.2 Affected copies that the lockfile does not show

Each entry whose version is in a range of an advisory that either capture saved for that package is compared with the current
associations. When none names that package, version and advisory, it is listed in `installed_affected` with its path, range and
advisory IDs, and `state` is `findings_present`. This holds for an incomplete list too, and also when Audit paired and cleared
every association. When the changed capture still has the advisory, its ranges count, not the older ones.

### 4.3 What does not change

- `comparison` and its receipt, `audit compare`, `trials`, `compare`, `verify` and `finish`. No signed step reads a list, so
  none becomes weaker or stronger.
- `complete` stays `false`.
- Without a list the output is byte for byte that of step 1.

## 5. What it cannot see

The guide says this, and the list carries it as `not_covered`:

- other platforms and runtimes than the declared one, and optional packages that were not installed;
- code copied into a package without its own `package.json`, or minified into another file;
- files that install scripts would download, when scripts were off;
- advisories for packages that neither capture reported: the list is checked only against advisories Audit saved;
- Yarn projects, Plug'n'Play included;
- whether the declared values are true, and whether the application loads a copy.

## 6. Acceptance

| AC | Case | Proof |
|---|---|---|
| 1 | The cases of section 1 are found, with npm and pnpm layouts | Test on made-up trees with the layouts of the real installs; one real run in a container, reported in the pull request |
| 2 | Another commit, lockfile or manifest: refused | Test |
| 3 | Link out of the project, unreadable manifest, missing development package, old install, limit: incomplete with a reason; a link cycle ends | Test |
| 4 | Unpaired association, complete list, no copy in a range: cleared; with each condition of 4.1 taken away: undecided | End-to-end test |
| 5 | A hidden affected copy: `installed_affected` with its path and `findings_present`, also when everything was paired | End-to-end test |
| 6 | Without a list the output is that of step 1; `comparison` is the same with and without one | Test |
| 7 | The saved captures of the real run with a real install of its last commit | Run, reported in the pull request |
| 8 | The user guide says how to make the list, what it proves and what it cannot see | Read |

One pull request on top of step 1: about 16 files, some 500 lines of code without tests.

## 7. Out of scope

- The `remediate` skill's cards.
- Running the install or the container.
- Several lists for one project, one for each platform.
- Python and PHP.
