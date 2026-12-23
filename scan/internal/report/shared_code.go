package report

import (
	"fmt"
	"io"
	"path"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/internal/scanmeaning"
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
	places := s.ListedPlaces()
	for i := range places {
		p := &places[i]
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

// repairCounts is the three repair counts as text, console and SARIF print
// them, zeros included.
func repairCounts(c analysis.OutcomeCounts) string {
	return fmt.Sprintf("vulnerable=%d exposed=%d poor-practice=%d", c.Vulnerable, c.Exposed, c.PoorPractice)
}

// sharedCodeSARIFLimit bounds the shared places named on one SARIF result.
const sharedCodeSARIFLimit = 5

// functionEntries gives, for each place on a card, the number of entries that
// reach the card's function.
func functionEntries(h *analysis.Homes) map[string]int {
	out := map[string]int{}
	for _, c := range h.Cards {
		for _, op := range c.Operations {
			out[op.PlaceID] = len(c.Entries)
		}
	}
	return out
}

// sharedPlaceMessage names a place with its own number of entries. behind is
// the number of entries that reach the function of its card, 0 for a place on
// none: it is named when it is more, since the function is then what several
// entries share, and one entry can reach the place.
func sharedPlaceMessage(p *analysis.SharedPlace, behind int) string {
	reached := fmt.Sprintf("%d entries", p.Counts.Entries)
	if behind > p.Counts.Entries {
		reached = fmt.Sprintf("%d of the %d entries that reach its function", p.Counts.Entries, behind)
	}
	return fmt.Sprintf("Shared code: %s, reached by %s, %s", strings.ToLower(sharedRoleWords(p.Role)), reached,
		repairCounts(analysis.OutcomeCounts{Vulnerable: p.Counts.Vulnerable, Exposed: p.Counts.Exposed, PoorPractice: p.Counts.PoorPractice}))
}

// sharedCodeRunProperty is the rule version and the place count by role of
// a recorded list, and the number of cards and included pages.
func sharedCodeRunProperty(s *analysis.SharedCodeReport, h *analysis.Homes) map[string]any {
	out := map[string]any{}
	if s != nil {
		counts := map[string]int{analysis.SharedRoleOperation: 0, analysis.SharedRoleValueStep: 0, analysis.SharedRoleWrapper: 0}
		for _, p := range s.ListedPlaces() {
			counts[p.Role]++
		}
		out["version"], out["places"] = s.Version, counts
	}
	if h != nil {
		out["counts"] = map[string]int{"cards": len(h.Cards), "included_pages": len(h.Pages)}
	}
	return out
}

// SharedCodeConsoleLinePrepared is the one stderr line a scan prints after
// its judgment line: the cards of the shared code part, the places on them, the
// problems to check there and in the whole report, each counted once, and
// the value steps and wrappers listed as facts, and the registered functions. A
// report without a card says nothing about cards.
func SharedCodeConsoleLinePrepared(w io.Writer, p *Prepared) {
	r, h := p.Report, p.Homes
	s := r.SharedCode
	if s == nil || h == nil {
		return
	}
	steps, wrappers := 0, 0
	for _, p := range s.ListedPlaces() {
		switch p.Role {
		case analysis.SharedRoleValueStep:
			steps++
		case analysis.SharedRoleWrapper:
			wrappers++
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
	t := h.Totals
	cards := ""
	if t.Cards > 0 {
		cards = fmt.Sprintf("%s on %s, each card reached by 2+ entries, hold ", plural(t.Places, "place"), plural(t.Cards, "card"))
	}
	fmt.Fprintf(w, "scan: shared code and middleware: %s%s to check (%s review=%d); problems to check in all %d (settings %d, single entries %d); %s and %s listed as facts; %s%s; see Shared code and middleware in findings.html\n",
		cards, plural(t.Shared.Active(), "problem"), repairCounts(t.Shared), t.Shared.Review,
		t.Settings.Active()+t.Shared.Active()+t.Entries.Active(), t.Settings.Active(), t.Entries.Active(), functions, plural(wrappers, "wrapper"), registeredConsoleWords(r), scope)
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

// Visible limits of a list of shared places: entries per list
// before "show the others", and links from one record.
const (
	sharedHTMLEntries = 25
	sharedHTMLLinks   = 5
)

type htmlPlace struct {
	Anchor, Role, File, Title string
	Line                      int
	Counts                    analysis.SharedPlaceCounts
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
	if o, _, ok := scanmeaning.FinalStatus(status); ok {
		return o.Words()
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

// sharedPlaceLinks names, for each use, every listed shared place that
// holds it, in the order of the places.
func sharedPlaceLinks(r *analysis.AnalysisReport) map[string][]htmlSharedLink {
	links := map[string][]htmlSharedLink{}
	if r.SharedCode == nil {
		return links
	}
	places := r.SharedCode.ListedPlaces()
	for i := range places {
		p := &places[i]
		words := sharedRoleWords(p.Role)
		if words == "" {
			continue
		}
		for _, e := range p.Entries {
			for _, id := range e.UseIDs {
				links[id] = append(links[id], htmlSharedLink{Anchor: sharedPlaceAnchor(p.ID), Label: fmt.Sprintf("%s, %s:%d", words, p.Location.File, p.Location.StartLine)})
			}
		}
	}
	return links
}

// capSharedLinks keeps the first links of a record that are not in skip, at
// most sharedHTMLLinks, and counts the rest.
func capSharedLinks(all []htmlSharedLink, skip map[string]bool) ([]htmlSharedLink, int) {
	var shown []htmlSharedLink
	more := 0
	for _, l := range all {
		switch {
		case skip[l.Anchor]:
		case len(shown) < sharedHTMLLinks:
			shown = append(shown, l)
		default:
			more++
		}
	}
	return shown, more
}

// buildSharedFacts gives the listed shared places that are no line of a
// card: functions an input passes through, wrappers, and operations whose
// records are shown at a page, an entry or in the settings. They are facts
// about which entries a place serves; no record is counted here. Each entry
// line links to the record of its first listed use.
func buildSharedFacts(r *analysis.AnalysisReport, h *analysis.Homes) []htmlPlace {
	s := r.SharedCode
	onCard := map[string]bool{}
	for _, c := range h.Cards {
		for _, op := range c.Operations {
			onCard[op.PlaceID] = true
		}
	}
	labels := map[string]string{}
	for _, e := range r.Entries {
		if _, ok := labels[e.ID]; !ok {
			labels[e.ID] = EntryLabel(e)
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
	status := map[string]string{}
	findingOf := map[string]string{}
	for _, f := range r.Findings {
		if _, ok := status[f.UseID]; !ok {
			status[f.UseID], findingOf[f.UseID] = f.Status, f.ID
		}
	}
	others := sharedWrapperIndex(r)
	var places []htmlPlace
	listed := s.ListedPlaces()
	for i := range listed {
		p := &listed[i]
		words := sharedRoleWords(p.Role)
		if words == "" || p.Role == analysis.SharedRoleOperation && onCard[p.ID] {
			continue
		}
		hp := htmlPlace{Anchor: sharedPlaceAnchor(p.ID), Role: words, File: p.Location.File, Line: p.Location.StartLine, Title: p.Title,
			Counts: p.Counts, ValueStep: p.Role == analysis.SharedRoleValueStep, Wrapper: p.Role == analysis.SharedRoleWrapper, SiblingCount: len(p.SiblingsWithout)}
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
			hp.Others = others.of(p, label)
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
				if scanmeaning.RepairStatus(status[id]) && !finding {
					finding = true
					line.Anchor = reviewAnchor("finding", findingOf[id])
				}
				present[sharedStatusWords(status[id])] = true
			}
			var words []string
			for _, o := range scanmeaning.Outcomes() {
				if present[o.Words()] {
					words = append(words, o.Words())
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
	return places
}

// sharedWrappers indexes, once for the report, the folder of each entry and
// the listed wrapper places each entry cites.
type sharedWrappers struct {
	folders map[string]string
	byDir   map[string][]string // folder -> entries that cite a listed wrapper
	cites   map[string][]string // entry -> wrapper place IDs
}

func sharedWrapperIndex(r *analysis.AnalysisReport) sharedWrappers {
	x := sharedWrappers{folders: map[string]string{}, byDir: map[string][]string{}, cites: map[string][]string{}}
	for _, e := range r.Entries {
		if _, ok := x.folders[e.ID]; !ok {
			x.folders[e.ID] = path.Dir(e.Location.Span.File)
		}
	}
	for _, p := range r.SharedCode.ListedPlaces() {
		if p.Role != analysis.SharedRoleWrapper {
			continue
		}
		for _, e := range p.Entries {
			if len(x.cites[e.EntryID]) == 0 {
				if dir, ok := x.folders[e.EntryID]; ok {
					x.byDir[dir] = append(x.byDir[dir], e.EntryID)
				}
			}
			x.cites[e.EntryID] = append(x.cites[e.EntryID], p.ID)
		}
	}
	return x
}

// of lists, by label, the entries in the folders of a wrapper place's
// entries that cite a different listed wrapper place and not this one. The
// saved siblings leave these out.
func (x sharedWrappers) of(p *analysis.SharedPlace, label func(string) string) []string {
	dirs := map[string]bool{}
	for _, e := range p.Entries {
		if dir, ok := x.folders[e.EntryID]; ok {
			dirs[dir] = true
		}
	}
	seen := map[string]bool{}
	var out []string
	for dir := range dirs {
		for _, id := range x.byDir[dir] {
			if seen[id] || slices.Contains(x.cites[id], p.ID) {
				continue
			}
			seen[id] = true
			out = append(out, label(id))
		}
	}
	slices.Sort(out)
	return out
}
