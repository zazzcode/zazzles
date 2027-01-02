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
exact versions yourself. With Yarn 1, hold back a young release that another package brings with a temporary entry in
`resolutions`. Take the entry out before you commit, install again, and check that the version stayed. With another
manager, hold the step if you cannot keep the release out.

After each command read the changed versions in the lockfile, and look up when each was
published. None may be younger than the limit.

## When the only fix is younger

Audit lists such a fix in `digest.md` under "Fixes too new to install", with the time when
it can be installed. The list also has a fix that needs a new package younger than the limit.
For that one, look for an older release of the fix and read the advisory of the fix. Compare
and test the new package, and make the exception for it. The draft names both. Another new package can hold
the fix longer, so run Audit again when the time has come.

If the team asked for the young release, go to the first row of
[the table](#when-an-older-release-fixes-it-too).

1. If an older release fixes the weakness too, that one is the default.
   [The table](#when-an-older-release-fixes-it-too) says when the younger one gets a draft too.
2. Otherwise check the young release before you use it:
   - The publisher's advisory names this version as the fixed one.
   - Compare it with the version before: what changed, new install scripts, new
     dependencies, a new publisher.
   - Install and test it in a throwaway container without passwords or keys.
3. If one of these looks wrong, do not open a draft with this version. List the finding
   as not fixed, with a warning and what you saw.
4. Otherwise open a separate draft with only this change: one package, and what must move
   with it. Put nothing on top of it. The
   exception covers this one version, never the whole limit, and the draft names it. npm
   can only name the package, so give the exact version in the command. If npm has no such
   option, use as `--before` the time when this version was published. That lets in other
   packages up to that time too: none of them may be younger than the limit.
5. In the [overview](behavior.md#start-with-the-overview) of the other work, list the
   finding under "Not fixed, and why" with a link to that draft.

### Mark the draft with the young release

Begin the title with `🚨 UNDER 24 HOURS OLD:`, then the CVE, the package and the version, such as
`🚨 UNDER 24 HOURS OLD: CVE-2026-12345, example-lib 2.2.0`. Without a CVE use the GHSA number. With
neither, write only the package and the version. If the
release closes several weaknesses, name the most severe one and "+2 more". Start the text
with this box, above everything else. GitHub shows it in red:

```markdown
> [!CAUTION]
> # 🚨 UNDER 24 HOURS OLD: NAME VERSION 🚨
> Published: TIME UTC. **The cooldown period ends: TIME UTC.**
> Advisory: CVE, SEVERITY, URL
> Why not wait: REASON
> Merging before that means accepting the risk of a release that nobody has watched for long.
> No older release fixes this weakness.
```

Write one advisory line for each weakness that the release closes, with the full URL of the
publisher's advisory, or of the CVE record if there is none. Open each URL before you use it.
If there is no advisory at all, write `Advisory: none`.

REASON is one sentence. Write "attackers already use this weakness (zero-day)" only when the
advisory or the known-exploited list in Audit's report says so, and name that source.
Otherwise say what the fix closes, or who asked for this version and why.

If the project's limit is longer, write that one in place of 24 hours, also in the title
and in the boxes of Option A and Option B. If the fix is old enough but needs a new package
that is too young, write in the title and in the heading of the box
`CVE-2026-12345, example-lib 2.2.0 needs new-dep 1.0.0`. The times are then those of new-dep. Give times, not "5 hours old":
the text stays while the hours pass.

Then write: the advisory, and why waiting is a risk; what you checked; what is not known.
End with the conditions for a merge. They are the same for a person and for an agent.
Whoever merges does one of these:

- waits until the period ends, and has Audit and the tests run again on this draft first
- accepts the risk now, and writes the reason in the pull request before the merge

You do not merge it, and you do not accept the risk for the team. If you still work on the
draft when the period has ended, run Audit and the tests again. When both pass, replace the
box with that result and take the mark out of the title. For Option B, keep
`OPTION B (merge only one):` in the title and the line "Merge only one" in the text, and
correct in Option A what it says about the age of Option B.

### When an older release fixes it too

Take the first row that fits:

| The younger release | What you open |
|---|---|
| Was asked for by the team, for any reason | One draft with the younger release, checked and kept apart as in steps 2 to 4. If the reason is not a weakness, skip the check of the advisory. The last line of the red box is `Older release that also fixes it: VERSION`, or without a weakness `Older release: VERSION` |
| Also closes a weakness that the older one leaves open, and an advisory says so | Two drafts from the same parent, Option A and Option B. Each has only this package and what must move with it |
| Closes no other weakness | The usual draft with the older release, with one line that names the younger one and its publish time |

For Option A and Option B, follow the rules for [mutually exclusive options](stack.md#compare-mutually-exclusive-options):
stack nothing on either draft, because nobody knows yet which one stays.

Each title goes on with the CVE, the package and the version. Option A names a weakness that
it fixes. Option B names the one that only the younger release closes.

| Draft | Title begins with | Text begins with |
|---|---|---|
| Older release, the default | `✅ OPTION A, default (merge only one):` | The box below |
| Younger release | `🚨 OPTION B, UNDER 24 HOURS OLD (merge only one):` | The red box above, with the last line replaced by: `Merge only one: this or Option A, LINK, which is older than 24 hours. Close the other.` |

```markdown
> [!TIP]
> # ✅ OPTION A, the default choice: NAME VERSION is older than 24 hours
> Fixes: CVE, URL
> Leaves open: CVE, URL. Option B closes it.
> Merge only one: this or Option B, LINK, which is younger than 24 hours. Close the other.
```

Check the younger release as in step 2. If something looks wrong, there is no Option B: open
only the older one, and write in its text what you saw. Whoever merges one closes the other; you close
neither. In the overview of the other work, list the findings under "Not fixed, and why" with
both links and "merge only one", until one is merged. The overview of each option says what
that option fixes and leaves open.
