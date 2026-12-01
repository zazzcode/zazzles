# Remediation Skills

[Zazzles modules](../README.md#modules) · [Remediation Skills user docs](../docs/agent/README.md) · [Remediation philosophy](../docs/philosophy.md)

**Remediation Skills** (`agent/`) are skills, playbooks, guides and agent definitions
installed into a repository. The user's own coding agent follows them to fix security findings,
ending in draft pull requests a person reviews. They are not a separate program and run no model
of their own. This module was previously planned as Zazzles Agent, and before that as Fix.

The skills work with findings from any source: [Code Scan](../scan/README.md),
[Dependency Audit](../audit/README.md) and [Endpoint Probe](../probe/README.md) reports, other
scanners' SARIF files (SAST, DAST, endpoint probes), or a SAST tool's API. With them installed,
the coding agent:

- fixes every finding: it upgrades every dependency with a known vulnerability, or replaces it with
  built-in features or in-app code when that is simpler, and fixes every reported vulnerability and
  poor practice, investigating Review items rather than guessing;
- splits the work into pull requests that suit the user, for example one per CVE severity level;
- writes tests on the current version before changing code, where the affected code has none;
- asks the committer at fixed checkpoints and records the answers in the plan.

The remediation follows the [remediation philosophy](../docs/philosophy.md): connect each change
to its finding, preserve intended behavior and existing protections, and verify.

**Status:** in work. [Implementation plan](../.zazz/project/implementation-plan.md#next-up)
