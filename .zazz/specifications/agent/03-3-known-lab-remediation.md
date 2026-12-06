# Known-lab and unattended remediation workflow

## Scope

Update the root README and module index, `docs/agent/`, the generated setup and rule templates
under `agent/install/`, and the installed Lead skill, guides, playbooks and process templates
under `agent/assets/`. The installer flags obsolete generated checkpoint wording for
manual update. Add asset and installer tests for both the dispatch and upgrade paths.
Document the policy for code remediation in a requested later phase. The delivery changes
documentation and agent guidance. Scanner and audit engines stay outside this scope.

## Contract

- User docs MUST present install, capture audit, plan, and execute in that order with copyable
  commands and prompts. Show a named remediation fork and separate reference lab.
- The installed guidance MUST infer ordinary local implementation authority from an
  unattended remediation request. Audit-only and plan-only boundaries, independent evidence
  review and the committer's C5/C6 authority MUST remain explicit.
- A remediation request MUST include intentional vulnerabilities in its stated phase by
  default. The retirement playbook MUST join finding, behavior checks, fixture expectations
  and generated evidence. Explicit preservation exceptions and reference-lab separation MUST
  carry through intake, execution and closeout.
- A known uncovered package artifact MUST remain a separate coverage gap even if a
  lock-graph audit is clean.

## Verification

Run `go test ./agent/...`, Markdown lint on the changed source documents and shipped assets,
and compare the installed authority and decision table with the user and generated examples.
