# Install Zazzles Remediation Skills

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

Open `.zazzles/SETUP.md` in the target and follow its steps. It contains prompts for
checking skill discovery and starting a planning run. It also explains each setting.
The installer writes any rule-file recommendations to `.zazzles/agent-rules.md` and
leaves your rule files untouched. Apply required items before checking discovery.

Commit the full skills, pointers, any linked folders they use, the `.zazzles/`
support files, and the rule-file additions you applied. Keep local findings, plans, prompts and run logs under `.zazzles/runs/`.
Its committed `.gitignore` keeps those files local. Teammates and cloud sessions see the
skills after they check out the commit and open the repository in a supported tool.

The installer discovers the skill directories present in the checkout. The planning
increment includes the Lead and specification-author skills. The execution increment
adds the other three companion skills.

| Skill | Who loads it |
| --- | --- |
| `zazzles-dependency-remediation` | The Lead reads the findings, triages packages, asks scope questions, and writes the plan. |
| `zazzles-spec-builder` | The Lead drafts a remediation specification. The specification reviewer uses it when review mode is available. |
| `zazzles-spec-driven` | The implementer uses it in the execution increment to carry out approved work. |
| `zazzles-pr-builder` | The implementer uses it in the execution increment to prepare a draft pull request. |
| `zazzles-pr-review` | The independent reviewer uses it in the execution increment to review the draft. |

## Update

From the desired Zazzles revision, preview an update before applying it:

```sh
sh agent/install/install.sh --target ../my-app --detected --dry-run
sh agent/install/install.sh --target ../my-app --detected --yes
```

The update reuses the installed folders unless you choose new ones. It refreshes
unmodified files, removes unmodified files retired from the asset tree, and lists
local edits that it keeps. Your existing settings stay in `.zazzles/config.json`.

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
