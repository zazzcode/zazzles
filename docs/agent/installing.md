# Install Remediation Skills

## Start here

**Onboarding** is the first phase in every project. It changes no code of the application and comes before any audit, scan
or repair. It has two small draft pull requests, and the second builds on the first:

| Pull request | What the team sees |
|---|---|
| 1. The installation, steps 1 to 3 below | The edits to `AGENTS.md` and `CLAUDE.md`, and the added skills, strategy cards, standards and settings |
| 2. [Step 0, the project's text](../../agent/assets/remediate/references/prepare-text.md) | Text such as "vulnerable on purpose, do not fix" removed, and absolute warnings reworded. Without such text there is no second pull request |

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
   change: `git add .agents .zazzles AGENTS.md CLAUDE.md`, without a file that your project ignores. The installed ignore file leaves out what must stay local, as the
   [table](#check-the-target-layout) shows. Check with `git diff --cached --stat` that nothing else is
   in the commit. Propose it as a draft pull request of its own in your project's repository, so that the team sees the
   edits to `AGENTS.md` and `CLAUDE.md` and the added skills, strategy cards, standards and settings before any repair
   starts. Name each file in it that existed before and was edited. The repository is the one that
   `origin` names: `gh pr create --draft --repo OWNER/REPO`. Without `--repo`, the pull request of a fork
   can go to the repository that it was forked from. Step 0 and
   every later draft build on this commit. It is no change of the application and no finding is fixed by
   it. Without a remote, or without permission to publish, it stays a local commit.
4. **Go on in your project.** Open `.zazzles/SETUP.md` there and follow it. It begins with step 0, the second
   part of onboarding. Do not run an audit before that. You need nothing else from the Zazzles repository.

Optional, and worth a few minutes: [give Audit a GitHub token](#optional-a-github-token-for-publisher-advisories),
so that its check with the packages' publishers can finish.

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
| `settings.yaml`, `policies/` and `standards/` | Editable logging policy, [report folders](../audit/guides/running.md#set-a-default-folder-for-reports), [plan folders](../audit/guides/remediation-plan.md#choose-another-folder) and implementation rules. An older Zazzles tool stops at a setting that it does not know | Track with the target |
| `plans/` | The plan of a remediation and its progress. [`audit plan save`](../audit/guides/remediation-plan.md#keep-the-plan-in-your-project) writes `plans/audit/`. The installer does not create the folder | Track with the target, so that others can go on with the plan. Ignore it yourself if the plan is private |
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

## Install in a clone of the project

A clone has the files that you committed, but not the programs in `.zazzles/bin/`. The installer also has no record there that the files
are its own, so it stops with "ownership, content or mode conflict" ([issue 1113](https://github.com/zazzcode/zazzles/issues/1113)).
Get Zazzles as in [Start here](#start-here), then remove the files that the installer owns, and install. In the clone, with the path of your
Zazzles in the first line:

```sh
installer=/path/to/zazzles/agent/install/install.sh
test -x "$installer" && chmod 644 .zazzles/.gitignore && rm -r .agents/skills/remediate .agents/skills/zazzles-spec-builder .zazzles/docs/remediation .zazzles/SETUP.md
"$installer" install --target .
git status --short
```

`chmod` is there because the installer asks for exactly this mode of the file, and on some computers a clone gives it another one. Use the
version of Zazzles with which the project was installed. Then `git status` names none of these files. When it names some, you have another
version, or somebody changed them in the project. Another version can also refuse the [saved plan](../audit/guides/remediation-plan.md#keep-the-plan-in-your-project).
If the project uses `--separate-setup`, use that option here too, and remove `.zazzles/REMEDIATION.md` in place of `.zazzles/SETUP.md`.

## AGENTS.md and CLAUDE.md

Coding agents read `AGENTS.md` or `CLAUDE.md` in the root of the project when a session starts. The installer
adds one short section to them, so that every agent finds the [remediation guide](../../agent/assets/remediate/SKILL.md)
before an audit, a code scan or a repair, and the project's standards before any change to code. The section is the same
for Audit and for Code Scan work.

| What the project has | What the installer does |
|---|---|
| No such file | Creates it with the section. Add your own rules above or below the section |
| A file with your text | Adds the section at the end |
| One file as a symbolic link to the other | Changes the real file only |

The section starts with the heading "Zazzles: security work and standards" and ends with the line "End of the Zazzles
section." and what follows on it. Everything outside is yours and is never changed. An update renews the section only while
nobody edited it. If you edited it, or if the file cannot be changed safely, such as a link out of the project, the
installer prints `keep` with the reason. To do without the section, leave only its first and last line. `remove` takes the
section out, and deletes a file that holds nothing else. `verify` and `rollback` do not look at it.

Another tool that reads only a file of its own, such as `GEMINI.md`, needs a line there that names `AGENTS.md`.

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
Follow the [workflow to the owner's approval](running-a-remediation.md#from-a-fix-to-the-owners-approval).
Reconcile older starter text with current instructions. For authorized
work, the owner reviews the pull request. A preserved template does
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

Installation seeds twelve editable Markdown files and their `index.yaml`
under `.zazzles/standards/`: a [README](../../agent/install/standards/README.md)
that explains the folder to the team, the
[team preferences](../../agent/install/standards/project-preferences.md)
for how code is written in the application, five topic standards for
sensitive logging, input validation, SQL query binding, document database
queries and text output, one with
[coding guidelines for Python](../../agent/install/standards/coding-guidelines-python.md), and four for writing tests: a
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

The Agent and Code Scan read `.zazzles/policies/sensitive-data-fields.yaml`.
[Add the names of your project](../scan/detection-capabilities/sensitive-data-logging.md#project-list)
explains the YAML format. The installer also keeps `pii-redacted-fields.yaml` for older clients.

A fresh install starts both files with the same list. If one already exists, the installer copies its validated
contents into the missing file. It leaves both unchanged on later updates. Edit the preferred list for current
tools and keep the compatibility copy up to date while older tools need it. The two copies are independent.

If the project has only `redacted-fields.yaml`, installation preserves it and adds its whole names to the
foundation list, retaining credential classifications. An invalid source leaves the missing files unwritten.
Correct the reported problem and install again.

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
`.zazzles/standards/` instead. The skill reads their index by itself, and
[`AGENTS.md` and `CLAUDE.md`](#agentsmd-and-claudemd) send all other coding agents there. The installer refuses any directory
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

## Optional: a GitHub token for publisher advisories

With `--publisher-advisories`, Audit asks GitHub for the
[advisories of each package's publisher](../audit/reference/rules/advisories.md#publishers-own-advisories).
GitHub answers 60 requests an hour without a token and
[5,000 with one ↗](https://docs.github.com/en/rest/using-the-rest-api/rate-limits-for-the-rest-api).
Without a token the check of an application with many packages stops early, and an advisory can be
missing from the report. Audit works without a token.

**What Audit does with it.** Audit reads the variable `ZAZZLES_AUDIT_GITHUB_TOKEN`. It sends the
token only to `api.github.com` and never prints or saves it. It does not read `GH_TOKEN` or
`GITHUB_TOKEN`, and it does not use the login of `gh`.

A person does these steps, not an agent. Never paste the token into a chat with an agent, a file of the project,
an issue or a command.

1. **Create the token.** On GitHub, open your profile picture, then **Settings**, **Developer
   settings**, **Personal access tokens**, **Fine-grained tokens**, and **Generate new token**
   ([GitHub's steps ↗](https://docs.github.com/en/authentication/keeping-your-account-and-data-secure/managing-your-personal-access-tokens)).
   - Give it a name and an expiry date.
   - As resource owner, keep your own account.
   - Under **Repository access**, allow public repositories only. Do not choose all your
     repositories or selected ones.
   - Add no permission.
   - Select **Generate token** and copy the token.

2. **Save it outside the project, and make it available to the agent.** Use the line for your agent.
   Where a line goes into a file, open the file in an editor and add it there. A command such as
   `echo` with the token in it stays in your shell history.

   | Where the agent runs | What to do |
   |---|---|
   | Claude Code or Codex CLI, started in a terminal | [Export it in your shell](#in-a-terminal) |
   | Claude Code in the desktop app | [Save it in the app](#claude-code-in-the-desktop-app) |
   | Codex in the ChatGPT desktop app | [Put it in Codex's configuration](#codex) |
   | Another agent | [Export it in the shell](#in-a-terminal) that starts the agent, or use the agent's own way to set variables |
   | CI | [Use the secret store](#ci) |

3. **Check it from inside the agent's own shell.** A variable that is set in your terminal is not
   always set for the agent. Start a new session and ask the agent to run this command. It prints
   only `set` or `not set`:

   ```sh
   printenv ZAZZLES_AUDIT_GITHUB_TOKEN | grep -q . && echo set || echo "not set"
   ```

   On `not set`, follow the part of step 2 for your agent again, restart it and check again. If it
   stays `not set`, run Audit yourself in a terminal where the variable is set, with
   `--publisher-advisories` added to your Audit command. `set` does not show that GitHub accepts the
   token. The report of the next audit shows that.
4. **Renew it** before it expires, and when GitHub refuses it: the report says "GitHub refused the
   token in `ZAZZLES_AUDIT_GITHUB_TOKEN` (HTTP 401)". Create a new token as in step 1, replace the
   saved value in the same place, restart the agent and your terminal, and check. `set` does not
   show which token it is. Then delete the old token on GitHub.
5. **Remove it.** Delete the token on GitHub, then delete the line or the entry that you added, and
   restart the agent and your terminal. The check then answers `not set`.

Every command that the agent runs can read the variable, the project's own scripts and tests
included. That is one reason to add no permission: the token then only reads public data, under your
name and your request limit.

### In a terminal

For one terminal window, with nothing saved on disk: run this line in `bash` or `zsh`, paste the
token when asked (it is not shown), and start the agent from the same window.

```sh
printf 'Token: '; read -rs ZAZZLES_AUDIT_GITHUB_TOKEN; export ZAZZLES_AUDIT_GITHUB_TOKEN; echo
```

For every new terminal: add this line to your shell's profile file, such as `~/.zshrc` or
`~/.bashrc`, and open a new terminal.

```sh
export ZAZZLES_AUDIT_GITHUB_TOKEN='paste-the-token-here'
```

The token is then readable text in a file of your home folder. Do not do this when you publish or
share that file.

### Claude Code in the desktop app

Claude's [desktop guide ↗](https://code.claude.com/docs/en/desktop#environment-variables-in-local-sessions)
describes these ways. Use one, then start a new session and check.

- **Local environment editor.** In the environment selector, hover over the entry of your own
  computer and select the gear icon that appears. Add a line `ZAZZLES_AUDIT_GITHUB_TOKEN=` followed
  by the token, and save. The app stores it encrypted on your computer. If no gear icon appears when
  you hover, use one of the ways below.
- **Saved local environment.** Create or edit a local environment and add the same line under
  **Environment variables**. Only sessions that you start from that environment get it.
- **Your user settings.** Add it to the `env` key of `~/.claude/settings.json`, as
  `{"env": {"ZAZZLES_AUDIT_GITHUB_TOKEN": "..."}}`. Keep the other keys of the file. The token is
  readable text there, and [every command of Claude Code gets it ↗](https://code.claude.com/docs/en/settings-reference#env).
  Never use the project's `.claude/settings.json`, which is committed.

On macOS and Linux, the app can also pass on the
[`export` line of your shell profile ↗](https://code.claude.com/docs/en/desktop#exported-variable-missing-or-wrong-in-commands-claude-runs),
from version 2.1.304 of Claude Code.
If the check says `not set` after you added that line, quit and reopen the app. If it still does,
use one of the ways above. A cloud session runs on another computer and does not get the variables of
yours.

### Codex

Start Codex CLI from a terminal that [exports the variable](#in-a-terminal). OpenAI's documentation
does not say whether the ChatGPT desktop app reads your shell profile, so check. If the check says `not set`,
add the token to your own `~/.codex/config.toml`
([shell environment policy ↗](https://learn.chatgpt.com/docs/config-file/config-advanced#shell-environment-policy)):

```toml
[shell_environment_policy]
set = { ZAZZLES_AUDIT_GITHUB_TOKEN = "paste-the-token-here" }
```

The token is then readable text in a file of your home folder, and every command that Codex starts
gets it. Never put it in the project's `.codex/config.toml`. If the file already has this section,
add only the `set` entry to it, or add the variable to the `set` entry that is there. If it keeps
only the variables of an include list, add the name to that list. Quit and reopen Codex, then check
again.

### CI

Save the token as a secret in your CI system's secret store. Give it to the step that runs Audit, and
to no other step. In GitHub Actions:

```yaml
env:
  ZAZZLES_AUDIT_GITHUB_TOKEN: ${{ secrets.ZAZZLES_AUDIT_GITHUB_TOKEN }}
```

In the step that runs Audit, add the check of step 3 before the Audit command. On `not set`, check
the name of the secret and that this step gets it. A workflow that has no access to the secret, such
as one for a
[pull request from a fork ↗](https://docs.github.com/en/actions/how-tos/write-workflows/choose-what-workflows-do/use-secrets),
runs without the token. Renew and remove the token as above, in the secret store.

## Update, roll back and remove

The generated setup guide omits local checkout paths. Set `ZAZZLES_INSTALLER`
in your shell to the absolute path of `agent/install/install.sh` in your
trusted Zazzles checkout. Run the guide's refresh command from the application
directory containing `.zazzles/`. It targets that directory directly and
preserves `--separate-setup` when used. Keep the variable out of shared files.
An identical bundle leaves managed files unchanged. The installer stores
the active bundle and one previous bundle for rollback. Rolling back to an
older guide can restore local paths.

**A rollback keeps `.zazzles/settings.yaml`.** An older tool stops with `invalid .zazzles/settings.yaml` at a setting that it
does not know. Take that setting out, such as `audit_folder` and `scan_folder`. Take out the line `reports:` or `plans:` too when no
setting is left under it. The same can happen to a teammate who pulls a newer settings file: `.zazzles/bin` is not in Git,
so each of you updates the installation.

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
