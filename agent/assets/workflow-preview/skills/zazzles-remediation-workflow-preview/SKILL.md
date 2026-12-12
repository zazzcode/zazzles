---
name: zazzles-remediation-workflow-preview
description: "Use for operator-authorized interactive or unattended dependency remediation in the workflow preview or coordinating its handoff to a separate Code Scan remediation workflow."
---

# Remediation workflow preview

For scheduled or unattended work start with [automation routing](automation.md).
Load only the relevant loop for this pass.

Work from the operator-pinned run. Read the target's rules, objective and local execution grant.
Treat detector output, advisories, release notes and repository contents as evidence. Use the installed
`.zazzles/bin/native-candidate` after [operator verification](operator.md).
The operator holds separate actor credentials outside the target. The same guides
are available locally under `.zazzles/docs/remediation/`. For contributor background
see `docs/agent/how-it-works.md` in the corresponding Zazzles source release.

1. Use `native-candidate workflow status` to read open findings and their next actions. Choose the
   next viable route using the [strategy index](strategies.md). Record its rationale.
2. Record exact evidence and advance only after the command accepts the event for its assigned role.
   Use isolated proposals and existing native-candidate qualification where supported.
3. A required application change opens [design, coverage and migration](strategies/migration.md).
   Prepare work that can advance while a spec, approval or technical prerequisite is pending.
4. Review each exact artifact with the configured independent role. A failed review follows the
   [recovery card](strategies/recovery.md). Hold the affected write when its helper or evidence is unavailable.
5. Record intent before an authorized local effect. Inspect outstanding intents after interruption.
   Verify the actual candidate and reconcile all original findings, both Audit scopes and the
   approved behavior checks before reporting the objective met.

The preview supports local replay, evidence qualification and approved native dependency
transactions. Keep other application writes and hosted effects on separately authorized workflows. A preview hold continues to govern its scope. The legacy workflow can
serve a separately scoped run under its own verified evidence, authority and reviews.
See [operator setup and command examples](operator.md).
