# Install Remediation Skills

Use a trusted Zazzles checkout and the Go version declared in its [go.mod](../../go.mod).
The installer builds native Remediation and Dependency Audit binaries for macOS or Linux.
It installs into an existing application directory. Use either an explicit path or
`--detected` from inside the application.

```sh
installer=/path/to/trusted/zazzles/agent/install/install.sh
"$installer" install --target /path/to/application --dry-run
"$installer" install --target /path/to/application
"$installer" verify --target /path/to/application
```

`--detected` selects the closest Git worktree root from the current directory.
Outside a worktree, it selects the current directory. Both forms work without a TTY.
A dry run builds and checks the proposed bundle without writing to the target.
A path collision stops installation before replacing any managed files.
Keep non-installer writers away from managed paths during update and removal.
The installer serializes cooperating processes and rechecks bytes before changes.
It cannot exclude an unrelated editor racing the final rename or unlink.

If the target already owns `.zazzles/SETUP.md`, keep that file. Use
`install --separate-setup --target /path/to/application` to write the guide
to `.zazzles/REMEDIATION.md` instead. Repeat that option on refresh.
All other collision checks remain in force. Verify and remove use the saved
manifest. When multiple skill generations coexist, explicitly select
`remediate` for this workflow.

## Check the target layout

Review the files you intend to share. The installer never stages them.
Inspect your own ignore rules. Older setup guides can contain local paths.
Refresh the installation before sharing those guides.

| Under `.zazzles/` | Purpose | Git policy |
|---|---|---|
| `.gitignore` and `specs/` | Project rules, design decisions and review history | Track with the target |
| `settings.yaml`, `policies/` and `standards/` | Editable logging policy and implementation rules | Track with the target |
| Setup guide and `docs/remediation/` | Generated operating instructions | Review, then track |
| `bundle.json` | List of the installed files that belong in Git | Track with those files |
| `runs/` | Per-run inputs, evidence and resumable state, and the review log the lead creates with `remediate review init` | Ignore |
| `ephemeral/` | Temporary experiments, scratch notes and local handoffs | Ignore |
| `bin/` and `install-state/` | Executables, manifests and rollback state | Ignore |

Track the two installed skills under `.agents/skills/` as well. Do not edit
`bundle.json` or the generated guides, and leave them out of formatters that
rewrite files on commit. An edited file is a conflict at the next update.

The installer never creates, changes or removes a review log. A fresh clone
does not have one: the lead restores it before agents start on a new machine.
New run and scratch directories use mode `0700`. Existing owner-controlled
directories may be readable by others. Review permissions before saving
private material. Never store credentials there. Ignore rules cannot protect
files already tracked by Git.

From the repository root, confirm that the first command identifies both
ignore rules and the second lists the shareable specifications.

```sh
git check-ignore -v .zazzles/runs/example.json .zazzles/ephemeral/note.md
git ls-files --cached --others --exclude-standard -- .zazzles/specs/
```

## Keep refactor specifications in the target

Use [zazzles-spec-builder](../../agent/assets/zazzles-spec-builder/SKILL.md)
for shared changes, caller migrations, new dependencies or framework choices.
Link the reviewed spec in the implementation draft. For a local repair that
restores an agreed contract, put the rationale and test evidence in the PR.
Use one recommended solution unless distinct tradeoffs justify separate
mutually exclusive drafts from the same parent. The owner decides what merges.

Installation creates two editable starter documents under `.zazzles/specs/`
when missing. The [authoring guide](../../agent/install/specs/README.md)
explains when to open a refactor specification. The
[index](../../agent/install/specs/specs-index.md) tracks the purpose, finding
references, reviewed revision, implementation drafts and owner decisions.
Follow the [draft workflow](running-a-remediation.md#work-in-draft-prs).
Reconcile older starter text with current instructions. For authorized
work, the draft PR is the owner review gate. A preserved template does
not create a new approval requirement. Respect explicit target rules.
Commit these files with the target repository. Keep run artifacts private.

The installer preserves existing regular files, including customized guides
and indexes. It rejects symbolic links and incompatible file types at the
starter paths. An update restores missing starter documents. Verification,
rollback and removal leave target specifications alone. Review the target's
own Git ignore rules before committing.

## Install in a clone

The executables and the ownership state are not in Git, so each clone needs
one installation. Run the usual `install` command in it, with the same or a
newer Zazzles version. When the repository commits `.zazzles/REMEDIATION.md`,
add `--separate-setup`, as the command in that file does.

```sh
"$installer" install --target /path/to/clone --dry-run
"$installer" install --target /path/to/clone
```

The installer reads `.zazzles/bundle.json`, which lists the committed files
and their SHA-256. It adopts each file that still has the listed bytes: the
file counts as installed, and the new version can replace or remove it.
Commit the changed files after an update.

Do the same after a pull that brings other framework files into a checkout
where Zazzles is already installed. Until then, `verify` and `rollback` stop
and say so. Files that this machine installed and nobody edited stay owned.

- **Conflicts.** The installer changes nothing and lists every file that was
  edited after installation. Move or delete each listed file, then install
  again: `install` writes every missing file. This also works when the edit
  was committed, and for changed rules in `.zazzles/.gitignore`.
- **Merge conflicts.** When two branches have different framework versions,
  take all framework files from one branch, in a merge or a rebase. Then
  finish the merge and install. BRANCH is the name of either branch:

  ```sh
  set -- .zazzles/bundle.json .zazzles/docs/remediation .zazzles/SETUP.md \
    .agents/skills/remediate .agents/skills/zazzles-spec-builder
  git rm -r -q -f -- "$@" && git checkout BRANCH -- "$@"
  ```

  These are the installer's own paths. Leave out those that your repository
  does not track, and use `.zazzles/REMEDIATION.md` if you have that guide.
  Never add other paths: `git rm -f` deletes local edits there, and files of
  your own that Git tracks there and BRANCH does not have.

- **File modes.** Git keeps only the executable bit, so the installer reads
  mode `0664`, which `umask 002` gives, as `0644`. It refuses other modes.
  For a clone with mode `0600`, make a new clone under `umask 022`.
- **Rollback.** The first installation in a clone has no previous bundle, so
  `rollback` works only after the next update. To go back earlier, run
  `install` from an older Zazzles version that also writes `bundle.json`.
- **Removal.** `remove` works in a clone too. It deletes the files with the
  listed bytes and keeps edited ones.

The installer does not trust the repository. It accepts only listed paths that
it installs itself and refuses the whole list otherwise. In the two installed
guide directories, a repository can still list a Markdown file of its own under
`references/`, and the installer then removes that file as one of an older version.

`.zazzles/bin/` and `.zazzles/install-state/` must never be in Git. If Git
tracks a file there, every installer action stops and names it. Do not run
them. Remove them with `git rm`, commit, then install again. The check
needs `/usr/bin/git`. When Git cannot list the files of a target that is in a
Git work tree, the installer stops as well. The repository must belong to the
user who runs the installer. Run it as that user or make your own clone. Do
not change `safe.directory`: the installer ignores it.

### Move an installation that has no list

An installation made by an earlier Zazzles version has no `bundle.json`.
In the checkout where it was installed, run `install` once and commit the
result. If you have only a clone, first check that the managed files have no
local changes. Then delete them, which Git can undo, and install:

```sh
git status --short .agents .zazzles
git rm -r .agents/skills/remediate .agents/skills/zazzles-spec-builder \
  .zazzles/docs/remediation .zazzles/SETUP.md
"$installer" install --target .
```

Use `.zazzles/REMEDIATION.md` instead of `.zazzles/SETUP.md` for an
installation with `--separate-setup`. Compare the result with `git diff HEAD`
before you commit it, to see edits that someone committed earlier.

## Customize remediation policy

Installation seeds seven editable Markdown files and their `index.yaml`
under `.zazzles/standards/`: a [README](../../agent/install/standards/README.md)
that explains the folder to the team, the
[team preferences](../../agent/install/standards/project-preferences.md)
for how code is written in the application, and five topic standards for
sensitive logging, input validation, SQL query binding, document database
queries and text output. Agents read the preferences before every repair.
An entry left `Not decided` sends the agent to the project's own code and
never stops the work. No preference can close or skip a finding, lower a
repair rule or switch off verification. Set conventions for your
architecture, tools, directories and tests in these files. Add a file and
route it by path or activity in `index.yaml` following the
[customization example](../../agent/assets/remediate/references/project-settings.md#customize-project-standards).
When an upgrade adds standards beside an existing index, the installer asks
you to review the routes and leaves that index intact. Add a route for the
new file yourself. Agents read `project-preferences.md` whether or not the
index lists it; its route serves tools that read only the index:

```yaml
  - file: project-preferences.md
    applies_to:
      paths: []
      activities:
        - Planning, making or reviewing any remediation change
        - Writing a remediation specification or plan
    purpose: How this team writes code. Read first. Not decided means follow the project.
```

An upgrade never replaces a standard that already exists, edited or not. No package is selected or installed by these templates.
These files and other project instructions can set stricter rules than the Agent's default for
override rows and unreferenced removal; see
[choose and review a candidate](how-it-works.md#choose-and-review-a-candidate).

The installer seeds missing project settings, field names and standards.
Existing regular files survive updates, rollback and removal.

The sensitive field names are in `.zazzles/policies/pii-redacted-fields.yaml`.
The Agent masks these fields, and Code Scan reports log calls that write them.
[Add the names of your project](../scan/detection-capabilities/sensitive-data-logging.md#project-list)
shows the form of an entry. An update never changes this file. A project that
has only the older `redacted-fields.yaml` gets the new file with the Zazzles
list and those of its names that this list does not find, or has outside
`credentials` although the older file has them there. The older file stays.
Delete it only when you will not go back to the earlier version, which needs it. When the older file is not valid, the installer writes
no new file and says why. Correct or delete the older file, then install again.

Verify checks the managed installation. Review project policy separately using the
[agent guide](../../agent/assets/remediate/references/project-settings.md)
installed under `.zazzles/docs/remediation/references/`. Keep the generated
guides intact. Edit the project files listed there.

For a known logging caller, run
`./.zazzles/bin/remediate logging-check . REQUEST.json` from the target root.
Review the generated check and reuse it for the baseline and candidate.
See the [request example](../../agent/assets/remediate/references/project-settings.md#generate-the-check-before-changing-the-application).
The helper takes field names and a fixed event format. It never filters live logs.

## Use the installed tools

From the target root, open the installed setup guide. Agent hosts discover
`.agents/skills/remediate/SKILL.md` and
`.agents/skills/zazzles-spec-builder/SKILL.md`. Other hosts can read
`.zazzles/docs/remediation/SKILL.md` and `.zazzles/docs/remediation/spec-builder.md`.
Use the updated installer to verify, roll back or remove the bundle. Older
installers cannot read the added paths in current or previous manifests,
such as the strategy cards and `bundle.json`: refresh, rollback and remove use the newest
installer.

Both guide copies hold the entry guide `SKILL.md` and its `references/`:
the dependency and source guides, the shared-code guide `shared-code.md`,
the review log card `review-log.md`, and in `references/strategies/` one card per Code Scan strategy, three
data-layer notes for JavaScript and TypeScript, Python and PHP, and the card
index `index.md`. A Code Scan packet names each item's card by its path
under the skill directory. Cards are managed files: a refresh updates them
and refuses to overwrite a local edit. Put project rules in
`.zazzles/standards/` instead. The installer refuses any other directory
below `references/`.

```sh
./.zazzles/bin/remediate --help
./.zazzles/bin/audit version
```

Each launcher checks the ownership, permissions and SHA-256 of its private executable.
It executes a verified temporary copy outside the target. Retain the launcher's digest
from a trusted installation if you need to verify the launcher independently. The
installed tools work without the Zazzles checkout. Application runtimes, operator keys
and service permissions belong to the operator. See the [workflow design](how-it-works.md).

## Update, roll back and remove

The generated setup guide omits local checkout paths. Set `ZAZZLES_INSTALLER`
in your shell to the absolute path of `agent/install/install.sh` in your
trusted Zazzles checkout. Run the guide's refresh command from the application
directory containing `.zazzles/`. It targets that directory directly and
preserves `--separate-setup` when used. Keep the variable out of shared files.
An identical bundle leaves managed files unchanged. The installer stores
the active bundle and one previous bundle for rollback. Rolling back to an
older guide can restore local paths.
`verify` checks managed paths, modes, hashes and the rollback archive.

```sh
"$installer" rollback --target /path/to/application --dry-run
"$installer" rollback --target /path/to/application
"$installer" remove --target /path/to/application --dry-run
"$installer" remove --target /path/to/application
```

Updates and rollback require every managed file on disk to match its recorded bytes and mode.
A missing file is written again. If a path conflicts, move or delete each listed file,
then run the same command again. If the installer cannot verify an archived file,
delete `.zazzles/install-state/` and `.zazzles/bin/`, then install. There is no rollback
bundle after this. Removal deletes matching managed files
and lists preserved files. It retains locally edited files, user rules,
specifications, run evidence, scratch work and `.zazzles/.gitignore`. The
installer recognizes the previous unmodified three-rule ignore file and
adds the scratch rule on refresh. Refresh before verifying an older installation.

Both recognized versions of `.zazzles/.gitignore` need mode `0644` or `0664`.
A restrictive checkout mask can produce `0600` with identical content.
Install and rollback planning report the observed and required modes
in that case. Changed rules cause a content conflict. Both refusals
preserve the file. For a mode conflict, make a new clone under `umask 022`.
For changed rules, move or delete the file, then run the same command again.
Put rules of your own in another `.gitignore`.

First publication requires an atomic rename that refuses an existing
destination on macOS or Linux. Unsupported filesystems stop the installation.

If installation was interrupted, the launchers and read-only installer checks report
the unfinished transaction. Repeat a write operation to reconcile it from the stored
bundle before proceeding. If a local edit conflicts with recovery, the installer
reports the path and preserves the edit.
