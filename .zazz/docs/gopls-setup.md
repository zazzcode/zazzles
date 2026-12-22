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
server per session. Avoid registering the MCP server alongside this plugin.

Ask the agent to use its LSP tool to follow both `cli.Run` calls above, hover over
`Run` to verify the arguments and return type, then list references to `VerifyDiscovery`.
Verify paths and test callers. Inspect plugin errors if the tool is missing. Claude can
receive diagnostics when it opens or edits files. Silence does not verify a clean build.

## Codex

Use the [gopls MCP server](https://go.dev/gopls/features/mcp) over local stdio. Check
`codex mcp list` for an existing registration under any name. Preserve a working
entry. For a new read-only registration, add
one table in the [Codex user configuration](https://developers.openai.com/codex/mcp)
at `~/.codex/config.toml`. Leave `cwd` unset so each new session uses its own root.

```toml
[mcp_servers.gopls]
command = "gopls"
args = ["mcp"]
enabled_tools = [
  "go_workspace", "go_search", "go_file_context",
  "go_package_api", "go_symbol_references", "go_diagnostics",
]
```

If you created the entry with `codex mcp add gopls -- gopls mcp`, add the allowlist
to that table before starting the trial. Use only one registration.
The allowlist excludes workspace renames and network vulnerability checks. Save files
before asking the detached server to inspect them. Do not import `gopls mcp -instructions`
as startup policy. The repository's [agent instructions](../../AGENTS.md) apply.

Use the server name from `codex mcp list` when checking the entry with
`codex mcp get NAME`. For the new table above, run `codex mcp get gopls`.
Start a fresh session at the worktree root and check `/mcp`. Verify the tool results.

1. Call `go_workspace` without a directory override. Require this checkout's physical
   module root before relying on other calls.
2. Call `go_symbol_references` with `file` set to the absolute path of `scan/cli/main.go`
   and `symbol` set to `Run`. Verify both entry points above. For the reverse lookup
   check the import and use `go_search` to locate candidate declarations. Confirm
   the exact definition with the CLI commands above when names collide.
3. Repeat with the absolute path of `scan/internal/langjs/discovery_verify.go` and
   `VerifyDiscovery`. Check the test file and call locations.
4. Call `go_diagnostics` with the absolute paths in `files`. It checks the workspace
   and runs additional analysis on the named files. Inspect reported locations before
   acting. Leave unrelated findings alone.

For a simple entry-point question read the two short files first. A reference query
for a widely used symbol like `Run` can return dozens of unrelated test locations.
Use `go_file_context` for cross-file dependencies and `go_package_api` for a package
surface when needed. After a Go edit check diagnostics for the changed files, then run
the assigned build, vet and tests.

## Antigravity

First check whether the agent can already resolve both definitions and the verifier
references. An editor's Go navigation alone does not demonstrate agent access. If
needed, add a local stdio server in [Antigravity MCP settings](https://antigravity.google/docs/mcp/).
Merge only the `gopls` entry into the user file's `mcpServers` object. Preserve existing
servers and omit a fixed worktree path.

```json
{
  "mcpServers": {
    "gopls": {
      "command": "gopls",
      "args": ["mcp"],
      "enabledTools": [
        "go_workspace", "go_search", "go_file_context",
        "go_package_api", "go_symbol_references", "go_diagnostics"
      ]
    }
  }
}
```

Restart the server from the assigned workspace and check the tool list. Repeat the
Codex workspace, reference and diagnostic checks through the agent. Mark the client
pending until it returns the correct paths.

## Switching branches and rollback

Start a separate session in each active checkout. On a stacked branch change, check
the new HEAD and repeat a lookup against the checked-out files. If the result is
stale, restart the server in that checkout. A result from a sibling is a stop condition.

If the tool is missing in a verified checkout, use bounded text search and read the
matching lines. Check the import path as well as the symbol name.

```sh
git grep -n -F 'cli.Run(' -- scan/cmd/scan/main.go cmd/scan/main.go
git grep -n -F 'VerifyDiscovery(' -- 'scan/*.go'
```

Before a trial, record which entries already exist. Restore any edited entry to its
previous state. For a newly added entry, use `codex mcp remove gopls`, remove only the
Antigravity `gopls` entry, or disable the new Claude plugin in `/plugin`. Restart that
client and check that the other registrations remain unchanged.
