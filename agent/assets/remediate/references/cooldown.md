# Keep the cooldown period

A release that is a few hours old can be harmful, and nobody has noticed yet. So take
no release that is younger than the cooldown period: 24 hours, or longer when the
project's preferences or its package manager settings say so.

## Set the limit for every command that chooses versions

The package manager does not know the limit that Audit used. The npm commands in Audit's
plan carry it as `--before`: keep it.
For npm, pnpm and Yarn, Audit names the limit in `digest.md`. For Python and Composer, Audit applies none, so its target
can be too young. Give the limit to every command that you run, also to an install that
refreshes the lockfile. An upgrade can bring in new packages, and they need the limit too.
If the project's own limit is longer, write that one: these settings replace it.

| Manager | How to set 24 hours | Exception for one version |
|---|---|---|
| npm | `--before TIME`, or `--min-release-age=1` (days) where its help shows it | `--min-release-age-exclude=NAME` where its help shows it, see below |
| pnpm 11, 12 | `minimumReleaseAge: 1440` (minutes) in `pnpm-workspace.yaml` | `minimumReleaseAgeExclude`: `NAME@VERSION` |
| Yarn 4.10 or later | `YARN_NPM_MINIMAL_AGE_GATE=1d` | `YARN_NPM_PREAPPROVED_PACKAGES=NAME@VERSION` |
| Composer with `policy.cooldown` | `COMPOSER_POLICY_COOLDOWN_PERIOD="24 hours"` | `policy.cooldown.ignore`: the package with a `constraint` for the version |
| pip 26 or later | `--uploaded-prior-to TIME` | none |

Read the installed manager's help first. If it has no such setting, as Yarn 1, choose
exact versions yourself.

After each command read the changed versions in the lockfile, and look up when each was
published. None may be younger than the limit.

## When the only fix is younger

Audit lists such a fix in `digest.md` under "Fixes too new to install", with the time when
it can be installed. The list also has a fix that needs a new package younger than the limit.
For that one, look for an older release of the fix and read the advisory of the fix. Compare
and test the new package, and make the exception for it. The draft names both. Another new package can hold
the fix longer, so run Audit again when the time has come.

1. If an older release fixes the weakness too, use that one.
2. Otherwise check the young release before you use it:
   - The publisher's advisory names this version as the fixed one.
   - Compare it with the version before: what changed, new install scripts, new
     dependencies, a new publisher.
   - Install and test it in a throwaway container without passwords or keys.
3. If one of these looks wrong, do not open a draft with this version. List the finding
   as not fixed, with a warning and what you saw.
4. Otherwise open a separate draft with only this change. Put nothing on top of it. The
   exception covers this one version, never the whole limit, and the draft names it. npm
   can only name the package, so give the exact version in the command. If npm has no such
   option, use as `--before` the time when this version was published. That lets in other
   packages up to that time too: none of them may be younger than the limit.
5. In the [overview](behavior.md#start-with-the-overview) of the other work, list the
   finding under "Not fixed, and why" with a link to that draft.

Start the text of that draft with this warning:

> This fix is younger than the cooldown period of 24 hours.

If the project's limit is longer, write that one in place of 24 hours.

Then write: the package, the version, when it was published and when the period ends;
the advisory, and why waiting is a risk; what you checked; what is not known. End with
the conditions for a merge: wait until the period ends and run Audit and the tests again,
or a person accepts the risk now.
