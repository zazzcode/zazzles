package report

import (
	"fmt"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// settingGroupWords is the head of a setting group, the same in HTML and text.
func (w *homeWords) settingGroupWords(g *analysis.SettingsGroup) string {
	s := g.Home
	switch s.Kind {
	case analysis.SettingApplication:
		for _, a := range w.r.Applications {
			if a.ID == s.ApplicationID && s.ApplicationID != "" {
				if a.Root == "." {
					return "App-wide settings · application at the scan root"
				}
				return "App-wide settings · application " + boundedReviewText(a.Root)
			}
		}
		return "App-wide settings · application not identified"
	case analysis.SettingGroup:
		if s.Qualifier != "" {
			return "Settings for a scope · " + boundedReviewText(s.Qualifier)
		}
		return "Settings for a scope"
	}
	return "Setting whose scope is not recorded"
}

// settingGroupAnchor preserves the application anchor for application settings.
func settingGroupAnchor(g *analysis.SettingsGroup) string {
	if g.Home.Kind == analysis.SettingApplication {
		return reviewAnchor("application", g.Home.ApplicationID)
	}
	return reviewAnchor("settings-group", g.Key)
}

// settingAnchor is the anchor of one check of a settings row: its place,
// check and reach. The row of a setting problem keeps the anchors of all its
// checks, the first as its anchor and the others as aliases.
func settingAnchor(u *analysis.CandidateUse, h analysis.SettingHome) string {
	return reviewAnchor("setting", fmt.Sprintf("%q %d %d %q %q %q %q %q", u.Sink.Span.File, u.Sink.Span.StartByte, u.Sink.Span.EndByte, u.Sink.SHA256,
		u.Configuration.Check, h.Kind, h.ApplicationID, h.Qualifier))
}

// settings builds the settings part: its groups in the setting order of
// repair_rank, and in each group one row for each setting problem.
func (b *reviewBuilder) settings(entryScoped bool) *htmlSettings {
	h := b.homes
	b.settingRow = map[int]string{}
	if len(h.Settings) == 0 && !entryScoped {
		return nil
	}
	homes := analysis.PartitionSettings(b.r)
	apps := map[string]analysis.Application{}
	for _, a := range b.r.Applications {
		apps[a.ID] = a
	}
	v := &htmlSettings{EntryScoped: entryScoped}
	for gi := range h.Settings {
		g := &h.Settings[gi]
		group := &htmlSettingGroup{Anchor: settingGroupAnchor(g), Kind: g.Home.Kind, Head: b.words.settingGroupWords(g),
			Repair: b.homes.RankOf(scanmeaning.HomeSetting, g.Key)}
		group.RankLabel = b.words.rankLabel(group.Repair)
		if g.Home.Kind == analysis.SettingApplication {
			if a, ok := apps[g.Home.ApplicationID]; ok && g.Home.ApplicationID != "" {
				group.Identified, group.Root, group.Members = true, b.labels.label(a.Root), applicationMembers(len(a.EntryIDs), entryScoped, "")
			}
		}
		members := map[string]bool{}
		for _, id := range g.Members {
			members[id] = true
		}
		for _, p := range g.Problems {
			pr := &h.Problems[p]
			first := &b.r.Uses[h.Use[pr.Records[0]]]
			home := homes[first.ID]
			set := &htmlSetting{Key: pr.Key, Title: b.r.Findings[pr.Records[0]].Title, Checks: b.words.problemChecks(pr), Kind: home.Kind,
				Qualifier: b.labels.label(home.Qualifier), Location: b.labels.location(first.Sink.Span, ""), Recorded: home.Recorded,
				Behind: settingBehind(home, apps, entryScoped), Worst: outcomeStatus(pr.Worst)}
			set.Check = strings.Join(set.Checks, ", ")
			for _, id := range home.EntryIDs {
				set.Members = append(set.Members, b.entryLink(id))
			}
			for _, i := range pr.Records {
				u := &b.r.Uses[h.Use[i]]
				anchor := settingAnchor(u, homes[u.ID])
				if set.Anchor == "" {
					set.Anchor = anchor
				} else if anchor != set.Anchor && !slices.Contains(set.Aliases, anchor) {
					set.Aliases = append(set.Aliases, anchor)
				}
			}
			set.Body = b.problemBody(pr, p, b.newExcerptIndex(), nil)
			for _, i := range pr.Records {
				c := b.callers[i]
				c.Carrier = true
				link := b.entryLink(c.Use.EntryID)
				if !slices.ContainsFunc(set.Carriers, func(l reviewLink) bool { return l.Anchor == link.Anchor }) {
					set.Carriers = append(set.Carriers, link)
				}
				// A carrier that is not a member links to the setting; a member
				// reaches it through its links to problems elsewhere.
				if row := b.rows[c.Use.EntryID]; row != nil && !members[c.Use.EntryID] && !slices.ContainsFunc(row.SettingLinks, func(l reviewLink) bool { return l.Anchor == set.Anchor }) {
					row.SettingLinks = append(row.SettingLinks, reviewLink{Anchor: set.Anchor, Label: boundedReviewText(fmt.Sprintf("%s at %s:%d", set.Check, first.Sink.Span.File, first.Sink.Span.StartLine))})
				}
			}
			slices.SortFunc(set.Carriers, func(a, b reviewLink) int { return strings.Compare(a.Label+a.Anchor, b.Label+b.Anchor) })
			set.Add(pr.Worst)
			set.Mixed = mixedMarks(h, []int{p})
			set.Pills = settingPills(b.r, pr.Records)
			v.Derived = v.Derived || !set.Recorded
			switch set.Kind {
			case analysis.SettingApplication:
				v.AppCount++
			case analysis.SettingGroup:
				v.ScopedCount++
			default:
				v.UnrecordedCount++
			}
			b.settingRow[p] = set.Anchor
			group.Settings = append(group.Settings, set)
		}
		v.Groups = append(v.Groups, group)
	}
	v.Total = v.AppCount + v.ScopedCount + v.UnrecordedCount
	return v
}
