# 09 Installation and recovery

## Capability and scope

Requires 08.

## Implementation contract

Install one complete bundle. Emit a versioned ownership manifest with an exact executable allowlist. Preserve modified managed files and run records.

Install the same self-contained agent guides in the primary skill and the target root
under `.zazzles/docs/remediation/`. The setup guide must route to the local entry,
including when the Zazzles checkout is absent. Repeating the generated update command
refreshes the same bundle. Verify identical card content, dry run, managed rollback
and retention of local notes. Public architecture and user flows live under
`docs/agent/`. Development contracts remain under `.zazz/`.

Build the matching Agent and Audit commands from the trusted checkout during
installation. Install private host executables and a hash-checking launcher under
`.zazzles/bin/`. Keep binaries out of version control. Stage, verify and remove
them under the same ownership and conflict rules as managed guides. Prove operation
without a Zazzles checkout in the target, refusal of a substituted executable,
and the external runtime boundary for native writes. Keep actor credentials,
application runtimes and live service permissions under operator control.

## Acceptance

Disposable shell runs cover dry-run, unattended repeats, collision, fresh installation and recovery with local modifications retained.

First publication must never overwrite a late collision. Stop after publication
and verify the next write can reconcile without relaxing foreign hardlink checks.

## Isolate installer tests

Keep automatic root detection inside each temporary target, even when the
temporary directory is inside another Git checkout. Preserve explicit path,
real repository and linked worktree marker tests. Leave production root
detection unchanged. Run `TestInstallerFixtureInsideRepository` and the
installer suite with a temporary enclosing Git marker. Check that the
enclosing directory receives no guides, commands or installation state.

## Portable setup instructions

Keep local source and target paths out of both generated guide variants.
For the same inputs and setup mode, require identical guide bytes across
install directories. Run the documented refresh command from the target
directory with a trusted installer path supplied by the operator. Exercise
spaces and quotes in that path, refuse an unset path and preserve the
separate guide option. Check preview, upgrade, verification and rollback
with existing ownership rules. Keep project files and caller evidence intact.
Run `go test ./agent/install -count=1` for `TestPortableSetupGuide` and
the lifecycle checks, including `TestUpdateAndRollback`.

## Install from a clone

Teams commit the installed guides. The ownership state in
`.zazzles/install-state/` and the executables stay out of Git. So in a clone
the installer sees files that it does not own, and refuses to install or
update. A pull that brings a newer framework into an installed checkout has
the same problem.

**Record.** Installation writes `.zazzles/bundle.json`, a managed file that
belongs in Git. It holds a schema version and the SHA-256 of each managed file
that belongs in Git except itself. It names no executable, path of a machine, time or person, so macOS and Linux write the
same bytes. For this reason it does not hold the bundle ID of the ownership
state, which covers the executables. It has no digest over the list either:
whoever changes the list can compute it.

**Adoption.** When the record on disk is valid and is not the one this machine
installed, `install` and `remove` own a shared file whose bytes match the
record or this machine's own state. A target can keep some files out of Git,
and a pull or merge can leave an installed file behind, so the state still
counts. The transaction saves these files, so recovery works as for any other
update.

1. A file with the recorded bytes and mode can be updated, or removed when the
   new bundle does not have it.
2. A file with other bytes is a conflict. The message names the path and says
   that it was edited after installation. Install and verify list all
   conflicts, not only the first one. One rule leads out of every
   conflict, also when the edit is committed: move or delete each listed file,
   then run the same command again. It holds for changed rules in
   `.zazzles/.gitignore` too. So a missing managed file is no conflict for a write, in a clone and
   in an installed checkout. It is created like a new file, which never
   replaces a file that appears meanwhile. `verify` still reports it.
3. Executables are never adopted. Without a record, files that the ownership
   state does not list stay refused, identical ones included.
4. `remove` deletes adopted files with the recorded bytes and preserves and
   names the edited ones, as in an installed checkout.
5. Adoption adds no rollback archive, because the committed bundle has no
   executables to restore. `rollback` works after the next update. It refuses
   while the committed files come from another installation.
6. `verify` says to run `install` when the framework is committed but not
   installed on this machine, or when Git brought other framework files.

**Modes.** The installer reads exactly `0664` as `0644`, for shared files only.
Git keeps only the executable bit, so both are the same committed file, and
`umask 002` is a common default: a refusal would come back with every file
that Git writes. It would protect nothing, because the directories of the same
clone have the same group access and are accepted, and the bytes are checked
by digest. The installer changes no mode of an unchanged file. It still
refuses `0600` and says to make a new clone under `umask 022`, because under
`umask 077` committed files can have the modes of private state. Executables
and private state keep their exact modes.

**Tracked private state.** The modes of private state are no proof that this
machine wrote it. When the target is in a Git work tree, every action first
asks Git for the tracked files. If one of them is in `.zazzles/bin/` or
`.zazzles/install-state/`, or if one of these directories or `.zazzles/` is a
submodule or a link, the action stops before it reads that state and names the
paths. The file system decides whether two names are the same: each has its
own rules for case and Unicode, and APFS reads one ligature as two letters.
For names that are not in the work tree, case is ignored. The call uses no
shell, and the configuration of the repository cannot run a hook, pager,
monitor or transport. Git gets `HOME`, so that it can expand `~` there, and
reads no global configuration. A failing call is a refusal. A repository of
another user is refused as well, and the message does not repeat Git's advice
to change `safe.directory`. A target outside a Git work tree has no such check.

**Hostile record.** The target repository is not trusted. The record can name
only shareable paths of the bundle allowlist, with both copies of each guide.
An unknown version or field, a duplicate or foreign path, an executable, a
wrong digest, a form that the installer does not write, a symbolic or hard
link, or a file over the size limit makes it invalid. The installer then
refuses and changes nothing. The checks before each write, the hard link
check and the atomic first publication do not change.

**Older installations.** They have no record. The guide says how to move them.
There is no other compatibility code.

Acceptance, with real Git in `agent/install/clone_test.go`:

- Install, commit, clone. The same bundle and a bundle with a changed, an
  added and a removed file both install and verify in the clone. A dry run
  shows the adoption and changes nothing.
- An installed checkout that pulls a newer committed bundle installs again.
- Edited files are all listed and kept. After the listed file is deleted,
  `install` succeeds, with a committed edit in a clone and with a pulled one in
  an installed checkout.
- A pull installs when the target ignores `.agents/`, and when a file of the
  older bundle stays behind. A merge and a rebase of two bundles install
  after the guide's command, with files that both changed, both added, or one
  changed and the other removed. `remove` after a pull removes files of both kinds.
- A clone under `umask 002` installs, verifies, and verifies again after Git
  writes a file. A clone under `umask 077` is refused with the way out. A clone
  without a record is refused.
- A clone with a planted pending transaction stops every action and stays the
  same. So do another spelling of the directory that the file system accepts, a
  committed link, a broken index and a lost repository. Configured commands do
  not run, also from a file in the home directory.
- An interrupted adoption recovers. An edit during the build is kept.
- Each hostile record is refused by every action, and the target stays the same.
- The record is the same for two executables builds and two target paths.

## Implementation and review change log

The installed guide test selected its enclosing repository when the
temporary directory was inside that checkout. Mark disposable test roots
before invoking the installer, including failure and recovery paths.

December 14, 2026. Setup review found machine paths in the generated
refresh command. The portable setup checks above cover both guide names
and the operator-supplied path so equivalent installs can share the guide.

December 22, 2026. A second run in a fresh clone could not install or update,
because the framework was committed and the ownership state was not. The
committed record above closes that gap.

December 22, 2026. The first review of the committed record found refusals
without a way out: a committed edit, a target that ignores one guide directory,
and `umask 002`. It also showed that a clone under `umask 077` can bring its
own private state. The rules on conflicts, modes and tracked state above are
the answer. The second review found a spelling that only the file system
folds, and a merge command that failed when one branch had removed a guide.
