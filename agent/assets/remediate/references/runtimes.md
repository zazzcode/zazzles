# Remediate end-of-life runtimes

Check Node.js, Python and PHP on every remediation pass before package selection
or resolution, including when Audit reports zero package findings. Work from
the exact target revision and cover every project and environment it uses or
explicitly supports. Retain the original runtime and dependency baselines before
making changes, including both dependency scopes and their original advisory IDs.

## Start from Audit's lifecycle evidence

- Run `audit query runtime --bundle DIR` on the baseline capture and read
  `recommendation_evidence.lifecycle` and `runtime_layer` in `inspect` or
  `coverage`. Each row names the project, runtime, environment and context,
  its status (`supported`, `ending`, `eol` or `unknown`), end dates and the
  suggested line from the schedule saved in the bundle.
- Reread the live upstream sources only when the schedule is stale (limit
  `schedule_stale:<runtime>` or more than 90 days old), a row is `unknown`,
  or a newer line exists than the schedule lists. Otherwise cite the saved
  schedule's identity and age.
- Act on `runtime_layer.state`. It reads the baseline's `current_basis` and
  measured releases (`observed`), so a declared floor never passes for the
  running release. An `eol` row bound by an exact or line declaration, in any
  environment, always makes the state `required`.

| State | Next step |
|---|---|
| `required` | Upgrade to the maintained line first. |
| `floor_only` | Raise the stale floor only. The measured supported release verifies it. |
| `unverified` | Measure the running release before choosing between an upgrade and a floor edit. Dependent actions stay held. |
| `none` | Audit planned no runtime move for this project and no exact or line pin is `eol`. Still act on any `eol` or `ending` lifecycle row for another environment or support promise, using the sections below. Plan package work on the base. |

- `recommended_below_locked_minimum` in the reasons means the recommended
  line is below a locked package's minimum runtime. Choose the smallest
  maintained line that meets that minimum and has at least 12 months of
  security support left, test it and record the choice. This is a planning
  decision, not missing evidence: do not recapture for it.
- Record a measured release as a `--runtime-evidence` record
  (`zazzles.audit.runtime-observation/v1`) for the next authorized capture.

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
- For a `required` layer, a confirmed end-of-life runtime or explicit support
  promise, drive the upgrade to the current maintained stable release, choosing
  the latest Node.js LTS for Node.js. For `floor_only`, edit only the stale
  floor. Prefer a supported line that fits the target when the newest release
  would require unrelated platform changes.
  Document the constraint and test the selected line. Follow upstream migration guidance and reconcile
  actual pins, image and platform settings, compatibility floors, supported
  matrices and documentation. Make the runtime upgrade the first implementation
  layer for affected work. Stack only Audit's `dependent` actions on it and plan
  `independent` actions on the base. Include the minimum dependency or caller changes
  needed to build and run that layer. If compatibility requires intermediate
  steps, identify the blockers and keep the path to the maintained release explicit.
- Investigate unknown versions, environments or support. If a dependency on
  that evidence blocks safe progress, hold only the affected work and continue
  eligible work. Report the missing evidence and what would resolve it.
- Use the [migration process](migration.md) when runtime behavior, callers or
  a public support contract changes. Pin the independently reviewed design
  revision before implementation. Implement and test within the grant without
  waiting for owner approval unless stricter instructions apply. Link the
  reviewed design from each authorized draft. Keep the PR in draft through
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
  matrix, build, startup and representative behavior. Rebuild and exercise
  affected images and check the pinned production artifact when authorized.
- Once the upgraded runtime is verified, select the dependent package changes
  and regenerate their lockfiles on the new runtime with the target's pinned
  resolver. Independent actions stay on the base. Get fresh
  dependency evidence for all and production scopes. Compare both scopes against
  the original baselines and the immediate parent for any stacked layer.
- Recheck the runtime inventory, support evidence and changed pins on the final
  head and repeat on the exact integrated revision when available. Treat blocked
  or unobserved environments as open. Keep the runtime work open when only the
  package findings have cleared.
- Report unresolved end-of-life releases, evidence gaps and compatibility
  blockers with their affected environments and next action. Include dated
  lifecycle sources, exact tested versions, lockfile and application checks,
  results for both dependency scopes and the draft or publication status.
