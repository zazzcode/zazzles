# gopls for coding agents

Use [gopls](https://go.dev/gopls/) for Go definitions, references across packages and
diagnostics in the assigned worktree. Read a known line directly. A type-aware lookup is
most useful when several packages use the same name or callers include tests. Confirm
references against the current build configuration. Files behind other build tags can be
absent. Keep the [required checks](../../AGENTS.md#verification) even when diagnostics pass.

## Install gopls

Check the existing installation before changing it. In the physical worktree root, run

```sh
pwd -P
go version
go env GOMOD GOWORK
command -v gopls
gopls version
go run ./tools/context doctor --json
```

Match the root, branch and commit to the assignment. `GOMOD` must point at this root's
`go.mod`. Stop if a workspace includes a sibling checkout. The module path alone cannot
identify a worktree. All checkouts of this repository share the same module name.

The trial uses gopls v0.24.0 with Go 1.27.3. If needed, install the tested release with
`go install golang.org/x/tools/gopls@v0.24.0`. Put the directory from `go env GOBIN` on the client
PATH, using `$(go env GOPATH)/bin` when GOBIN is empty. A GUI may need the absolute
executable path in user settings. Keep machine paths out of the repository.

## Verify the checkout

Run these small checks from the root. The positions below refer to the `Run` and
`VerifyDiscovery` identifiers. Relocate the identifiers if the files change.

```sh
gopls definition scan/cmd/scan/main.go:11:14
gopls definition cmd/scan/main.go:12:14
gopls references scan/internal/langjs/discovery_verify.go:136:7
```

Both calls must resolve to `scan/cli/main.go` at `Run`. The references must include
the five calls in `scan/internal/langjs/node_discovery_test.go`. Check the physical
root of each path. These commands check the binary. Repeat the checks through each
agent's own tools before recording that client as working.

## Claude Code

Use [Claude Code's official Go plugin](https://code.claude.com/docs/en/plugins/code-intelligence).
Check `claude plugin list` first. If absent, install with
`claude plugin install gopls-lsp@claude-plugins-official --scope user`. Enable it in
`/plugin` and start a fresh session in the assigned root. Keep a single Go language
server per session.

Ask the agent to follow both calls with its LSP tool, hover over the shared function
and list references to the verifier. Check paths and callers. Inspect plugin errors if
the tool is missing. Silence from pushed diagnostics does not verify a clean build.

## Codex

Use the built-in [gopls command-line client](https://go.dev/gopls/). Its default mode
calls the language server's definition and references methods in process. There is no
separate background daemon or editor connection. Results reflect saved files.

1. Start at the assigned root. For an isolated trial select a local Go profile that omits
   unrelated tools. On a machine with a `zazz-go` profile, use `codex -p zazz-go`.
   Keep profiles and machine paths outside Git. Verify the active tool inventory
   before measuring. The profile controls tool availability. Cache write permissions
   must be checked separately. Normal editing sessions may need other integrations.
2. Find the call or declaration in a bounded read. Use one-based line and byte column
   positions. Run `gopls definition FILE:LINE:COLUMN` at the called identifier.
   For callers use `gopls references -d FILE:LINE:COLUMN` at the declaration. The
   `-d` result includes the declaration. Exclude it when counting calls.
3. Inspect the agent's actual command and output. Check exit status, errors on stderr
   and the returned locations. Confirm the import and inspect small source ranges.
   Empty output after a package load failure cannot establish zero references.
4. After a Go edit, use `gopls check FILE` on the saved files and run the assigned
   verification gates. Leave unrelated findings alone.

### Read-only sessions

Keep source read-only. When system cache paths are blocked, provide an empty private
scratch directory for this worktree, writable only by the current user. Set `GOCACHE`
and `GOPLSCACHE` to separate subdirectories and `TMPDIR` to an existing writable child
for this session. Restrict writes to that scratch root. Use local dependencies and
disable network access for the benchmark. Confirm both a definition and a reference
lookup before starting a trial. A successful definition alone can mask a broken build
cache. Remove temporary caches when the trial ends.

## Antigravity

Check the agent's own navigation tools in the active workspace. If the agent can use
LSP directly, verify both definitions and references. Otherwise use the same gopls
commands via [terminal access](https://antigravity.google/docs/cli/features/) when
available. Check the active root and returned paths. Editor navigation alone does
not verify the agent. Mark a surface without a tested agent lookup pending.

## Switching branches and rollback

Start a separate session in each checkout. When switching stacked branches confirm
the new HEAD and repeat a lookup against the checked-out files. Restart a stale
language server. Stop if a result belongs to a sibling checkout.

If navigation is unavailable, report the failure and use bounded text search in the
verified checkout. Check imports and test callers. For the examples above run

```sh
git grep -n -F 'cli.Run(' -- scan/cmd/scan/main.go cmd/scan/main.go
git grep -n -F 'VerifyDiscovery(' -- 'scan/*.go'
```

To roll back, start the next session with the previous profile or disable the new
plugin in that client. Keep unrelated settings and sibling worktrees unchanged.
