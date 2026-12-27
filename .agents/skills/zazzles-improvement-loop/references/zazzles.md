# Zazzles facts

What the phases need to know about this repository, in one place. The linked documents own the details.

## The three parts

| Part | What it does | Code and text |
|---|---|---|
| Remediation Framework | Guides a coding agent from evidence to reviewed pull requests | Installed skill and cards `agent/assets/remediate/`; standards installed in the target `agent/install/standards/`; installer `agent/install/`; `remediate` tool `agent/cmd/`, `agent/cli/`, `agent/internal/`; guides `docs/agent/` |
| Dependency Audit | Finds vulnerable and outdated packages and runtimes, and recommends targets | `audit/`, guides `docs/audit/` |
| Code Scan | Finds weaknesses in the application's own code, with optional model judgment | `scan/`, analysis rules `docs/scan/analysis/`, guides `docs/scan/` |

## Where a fix belongs

| The cause | Fix it in |
|---|---|
| Audit reports something wrong, unclear or incomplete | Dependency Audit. A correct report needs no warning in the skill |
| Code Scan misses or misreads code, lacks evidence, asks or judges wrongly, or advises a wrong repair | Code Scan, as a general rule by the [analysis guides](../../../../docs/scan/analysis/README.md) and [general detection](../../../../.zazz/standards/general-detection.md), never one application's names |
| Saved evidence cannot be read, selected or compared | The `remediate` tool |
| The agent had the facts and did the wrong thing, or had no rule | The installed skill |
| A rule about how the target's code or tests are written | The standards installed in the target. They are not zazzles' own `.zazz/standards/` |
| Text in the target misled the agent | The installed skill's step that prepares the text, not a rule that argues with the text |
| Work that the agent cannot do, such as replacing a production key | A "Required follow-up" for the development team in the remediation report, also handed to the agent that repairs the code |

## Sample applications

The [sample catalog](../../../../.zazz/project/vulnerable-sample-apps.md#applications) has sources, pinned revisions and
expected Code Scan findings, and the [sample reports](../../../../docs/samples/README.md) show which applications Audit
covers. Both hold answers: they are for you and the evaluator, never for the agents of a run. A good set has npm, pnpm,
Yarn, Python and PHP, a server framework of each language, and one larger application.

Work on a copy: a clone outside every zazzles worktree, pushed only to a test repository that the owner created empty, such
as `<application>-test`. Fill it like this, for a first and for a next run. The copy then has the history up to the start
commit, and no tags, other branches or later commits, which can hold fixes or an earlier run. `$BRANCH` is the name
of the original's default branch, because its CI may run for that name only:

```bash
git init -b "$BRANCH" "$APP"
git -C "$APP" fetch --no-tags <original source> <full start commit>
git -C "$APP" checkout -B "$BRANCH" FETCH_HEAD
git -C "$APP" remote add origin <test repository>
git -C "$APP" push -u origin "$BRANCH"
```

## Build, install, audit, scan

The lead runs the first block from a clean zazzles worktree at the recorded commit. `$APP` is the application's copy and
`$OUT` a private folder outside both repositories.

```bash
CGO_ENABLED=0 go build -o "$OUT/bin/audit" ./audit/cmd/audit
go build -o "$OUT/bin/remediate" ./agent/cmd/remediate
go build -o "$OUT/bin/scan" ./scan/cmd/scan
agent/install/install.sh install --target "$APP" --dry-run
agent/install/install.sh install --target "$APP"
agent/install/install.sh verify --target "$APP"
```

The installer puts the skill, `audit` and `remediate` in the application, but not `scan`. In the application the agent
starts at `.zazzles/SETUP.md` and runs these itself; put the exact scan command in its brief.

```bash
"$OUT/bin/audit" run --target "$APP" --out "$OUT/audit-before" --scope all --remediation-facts --package-freshness --no-input
"$OUT/bin/scan" --analyze --run-manifest --repository-id "$ID" --output-dir "$OUT/scan-before" "$APP"
```

The scan above makes no model call. `$ID` is an invented name for the application. `--judge` sends paid requests and needs
the owner's word. More: [install](../../../../docs/agent/installing.md),
[run a remediation](../../../../docs/agent/running-a-remediation.md),
[run an audit](../../../../docs/audit/guides/running.md), [run a scan](../../../../docs/scan/running-scans.md),
[decision models](../../../../docs/scan/decision-models.md).

## Agents and models

[Models for each role](../../../../.zazz/standards/project-preferences.md#models-for-each-role) owns the choice for the lead,
builders, evaluators and reviewers. An application agent runs on the latest available Opus or Astra. When it is stuck, it may
call in the model that the table has for the most difficult work, if the scope that the owner confirmed includes it.

## Branches, pull requests and checks

- Branch from current `origin/stage`; pull requests are drafts to `stage` or to the parent branch. The Git and GitHub
  identity is `zazzcode`.
- Titles, slices, review passes and "ready": [PR process](../../../../.zazz/standards/pr-process.md),
  [PR slices](../../../../.zazz/standards/pr-slices.md).
- Follow [contract selection](../../../../.zazz/standards/spec-hygiene.md#where-the-contract-lives)
  and [catalog maintenance](../../../../.zazz/standards/spec-hygiene.md#maintaining-the-specification-index)
  for each deliverable in the [dated index](../../../../.zazz/specifications/index.md).
- Checks: [contributor guide](../../../../docs/contributing.md#verification). At least these, for the parts that changed:

```bash
gofmt -l audit agent scan tools
go vet ./audit/... ./agent/... ./scan/...
go test ./audit/... ./agent/... ./scan/... ./tools/docguard
go run ./tools/mdlint -base "$(git merge-base origin/stage HEAD)"
go run ./tools/prsize -base "$(git merge-base origin/stage HEAD)"
```

Commit before you run the last two. For a skill in `.agents/skills/` also run the front matter command of
[Zazz framework skill validation](../../../../.zazz/standards/zazz-framework-skill-authoring.md#validation). For a stacked pull request, use its parent branch in
place of `origin/stage`.

## Which text owns what

| Text | Owns |
|---|---|
| This skill | The loop over several applications, the list, the discussion, the building order and the next run, for all three parts |
| [Code Scan pilot guide](../../../../.zazz/docs/scan-remediation-iterative-improvement-guide.md) | How Code Scan evidence is captured, bound, reconciled, evaluated and repeated, and the pilot on one application at a time |
| [`remediate` skill](../../../../agent/assets/remediate/SKILL.md) | How an application is remediated |

Code Scan work in a run follows the guide's evidence rules. You apply them; the application agents do not get the guide,
which is not for a clean remediation context. Three things differ. All applications of a run must meet the same zazzles, so
they may run side by side, and a tool gap is recorded and its affected work held, not corrected during the run. And the
application's agent prepares the text and takes the baseline as the installed skill leads it; you do neither.
When the owner asks for the pilot instead, the guide governs all of it; use phases 3 to 8 for the gaps that the owner wants
to discuss.
