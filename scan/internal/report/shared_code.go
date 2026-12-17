package report

import (
	"fmt"
	"io"
	"path"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// sharedRoleWords names a role for a reader. A role this build does not know
// has no words and is not shown.
func sharedRoleWords(role string) string {
	switch role {
	case analysis.SharedRoleOperation:
		return "Operation"
	case analysis.SharedRoleValueStep:
		return "Function the input passes through"
	case analysis.SharedRoleWrapper:
		return "Wrapper"
	}
	return ""
}

// sharedPlacesByUse maps each use to the places that list it, in saved order.
// Places of a role this build does not know are left out.
func sharedPlacesByUse(s *analysis.SharedCodeReport) map[string][]*analysis.SharedPlace {
	out := map[string][]*analysis.SharedPlace{}
	if s == nil {
		return out
	}
	for i := range s.Places {
		p := &s.Places[i]
		if !analysis.SharedRoleKnown(p.Role) {
			continue
		}
		for _, e := range p.Entries {
			for _, id := range e.UseIDs {
				out[id] = append(out[id], p)
			}
		}
	}
	return out
}

// sharedCodeSARIFLimit bounds the shared places named on one SARIF result.
const sharedCodeSARIFLimit = 5

func sharedPlaceMessage(p *analysis.SharedPlace) string {
	return fmt.Sprintf("Shared code: %s, reached by %d entries, %d findings", strings.ToLower(sharedRoleWords(p.Role)), p.Counts.Entries, p.Counts.Findings)
}

// sharedCodeRunProperty is the rule version and the place count by role.
func sharedCodeRunProperty(s *analysis.SharedCodeReport) map[string]any {
	counts := map[string]int{analysis.SharedRoleOperation: 0, analysis.SharedRoleValueStep: 0, analysis.SharedRoleWrapper: 0}
	for _, p := range s.Places {
		counts[p.Role]++
	}
	return map[string]any{"version": s.Version, "places": counts}
}

// SharedCodeConsoleLine is the one stderr line a scan prints after its
// judgment line. It counts use-level places, the distinct findings they hold,
// and wrapper places. Rule version 1 lists no middleware.
func SharedCodeConsoleLine(w io.Writer, r *analysis.AnalysisReport) {
	s := r.SharedCode
	if s == nil {
		return
	}
	status := make(map[string]string, len(r.Findings))
	for _, f := range r.Findings {
		status[f.UseID] = f.Status
	}
	operations, steps, wrappers := 0, 0, 0
	findings := map[string]bool{}
	for _, p := range s.Places {
		switch p.Role {
		case analysis.SharedRoleOperation:
			operations++
		case analysis.SharedRoleValueStep:
			steps++
		case analysis.SharedRoleWrapper:
			wrappers++
			continue
		default:
			continue
		}
		for _, e := range p.Entries {
			for _, id := range e.UseIDs {
				if analysis.SharedStatusGroup(status[id]) == "findings" {
					findings[id] = true
				}
			}
		}
	}
	functions := fmt.Sprintf("%d functions the input passes through", steps)
	if steps == 1 {
		functions = "1 function the input passes through"
	}
	scope := ""
	if sharedEntryScoped(r) {
		scope = "; counted within the selected entries only, shared use outside them is not shown"
	}
	if len(r.SkippedFamilies)+len(r.OnlyFamilies) > 0 {
		scope += "; analyzer families selected, unjudged records counted with their unjudged status"
	}
	fmt.Fprintf(w, "scan: shared code: %s and %s, reached by 2+ entries, hold %s; %s%s; middleware not listed; see Shared code in findings.html\n",
		plural(operations, "operation"), functions, plural(len(findings), "finding"), plural(wrappers, "wrapper"), scope)
}

// sharedEntryScoped reports whether the run analyzed only selected entries.
func sharedEntryScoped(r *analysis.AnalysisReport) bool {
	s := r.SelectedScope
	return r.SelectedRoute != "" || s != nil && (s.RegistrationFile != "" || s.Route != "" || s.Kind != "" || s.ID != "")
}

func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

// Visible limits of the HTML section: places before "more places", and
// entries per list before "show the others".
const (
	sharedHTMLPlaces  = 50
	sharedHTMLEntries = 25
	sharedHTMLLinks   = 5
)

type htmlSharedCode struct {
	OtherVersion bool
	EntryScoped  bool
	Places, More []htmlPlace
	Skipped      []string
	Only         []string
}

type htmlPlace struct {
	Anchor, Role, File, Title string
	Line                      int
	Entries, Findings, Review int
	ValueStep, Wrapper        bool
	// InFunction marks an operation whose title is the first line of the
	// function that holds it, not the operation's own text.
	InFunction           bool
	WithFinding, Without htmlPlaceList
	Siblings             []string
	SiblingsMore         []string
	SiblingCount         int
	// Others are entries in the same folders that record a different listed
	// wrapper, computed for the view from the saved places.
	Others, OthersMore []string
	OtherCount         int
}

type htmlPlaceList struct {
	Count         int
	Visible, Rest []htmlPlaceEntry
}

type htmlPlaceEntry struct {
	Label, Anchor, Statuses, Input string
}

type htmlSharedLink struct {
	Anchor, Label string
}

// sharedPlaceAnchor is the HTML anchor of a place, from its ID. The review
// prefix lets the report script open the place and its enclosing list.
func sharedPlaceAnchor(id string) string {
	return "review-place-" + id[strings.LastIndexByte(id, ':')+1:]
}

func sharedStatusWords(status string) string {
	switch status {
	case "confirmed_vulnerability":
		return "Confirmed"
	case "poor_practice":
		return "Poor practice"
	case "needs_review", "needs_evidence", "supported_potential":
		return "Review"
	case "protected_for_claim":
		return "Protected"
	case "not_applicable":
		return "Not applicable"
	}
	return status
}

func sharedInputWords(value *string) string {
	if value == nil {
		return ""
	}
	switch *value {
	case analysis.InputSourceInside:
		return "input recorded here"
	case analysis.InputSourceOutside:
		return "input recorded outside"
	case analysis.InputSourceMixed:
		return "input recorded here and outside"
	}
	return ""
}

func splitPlaceList(all []htmlPlaceEntry) htmlPlaceList {
	l := htmlPlaceList{Count: len(all), Visible: all}
	if len(all) > sharedHTMLEntries {
		l.Visible, l.Rest = all[:sharedHTMLEntries], all[sharedHTMLEntries:]
	}
	return l
}

// buildSharedCodeView projects the saved shared_code object. Each entry line
// links to the caller line of its first listed use, which is the finding
// article or, for a folded member, its line in the representative's list.
// settingUses are the uses whose records the settings part shows. A place
// reached only by them is listed there, not again as shared code.
func buildSharedCodeView(r *analysis.AnalysisReport, settingUses map[string]bool) (*htmlSharedCode, map[string][]htmlSharedLink, map[string]int) {
	s := r.SharedCode
	if s == nil {
		return nil, nil, nil
	}
	v := &htmlSharedCode{OtherVersion: s.Version != analysis.SharedCodeRuleVersion, EntryScoped: sharedEntryScoped(r),
		Skipped: r.SkippedFamilies, Only: r.OnlyFamilies}
	labels, folders := map[string]string{}, map[string]string{}
	for _, e := range r.Entries {
		if _, ok := labels[e.ID]; !ok {
			labels[e.ID], folders[e.ID] = EntryLabel(e), path.Dir(e.Location.Span.File)
		}
	}
	label := func(id string) string {
		if labels[id] != "" {
			return labels[id]
		}
		return id
	}
	sinkText := map[string]string{}
	for _, u := range r.Uses {
		if _, ok := sinkText[u.ID]; !ok {
			sinkText[u.ID] = analysis.SharedTitle(u.Sink.Text)
		}
	}
	wrapperEntries := map[string]map[string]bool{}
	for _, p := range s.Places {
		if p.Role == analysis.SharedRoleWrapper {
			set := map[string]bool{}
			for _, e := range p.Entries {
				set[e.EntryID] = true
			}
			wrapperEntries[p.ID] = set
		}
	}
	status := map[string]string{}
	findingOf := map[string]string{}
	for _, f := range r.Findings {
		if _, ok := status[f.UseID]; !ok {
			status[f.UseID], findingOf[f.UseID] = f.Status, f.ID
		}
	}
	links, more := map[string][]htmlSharedLink{}, map[string]int{}
	var places []htmlPlace
	for i := range s.Places {
		p := &s.Places[i]
		words := sharedRoleWords(p.Role)
		if words == "" || settingsOnly(p, settingUses) {
			continue
		}
		hp := htmlPlace{Anchor: sharedPlaceAnchor(p.ID), Role: words, File: p.Location.File, Line: p.Location.StartLine, Title: p.Title,
			Entries: p.Counts.Entries, Findings: p.Counts.Findings, Review: p.Counts.Review,
			ValueStep: p.Role == analysis.SharedRoleValueStep, Wrapper: p.Role == analysis.SharedRoleWrapper, SiblingCount: len(p.SiblingsWithout)}
		if p.Role == analysis.SharedRoleOperation {
			// The saved title is the holding function's first line unless it
			// equals the operation's own text.
			hp.InFunction = true
			for _, e := range p.Entries {
				for _, id := range e.UseIDs {
					if sinkText[id] == p.Title {
						hp.InFunction = false
					}
				}
			}
		}
		if hp.Wrapper {
			hp.Others = sharedOtherWrapperEntries(p, wrapperEntries, folders, label)
			hp.OtherCount = len(hp.Others)
			if len(hp.Others) > sharedHTMLEntries {
				hp.Others, hp.OthersMore = hp.Others[:sharedHTMLEntries], hp.Others[sharedHTMLEntries:]
			}
		}
		var with, without []htmlPlaceEntry
		for _, e := range p.Entries {
			line := htmlPlaceEntry{Label: labels[e.EntryID], Input: sharedInputWords(e.InputSourceHere), Anchor: reviewAnchor("entry", e.EntryID)}
			if line.Label == "" {
				line.Label = e.EntryID
			}
			finding := false
			present := map[string]bool{}
			for _, id := range e.UseIDs {
				if analysis.SharedStatusGroup(status[id]) == "findings" && !finding {
					finding = true
					line.Anchor = reviewAnchor("finding", findingOf[id])
				}
				present[sharedStatusWords(status[id])] = true
			}
			var words []string
			for _, w := range []string{"Confirmed", "Poor practice", "Review", "Protected", "Not applicable"} {
				if present[w] {
					words = append(words, w)
				}
			}
			if !finding && len(e.UseIDs) > 0 {
				line.Anchor = reviewAnchor("finding", findingOf[e.UseIDs[0]])
			}
			line.Statuses = strings.Join(words, ", ")
			if finding {
				with = append(with, line)
			} else {
				without = append(without, line)
			}
			for _, id := range e.UseIDs {
				if len(links[id]) < sharedHTMLLinks {
					links[id] = append(links[id], htmlSharedLink{Anchor: hp.Anchor, Label: fmt.Sprintf("%s, %s:%d", sharedRoleWords(p.Role), p.Location.File, p.Location.StartLine)})
				} else {
					more[id]++
				}
			}
		}
		byLabel := func(a, b htmlPlaceEntry) int {
			if c := strings.Compare(a.Label, b.Label); c != 0 {
				return c
			}
			return strings.Compare(a.Anchor, b.Anchor)
		}
		slices.SortStableFunc(with, byLabel)
		slices.SortStableFunc(without, byLabel)
		hp.WithFinding, hp.Without = splitPlaceList(with), splitPlaceList(without)
		for j, id := range p.SiblingsWithout {
			if j < sharedHTMLEntries {
				hp.Siblings = append(hp.Siblings, label(id))
			} else {
				hp.SiblingsMore = append(hp.SiblingsMore, label(id))
			}
		}
		places = append(places, hp)
	}
	v.Places = places
	if len(places) > sharedHTMLPlaces {
		v.Places, v.More = places[:sharedHTMLPlaces], places[sharedHTMLPlaces:]
	}
	return v, links, more
}

// settingsOnly reports a place whose every listed use is a setting shown in
// the settings part.
func settingsOnly(p *analysis.SharedPlace, settingUses map[string]bool) bool {
	listed := false
	for _, e := range p.Entries {
		for _, id := range e.UseIDs {
			if !settingUses[id] {
				return false
			}
			listed = true
		}
	}
	return listed
}

// sharedOtherWrapperEntries lists, by label, the entries in the folders of a
// wrapper place's entries that record a different listed wrapper place. The
// saved siblings leave these out.
func sharedOtherWrapperEntries(p *analysis.SharedPlace, wrapperEntries map[string]map[string]bool, folders map[string]string, label func(string) string) []string {
	own, dirs := wrapperEntries[p.ID], map[string]bool{}
	for id := range own {
		if dir, ok := folders[id]; ok {
			dirs[dir] = true
		}
	}
	seen := map[string]bool{}
	var out []string
	for place, entries := range wrapperEntries {
		if place == p.ID {
			continue
		}
		for id := range entries {
			if dir, ok := folders[id]; ok && dirs[dir] && !own[id] && !seen[id] {
				seen[id] = true
				out = append(out, label(id))
			}
		}
	}
	slices.Sort(out)
	return out
}
