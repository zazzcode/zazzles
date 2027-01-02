# Planning changes and assigning credit

[Dependency Audit](../../README.md) · [Rules index](../../rules.md)

See [candidate selection](candidates.md#candidate-recommendations) for release eligibility and [reading the digest](../../guides/results.md#read-the-digest) for an example.

[Plan and next steps](#plan-and-next-steps) · [A parent move that keeps the locked child](#a-parent-move-that-keeps-the-locked-child) · [Steps on the planned graph](#steps-on-the-planned-graph) · [Plan on the combined graph](#plan-on-the-combined-graph) · [Copies that come back](#copies-that-come-back) · [Controllers moved together](#controllers-moved-together) · [Packages that refuse each other](#packages-that-refuse-each-other) · [Vendored copies](#vendored-copies) · [Archive inspection](#archive-inspection) · [Unmet peers](#unmet-peers) · [Change size and refactors](#change-size-and-refactors) · [Highest compatible target](#highest-compatible-target) · [Bounds](#bounds) · [Digest rows](#digest-rows) · [Joint rows](#joint-rows) · [Override commands](#override-commands) · [Yarn commands](#yarn-commands) · [pnpm commands](#pnpm-commands) · [Route preference for a left copy](#route-preference-for-a-left-copy) · [Action classes](#action-classes)

## Plan and next steps

Audit combines a project's recommendations into one plan that
covers the most affected copies, merges identical actions and names conflicting targets.
For each copy a recommendation leaves, Audit names the highest compatible eligible clearing
release, on the same major line as the lowest one, and how to reach it: a lock refresh when the selectors already admit it, a manifest range to edit,
a parent release that admits it, or an override (npm and pnpm, or a Yarn `resolutions` entry). A parent upgrade is
named only when it can be carried out: every selector of that parent admits the new parent
release, or is a root declaration the step lists for editing. In an npm, pnpm or Yarn
workspace, a member that other members link also declares its dependencies, except its
development dependencies, on its own linked node; that edge is the member's manifest
declaration, changed by the same edit (`member_manifest_edit` in the
[evaluation trace's](../candidate-data.md#evaluation-trace) edge results). It is not a second
edit, and does not block a change that edits the manifest. A controller recommendation and a
joint trial follow the same rule. A refresh also names the
release the package manager selects today, the highest stable release every selector
admits, and whether that release is clear. The plan lists only actions that change
something, and names each recommendation it leaves out with the reason: a conflicting
target, no added coverage, or the recommendation's own status. When a clearing release
exists but cannot be installed, the step is `upgrade-blocked` and names the unbound runtime,
extension, Composer conflict or parent selector. `replace` means no release clears the copy, or only deprecated releases do.
A copy that depends on what the package manager resolves (`requires_resolution`), or whose
release evidence is incomplete, gets no step. When a newer runtime would let the controller clear,
the recommendation names that release and its `engines`. When the chosen target is above
the lowest candidate release, the minimum is listed as an alternative.

## A parent move that keeps the locked child

A `parent-upgrade` step names a parent release
only when that release's declaration excludes the child's locked version. A release whose
declaration still admits it leaves the child where it is, because the package manager keeps a
locked version that satisfies every selector; the step would clear nothing alone and is
skipped for the next release. Audit does not name the two-command route (move the parent, then
refresh the child) as a step; a recommendation names it as a `child-refresh` action.

## Steps on the planned graph

Next steps are judged on the graph the recommendation's own
plan produces, so a step names the parent release the plan installs, not the one locked
today. A parent-upgrade step skips parent releases that a known advisory covers. When the
parent is pinned by a single other package, Audit also looks one level higher and names the
grandparent release whose refresh installs a clearing copy, listing the releases it expects
in `through`, when the parent's other selectors admit that parent release or are root
declarations the step lists for editing. When a changed release makes the package manager reuse another locked copy
that is still affected, the copy is `becomes_locked_copy` and names that location in
`becomes`; that copy's own entry carries the steps. A recommendation's own steps stay on its
own graph, so a reader of one recommendation sees a self-consistent answer. A refresh of an
intermediate that makes the package manager select another locked copy of the parent, so the
copy's route disappears, is not a step: the copy keeps the override or other route the steps
name, and the package manager's `why` command shows the shorter one.

## Plan on the combined graph

Audit judges the plan on the graph that all its picked
recommendations produce together: the union of their controller and intermediate releases and
the releases the plan's refreshes install (`resolves_to`, the release the package manager
selects, else `target`), routed from every controller the recommendations
were computed for. Each affected copy those changes reach gets the same clearing rule a single
recommendation uses, so the plan and the recommendations agree on what clears; a copy they do
not reach keeps its disposition. A copy the combined graph no longer selects is judged only
against the dependencies resolved afresh by the recommendations that reach it, because
another recommendation's resolved subtree could at most install a new copy elsewhere. A
picked recommendation whose target rests on a projected tree routes through that tree on the
combined graph, so the residuals beneath it get steps instead of
`consolidated_graph_unknown`; a copy the projection drops that other declarations still
select is judged on their selectors. A covered copy the combined graph no longer clears returns to
`remaining` and the refresh that served only it is dropped; a refresh whose target the
combined selectors exclude moves to the highest admitted clearing release on its line, else
the lowest; a remaining copy the combined graph clears is covered, with a `child-refresh`
appended when it needs one. When that retargets, removes or appends a refresh the graph
routes through, Audit builds the graph again through what the plan now installs, at most three
times. `plan.reconciled` lists each such change. The steps of what
remains are searched on the combined graph, so a parent step for a package the plan moves
starts from the plan's release and offers only higher ones. A parent or manifest step that
leaves other selectors excluding every clearing release lists them in
`remaining_selectors`, because it does not clear the copy alone. This holds when the plan
picks nothing too: its combined graph is then the locked graph, and each remaining copy keeps
its own steps with these selectors marked while the plan's marking allowance lasts; a copy
with a parent or manifest step judged after it is spent is held with `consolidated_limit`, so
no unmarked step can read as clearing it alone. Where the combined graph
cannot be built (an unknown route, two picks moving one location differently, an ambiguous
dependency route or a spent allowance), the copies it reaches keep their own reason, get no
step and carry `hold`; nothing is derived from missing evidence. Why: a step judged on one
recommendation's graph can name a release the plan already passes, or a parent move that a
second pin defeats, and a planner acting on it would do work that clears nothing.

## Controllers moved together

After the plan is reconciled, Audit tries sets of two or
three declared dependencies that the evidence names: the declarations that reach a copy the
plan leaves (a copy reached by four or more is skipped), a controller whose trial release is
held by another's peer or selector, and a controller whose release declares another. Sets are
ordered by production scope, worst band and number of the copies the plan leaves beneath
them, and at most 32 are tried (`joint_limit` otherwise). Each member contributes its selected
target, the newest eligible release of its installed line and the newest eligible release of
the nearest later line that has one, using only releases its own search evaluated or
projected, so the pass looks nothing up. At most nine combinations per set are tried, lowest
total breaking distance first; a set stops at its first success. A combination is the plan's
combined graph with every member moved: each member must be eligible on its own, with peers
between members judged at their moved releases; its manifest declaration is edited and every
other selector must admit it; a release 06 projected routes through its projected tree, any
other resolves only its own new dependencies afresh. It succeeds when it covers a copy the
plan does not, no member clears that copy alone (with the others left installed), it
introduces no affected version and it leaves no copy the plan covers. The plan picks such a
joint recommendation when its targets equal the picked actions, replace a lower target of a
member's own single recommendation, or meet no picked action; any other difference is a
conflict. A pick supersedes (`superseded_by_joint`) every picked single recommendation of a
member that does not stay at its own selected target, whatever its actions, because the trial
judged the member without it; its actions leave the plan. Then the plan is reconciled again on
the final actions, and a pick none of whose copies the reconciled plan covers is dropped and
the plan built again; each action of a picked joint recommendation carries `joint`, and a
pick's `covered` and `added` are the copies the plan covers through it. Each graph build of a
combination has the allowance of 200,000 visits, an evaluation at most three builds, and a
combination its evaluation and one per member alone. Why: a copy two controllers pin
together is cleared by neither alone, and without trying them together the only route left is
an override.

## Packages that refuse each other

A Composer release can name versions of other packages that it does not work with. Each move of the plan is
judged against the versions of today. So the fixed releases of two packages can each be held by the other, although
they go together.

After the joint sets, Audit looks at each copy that the plan leaves with a fixed release and either
`conflicting_dependency` or nothing known in its way. It moves the copy, and every package that is in the way, until
no two of them refuse each other:

- A package takes the highest release of its line that every declaration admits and no advisory names. A package without an
  advisory moves too when it is in the way.
- Both directions count: what the release refuses or needs, and what the other packages refuse or need of it. A package that
  the plan moves already is judged at its planned release.
- A package moves only up, and once in each set. One that the plan moves already can go higher. Its action then has the new release.
- The search tries at most 2,000 releases for each set. When it gives up there, the copy stays open with
  `set_search_limit`. It also does not go back to a lower release of a package that it has placed, so it can miss a set.
- Audit works out the project after every move, and takes the set only when that ends no worse than without it: no new
  conflict, and no affected package that was gone or fixed. Otherwise the copy stays open with `set_ends_worse`.
- The copy stays open as before when a declaration excludes the release, when a package in the way has no release that fits,
  or when something cannot be read.

The set is a joint recommendation with `origin: conflict`: its actions carry the same `joint` and belong in one change. A copy
that needs no other package is an ordinary action.

### The project after every move

When no action changes any more, Audit reads three answers from the project as it is after every move: which packages are still
there, at which version, and whether what each of them needs and refuses holds.

| Answer | Where it stands |
|---|---|
| An installed package that no action moves has to move | `follows` of the first action that needs it, with a release that fits all the others, the highest one where that works. Without one there is no `target` |
| An affected package is still there without a fix | `remaining` with `selected_again`, also when an upgrade alone would have fixed or removed it |
| An affected package that was open is gone, or follows to a fixed release | `covered` |
| Two packages do not go together | `plan.unconfirmed` of each step that it is about, with `package_manager_can_refuse` and the pair in `refuses` |
| What a planned release needs could not be read | `plan.unconfirmed` of its step, with `projection_metadata_incomplete` |

A need that today's version of the same package has too is not new, and what is not installed for it today is not missing after the plan.

**A package that is new to the project.** Which release of it the package manager takes is not known before it runs. So such a package never
rejects a set:

- Audit expects its highest release that goes with every planned release. What that one needs is still there. An affected package among that
  stays open.
- When the run read its releases and none goes with the plan, the package manager can refuse the plan. `package_manager_can_refuse` names it.
- When the run did not read its releases, `plan.unconfirmed` names it only when an affected package is gone, because the new one could bring that back.
  When nothing is gone it is not named. It can still refuse a planned release.

**A plan that can be refused.** Audit looks for one project in which every need and every conflict holds: the planned releases, a release for each package that
no action moves, and one for each new package that the run read. It asks the registry for nothing more. A pair that nothing solves is set aside, and the search goes
on for the others. For each pair that is left, `refuses` names the two packages, such as "a 1.4.0 refuses b 1.4.0". When one of them would have to follow or is new, and has no
version, it also says that Audit found none to go with the plan. An affected version does not count, although the package manager could take it. After 2,000 tries for the whole
project the search stops. When it stopped, or when a version could not be read, the note says that Audit could not check every version.

The page of the plan says each of these notes at the step and beside the count of the end. It does not say "Fixes all" then.

All this is for the package managers that install one version of each package. npm, pnpm and Yarn install several beside each other,
so a version of one copy decides nothing about another one. [Copies that come back](#copies-that-come-back) is the check for them.

## Vendored copies

A copy installed inside another package's published archive (npm and
pnpm bundled dependencies) cannot move on its own. Audit groups such affected copies by the
package that vendors them, the owner, and routes each group at the declared dependencies whose
paths reach the owner (`candidates[].vendored`). A trial covers a vendored copy only when its
projected or evidenced tree no longer reaches the owner on any path and installs no other
release of it (`vendored_owner_removed`), or when it moves the owner to a release whose
published archive was inspected, matches its registry release and vendors the package at an
unaffected version (`verified_archive`; an affected archived version leaves the copy with
`affected_release`). Such a release counts the copies as cleared when the controller's target
is chosen. For a group the plan leaves open, each controller's own outcome is read from its
selected target and the newest release of each line its search tried: `owner_removed`,
`owner_updated_verified` or `owner_updated_unverified` when a release drops or moves the
owner, `owner_kept` when every such release keeps it, `no_later_release` when the controller
has no eligible later release (an opaque declaration has none), `shared_owner` when another
declared dependency still reaches the owner (such groups are also tried as joint sets), and
`unknown` when the trials could not tell. When the owner's own copy is affected and its route
is an override to another release, the group's outcome is `owner_overridden`: its copies keep
reason `vendored_owner_override_unverified` and an `owner-override` step naming the owner, the
forced release and `verify: "inspect-artifacts"`; with a verified clear archive the override
row clears them. Otherwise the group takes the outcome of its first controller in the order
`owner_kept`, `no_later_release`, `owner_updated_unverified`, then the others: reasons
`vendored_owner_kept` and `vendored_no_route` (route: replace the controller),
`vendored_owner_update_unverified` with an `owner-upgrade` step naming the controller, its
target, the owner's new release and `verify`, `vendored_owner_removed` (or `verified_archive`)
with a `parent-upgrade` step when a controller release above the plan's target that is not the
controller's target removes the owner (or moves it with a clear archive), or the projection's stop reason (`bundle_unverified`
when no controller was projected). An override or refresh is never proposed for a vendored
copy. Why: registry metadata names vendored packages but not their versions, so only a removed
owner or an inspected archive is evidence; an owner upgrade without inspection is a step.

## Archive inspection

`--inspect-artifacts` requires `--remediation-facts` and stays off by
default. It downloads the published archives of vendoring owners at the releases a trial
considers, at most 50 archives, 16 MiB each and 128 MiB in total, compressed, checks each
against the registry's integrity digest before reading it, reads only the packaged
`package.json` files and executes nothing. It turns `owner_updated_unverified` and
`owner_overridden` into a verified result. The archive evidence is saved with the candidate
inputs, so raw replay reads it back without a request; the digest's run conditions name the
number of archive entries in the saved candidate inputs, which includes entries not downloaded
(archive limit, offline) and archives that failed the integrity check. Why: a gate audit should not download archives by default, and
the digest says when inspection would settle a group.

## Unmet peers

A refresh or resolution names the peers a release it installs requires and
an installed copy does not satisfy, as `unmet_peers` on the plan action. Every installed copy
of the peer is checked, so an entry can name a copy the dependent would not use. They are
reported for the planner and do not hold the recommendation.

## Change size and refactors

Each controller action and each manifest edit, parent
upgrade, override or blocked upgrade records its `change_size`. A change that crosses a
major, or a minor below 1.0, sets `refactor_required`, because such a release may remove or
change APIs and the planner writes a refactor specification first. A child moved inside its
parent's own range is part of the parent's change and is not flagged.

## Highest compatible target

A controller moves to the highest release on the same major
line as the lowest release with the best coverage (the same minor for 0.x), as long as it is
eligible, covers at least as many copies and needs no more actions, resolutions or
conditional copies. Semver promises such a release needs no rework, and it carries later
fixes, so it outlasts the minimum. A new major is never chosen for this reason.

## Bounds

One controller search visits at most 200,000 graph locations, and the
resolution search has its own allowance. The combined plan graph has its own allowance of
200,000 visits, its step search 20,000 release scans per picked recommendation, and the marking
of the steps copies keep from their own recommendation 20,000 release scans per plan; a spent
allowance holds the copies not yet judged with `consolidated_limit`, which the project
reasons name. A trial changes at most two intermediate packages
at once. The search on the current declarations may spend a quarter of the remaining
allowance and each controller release an eighth, so higher controller releases are still
tried on large graphs; a cut-short search leaves the minimum unknown. A tenth of the
allowance is kept for the controller's newest stable release, and a controller that leaves
copies also tries the exact versions its sibling controllers move to, because publishers
release companions in step. A target found only that way leaves the minimum unknown.
Evaluated releases held by `range_excludes` name the excluding selectors. A run looks up at most 2,000 packages and 1 GiB of
metadata, and keeps at most 256 MiB of candidate evidence for replay.

## Copies that come back

A change that drops or moves an affected copy clears it only when nothing the plan installs selects the
affected version, or another affected version of the package, again. After the plan is chosen, Audit
follows what every planned release of an npm, pnpm or Yarn project installs: a new package, or a
locked package that another change drops, can need the old version. The check makes no request and does
not change the chosen releases. It has three results.

| Result | When | Where it stands |
|---|---|---|
| Comes back | After every planned change, an affected version is installed whichever release the package manager picks for each range | The copy moves from `covered` to `remaining` with `selected_again` and a version in `target` |
| Can stay or come back | The order of the upgrades or today's lockfile can keep it, or the highest releases bring it back but another choice would not | The copy stays counted. `plan.unconfirmed` names it with `affected_version_may_remain` |
| Not known | The release metadata the run read ends, an override is not verified, or 20,000 dependencies were followed | The copies stay counted. `plan.unconfirmed` names the planned release and where the check stopped |

Two situations are common. A planned release admits the locked version and is installed before the change
that moves or drops the copy. Or a refresh runs before the upgrade that opens or drops the range which
excludes the new version: it then does nothing. So look the package up in the lockfile after the step and
after the last step.

What a package gets depends on the package manager. npm takes the nearest copy above it, pnpm any locked
copy, and Yarn a locked copy only for a range the lockfile already has. npm and pnpm also install a
missing peer that is not optional. A verified root override replaces the range. For a range without such
a copy, Audit follows the highest release. That is the likely one, not a certain one: a package manager
can share a release another package needs, or prefer the `latest` one. A lower release that would bring
the affected version while the highest does not gives no doubt: that would mark almost every row.

Python and PHP projects hold one version of each package, and have [their own check](#the-project-after-every-move). Not checked: copies bundled in
another package's archive; a copy that only the removal of an unused dependency clears; a row that is a
step for a copy left open, not part of the plan; and a release above the planned target that an in-range
command such as `npm update` installs instead.

## Digest rows

`dependencies.jsonl` turns the plan into one row per declared
direct dependency, plus a runtime row and the refresh, parent and override sets. Every count
is in affected copies, and each affected copy is cleared by exactly one row or left in exactly
one line of `## Left open` in `digest.md`. `digest.md` shows the rows as a table only for a project
[without steps on the plan's page](../../guides/results.md#a-project-without-steps-on-the-page). Per-location refreshes of one package merge into one package
record. A refresh whose selectors all come from releases another plan action installs, whose
locked release those selectors exclude and which the ranges locked today do not admit, runs
when that action does: it is no refresh-set or parent-set member, the row that moves the
controller clears its copies, and an intermediate the controller installs gets no row. A
copy that becomes another locked copy (`becomes_locked_copy`) is cleared by the row that
clears that copy, counts in that row's `Clears` and not in its `Alone`, and is no longer
left. A refresh set member shows the release the package manager selects (`resolves_to`).
A left copy whose refresh step `clears` joins the refresh set; a parent move of a
package that is not a declared dependency joins the parent set, or the override set when its
dependents' ranges exclude the target. A step naming a declared dependency without its own
action becomes that row's action, marked `step`. When one plan action or step edits several
declarations of a location, for example two workspace members that pin the same version, it is
one row: the declaration its recommendation names, else the first by manifest path, carries one
command per edited declaration, its own first, and has no command when any of them has none, so
its `clears` never counts a declaration its commands leave. A step counts a listed declaration
of its location only when its range excludes the target. In a pnpm project every declaration of
the location counts, because pnpm keeps the locked copy of a manifest that is not edited. Another action or step at the same
target adds its declarations, a higher one replaces them. A grandparent step that also edits
the parent's own declaration, so that it admits the parent release the grandparent installs,
has no command (`template_not_implemented`), because installing the grandparent does not change
that declaration. `action.edits` lists the other declarations the action edits, and
a table of `digest.md` says "Also edit" for them when the row has no command. A package keeps each location's own target;
a record lists `moves` when they differ. When the plan or an earlier chosen route already
moves a step's package at that location to the same or a higher target, the copy joins that
move, whatever the file order. A step is dropped when its copy is already covered or when its
`current` differs from what the plan leaves there; the count is a run condition. From
evaluator 6 the plan's steps are already judged on the combined graph, so for its companions
this check finds nothing; it stays for companions of earlier evaluators. A step with
`remaining_selectors` is never a clearing route: the copy takes the next route that has
none, or is left with that step's route. A location `plan.reconciled` marks `covered` is
cleared by the controller row its `moved_by` names, since only that recommendation's changed
releases select it and it cannot move before that row; otherwise by its `child-refresh` row,
else by the controller action of the first recommendation it names, and a held copy with no step is left with its `hold` as reason. When a
refresh or parent set moves a declared dependency's own copy at least as far as the
dependency's own action, the set's move replaces that action; when the own action goes
further, the set no longer names it.

## Joint rows

The members of a picked joint recommendation keep their own rows in the
canonical order, each with its own class, target and command; `action.with` names the other
members and the flag `joint:#n` points from an earlier member to the member last in canonical
order, and from that member to the first. The copies only the combination clears count in
`clears` of that last member and in its `joint_clears`, so `open_after` holds once every
member is applied, and in no member's `standalone_clears` or `leaves`. When a member's usage is
`not-found`, the rows are not shown as joint: the removal claims what removal clears and the
other members keep their rows; a copy only the combination cleared goes to a member it is
reached from, and when none is it is left with `own_action_removed`.

A copy with `selected_again` is in no row's `clears`; it stays open. That also holds when the
row that would clear it removes an unused dependency, unless every upgrade that selects the copy
again is removed too. A count that is not confirmed has a `?` in `audit query` and in the `Clears` column of a
table of `digest.md`, such as `2?`, and the row's entry there says which package to check and why. In the record it is
`clears.unconfirmed` with the note `clears_unconfirmed`. A copy that can remain is named on the row that
counts it, and a release Audit could not follow on the row that installs it.

## Override commands

With npm 12 an override member writes the installed versions into the key,
`overrides[<name>@<from>]=<to>`, so it forces only the copies the record covers. Without that
confirmed template a flat key is written only when every installed copy of the name is a
member copy with one target and no other row moves the name. A command that would change a
copy an earlier row moves to another version is withheld (`command_conflicts_earlier_row`)
and counted in the run conditions.

**When the project declares the package itself.** npm refuses (`EOVERRIDE`) an entry that forces a version on copies
which the project's own declaration covers. When no other row writes that declaration, the member's commands raise it
first and keep the entry. `action.declaration` has the section, the text before and after, and in `covers` the forced versions that it covers.
There are two cases:

| The project's own copy | The new text begins at | What moves |
|---|---|---|
| It is another one, in a newer version | The version that the project has | The library's copies. When the new range also holds the forced version, npm can move the project's own copy to it, as with any override |
| It is one of the forced copies, because a library shares it | The forced version | **The project's own dependency too,** often to a new major version. `package.own_moves` lists it, and the digest and the decision on the plan page say it |

```text
npm pkg set 'dependencies[<name>]=^1.5.0'           the first case: the project has 1.5.0
npm pkg set 'overrides[<name>@1.1.2]=2.0.5'
npm install --package-lock-only

npm pkg set 'dependencies[<name>]=2.0.5'            the second case: the project has 1.1.2
npm pkg set 'overrides[<name>@1.1.2]=2.0.5'
npm install --package-lock-only
npm pkg set 'dependencies[<name>]=^2.0.5'
npm install --package-lock-only
```

The second case installs the one version before it writes the range. Else npm takes the newest release in the range, which is not the one that the row names. The entry is there at the first install, so that the library gets the forced version too.

- **The form stays:** a caret, a tilde or one exact version. The range can become narrower: `~1` holds 1.6, and `~1.5.0` does not.
- **No command** (`declaration_covers_override`) for any other form: a tag, an alias, an address, several ranges, an open number such as `1.x`
  and an open upper end such as `>=1.0.0`, with which npm would move the project's own copy to another major version. Also none for a peer range alone, because raising it
  would shut out users of the package, and none when the project has an older version than the copy, because the raised range would still cover it.
- **What to do then.** Change the declaration by hand, so that it no longer covers the old version. Then the entry holds. For a copy that only a library has, an entry below
  that library also works (`overrides[<library>][<name>]`), and the declaration can stay.
- **Two versions in two pull requests.** Only the one whose copies the declaration covers raises it. When it covers both, the one with the project's own copy writes it, and the other needs that one.
- **A name in several sections.** npm follows the line in `devDependencies`, then `optionalDependencies`, `peerDependencies` and `dependencies`. Audit reads and writes the same line. When a name stands in `peerDependencies` and with another range in `dependencies`, any `npm pkg set` writes the peer range over the other and can so move a package that no row names. Then a forced version has no command (`template_unverified`).
- **Prereleases and git addresses.** npm refuses less than Audit assumes. For a forced prerelease Audit can raise a declaration without need, which does no harm. For a git address there is no command, although npm would accept the entry.
- **Only npm, and only the project's own manifest.** Real runs of 2026-12-30 with a local registry: npm 12.2.0 refuses. pnpm 11.25.0 and 12.23.0, Yarn 1.22.22
  and Yarn 4.19.0 do not, and apply the entry to the declaration too. npm does not refuse for the declaration of a workspace member.

**A check follows each version that is forced with npm.** npm can leave an old copy where it stands and report success. The result depends on the whole tree: where the copies stand,
what they depend on and what earlier steps install. Audit does not predict it. It prints the simplest commands and one that looks at the result:

```text
npm pkg set 'overrides[<name>@1.1.2 || 1.2.0]=2.0.5'
npm install --package-lock-only
npm query '[name="<name>"]:not([version="2.0.5"])' --package-lock-only --expect-results=false
```

- **One entry for all old versions with the same target.** A library's range can hold two old versions, and npm uses only the first entry that fits the range.
- **What the check does.** It reads the lockfile alone, lists each copy of the package at another version than the ones it names, and fails when there is one.
- **The versions that it names** are those to which a row moves a copy, and those that Audit found clear today and this row does not replace. It does not go by the ranges of the libraries:
  a new release of a library can ask for another affected version, and then every range fits.
- **When it lists a copy:** remove the entry of that copy from the lockfile, run the install again and repeat the check. A copy that is still listed counts as open until the next audit.
- **A listed copy need not be affected.** It can also have a release that came out after the audit or that Audit did not look at. The next audit tells.
- **The count of the row** has a `?` and the doubt `forced_copy_can_stay` in `clears.unconfirmed`. In a set, each package has its own check, in its own `package` record. A table of `digest.md` has them behind the commands of the set, and a shortened digest keeps them all.
- **Seen with npm 12.2.0** and a local registry on 2026-12-30: of 215 plans of random projects, 112 left nothing listed. In 71 an affected copy stayed, and the check listed it each time: 36 after an earlier update of the same package,
  29 in other workspaces, and 6 where the package has dependencies or an optional peer. The advice removed the affected copy in 53 of the 71. In 32 plans the check listed only copies that no advisory covers. These projects are made to be difficult.
- **The check needs npm 10 or newer.** npm 9 lists the copy and does not fail, and npm 8 can list nothing.
- **Only npm.** Audit prints no command for a forced version with pnpm, and the commands for Yarn have no check.

The checks with the installed npm are `TestDeclaredOverrideIntegration`, `TestOwnCopyOverrideIntegration` and `TestNPMPlanIntegration`, which runs whole plans of random projects and follows the advice for a listed copy.

## Yarn commands

Audit writes a Yarn command only where a recorded run of real Yarn moved exactly the named
package to the target and nothing else. The runs, with Yarn 1.22.22 and Yarn 4.19.0 against a
local test registry with scripts off, are committed in `audit/testdata/yarn-commands/` and
checked on every test run. The commands are for the project's Yarn line, which digest.md states
in the project's run condition: `Commands: Yarn 1` or `Commands: Yarn 4`. The line comes from
`yarn.lock` (the v1 format is Yarn 1; Berry metadata 8 to 10 is Yarn 4) and the `packageManager`
pin; when they disagree, the pin has no exact version, or a Berry lockfile below metadata 8 has
no pin, the condition is `Commands: none; the Yarn version is not known`, and a line other than
1 or 4 gives `Commands: none; Yarn <n> is not confirmed`.

| Template | Yarn 1 | Yarn 4 |
| --- | --- | --- |
| Install (bump, major, parent-led) | `yarn add --ignore-scripts [--dev\|--optional] [--exact] '<name>@<range>'` | `yarn add --mode=update-lockfile [-D\|-O] [-E] '<name>@<range>'` |
| Remove (`remove-unused`) | `yarn remove --ignore-scripts '<name>'` | `yarn remove --mode=update-lockfile '<name>'` |
| Refresh set | none | `yarn up -R --mode=update-lockfile '<name>'…`, each name once, sorted |
| Override set | `npm pkg set 'resolutions[<name>]=<to>'` per package, then `yarn install --ignore-scripts` | the same `npm pkg set` commands, then `yarn install --mode=update-lockfile --no-immutable` |

- **Scripts off.** `--ignore-scripts` (Yarn 1) and `--mode=update-lockfile` (Yarn 4, which
  links nothing) are part of the command, so a pasted command runs no package script. Yarn 4's
  commands change only `package.json` and `yarn.lock`; the project's own install follows.
- **Ranges and flags.** A declared exact pin is written `'<name>@<target>'` with `--exact` or
  `-E`; any other range `'<name>@^<target>'`. The section flag keeps the declaration where it
  is. Every package spec is single-quoted. Each flag, `-W` and `--cwd` was confirmed in its own
  recorded run; a row that needs two of them (for example `--dev --exact`, or a section flag with
  `-W` or `--cwd`) joins the confirmed forms in the order of the table, a combination no run
  recorded as such.
- **Workspaces.** A member's row runs `yarn --cwd <dir> add` or `yarn --cwd <dir> remove` from
  the project directory. At the root of a Yarn 1 workspace project the install and remove add
  `-W`, which Yarn 1 requires there and Yarn 4 refuses. Refresh and override are project-wide and
  write the root `package.json`. A project is a workspace project when Audit found members; a Yarn
  1 root that declares `workspaces` matching no member gets no `-W`; Yarn 1 is expected to refuse
  the command, as it refused `yarn add` without `-W` at a workspace root, but that case was not
  run.
- **Overrides.** Yarn matches a `resolutions` key against the declared range, not the installed
  version, so an override member always gets the flat key, under the guards of
  [override commands](#override-commands). On Yarn 1 an override group that names a package any
  `package.json` of the project declares has no command (`template_unverified`): a Yarn 1
  resolution leaves a declared dependency's entry where it was.

No command, with the class, target and selectors kept:

- `template_not_implemented`: a refresh on Yarn 1 (`yarn upgrade` of a transitive package
  changes nothing, and of a declared one also moves its dependencies), any template with a
  failed recorded case on the line, and a Yarn project whose lockfile is not in the input
  (only the offline sample gallery replays so; its project has no `Commands` condition).
- `template_unverified`: the line is not known or is not 1 or 4; the declaration uses `npm:`
  (an alias) or `workspace:`, which the template would replace with a plain range; an install
  subject in `peerDependencies`; a name, target or member directory that fails validation.
- `opaque_declaration`: a `patch:`, `portal:`, `file:`, `link:`, `exec:`, Git or URL
  declaration, for the install and the remove template; npm's remove writes its command for such a
  declaration.

**Why.** A Yarn command written from the npm and pnpm templates, or run by the other line's
Yarn, can change more than the record covers: in the recorded runs Yarn 1 on a Berry project
rewrote the whole lockfile in the v1 format. Each printed form is the one measured to move only
what the row names.

## pnpm commands

Audit prints no pnpm command, on any pnpm version. A pnpm row has its class, its target and, in
`action.edits`, every other manifest that declares the copy: pnpm keeps the copy of a manifest
that is not edited, also when its range admits the target, so each of them needs the edit. The
list holds up to 20 declarations and `edits_more` counts the rest. Declarations of another copy,
such as a parent that must admit the target, come first. The cut declarations of the row's own
copy are among the project's other dependency records with the same `name` and `installed`
version, except one under another name (an alias). A declaration of another package is not found that way; it is cut only
when those of other copies alone do not fit.

A row whose class has a command on other package managers gives
`template_unverified` as its reason, or `opaque_declaration` for a `catalog:` declaration or one
from a folder, Git or a URL, or `template_not_implemented` when its action also edits a
declaration of another package. The
[pnpm card](../../../../agent/assets/remediate/references/ecosystems/pnpm.md#apply-a-row-without-a-command)
of the remediation skill has the steps, with a check of the lockfile afterwards.

**Why.** A command belongs in a row only when it does what the row says: the named manifests
reach the target, every copy the row counts as cleared leaves the lockfile, and no other package
moves. For pnpm that could not be shown.

- `pnpm add` and `pnpm remove` do more than their arguments say. Each one also brings the whole
  project in line with its files and resolves peers again. So a command for one row can move a
  package of another, and a copy the row counts as cleared can stay because something else
  selects it again.
- pnpm 11 and 12 differ in where. A copy that a package of another member depends on stays on
  pnpm 11; a copy that a member has only as an automatically installed peer stays on pnpm 12.
- A check with the real pnpm (`TestPNPMCommandsIntegration`, run by hand with each version)
  makes the plan with the real `audit ingest` or `audit run`, runs a printed command alone and
  in both orders of the rows, and compares manifests, `pnpm-workspace.yaml` and the lockfile
  with what the row says. On 2026-12-22 and 23 it ran a rule that printed a command only for
  project shapes it could prove from the capture. Three independent reviews each found
  further shapes, with several thousand random projects: first what a target release selects
  again, then peers and project files that differ from the lockfile, then more forms of both.
- The last forms cannot be seen in what Audit captures today. A release can name a peer only in
  `peerDependenciesMeta`, which the saved release metadata does not keep. An optional dependency
  of a locked release that had no matching version when the lockfile was written is in no file
  of the project. And whether a project is in step with its files is something only pnpm itself
  answers fully.
- Until that day pnpm 12 had `pnpm add` and `pnpm remove` for every row. The same check shows
  those commands wrong in about half of its shapes, largely the same ones as on pnpm 11, so
  they are withdrawn. A bundle that an earlier build saved still holds them: `audit report`
  shows a saved bundle as it is, and `audit ingest --raw` makes its plan again without them.

**What a later rule needs.** The peers of every release a plan installs, those named only in
`peerDependenciesMeta` included; pnpm's own answer that the lockfile is in step with the project
(`pnpm install --frozen-lockfile` before the command); and a pass of the check, with its random
shapes, on every pnpm version it prints for. The two command forms that held where their rows
were right are kept in the code, unconfirmed: `pnpm add --ignore-scripts [-D]
[-w|--filter ./<dir>] <name>@<target>` and `pnpm remove --config.ignore-scripts=true
[--filter ./<dir>] <name>`. Scripts are off because `pnpm add` runs the build script of a newly
installed release that the project allows to build, and pnpm 11 rejects `--ignore-scripts` on
`remove`.

## Route preference for a left copy

First available wins: a refresh that `clears`, a parent
move inside the breaking line, an override inside it, a parent move across it, an override
across it, then replace. A parent step naming a package that is not a declared dependency is
not chosen, and an override is never written into a vendored copy.

## Action classes

Each row has one class, chosen in this order: `remove-unused` (the usage
scan found no reference in any category; see [Usage evidence](maintenance.md#usage-evidence)), `replace` (no release of the
dependency clears a copy, every left copy it alone controls has a `replace` step for it, or
every such copy is in a vendored group whose outcome is `no_later_release` or `owner_kept`,
and nothing it reaches is cleared; when a release or set clears some of its copies the class
comes from what clears them and the record carries `partial_replace`),
`major`, `bump` or `parent-led` for a row with its own action (across the breaking line, own
copy affected, own copy clear; a move of the dependency's own copy to a release its declared
range admits needs no manifest edit and is a refresh, not a `bump`), then `override` or
`refresh-in-range` when a set clears its
copies, else `none`. `clears.via` names the set, or for a `none` row the one other row that
clears every cleared copy it reaches once the rows are ordered (another declaration of the same
location, a parent row whose child it shares, or the joint member last in canonical order). A
row whose action edits the `none` row's declaration is named only when its commands edit it, or
when it has no command and lists the declaration in `action.edits`. A table of `digest.md` shows `in #n`
and "Its copies are cleared by row n", or "Its copies not left open are cleared by row n" when
the row also leaves copies. Rows sort by class, then the copies each row clears alone, worst band,
production first, name and ID. With an unbound runtime, a target whose runtime requirement
every line of the runtime schedule released at the assessment time satisfies needs no runtime
move. A Python line counts only when the requirement admits all its releases.
[Record fields](../records.md#digest-and-dependency-records)
