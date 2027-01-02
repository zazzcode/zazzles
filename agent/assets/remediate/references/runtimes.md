# Remediate end-of-life runtimes

Check Node.js, Python and PHP on every remediation pass before package selection
or resolution, including when Audit reports zero package findings. Work from
the exact target revision and cover every project and environment it uses or
explicitly supports. Retain the original runtime and dependency baselines before
making changes, including both dependency scopes and their original advisory IDs.

## Start from Audit's lifecycle evidence

- Run `audit query runtime --bundle DIR` on the baseline capture and read
  `recommendation_evidence.lifecycle` and `runtime_layer` in `inspect`, or for
  Python and Composer projects in `coverage`. An npm, pnpm or Yarn project in a repository that `inventory` refuses has neither. There, the
  plan's unit of kind `runtime` and the rows of `audit query runtime` decide. When a row has `current_basis` `floor`,
  measure the running release first. Each row names the project, runtime, environment and context,
  its status (`supported`, `ending`, `eol` or `unknown`) and its end dates. `baseline.recommended`
  in a row is no order to upgrade: Audit gives it also when it plans none. The target is that of the plan's unit of kind `runtime`. Without such a unit, it is
  `runtime.recommended` of [Audit's recommendations](recommendations.md), with its `recommended_reason`.
- **A measured release comes before every file.** When `runtime.stated_by` has the `place` `measured`, Audit judged
  the plan on that release. When the plan then has no unit of kind `runtime`, and the support of that line does not
  end within 6 months, or the number in `runtime.upgrade_months_before_eol` of the project's settings, the target is
  the line of that release. Bring each `eol` pin and floor of the project to it, and no further. Measured releases of
  different lines state nothing. Then Audit goes by the files.
- **Files can be ahead of what runs,** after a merge and before the next deployment. When the files name a newer version
  than the measured one, Audit goes by the files. Change no runtime file to the older release. Bring each `eol` pin and
  image of the project to the version that Audit goes by, and no further. Tell the owner that the new version is not
  deployed yet.
- After the owner has deployed an upgrade, measure again and record it with `--runtime-evidence`. Audit cannot see that a record is old.
- Composer obeys `config.platform.php`, whatever was measured. When its value does not allow a release that the plan
  names, set it to the measured release in the same draft.
- Reread the live upstream sources only when the schedule is stale (limit
  `schedule_stale:<runtime>` or more than 90 days old), a row is `unknown`,
  or a newer line exists than the schedule lists. Otherwise cite the saved
  schedule's identity and age.
- When the plan has a unit of kind `runtime`, and the state below is `none`, upgrade as for
  `required`: the plan also upgrades a runtime whose support ends soon.
- Act on `runtime_layer.state`. It reads the baseline's `current_basis` and
  measured releases (`observed`), so a declared floor never passes for the
  running release. An `eol` row bound by an exact or line declaration, in any
  environment, always makes the state `required`.

| State | Next step |
|---|---|
| `required` | Upgrade to the Audit target. |
| `floor_only` | Raise the stale floor only, at most to the lowest measured release. That release verifies it. The plan can have no pull request for this. |
| `unverified` | Measure the running release before choosing between an upgrade and a floor edit. Dependent actions stay held. |
| `none` | Audit planned no runtime move for this project and no exact or line pin is `eol`. Still act on any `eol` or `ending` lifecycle row for another environment or support promise, using the sections below. |

- `recommended_below_locked_minimum` means a locked package requires a newer
  line than the maintained target. Check the blocking package and its runtime range.
  This is a planning decision, not missing evidence. Keep affected changes held
  until you have a verified route and do not recapture for it.
- Read "Python wheels", "Python floor" and "Node floor" in the run conditions of `digest.md`.
  They are warnings. For a package without a wheel for the new Python, plan the named release
  together with the upgrade, or prove in a container that it builds. Raise a floor that locked
  production packages do not support. No such line does not prove that all is well: Audit
  reads affected Python packages only, and nothing for Yarn.
- Record a measured release as a `--runtime-evidence` record
  (`zazzles.audit.runtime-observation/v1`) for the next authorized capture.

This card is about runtimes. For packages, read
[the support dates](strategy.md#read-the-support-dates).

## Establish which releases are in use or supported

- Inspect development, test, CI, build and deployment configuration. Follow
  version files, workflow matrices, build arguments, container stages and base
  images, deployment manifests and platform configuration to the effective
  runtime versions. Record the source path and line, environment, resolved
  release and image or artifact digest where applicable. Include inactive
  paths that are still part of the target's support promise. For example,
  compare Node.js version files, package engines and CI setup with the
  runtime in the final image. Check Python virtual environments and marker
  versions. For PHP, compare Composer's platform setting with CLI and
  the actual server runtime, including distribution package defaults.
- Read support documentation and manifest constraints alongside actual pins.
  Record compatibility floors and explicit support promises separately. A
  local interpreter, broad range or engine declaration cannot establish which
  version a target uses. A range that permits end-of-life releases is also
  distinct from a documented promise to support them.
- When the saved schedule needs a reread, read the live upstream sources for
  each affected release line or explicit support promise. Record the source URL,
  observation date, support phase and relevant support end dates. Resolve
  ambiguous or conflicting evidence before relying on it.
  - Node.js uses the [release status](https://nodejs.org/en/about/previous-releases)
    and [Release Working Group schedule](https://github.com/nodejs/Release#release-schedule).
  - Python uses the [Developer's Guide version status](https://devguide.python.org/versions/).
  - PHP uses [supported versions](https://www.php.net/supported-versions.php)
    and [unsupported branches](https://www.php.net/eol.php).

## Decide and carry out the upgrade

- Active and security-maintained releases may stay when compatible. If relying
  on vendor support beyond upstream end of life, require dated vendor evidence
  for the exact distribution, release, update channel and security coverage.
  Record the upstream end-of-life status and the vendor support end date separately.
- For a `required` layer, a confirmed end-of-life runtime or an explicit support
  promise, use the Audit target by default. It is the smallest supported Node.js LTS line, Python
  stable line or PHP supported branch that the locked packages accept and that has enough
  support: more than 6 months, or more than the number in `runtime.upgrade_months_before_eol` of the
  project's settings. Use another supported line only for a recorded reason, such as the framework's
  supported runtime range, unrelated platform changes or a deployment constraint.
  Before you take another line, check the supported lines above the target, up to `runtime.newest`,
  smallest first. Take the first one that the reason does not exclude, and
  record why, also in the `note` of the [plan's entry](dependencies.md#write-down-what-became-of-each-pull-request).
  Record until when each line gets security fixes, or "unknown". The
  publisher's own date wins.
  Review the impact of the chosen line first. A Python projection with
  blockers or uncertain evidence needs review before use. Hold dependent work while resolving blockers on
  the proposed line. A target with `no_compatible_maintained_line` needs its runtime
  constraints resolved first.
  If `current_source` is `platform-disabled`, keep Composer work that depends on the
  disabled PHP platform held while verifying the actual runtime.
  Record why before choosing a line Audit did not name.
  For `floor_only`, edit only the stale floor.
  Test the selected line and
  [compare the old and the new version](behavior.md#compare-the-old-and-the-new-version).
  Follow upstream migration guidance and reconcile
  actual pins, image and platform settings, compatibility floors, supported
  matrices and documentation. Make the runtime upgrade the first implementation
  layer for the work that needs the new version, after the [tests work](tests.md). [One rule](stack.md#what-a-draft-stands-on)
  says what each draft stands on. Include
  the minimum dependency or caller changes needed to build and run that layer. If compatibility requires intermediate
  steps, identify the blockers and keep the path to the maintained release explicit.
- Investigate unknown versions, environments or support. If a dependency on
  that evidence blocks safe progress, hold only the affected work and continue
  eligible work. Report the missing evidence and what would resolve it.
- Use the [migration process](migration.md) when runtime behavior, callers or
  a public support contract changes. Pin the independently reviewed design
  revision before implementation. Implement and test within the grant without
  waiting for owner approval unless stricter instructions apply. Link the
  reviewed design from each authorized draft, or follow the
  [rule for a private design](migration.md#propose-the-design-in-the-target-repository).
  Keep the PR in draft through
  independent agent review, fixes and passing re-review on the final head.
  Present the proposal for owner acceptance through its PR. Only the owner
  marks it ready. Follow [branch management](stack.md) for publication and
  preserve all signed gates.
- Keep lifecycle evidence and unresolved runtime work distinct from signed
  package findings. Preserve original advisory IDs and let the controller
  decide eligibility for actions it governs. Honor its holds and do not bypass
  engine or platform checks, review requirements or any other control.

## Verify and report

- Verify the actual runtime version in clean test and deployment environments
  or their authorized equivalent. Validate lockfiles using the target's pinned
  resolver and confirm intended installations. Exercise the relevant test
  matrix, build, [startup](behavior.md#run-the-application-safely) and representative behavior. Rebuild and exercise
  affected images and check the pinned production artifact when authorized.
- Once the upgraded runtime is verified, select the dependent package changes
  and regenerate their lockfiles on the new runtime with the target's pinned
  resolver. Independent actions stay where you planned them. Get
  fresh dependency evidence for all and production scopes. Compare both scopes against
  the original baselines and the immediate parent for any stacked layer.
- Recheck the runtime inventory, support evidence and changed pins on the final
  head and repeat on the exact integrated revision when available. Treat blocked
  or unobserved environments as open. Keep the runtime work open when only the
  package findings have cleared.
- Report unresolved end-of-life releases, evidence gaps and compatibility
  blockers with their affected environments and next action, in the PR's
  [overview](behavior.md#start-with-the-overview). Include dated
  lifecycle sources, exact tested versions, lockfile and application checks,
  results for both dependency scopes and the draft or publication status.
