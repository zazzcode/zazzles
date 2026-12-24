# Set up the optional GitHub token for publisher advisories

## 1. Capability

[Issue 597](https://github.com/zazzcode/zazzles/issues/597): without a token, GitHub's limit of 60 requests an hour stops
[Audit's check with the publishers](../audit/30-publisher-advisories.md) early, and no page said how a person sets the
token up or what the remediating agent does then. The owner accepted on 2026-12-23: a token of its own, with full setup
instructions; the login of `gh` is not used.

## 2. Required reading

- [Look up the publishers' own advisories](publisher-advisories-lookup.md).

## 3. Rules

- The install guide holds the whole setup in numbered steps: create, save outside the project, make it available to the
  agent, check it in the agent's shell without printing it, renew, remove, and CI. Other pages link to it.
- No text asks for a token with a permission. Audit reads only `ZAZZLES_AUDIT_GITHUB_TOKEN`.
- A person does the setup, not an agent, and the guide says so.
- What the guide says about Claude Code, the Codex tools and GitHub is linked to their documentation, or is a command
  that the person checks.
- A token that GitHub refused (`no_access` with `HTTP 401, token refused` in `not_checked`) comes first. It is
  reported and is never a clean result.
- When the check stopped at a rate limit: variable set, run the same audit again after the limit, on the same commit,
  into a new folder, and use that capture in place of the first; not set, do the separate lookup and name the variable
  once in the overview, with a link to the setup steps. The separate lookup covers what the check left open.
- An agent does not create a token, does not ask for one in the chat, and does not pass on the token of a signed-in `gh`
  or another token that it finds.
- The count of an audit whose check stopped early is not compared with another count.

## 4. Decisions

**Decision.** The full setup stands in the install guide only. **Why.** A person needs one page, and copies drift.

**Decision.** The check command is `printenv` piped to `grep -q .`. **Why.** It sees only an exported variable, which is
what Audit gets, and the value is in no command line and no output.

**Decision.** If a second run also stops at the limit, the agent does the separate lookup. **Why.** An unattended run
needs a next step.

## 5. Acceptance criteria

1. Both installed copies hold the rules of section 3 for the agent, between Audit's result and the lookup steps.
   `TestInstallPublisherToken`.
2. The install guide holds the numbered steps, the check command, the desktop app, Codex and CI, and the other pages link
   to it. `TestGuideSetsUpPublisherToken`.

Not proved here: that agents follow the rules. The case that shows it in the next run: an audit of an application with
many packages, without the variable, stops at the limit. The agent does the separate lookup, names the variable once in
the overview, asks for no token and compares no count. Also not tried: the setup in the Claude desktop app, the Codex
tools and a CI system. The guide states what their documentation says and has the check command.

## 6. Out of scope

Audit's messages and digest, which are a change of their own; the command in the installed setup guide
(`agent/install/bundle.go`), a separate decision; a message at the start of a run; and any use of the `gh` login.
