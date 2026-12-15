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
Inspect your own ignore rules and any local paths in generated setup instructions.

| Under `.zazzles/` | Purpose | Git policy |
|---|---|---|
| `.gitignore` and `specs/` | Project rules, design decisions and review history | Track with the target |
| `settings.yaml`, `policies/` and `standards/` | Editable logging policy and implementation rules | Track with the target |
| Setup guide and `docs/remediation/` | Generated operating instructions | Review before sharing |
| `runs/` | Per-run inputs, evidence and resumable state | Ignore |
| `ephemeral/` | Temporary experiments, scratch notes and local handoffs | Ignore |
| `bin/` and `install-state/` | Executables, manifests and rollback state | Ignore |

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

## Customize remediation policy

The installer seeds missing project settings, field names and standards.
Existing regular files survive updates, rollback and removal. Verify checks
the managed installation. Review project policy separately using the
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
`.agents/skills/remediate/SKILL.md`. The same skill and reference cards are available at
`.zazzles/docs/remediation/`.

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

The setup guide records the exact install command. Repeat it from the same trusted
source path to refresh the target. An identical bundle results in no changed managed
files. The installer stores the active bundle and one previous bundle for rollback.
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
