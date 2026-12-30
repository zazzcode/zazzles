package digest

import (
	"cmp"
	"fmt"
	"slices"
	"strconv"
	"strings"
)

func writeSets(b *strings.Builder, views []view, c collapse) {
	for _, set := range []struct{ name, title string }{{setRefresh, "Refresh set"}, {setParent, "Parent set"}, {setOverride, "Override set"}} {
		var lines []string
		hidden, checked := 0, false
		for _, v := range views {
			for _, r := range v.rows {
				if r.Kind != KindSet || !strings.HasSuffix(r.ID, ":"+set.name) || r.Set == nil {
					continue
				}
				for i, id := range r.Set.Members {
					p, ok := v.packages[id]
					if !ok || p.Package == nil {
						continue
					}
					if c.setLines && i >= 20 {
						hidden++
						continue
					}
					for _, line := range setLines(p.Package) {
						if len(views) > 1 {
							line += " (" + span(v.header.Dir) + ")"
						}
						lines = append(lines, line)
					}
					if p.Action != nil {
						if _, check := splitCheck(p.Action.Commands); check != "" {
							lines, checked = append(lines, "  - Check: "+span(check)), true
						}
					}
				}
				hidden += r.Set.MembersMore
			}
		}
		if len(lines) == 0 && hidden == 0 {
			continue
		}
		fmt.Fprintf(b, "## %s\n\n", set.title)
		for _, line := range lines {
			b.WriteString(line + "\n")
		}
		if hidden > 0 {
			fmt.Fprintf(b, "- %d more in the set record.\n", hidden)
		}
		if checked {
			b.WriteString("\nRun each check after the install. It lists every copy at a version that Audit does not know to be good. Remove the entry of a listed copy from the lockfile, run the install again and repeat the check. A copy that is still listed counts as open until the next audit.\n")
		}
		b.WriteString("\n")
	}
}

// setLines are a set member's lines: one per distinct target, naming the versions it moves.
func setLines(p *PackageMove) []string {
	if len(p.Moves) == 0 {
		return []string{"- " + span(p.Name) + " " + strings.Join(spans(p.From), ", ") + " to " + span(p.To) + ", " + quantity(p.Locations, "location")}
	}
	var targets []string
	from := map[string][]string{}
	locations := map[string]int{}
	for _, m := range p.Moves {
		if _, seen := from[m.To]; !seen {
			targets = append(targets, m.To)
		}
		from[m.To] = append(from[m.To], m.From)
		locations[m.To] += m.Locations
	}
	var out []string
	for _, to := range targets {
		out = append(out, "- "+span(p.Name)+" "+strings.Join(spans(from[to]), ", ")+" to "+span(to)+", "+quantity(locations[to], "location"))
	}
	if p.MovesMore > 0 {
		moves := "moves"
		if p.MovesMore == 1 {
			moves = "move"
		}
		out = append(out, fmt.Sprintf("- %s: %d more %s in the record", span(p.Name), p.MovesMore, moves))
	}
	return out
}

// leftLine is one line of Left open.
type leftLine struct {
	dir, id, copiesText, controllers, worst, scope, route string
	copies                                                int
}

func leftLines(views []view) []leftLine {
	var lines []leftLine
	for _, v := range views {
		for _, r := range v.rows {
			for _, cause := range r.Residual {
				lines = append(lines, leftLine{dir: v.header.Dir, id: cause.ID, copiesText: packagesText(cause.Packages, cause.PackagesMore),
					controllers: span(r.Name), copies: cause.Copies, worst: cause.WorstBand, scope: cause.Scope, route: routeText(cause.Route)})
			}
		}
		for _, g := range v.groups {
			info := g.Group
			text := packagesText(info.Packages, info.PackagesMore)
			if info.By == groupVendored && info.Owner != nil {
				text = quantity(g.Affected.Copies, "copy") + " vendored in " + span(info.Owner.Name)
				if info.Owner.Version != "" {
					text += " " + span(info.Owner.Version)
				}
			}
			var names []string
			for i, id := range info.Controllers {
				if i == 4 {
					break
				}
				names = append(names, span(id[strings.LastIndexByte(id, ':')+1:]))
			}
			controllers := strings.Join(names, ", ")
			if extra := len(info.Controllers) - len(names) + info.ControllersMore; extra > 0 {
				controllers += fmt.Sprintf(" and %d more", extra)
			}
			if controllers == "" {
				controllers = "none"
			}
			lines = append(lines, leftLine{dir: v.header.Dir, id: g.ID, copiesText: text, controllers: controllers, copies: g.Affected.Copies,
				worst: info.WorstBand, scope: g.Scope, route: routeText(info.Route)})
		}
	}
	slices.SortFunc(lines, func(x, y leftLine) int {
		return cmp.Or(cmp.Compare(scopeRank(x.scope), scopeRank(y.scope)), cmp.Compare(bandRank(x.worst), bandRank(y.worst)),
			cmp.Compare(y.copies, x.copies), cmp.Compare(x.id, y.id))
	})
	return lines
}

func packagesText(packages []PackageCount, extra int) string {
	var parts []string
	for i, p := range packages {
		if i == 3 {
			extra += len(packages) - 3
			break
		}
		parts = append(parts, span(p.Name)+" "+span(p.Version))
	}
	if len(parts) == 0 {
		return quantity(extra, "package version")
	}
	return strings.Join(parts, ", ") + more(extra)
}

func routeText(r Route) string {
	if r.Class == "" || r.Package == "" {
		if r.Class == "" || r.Class == ClassNone {
			return "none"
		}
		return r.Class
	}
	return r.Class + " " + span(r.Package)
}

func writeLeftOpen(b *strings.Builder, h Header, views []view, c collapse) {
	writeLeftTable(b, shownLeft(views, c), len(leftLines(views)), outcomes(h, views))
}

// writeLeftTable writes Left open: the outcomes, then a table of the lines given. total is the
// count of all lines, so a table without shown lines is told apart from no line at all.
func writeLeftTable(b *strings.Builder, lines []leftLine, total int, list []Outcome) {
	b.WriteString("## Left open\n\n")
	writeOutcomes(b, list, false)
	if total == 0 {
		return
	}
	b.WriteString("| ID | Left copies | Controllers | Copies | Worst band | Scope | Route |\n")
	b.WriteString("| --- | --- | --- | ---: | --- | --- | --- |\n")
	for _, l := range lines {
		fmt.Fprintf(b, "| %s |\n", strings.Join(leftCells(l), " | "))
	}
	b.WriteString("\n")
}

// leftCells are a Left open line's seven cells as digest.md writes them.
func leftCells(l leftLine) []string {
	return []string{cell(l.id), strings.ReplaceAll(l.copiesText, "|", "\\|"), strings.ReplaceAll(l.controllers, "|", "\\|"),
		strconv.Itoa(l.copies), l.worst, l.scope, strings.ReplaceAll(l.route, "|", "\\|")}
}

// shownLeft lists the Left open lines digest.md shows under the collapse.
func shownLeft(views []view, c collapse) []leftLine {
	var out []leftLine
	dev := 0
	for _, l := range leftLines(views) {
		if l.scope != "prod" {
			dev++
			if c.devLeft && dev > 20 {
				continue
			}
		}
		out = append(out, l)
	}
	return out
}

// notShown states each overflow application with its count and the query that lists what it
// collapsed.
func notShown(views []view, c collapse) []string {
	var out []string
	count := func(match func(Record) bool) int {
		n := 0
		for _, v := range views {
			for _, r := range v.rows {
				if match(r) {
					n++
				}
			}
		}
		return n
	}
	if c.support {
		out = append(out, "Support dates by package collapsed: `projects[].support` in `findings.json`.")
	}
	if c.publisher {
		out = append(out, "Publisher advisories by package collapsed: `publisher_advisories` in `findings.json` and `audit query advisories --source publisher`.")
	}
	if c.devNone {
		n := count(func(r Record) bool { return hiddenRow(r, collapse{devNone: true}) })
		out = append(out, fmt.Sprintf("%s of class `none` collapsed: `audit query deps --scope dev --class none`.", quantity(n, "development row")))
	}
	if c.devNoCommand {
		n := count(func(r Record) bool { return hiddenRow(r, collapse{devNoCommand: true}) })
		out = append(out, fmt.Sprintf("%s of class `refresh-in-range` or `override` without a command collapsed: `audit query deps --scope dev --class refresh-in-range,override`.", quantity(n, "development row")))
	}
	if c.setLines {
		n := 0
		for _, v := range views {
			for _, r := range v.rows {
				if r.Kind == KindSet && r.Set != nil && r.Set.Packages > 20 {
					n += r.Set.Packages - 20
				}
			}
		}
		out = append(out, fmt.Sprintf("%s beyond the first 20 of each set collapsed: `audit query deps --kind package`.", quantity(n, "set line")))
	}
	if c.devLeft {
		dev := 0
		for _, l := range leftLines(views) {
			if l.scope != "prod" {
				dev++
			}
		}
		out = append(out, fmt.Sprintf("%s of Left open beyond the first 20 collapsed: `audit query left --scope dev`.", quantity(max(dev-20, 0), "development line")))
	}
	if c.devNotes {
		out = append(out, "Notes beyond the command line dropped from development rows: `audit query deps --scope dev`.")
	}
	return out
}
