# Install Remediation Skills

## Start here

These steps are enough for a person or a coding agent. You need macOS or Linux, Git and the Go
version in [go.mod](../../go.mod).

1. **Get Zazzles.** Clone the public repository into a new folder outside your project. Its default
   branch is `stage`.

   ```sh
   git clone --depth 1 https://github.com/zazzcode/zazzles.git /path/to/zazzles
   ```

2. **Install.** Look at the dry run, install, then verify.

   ```sh
   installer=/path/to/zazzles/agent/install/install.sh
   "$installer" install --target /path/to/application --dry-run
   "$installer" install --target /path/to/application
   "$installer" verify --target /path/to/application
   ```

   If you cloned Zazzles only for this, delete the clone after `verify` succeeds.
3. **Commit the installed files** on a new branch, in one commit of their own and before any other
   change: `git add .agents .zazzles`. The installed ignore file leaves out what must stay local, as the
   [table](#check-the-target-layout) shows. Check with `git diff --cached --stat` that nothing else is
   in the commit. Propose it as a small draft pull request in your project's own repository, the one that
   `origin` names: `gh pr create --draft --repo OWNER/REPO`. Without `--repo`, the pull request of a fork
   can go to the repository that it was forked from. Step 0 and
   every later draft build on this commit. It is no change of the application and no finding is fixed by
   it. Without a remote, or without permission to publish, it stays a local commit.
4. **Go on in your project.** Open `.zazzles/SETUP.md` there and follow it. Do not run an audit
   before that. You need nothing else from the Zazzles repository.

## About the installer

Use a trusted Zazzles checkout and the Go version declared in its [go.mod](../../go.mod).
The installer builds native Remediation and Dependency Audit binaries for macOS or Linux.
It installs into an existing application directory. Use either an explicit path or
`--detected` from inside the application.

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
| Setup guide and `docs/remediation/` | Generated operating instructions | Review before sharing |
| `runs/` | Per-run inputs, evidence and resumable state, and the review log the lead creates with `remediate review init`. Its [README](../../agent/install/runs/README.md) explains the folder | Ignore |
| `ephemeral/` | Temporary experiments, scratch notes and local handoffs | Ignore |
| `bin/` and `install-state/` | Executables, manifests and rollback state | Ignore |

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

## Keep private files out of container images

A Docker build that copies the project folder, for example with `COPY . .`,
also copies the installed tools and the private run records under `.zazzles/`.
Git ignore rules do not apply to it. The installer does not change your
`.dockerignore`. Add these lines yourself, in the folder that you build from.
When the application is in a subfolder of it, put that path in front, such as
`web/.zazzles/`:

```text
.zazzles/
.agents/
```

First check that the image needs nothing from these folders:

```sh
git grep -nE '\.(zazzles|agents)' -- ':!.zazzles' ':!.agents'
```

A hit in application code, a build script or a Dockerfile, for example a step
that reads a file from `.zazzles/`, needs an exception: write `.zazzles/*` in
place of `.zazzles/`, and after it a line such as `!.zazzles/policies/`. Then
build the image and run its checks. If a Dockerfile has a `.dockerignore` file of its own,
such as `Dockerfile.dockerignore`, add the lines there too. Images that were
built before still contain the files.

## Keep refactor specifications in the target

Use [zazzles-spec-builder](../../agent/assets/zazzles-spec-builder/SKILL.md)
for shared changes, caller migrations, new dependencies or framework choices.
Link the reviewed spec in the implementation draft, unless it is kept in a private
place. For a local repair that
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

The installer preserves every file that you changed, including guides and
indexes. It rejects symbolic links and incompatible file types at the
starter paths. An update restores missing starter documents. It replaces a
document only when it still has an earlier starter text word for word, and
prints `update`. A document that you changed is never overwritten: the installer
prints `keep` with its path, so that you can compare it with the current
starter. Verification,
rollback and removal leave target specifications alone. Review the target's
own Git ignore rules before committing.

## Customize remediation policy

Installation seeds eleven editable Markdown files and their `index.yaml`
under `.zazzles/standards/`: a [README](../../agent/install/standards/README.md)
that explains the folder to the team, the
[team preferences](../../agent/install/standards/project-preferences.md)
for how code is written in the application, five topic standards for
sensitive logging, input validation, SQL query binding, document database
queries and text output, and four for writing tests: a
[general one](../../agent/install/standards/writing-tests.md) and one each for
JavaScript and TypeScript, Python and PHP. Agents read the preferences before
every repair.
An entry left `Not decided` sends the agent to the project's own code and
never stops the work. No preference can close or skip a finding, lower a
repair rule or switch off verification. Set conventions for your
architecture, tools, directories and tests in these files. Add a file and
route it by path or activity in `index.yaml` following the
[customization example](../../agent/assets/remediate/references/project-settings.md#customize-project-standards).
When an upgrade adds standards beside an index that you edited, the installer
asks you to review the routes and leaves that index intact. Add a route for the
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

An upgrade never replaces a standard that you edited. It renews one that still
has an earlier starter text. No package is selected or installed by these templates.
These files and other project instructions can set stricter rules than the Agent's default for
override rows and unreferenced removal; see
[choose and review a candidate](how-it-works.md#choose-and-review-a-candidate).

The installer seeds missing project settings, field names and standards.
Files that you edited survive updates. Rollback and removal leave all of these files as they are.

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
such as the strategy cards: refresh, rollback and remove use the newest
installer.

Both guide copies hold the entry guide `SKILL.md` and its `references/`:
the dependency and source guides, the shared-code guide `shared-code.md`,
the review log card `review-log.md`, and in `references/strategies/` one card per Code Scan strategy, three
data-layer notes for JavaScript and TypeScript, Python and PHP, and the card
index `index.md`. `references/ecosystems/` holds one card per package manager,
their index and the rules for supervised trials. A Code Scan packet names each item's card by its path
under the skill directory. Cards are managed files: a refresh updates them
and refuses to overwrite a local edit. Put project rules in
`.zazzles/standards/` instead. The installer refuses any directory
below `references/` other than these two.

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

Updates and rollback require every managed file to match its recorded bytes and mode.
If a path conflicts, retain any local changes in a separate file before restoring the
expected managed version or choosing removal. Removal deletes matching managed files
and lists preserved files. It retains locally edited files, user rules,
specifications, run evidence, scratch work and `.zazzles/.gitignore`. The
installer recognizes the previous unmodified three-rule ignore file and
adds the scratch rule on refresh. Refresh before verifying an older installation.

Both recognized versions of `.zazzles/.gitignore` require mode `0644`.
A restrictive checkout mask can produce `0600` with identical content.
Install and rollback planning report the observed and required modes
in that case. Changed rules cause a content conflict. Both refusals
preserve the file. Check the checkout policy before retrying. For a
disposable rehearsal, use a fresh checkout with the expected file modes
inside a private directory. Leave the original permissions intact.

First publication requires an atomic rename that refuses an existing
destination on macOS or Linux. Unsupported filesystems stop the installation.

If installation was interrupted, the launchers and read-only installer checks report
the unfinished transaction. Repeat a write operation to reconcile it from the stored
bundle before proceeding. If a local edit conflicts with recovery, the installer
reports the path and preserves the edit.
