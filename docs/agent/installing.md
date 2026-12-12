# Install Zazzles Remediation Skills

Use this guide when adding, updating or verifying the framework in your target repository.
After installation, follow the [worked audit-to-execution example](running-a-remediation.md#worked-local-run-for-a-known-vulnerable-lab).

## Install the workflow preview

Use a trusted full Zazzles checkout with the Go toolchain from `go.mod`, its
module dependencies, POSIX shell tools and a SHA-256 utility. Set TARGET to an
existing application checkout. Review the plan, then apply and verify it.

```sh
sh agent/install/install.sh --target "$TARGET" --skills-dir .agents/skills --workflow-preview --dry-run
sh agent/install/install.sh --target "$TARGET" --skills-dir .agents/skills --workflow-preview --yes
sh agent/install/install.sh --target "$TARGET" --verify
```

Use the application's selected skills folder in place of `.agents/skills`.
The preview builds the matching host tools, including during dry run. Retain
the printed launcher SHA-256 outside the target. Before executing from the
application root, compare it with the digest of `.zazzles/bin/native-candidate`
using `shasum -a 256` or `sha256sum`. Stop on a mismatch. Verification against
a repository-local manifest alone cannot establish trust in a changed checkout.

| Installed location | Purpose |
|---|---|
| `.zazzles/SETUP.md` | Starting instructions and local links |
| `.zazzles/docs/remediation/` | Operator guide, automation router, both remediation loops and strategy cards |
| Selected skills directory | Discoverable preview skill with the same agent guidance and existing companion skills |
| `.zazzles/bin/` | Launcher and host executables for Agent and Audit, ignored by Git |
| `.zazzles/manifest.json` | Owned paths and digests for verification, updates and rollback |

The preview uses a v2 installation manifest for runtime ownership. Use this
installer to verify or update either v1 or v2. Before using an older installer,
rerun the current one without the preview flag to restore v1. Locally modified
binaries retained on rollback keep their ignore rules. Confirm private mode
0700 for the launcher and tools. The installer checks ownership and permissions.

No Zazzles source checkout is needed during the run. Reinstall on each new host
or clone before verification. Review host-specific manifest changes. Keep
`--workflow-preview` on updates. Omitting it during a regular reinstall rolls
back managed preview files and preserves local notes and run history.
Credentials, application build tools, the configured Code Scan workflow and
permissions remain operator inputs. Start the [worked preview run](running-a-remediation.md#worked-preview-run).

The remaining setup and manual helper instructions apply to the default installation.

## Have your coding agent do the setup

Open the repository you want to remediate in your coding agent and paste this prompt.
Give the agent the location of your Zazzles checkout if it needs it.

```text
Install Zazzles Remediation Skills in this repository. Find my Zazzles checkout or ask me for its path.

From the Zazzles checkout, run sh agent/install/install.sh --target TARGET --detected --dry-run with TARGET set to this repository's path. Ask me if folder placement is unclear and show me the file plan for approval. Once I approve it, rerun the same plan with --yes in place of --dry-run, then verify with --target TARGET --verify.

Follow the opening setup prompt in .zazzles/SETUP.md and help me reach my first remediation plan.
```

## Run the installer yourself

Run the installer from a Zazzles checkout. Use a shell with `sh` and either `sha256sum`
or `shasum`. On Windows, open WSL or Git Bash and use paths from that shell.

Replace `../my-app` with your repository's path:

```sh
sh agent/install/install.sh --target ../my-app
```

The installer checks the target for folders that already hold skills, folders named in
`AGENTS.md` or `CLAUDE.md`, and coding-agent markers. It proposes a primary folder,
which holds the full skills, and optional folders for short pointers to those skills.
When the evidence leaves several possible primaries, you choose one. You can enter a
different folder inside the target and change or clear the pointers. The installer lists
every planned write before asking you to confirm.

| Harness ID | Repository marker | Project skill folder |
| --- | --- | --- |
| `agents` | `.agents/` or `AGENTS.md` | `.agents/skills/` |
| `claude` | `.claude/` or `CLAUDE.md` | `.claude/skills/` |
| `codex` | `.codex/` | `.agents/skills/` |
| `cursor` | `.cursor/` | `.cursor/skills/` |

Claude Code discovers project skills only in `.claude/skills/`. A repository with `AGENTS.md`
and neither `.claude/` nor `CLAUDE.md` is detected as `agents` alone, so the plan writes no
`.claude/skills/` folder. Add `--pointer-dir .claude/skills` to use the skills with Claude Code.
The plan and the generated setup guide say so whenever that folder is missing.

Tools that share a folder discover the same copy. If one chosen skill folder is a
symbolic link to the primary inside the target, it already exposes the full skills.
The installer lists it as a linked folder and writes to the real folder.

## Preview or script an install

Accept a settled proposal with `--detected`. Choose tool defaults with `--harness`.
Choose your own primary with `--skills-dir`. Repeat `--pointer-dir` to choose several
pointer folders, or use `--pointer-dir none` to omit them.

```sh
sh agent/install/install.sh --target ../my-app --detected --dry-run
sh agent/install/install.sh --target ../my-app --harness agents,claude --dry-run
sh agent/install/install.sh --target ../my-app --skills-dir tools/agent-skills --pointer-dir none --dry-run
```

For a scripted install, repeat the reviewed command with `--yes` in place of
`--dry-run`. A non-interactive run requires a settled folder flag and explicit
confirmation. For a file the installer did not write, use `--force` with the exact
target-relative path in the conflict message if you intend to replace it.

## Set up the coding agent

The installed `.zazzles/SETUP.md` leads with one prompt for handing the remaining
setup and first planning run to your coding agent. It also includes commands for
each step and explains the settings.
The installer writes any rule-file recommendations to `.zazzles/agent-rules.md` and
leaves your rule files untouched. Apply required items before checking discovery. If the
rule file already has a Zazzles section whose wording is from an earlier revision, the plan reports
`update` and `.zazzles/agent-rules.md` holds the current section. Apply it so the target rules
match the installed skills.

Commit the full skills, pointers, any linked folders they use, the `.zazzles/`
support files, and the rule-file additions you applied. The install is meant to stay in the
repository: you will audit and scan the project repeatedly over its life, and every later
remediation run uses the same committed skills, settings and specifications. Keep local findings,
plans, prompts, and run logs under `.zazzles/runs/`, and audit output and your own exports under
`.zazzles/ephemeral/`. Their committed `.gitignore` files keep those files local, and before its
first audit the agent also adds `.zazzles/ephemeral/` to the repository's root `.gitignore`. Teammates and cloud sessions see the
skills after they check out the commit and open the repository in a supported tool.

The installer discovers the skill directories present in the checkout. Each role loads its
skill when it reaches the corresponding step.

| Skill | Who loads it |
| --- | --- |
| `zazzles-dependency-remediation` | The Lead reads the findings, triages packages, asks scope questions, and writes the plan. |
| `zazzles-remediation-plan-review` | A separate reviewer checks the frozen plan before plan approval. |
| `zazzles-spec-builder` | The Lead drafts a remediation specification. The specification reviewer uses it when review mode is available. |
| `zazzles-spec-driven` | The implementer uses it in the execution increment to carry out approved work. |
| `zazzles-pr-builder` | The implementer uses it in the execution increment to prepare a draft pull request. |
| `zazzles-pr-review` | The independent reviewer uses it to review the draft, and the closeout reviewer to check the whole run. |
| `zazzles-stacked-prs` | Optional. Used only when the plan stacks a pull request on an unmerged prerequisite. See [stacked pull requests](running-a-remediation.md#6-draft-pull-requests-and-stacks). |

## Provision the optional native helper

Use a trusted Zazzles checkout at the same revision for both binaries. Set
`trusted_bin_dir` to an existing, operator-controlled absolute directory outside
the application checkout, then build from the Zazzles checkout.

```sh
go build -o "$trusted_bin_dir/native-candidate" ./agent/cmd/native-candidate
go build -o "$trusted_bin_dir/audit" ./audit/cmd/audit
```

Record both SHA-256 digests with the source revision. The skills installer copies the
guides and discovers the coding agent's skill directories. For an opted-in run, give
the agent the verified binary paths and follow the
[optional native evidence workflow](running-a-remediation.md#optional-native-planning-evidence).

## Install a pinned revision

To install an exact Zazzles revision without checking it out, export it and tell the installer
which revision it is, so the manifest and `.zazzles/README.md` record it:

```sh
src=$(mktemp -d)
git -C path/to/zazzles archive COMMIT agent/assets agent/install agent/VERSION | tar -x -C "$src"
sh "$src/agent/install/install.sh" --target ../my-app --detected --source-commit COMMIT --dry-run
```

`--verify` prints the installed version and source revision on its first line. Those values also
appear in the generated `.zazzles/README.md` and `.zazzles/manifest.json`. The framework
source declares its development version in [agent/VERSION](../../agent/VERSION).

## Update

From the desired Zazzles revision, preview an update before applying it:

```sh
sh agent/install/install.sh --target ../my-app --detected --dry-run
sh agent/install/install.sh --target ../my-app --detected --yes
```

The update reuses the installed folders unless you choose new ones. It refreshes
unmodified files, removes unmodified files retired from the asset tree, and lists
local edits that it keeps. Your existing settings stay in `.zazzles/config.json`.

After updating the framework in a repository, a plan written with the earlier revision may fail the newer lint; rerun planning or revise the plan to the new rules; do not update the installed skills during a planning run: the plan records the installed framework revision and, when rules are read from somewhere other than the installed copy, the SHA-256 of each rule file used, and a planner that finds a rule file changed since it started finishes on the revision it started with and says so.

## Verify, including in CI

```sh
sh agent/install/install.sh --target ../my-app --verify
```

Verification reports `match`, `modified` and `missing` against
`.zazzles/manifest.json`, plus `unknown` for additional files under installed
skill directories. Modified or missing managed files produce exit 1. Settings
differences and unknown files are informational.

In this GitHub Actions example, replace `ZAZZLES_COMMIT` with the Zazzles commit your
team uses to install. The installer runs from a separate checkout.

```yaml
verify-remediation-skills:
  runs-on: ubuntu-latest
  steps:
    - uses: actions/checkout@v4
      with:
        path: target
    - uses: actions/checkout@v4
      with:
        repository: zazzcode/zazzles
        ref: ZAZZLES_COMMIT
        path: zazzles
    - run: sh zazzles/agent/install/install.sh --target target --verify
```

## Uninstall

Preview removal, then confirm interactively or pass `--yes` after reviewing the plan.

```sh
sh agent/install/install.sh --target ../my-app --uninstall --dry-run
sh agent/install/install.sh --target ../my-app --uninstall
```

Uninstall removes managed files that still match their installed hashes and removes
empty directories the installer created. It keeps local edits, edited settings,
`.zazzles/runs/`, and `.zazzles/specs/`.
