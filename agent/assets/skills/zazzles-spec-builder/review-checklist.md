# Specification review checklist

- Compare every planned unit and affected workspace member with the findings. Verify all advisory
  IDs and aliases, installed versions, project paths and selected scope. Check that the clearing
  version is the lowest published stable version outside all affected ranges, or cite the accepted
  exception. A package manager's suggested latest fix does not establish the lowest fix.
- Link usage sites and readiness to source file and line. When tests are planned, check the named
  application boundary, planned behavior and test bound. Check prerequisite test work and the tier
  or work-item playbook's entry criteria.
- Map each acceptance criterion to a specific check, expected result and evidence location. Check
  that commands were verified in this project, cover its intended workspace and scope, and use the
  repository's install policies. Keep baseline and after results explicit.
- Check that allowed files and changes follow the approved dependency, test or design scope.
  Require observable halt conditions for failures, scope changes and escalations.
- Check that the implementer prompt names the current specification, exact skill files, checkout and
  base, results, first check, allowed files and stop conditions. Require role separation and an
  explicit C3 decision. Confirm the specification keeps a place for accepted changes and evidence.

Missing advisory IDs, a higher fix without accepted justification, and an acceptance criterion
with no check are `blocking`. Use `should fix` for a concrete within-scope improvement and `note`
for a non-blocking observation. Cite the affected section and the source for each finding.
