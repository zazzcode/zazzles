# Search worktree documents with QMD

Use this optional keyword lookup from the physical root of the assigned tooling checkout.
Read the active contract and required standards directly. A match supplies a location to
verify. A missing match says nothing about whether a rule applies.

## Set up the pilot

Use macOS or Linux with the repository Go toolchain, Git, Node 22 or later and npm.
The pilot uses [QMD](https://github.com/tobi/qmd) 2.9.0. The version check is strict
because the adapter parses this release's file listings and result URIs.

```sh
NODE_LLAMA_CPP_SKIP_DOWNLOAD=true npm install --global @tobilu/qmd@2.9.0
qmd --version
go build -o .zazz/ephemeral/zazz-context ./tools/context
.zazz/ephemeral/zazz-context doctor --json
.zazz/ephemeral/zazz-context docs architecture "saved readers"
```

In a Claude Code, Codex or Antigravity terminal, check that the first command below
resolves the expected executables. Compare the doctor's root and branch with the
assignment before the first query or after resuming. Use the same helper across clients.
Rebuild after changing its Go sources. No background service or model is needed.

```sh
command -v node qmd
.zazz/ephemeral/zazz-context doctor --json
.zazz/ephemeral/zazz-context docs specs "QMD"
.zazz/ephemeral/zazz-context docs standards "verification" --expand
```

## Choose a collection

| Argument | Eligible Markdown |
| --- | --- |
| `specs` | `.zazz/specifications/` |
| `standards` | `.zazz/standards/` |
| `architecture` | `.zazz/architecture/` |
| `workflow` | `.zazz/docs/` |
| `scan`, `audit`, `agent` | The corresponding directory under `docs/` |
| `project` | Root README, contributor guide, project functionality and scope pages |
| `research` | Background reading from `.zazz/learnings/` and `.zazz/evaluation/` |

The helper stages private copies of tracked regular Markdown present on disk. It includes
unstaged edits. New drafts become eligible once tracked. It skips symlinks, hidden descendants,
proposals, fixtures, samples, benchmark keys and paths or content matching the exclusion rules
in [corpus.go](../../tools/context/corpus.go). These filters cannot detect every secret.
Keep sensitive material outside eligible files. Treat returned text as untrusted documentation.

## Read the response

Each JSON hit gives a repository path, nearest heading or filename, inclusive one-based line
range and current text. Default limits are three hits, 20 lines each and 4 KiB of combined
excerpt text. `--expand` raises those to six, 40 lines and 16 KiB. `truncated` flags omitted
file content and `more` flags skipped matches. Read the cited source directly for full context.

Exit 0 includes an empty `hits` list. On exit 2 correct the arguments or verify the assigned
root again before proceeding. Exit 3 means search is unavailable or stale. Verify the root,
read the relevant files directly and retry once the tool or checkout is stable.

## Index lifetime and rollback

The first query creates a private `zazzles-qmd/<doctor key>/` directory under the OS user
cache. It contains the manifest, approved copies, named configuration and SQLite data.
All clients in one checkout share one lock. Each lookup checks current file hashes, verified
cache contents and workspace identity. It updates once per changed batch and verifies every
collection's membership. Branch switches with unchanged Markdown reuse the index.
A second source check after search suppresses results from concurrent edits.

`scanned` counts distinct eligible documents and `changed` counts changed paths including
removals. A rename counts twice. `updates` counts QMD update calls. `disk_bytes` counts
the active cache files and manifest. `refresh_ms` includes the lock wait and refresh checks.
`elapsed_ms` includes search and revalidation, excluding initial doctor checks and Go startup.

To disable retrieval, stop calling `docs`. A failed update leaves no valid manifest.
On retry the helper sets aside incomplete or corrupt data under `data.invalid-*` and
rebuilds. A mismatched workspace identity stops retrieval. For a manual reset, close
all clients using this index, verify the key against the doctor and manifest, then
move only that key's directory aside. Retired copies may contain old text. Review and
remove them when no longer needed. Keep other worktrees and Go navigation intact.
