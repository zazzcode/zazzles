# Remediation framework

Remediation Skills help your coding agent turn saved Dependency Audit evidence
into reviewed changes and verify every original finding on one integrated Git
revision. The agent chooses the approach. The target-local `remediate` command
qualifies evidence, enforces the signed workflow, and records what is ready,
blocked, or verified.

Browse the [seven sample applications and their project repositories](../samples/README.md). The
[Capital example](../audit/agents/README.md#when-a-fix-needs-investigation) shows how
to distinguish a proposed upgrade from a decision that needs investigation. Use a
complete baseline for remediation. Public samples and SBOMs omit required run evidence.

- [Install Remediation Skills](installing.md) in the application repository.
- [Check runtime support](running-a-remediation.md#check-runtime-support-before-selecting-packages)
  for Node.js, Python and PHP from Audit's lifecycle evidence before planning
  package updates.
- [Run a remediation](running-a-remediation.md) from saved captures through
  local verification and draft publication preflight.
- [Work in draft PRs](running-a-remediation.md#work-in-draft-prs) during
  unattended runs. Only the owner marks a proposal ready after independent
  agent review, fixes and a satisfactory final review.
- [Plan review units](planning-review-units.md) so each draft PR stays small,
  installable and reviewable, with slicing kept as a last resort.
- [Understand the architecture](how-it-works.md), including coverage,
  relationship-aware comparison, and recovery.
- [Run the Code Scan and remediation pilot](scan-remediation-iterative-improvment-guide.md) one application
  at a time. Build both Go tools and account for every reported finding.
- [Work with saved Code Scan evidence](code-scan-evidence.md) to inspect private intake,
  compare rescans and verify the evidence for independent source review.
- [Contribute](contributing.md) to the controller, evidence adapters, installer,
  and skill.

The integrated dependency workflow covers locked npm and pnpm projects with
both detector scopes, and locked Yarn 1 and Yarn 4 projects with their one all-scope pass,
with qualified frozen Audit evidence. Candidate preparation,
test execution, and any hosted publication require separately authorized actors
or tools. The included offline rehearsal exercises the controller with real
Audit capture and comparison over synthetic evidence. Code Scan repairs use an
[independent source handoff](how-it-works.md#code-scan-handoff).
