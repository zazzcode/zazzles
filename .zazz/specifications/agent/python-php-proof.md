# Prove a fix in Python and PHP, and cover what Audit does not check

## 1. Capability

The signed commands of the remediation tool refuse Python and Composer projects. The cards named those commands and did
not say what proves a fix instead, so an agent could take an advisory that is only missing from a list for a fixed one.
Audit can also leave out a package, above all one that comes from a Git address, and such a package looked clean. The
owner accepted the rules below on 2026-12-23. This deliverable changes the installed `remediate` skill and the user guides.

## 2. Required reading

- [Proof that an attack is stopped, and required follow-ups](proof-and-follow-up.md).
- [Look up the publishers' own advisories](publisher-advisories-lookup.md).
- [The pull request tells the team everything](pull-request-overview.md).

## 3. Rules

- For Python and PHP an advisory counts as fixed only when a new Audit run completed every check, no longer lists it, and the
  new locked version is outside the affected range that the first run recorded, for the full project and for production.
- When Audit is incomplete only because it cannot check certain packages, a fix of a package that it did check counts if all
  other conditions hold. For a package that only development uses, the full project is enough. Each unchecked package stands
  under "Not fixed, and why". The project is never called clean.
- The cards name the commands that work there: `coverage`, trial commits with a new capture each, `stack` and
  `audit compare`. "Supervised trials only" limits the signature, not the work.
- When a stack starts with a runtime upgrade, that layer is captured before any package changes and is the `--parent`.
- A package that Audit does not audit gets a lookup in four steps and stands in the pull request as "not audited by Audit".
- A branch or tag in a Git requirement is replaced by the full commit that the application has now. The pull request says that
  changes from that branch no longer arrive by themselves. If the commit cannot be found, nothing is changed.

## 4. Decisions

**Decision.** `unverified` in a comparison is undecided, and the card says what resolves each of the two common reasons.
**Why.** A trial with a small Composer project gave `unverified` for every advisory until the project declared its PHP
version. Audit reads only that declaration here: a capture with `--runtime-evidence` changed nothing. So the card compares
the release in use at both commits and then the versions.

**Decision.** A pass with exit 1 is complete. **Why.** Exit 1 only says that it found advisories. A draft that fixes one
package while another stays open would otherwise prove nothing.

**Decision.** After a runtime upgrade the card reads the two steps of the chain. **Why.** The comparison of the whole stack
says `environment_changed` for every advisory. The first step must keep advisory and package version, the second must clear it.

**Decision.** In Composer the commit rule covers only branches. **Why.** A tag is a normal version there. Composer refuses
`1.2.0#COMMIT`, and with `dev-main#COMMIT` the lockfile no longer holds the version that Audit needs.

**Decision.** For a package that Audit cannot check, the card has separate steps for Python and Composer. **Why.** For a
Composer project with a package on a branch, Audit's `reason` names no package, and Composer's output lists only packages with
an advisory. The lockfile shows which packages have a version number, and Composer checks those.

**Decision.** The commit rule stands once in `dependencies.md` for every package manager. **Why.** One place per rule; the
language cards link to it.

**Decision.** The user pages describe the rules of the two earlier layers too. **Why.** Those layers were built before the
pages existed.

## 5. Acceptance criteria

1. Both installed copies hold the three conditions, the commands and the meaning of `unverified`. `TestInstallPythonPHPProof`.
2. Both copies hold the four lookup steps and the commit rule for every package manager. `TestInstallUncheckedPackages`.
3. The running guide names the commands for these projects, and the user pages describe each rule.
   `TestGuidePythonPHPProof`, `TestRemediationRulePages`.

Tried on a small Python and a small Composer project: each named command, and each place of the commit except the Python
lockfiles. Not proved here: that an agent follows the cards.

## 6. Out of scope

Signed support for Python and PHP in the tool. Which packages move together, unused packages and the order of a Python runtime
upgrade come in the next layer.
