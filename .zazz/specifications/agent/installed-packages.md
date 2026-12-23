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

The result names the commit, the project, the lockfile's SHA-256 and the declared values. The files that the Audit capture
binds (manifests, lockfile, `.npmrc`, workspace settings and so on, absent ones included) and the tracked files of each local
folder that is installed must equal the committed ones, or the command fails.

### 3.2 What is read

1. The walk starts at `node_modules` of the project and of each workspace member and covers everything below: nested and
   bundled packages, and pnpm's `.pnpm`. Of a member only its manifest and its `node_modules` are read. A local folder that
   is installed and is no member is read whole.
2. A link is followed only inside `CHECKOUT`, and each real directory is read once. A link out of it is not followed and makes
   the list incomplete, as does a link from a `node_modules` or scope folder to a folder that is none.
3. An entry has name, version, path and position. Position `installed` is a folder `node_modules/NAME` or
   `node_modules/@SCOPE/NAME`, a member or an installed local folder; `inside` is any other folder with a `package.json`. The
   name comes from the manifest, so an alias is listed under its real name.
4. At position `installed`, a folder without a manifest or whose manifest has no name is an entry with the folder's name and no
   version. A link `node_modules/NAME` to a folder elsewhere whose manifest gives no name is an entry with the link's name and
   no version, because the application loads the folder under it. At position `inside`, a manifest without a name, such as
   `{"type":"module"}`, is no package. A manifest that cannot be read is an entry with the folder's name and no version. A
   manifest is read as npm reads it: a byte order mark is skipped, keys are matched exactly and the last of two equal keys
   counts.
5. All reads go through a handle on `CHECKOUT`, also when a link changes during the walk. Only regular files are opened. A name
   or version that is not valid for npm is not copied; the entry then has the folder's name and no version. Paths are cleaned
   of control characters.
6. Limits: 1 MiB for a manifest, 200,000 entries, 2,000,000 files and directories. Beyond a limit, or when the result is larger
   than `outcome` can read, the command fails.

### 3.3 Complete

`complete` is true only when every link is as in 3.2 and the install matches the lockfile. Supported are npm lockfiles 2 and 3
and pnpm lockfile 9. Others, and Yarn, are refused.

- **npm:** each lockfile entry under `node_modules` is on disk at its path with its name and version. A link is compared with its
  target. When that target is the committed folder that the lockfile names, another version is only listed in `lock_differs`:
  the commit says what is in it, and `npm ci` accepts a lockfile that was not refreshed after a version bump.
- **pnpm:** each lockfile package is on disk with its name and version in a folder of its own, `.pnpm/*/node_modules/NAME` or a
  hoisted `node_modules/NAME`. A copy inside another package does not count, so a hoisted layout that nests a second
  version is incomplete. Each lockfile package needs a folder of its own.
- A field that the lockfile does not have is not compared. Build metadata, as in `1.2.3+build.5`, is not compared either: the
  registry drops it, but the manifest in the archive keeps it.
- An entry that is not on disk is listed in `not_installed`. It is allowed only when the lockfile marks it optional. A missing
  development package, as after `--omit=dev`, makes the list incomplete; npm's mark `devOptional` is one of these.
- An entry with another name or version on disk makes the list incomplete. The exception is npm's entries inside a package
  that declares bundled dependencies, because the lockfile can be wrong there. The disk counts; the difference, also
  a copy that is gone, is listed in `lock_differs`. When the bundling package itself is not on disk, its copies are in
  `not_installed`. The project, its members and local folders are no such packages: npm installs what they bundle from the
  lockfile.

`reasons` says in words what made the list incomplete.

## 4. Use in `outcome`

`remediate outcome REPOSITORY BEFORE.json AFTER.json [INSTALLED.json ...]`, one list for each project at most.

A list is used only when its commit is the after-commit and its project and lockfile hash are those of the after-capture.
Otherwise the command fails. For each project with a list:

### 4.1 Clearing an unpaired association

The npm registry returns only the ranges that match the versions it is asked about. So Audit's saved ranges say nothing about a
version that the changed lockfile does not have. An association that step 1 explains counts as cleared only when all of
these hold:

1. The list is complete.
2. The changed capture does not report the advisory, and Audit does not doubt its identity (`locked_copies_affected: none`).
3. Every range that either capture saved for the advisory, under any of its linked IDs, can be read.
4. Every entry of the package in the list, at either position, has a version that the changed lockfile also has for a copy from
   a registry, so that Audit asked about it, and that lies outside all these ranges. Build metadata (`+...`) is not compared.
   A missing or unreadable version, or a prerelease, leaves the association undecided. So does an entry without a valid name,
   which can be any package.
5. No entry in `not_installed` is this package with a version in one of these ranges or one that cannot be compared, and none
   declares this package as bundled.

`cleared_by_installed` lists each such association with the versions, ranges and platform. `cleared`, the package rows and
`state` include them. An association that stays undecided although a list was given names the first condition that failed, in
`installed_reason` of its `unpaired_copies` entry, with the path of the copy for condition 4.

### 4.2 Copies that the lockfile does not show

For each package with an advisory that either capture saved, the entries whose version the changed lockfile does not have from
a registry are compared with all saved ranges of that package. For the versions it has, Audit has already answered.

- In a range: listed in `installed_affected` with its path, the range, the capture it is from and the advisory IDs. `state` is
  `findings_present`.
- Not in a range, or not comparable: listed in `installed_unknown` with its path, because nobody asked about that version.
  `state` is then at best `inconclusive`.

This holds for an incomplete list too, and also when Audit paired and cleared every association. `cleared` still counts what
Audit paired. `unchanged_control` stays as it is.

An entry without a valid name is always listed in `installed_unknown`. Each entry there names its reason. A clean result must
be true, so one such copy is enough for `inconclusive`; what was cleared for other packages, and for the same one by Audit's
own pairing, stays cleared. The cost: a framework that ships compiled copies without a version, such as Next.js with `cookie`,
does not reach `observed_zero` with a list when one of those packages has an advisory.

A list that is not complete is named in `installed_incomplete` with its reasons, and `state` is then at best `inconclusive`: it
was given to show the whole install, and does not.

### 4.3 What does not change

- `comparison` and its receipt, `audit compare`, `trials`, `compare`, `verify` and `finish`. No signed step reads a list, so
  none becomes weaker or stronger.
- `complete` stays `false`.
- Without a list the output is that of step 1.

## 5. What it cannot see

The guide says this, and the list carries it as `not_covered`:

- other platforms and runtimes than the declared one, and what optional packages that were not installed contain; those that
  declare bundled dependencies are named;
- code copied into a package without its own `package.json`, with one that has no name, or in an archive or another file;
- copies in the source of the application or its members;
- files that install scripts would download, when scripts were off;
- advisories that Audit did not save: for packages it did not report, and for versions that the lockfile does not have;
- an old install from an archive that changed but kept its name and version;
- Yarn projects, Plug'n'Play included;
- whether the declared values are true, and whether the application loads a copy.

## 6. Acceptance

| AC | Case | Proof |
|---|---|---|
| 1 | The cases of section 1 are found, with npm and pnpm layouts | Test on made-up trees with the layouts of the real installs; one real run in a container, reported in the pull request |
| 2 | Another commit, lockfile or manifest: refused | Test |
| 3 | Link out of the checkout, missing development package, old install, a bundled copy in place of a missing package: incomplete with a reason. A link cycle ends. A member without a version and a pnpm `file:` package are complete. A changed local folder is refused | Test |
| 4 | Unpaired association, complete list, no copy in a range: cleared, up to `observed_zero`; with each condition of 4.1 taken away: undecided with the reason. An uninstalled optional package that bundles something else does not block | Test, end to end for the main cases |
| 5 | A hidden copy in a range: `installed_affected` with its path and `findings_present`, also when everything was paired. A hidden prerelease, other version or copy without a version: `installed_unknown` | Test, end to end for the main cases |
| 6 | Without a list the output is that of step 1; `comparison` is the same with and without one | Test |
| 7 | The saved captures of the real run with a real install of its last commit | Run, reported in the pull request |
| 8 | The user guide says how to make the list, what it proves and what it cannot see | Read |
| 9 | A named pipe called `package.json`, a name with control characters, a byte order mark, a folder without a manifest and a link out of the checkout are handled as in 3.2 | Test |

Two pull requests on top of step 1: the command, then its use in `outcome`.

## 7. Out of scope

- The `remediate` skill's cards.
- Running the install or the container.
- Several lists for one project, one for each platform.
- Python and PHP.
