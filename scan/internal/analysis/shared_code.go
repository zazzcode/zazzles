package analysis

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"path"
	"slices"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/zazzcode/zazzles/internal/reportversion"
	"github.com/zazzcode/zazzles/internal/scanmeaning"
)

// SharedCodeRuleVersion identifies the rule that lists shared places. Any
// change to the rule raises it, so a reader recomputes only a report written
// by the same rule. Rule 3 lists every shared operation place, active or
// quiet, saves the cards and included pages, and counts each repair outcome
// on its own. Rule 4 keeps them and adds the registered functions of step 06
// (registrations and objects), facts that change no card and no status. Rule 5
// gives one card to each function that two or more entries stand behind, from
// all sources, with every operation inside it. internal/reportversion owns the
// number, so both readers read the rule this build writes.
const SharedCodeRuleVersion = reportversion.SharedCodeRule

// Roles of a shared place.
const (
	SharedRoleOperation = "operation"
	SharedRoleValueStep = "value_step"
	SharedRoleWrapper   = "wrapper"
)

// Where the input of a value step was recorded, relative to the place. It
// says where the analyzer recorded the read, not where the code reads it.
const (
	InputSourceInside  = "inside"
	InputSourceOutside = "outside"
	InputSourceMixed   = "mixed"
)

// sharedTitleLimit bounds a place title in characters.
const sharedTitleLimit = 120

// SharedCodeReport lists the places in the code that several entries reach.
// Sharing is a fact; it says nothing about whether one repair is enough.
// It also saves which places stand on one card of the shared code part and
// which on an included page, each as an array, possibly empty.
type SharedCodeReport struct {
	Version       int                  `json:"version"`
	Places        []SharedPlace        `json:"places"`
	Cards         []SharedCard         `json:"cards,omitzero"`
	IncludedPages []SharedIncludedPage `json:"included_pages,omitzero"`
	// Registrations and Objects are the registered functions of rule 4 (step 06), facts
	// about the code that change no status: the rows in source order and the objects
	// they name, sorted by ID. FileDigests are the digests of the files of their
	// locations that files does not list. UntiedLeftOut counts the untied rows that the
	// budget of the scan left out, UntiedWithoutObject the untied candidates without a
	// positive sign.
	Registrations       []Registration       `json:"registrations"`
	Objects             []RegistrationObject `json:"objects"`
	FileDigests         []FileDigest         `json:"file_digests"`
	UntiedLeftOut       int                  `json:"untied_left_out"`
	UntiedWithoutObject int                  `json:"untied_without_object"`
}

// SharedCard is one card of the shared code part: every operation place of
// one function that two or more entries stand behind, or the one place of an operation without a recorded
// function. Its ID is CardID; FunctionID is the only optional member.
type SharedCard struct {
	ID         string   `json:"id"`
	FunctionID string   `json:"function_id,omitempty"`
	PlaceIDs   []string `json:"place_ids"`
	// CountSources are the sources of the entries behind the card, sorted: roster,
	// the entries that reach its places, and from rule 5 ties and model, the entries
	// behind the registered definitions of each place (BehindOperation, design 2.5).
	// EntriesBySource is the number of distinct entries from each.
	CountSources    []string       `json:"count_sources"`
	EntriesBySource map[string]int `json:"entries_by_source"`
}

// SharedIncludedPage is an operation place in a file that one page includes
// and one other entry opens directly: the page's entry owns its records.
type SharedIncludedPage struct {
	PlaceID       string `json:"place_id"`
	OwnerEntryID  string `json:"owner_entry_id"`
	DirectEntryID string `json:"direct_entry_id"`
}

// ListedPlaces are the places the views show as facts and as links: the
// operation places with an active record and every other place. A quiet operation place stays in the saved file for the cards
// and is no fact of its own. Views read only a report of this rule
// (CheckSharedCodeRule).
func (s *SharedCodeReport) ListedPlaces() []SharedPlace {
	if s == nil {
		return nil
	}
	out := make([]SharedPlace, 0, len(s.Places))
	for _, p := range s.Places {
		if sharedListed(p) {
			out = append(out, p)
		}
	}
	return out
}

// sharedListed is the filter on active records: an operation or value step
// is listed when one of its records is active; a wrapper and any other role
// always.
func sharedListed(p SharedPlace) bool {
	return p.Role != SharedRoleOperation && p.Role != SharedRoleValueStep || p.Counts.Active() > 0
}

// SharedPlace is one place reached by at least two entries.
type SharedPlace struct {
	ID              string             `json:"id"`
	Role            string             `json:"role"`
	EvidenceKind    string             `json:"evidence_kind"`
	Location        Span               `json:"location"`
	SHA256          string             `json:"sha256"`
	Title           string             `json:"title"`
	Counts          SharedPlaceCounts  `json:"counts"`
	Entries         []SharedPlaceEntry `json:"entries"`
	SiblingsWithout []string           `json:"siblings_without"`
}

// SharedPlaceCounts counts the place's entries, the entries with at least one
// use that asks for a repair, and the listed uses by outcome, in column order.
type SharedPlaceCounts struct {
	Entries         int `json:"entries"`
	EntriesToRepair int `json:"entries_to_repair"`
	Vulnerable      int `json:"vulnerable"`
	Exposed         int `json:"exposed"`
	PoorPractice    int `json:"poor_practice"`
	Review          int `json:"review"`
	Protected       int `json:"protected"`
	NotApplicable   int `json:"not_applicable"`
}

// Active is the number of listed uses that still ask for work: a repair or
// Review.
func (c SharedPlaceCounts) Active() int { return c.Vulnerable + c.Exposed + c.PoorPractice + c.Review }

// SharedPlaceEntry is one entry that reaches a place, with the uses that
// reach it there. InputSourceHere is set for value steps only.
type SharedPlaceEntry struct {
	EntryID         string   `json:"entry_id"`
	UseIDs          []string `json:"use_ids"`
	Statuses        []string `json:"statuses"`
	InputSourceHere *string  `json:"input_source_here"`
}

// sharedNotValueKinds are transfer kinds that bind the object an operation is
// called on, not the value, so they do not put a function on the value's path.
var sharedNotValueKinds = map[string]bool{"sink_binding": true, "receiver_binding": true,
	"logger_binding": true, "module_import": true, "call_binding": true}

type sharedKey struct {
	role       string
	file       string
	start, end int
}

type sharedCandidate struct {
	key      sharedKey
	evidence Evidence
	title    string
	uses     map[string]bool
	entries  map[string]bool
	inside   map[string][2]int // entry -> dependencies with a source inside, outside
	holder   *Span             // operation: the smallest function holding it
}

// SharedCode lists the shared places of a report after its final statuses,
// with its cards and included pages (rule 3). It reads saved fields only:
// evidence kinds, spans and digests, entry and use joins, and final
// statuses. It is a pure function of the report.
func SharedCode(r *AnalysisReport) *SharedCodeReport {
	relations := sharedRelations(r)
	out := sharedPlaces(r, relations)
	out.Cards, out.IncludedPages = relations.saved()
	if r != nil {
		registeredReport(out, r.Registered, r.Files)
	} else {
		registeredReport(out, nil, nil)
	}
	return out
}

// sharedPlaces lists the place rows of rule 3: every operation, value step
// and wrapper that two or more entries reach. An operation is listed with
// quiet records only too; a value step needs an active record. From rule 5 an
// operation that one entry reaches is listed too when it stands on the card of
// its function (relations).
func sharedPlaces(r *AnalysisReport, relations sharedRelationSet) *SharedCodeReport {
	out := &SharedCodeReport{Version: SharedCodeRuleVersion, Places: []SharedPlace{}}
	if r == nil {
		return out
	}
	status := make(map[string]string, len(r.Findings))
	for _, f := range r.Findings {
		if _, seen := status[f.UseID]; !seen {
			status[f.UseID] = f.Status
		}
	}
	candidates := map[sharedKey]*sharedCandidate{}
	var order []sharedKey
	add := func(role string, e Evidence, title string) *sharedCandidate {
		k := sharedKey{role, e.Span.File, e.Span.StartByte, e.Span.EndByte}
		c := candidates[k]
		if c == nil {
			c = &sharedCandidate{key: k, evidence: e, title: title, uses: map[string]bool{}, entries: map[string]bool{}, inside: map[string][2]int{}}
			candidates[k] = c
			order = append(order, k)
		}
		return c
	}
	excluded := sharedExcludedSpans(r)
	usesByEntry, useEntry := map[string][]string{}, map[string]string{}
	known := make(map[string]bool, len(r.Entries))
	for _, e := range r.Entries {
		known[e.ID] = true
	}
	for i := range r.Uses {
		u := &r.Uses[i]
		if _, ok := status[u.ID]; !ok || !known[u.EntryID] {
			continue
		}
		usesByEntry[u.EntryID] = append(usesByEntry[u.EntryID], u.ID)
		useEntry[u.ID] = u.EntryID
		if _, ok := OperationOf(u); !ok {
			continue
		}
		helpers := sharedHelpers(u)
		holder := sharedSmallestHolder(helpers, u.Sink.Span)
		op := add(SharedRoleOperation, u.Sink, SharedTitle(u.Sink.Text))
		if holder != nil && (op.holder == nil || sharedSmallerSpan(holder.Span, *op.holder)) {
			op.holder, op.title = &holder.Span, SharedTitle(holder.Text)
		}
		op.uses[u.ID], op.entries[u.EntryID] = true, true
		skip := excluded[u.ID]
		for _, h := range helpers {
			if skip[sharedSpanKey(h.Span)] || holder != nil && sharedSpanKey(h.Span) == sharedSpanKey(holder.Span) {
				continue
			}
			inside, outside := 0, 0
			for _, d := range u.Dependencies {
				if !slices.ContainsFunc(d.Transfers, func(t Evidence) bool {
					return !sharedNotValueKinds[t.Kind] && sharedSpanValid(t.Span) && sharedContains(h.Span, t.Span)
				}) {
					continue
				}
				if sharedContains(h.Span, d.Source.Span) && sharedSpanValid(d.Source.Span) {
					inside++
				} else {
					outside++
				}
			}
			if inside+outside == 0 {
				continue
			}
			c := add(SharedRoleValueStep, h, SharedTitle(h.Text))
			c.uses[u.ID], c.entries[u.EntryID] = true, true
			n := c.inside[u.EntryID]
			c.inside[u.EntryID] = [2]int{n[0] + inside, n[1] + outside}
		}
	}
	cited := map[string][]sharedKey{}
	for _, reg := range r.Registrations {
		for _, e := range reg.DerivedFrom {
			if e.Kind != "wrapper_definition" || !sharedSourceBacked(e) || !known[reg.EntryID] {
				continue
			}
			c := add(SharedRoleWrapper, e, SharedTitle(e.Text))
			c.entries[reg.EntryID] = true
			if !slices.Contains(cited[reg.EntryID], c.key) {
				cited[reg.EntryID] = append(cited[reg.EntryID], c.key)
			}
		}
	}
	var wrappers []sharedKey
	for _, k := range order {
		c := candidates[k]
		if k.role == SharedRoleWrapper {
			for entry := range c.entries {
				for _, id := range usesByEntry[entry] {
					c.uses[id] = true
				}
			}
		}
		_, carded := relations[SharedPlaceID(SharedRoleOperation, c.evidence.Span, c.evidence.SHA256)]
		if len(c.entries) >= 2 || k.role == SharedRoleOperation && len(c.entries) == 1 && carded {
			if k.role == SharedRoleWrapper {
				wrappers = append(wrappers, k)
			}
			if p, ok := sharedPlace(c, status, useEntry); ok {
				out.Places = append(out.Places, p)
			}
		}
	}
	sharedSiblings(r, out.Places, wrappers, cited)
	SortSharedPlaces(out.Places)
	return out
}

func sharedPlace(c *sharedCandidate, status, useEntry map[string]string) (SharedPlace, bool) {
	p := SharedPlace{Role: c.key.role, EvidenceKind: c.evidence.Kind, Location: c.evidence.Span, SHA256: c.evidence.SHA256,
		Title: c.title, Entries: []SharedPlaceEntry{}, SiblingsWithout: []string{}}
	p.ID = SharedPlaceID(p.Role, p.Location, p.SHA256)
	byEntry := map[string]*SharedPlaceEntry{}
	for entry := range c.entries {
		byEntry[entry] = &SharedPlaceEntry{EntryID: entry, UseIDs: []string{}, Statuses: []string{}}
	}
	for id := range c.uses {
		e := byEntry[useEntry[id]]
		if e == nil {
			continue
		}
		e.UseIDs = append(e.UseIDs, id)
		if !slices.Contains(e.Statuses, status[id]) {
			e.Statuses = append(e.Statuses, status[id])
		}
	}
	for _, e := range byEntry {
		slices.Sort(e.UseIDs)
		slices.Sort(e.Statuses)
		if c.key.role == SharedRoleValueStep {
			n := c.inside[e.EntryID]
			where := InputSourceMixed
			switch {
			case n[1] == 0:
				where = InputSourceInside
			case n[0] == 0:
				where = InputSourceOutside
			}
			e.InputSourceHere = &where
		}
		p.Entries = append(p.Entries, *e)
	}
	slices.SortFunc(p.Entries, func(a, b SharedPlaceEntry) int { return cmp.Compare(a.EntryID, b.EntryID) })
	p.Counts = SharedCountsOf(p.Entries, status)
	if c.key.role == SharedRoleValueStep && p.Counts.Active() == 0 {
		return p, false
	}
	return p, true
}

// SharedCountsOf counts listed entries and the outcomes of their uses. A
// status outside the list adds to no outcome; the reader refuses it.
func SharedCountsOf(entries []SharedPlaceEntry, status map[string]string) SharedPlaceCounts {
	counts := SharedPlaceCounts{Entries: len(entries)}
	for _, e := range entries {
		repair := false
		for _, id := range e.UseIDs {
			o, _, ok := scanmeaning.FinalStatus(status[id])
			if !ok {
				continue
			}
			repair = repair || o.Repair()
			switch o {
			case OutcomeConfirmed:
				counts.Vulnerable++
			case OutcomeExposed:
				counts.Exposed++
			case OutcomePoorPractice:
				counts.PoorPractice++
			case OutcomeReview:
				counts.Review++
			case OutcomeProtected:
				counts.Protected++
			case OutcomeNotApplicable:
				counts.NotApplicable++
			}
		}
		if repair {
			counts.EntriesToRepair++
		}
	}
	return counts
}

// SharedPlaceID derives a place ID from its role, span and file digest. An
// edit to the file gives a new ID.
func SharedPlaceID(role string, s Span, digest string) string {
	sum := sha256.Sum256([]byte(strings.Join([]string{role, s.File, strconv.Itoa(s.StartByte), strconv.Itoa(s.EndByte), digest}, "\x00")))
	return "place:v1:" + hex.EncodeToString(sum[:])
}

// SortSharedPlaces orders places by Vulnerable and Exposed uses together, then
// Poor practice uses, Review uses and entries, each descending, then by ID.
func SortSharedPlaces(places []SharedPlace) {
	slices.SortStableFunc(places, compareSharedPlaces)
}

func compareSharedPlaces(a, b SharedPlace) int {
	x, y := a.Counts, b.Counts
	return cmp.Or(cmp.Compare(y.Vulnerable+y.Exposed, x.Vulnerable+x.Exposed), cmp.Compare(y.PoorPractice, x.PoorPractice),
		cmp.Compare(y.Review, x.Review), cmp.Compare(y.Entries, x.Entries), cmp.Compare(a.ID, b.ID))
}

// SharedTitle is the first line of a text as one safe line: each invalid
// byte becomes U+FFFD, the text ends at the first line break of any kind, every
// other control character becomes a space, and the cut at 120 characters
// never splits a character. Any source text gives a title both readers accept.
func SharedTitle(text string) string {
	// Each invalid byte becomes one U+FFFD, as JSON encoding does, so a title
	// recomputed from a saved report equals the title saved at scan time.
	var b strings.Builder
	for _, r := range text {
		if sharedLineBreak(r) {
			break
		}
		if unicode.IsControl(r) {
			r = ' '
		}
		b.WriteRune(r)
	}
	text = b.String()
	text = strings.TrimSpace(text)
	if utf8.RuneCountInString(text) > sharedTitleLimit {
		text = strings.TrimSpace(string([]rune(text)[:sharedTitleLimit]))
	}
	return text
}

func sharedLineBreak(r rune) bool {
	switch r {
	case '\n', '\r', '\v', '\f', 0x85, 0x2028, 0x2029:
		return true
	}
	return false
}

// SharedTitleValid reports whether a title is one line of at most 120
// characters of valid UTF-8 without control characters or line breaks.
func SharedTitleValid(t string) bool {
	return utf8.ValidString(t) && utf8.RuneCountInString(t) <= sharedTitleLimit &&
		!strings.ContainsFunc(t, func(r rune) bool { return unicode.IsControl(r) || sharedLineBreak(r) })
}

// sharedPathSafe is the relative source path both readers accept: valid
// UTF-8, so JSON keeps it as written, with no empty, dot or parent segment
// and no backslash, colon or control character.
func sharedPathSafe(path string) bool {
	if path == "" || !utf8.ValidString(path) || strings.ContainsAny(path, "\\:\x00") {
		return false
	}
	for part := range strings.SplitSeq(path, "/") {
		if part == "" || part == "." || part == ".." || strings.ContainsFunc(part, func(r rune) bool { return r < ' ' || r == 127 }) {
			return false
		}
	}
	return true
}

// OperationKey is one operation: the file and byte range of a use's sink.
// The shared code list (SharedCode) and the homes of the report (BuildHomes)
// both collect uses by it.
type OperationKey struct {
	File               string
	StartByte, EndByte int
}

// OperationOf returns the operation of a use. ok is false when the sink is
// not a source span with a file digest that both readers accept: such a use
// is no operation that entries can share.
func OperationOf(u *CandidateUse) (OperationKey, bool) {
	if !sharedSourceBacked(u.Sink) {
		return OperationKey{}, false
	}
	s := u.Sink.Span
	return OperationKey{File: s.File, StartByte: s.StartByte, EndByte: s.EndByte}, true
}

func sharedSpanValid(s Span) bool { return s.File != "" && s.EndByte > s.StartByte && s.StartByte >= 0 }

// sharedSourceBacked is a place span: a source span with a file digest.
// It needs a span and digest the readers accept and an evidence kind that is
// a label, so no source text can make a saved place invalid.
func sharedSourceBacked(e Evidence) bool {
	return sharedSpanValid(e.Span) && sharedPathSafe(e.Span.File) && e.Span.StartLine > 0 && e.Span.EndLine >= e.Span.StartLine &&
		validSavedDigest(e.SHA256) && sharedLabel(e.Kind)
}

func sharedSpanKey(s Span) [3]string {
	return [3]string{s.File, strconv.Itoa(s.StartByte), strconv.Itoa(s.EndByte)}
}

func sharedContains(outer, inner Span) bool {
	return outer.File == inner.File && outer.StartByte <= inner.StartByte && inner.EndByte <= outer.EndByte
}

// sharedSmallerSpan orders function spans: smaller first, then earlier.
func sharedSmallerSpan(a, b Span) bool {
	la, lb := a.EndByte-a.StartByte, b.EndByte-b.StartByte
	return la < lb || la == lb && (a.File < b.File || a.File == b.File && a.StartByte < b.StartByte)
}

// sharedHelpers returns the use's helper_definition evidence from every
// saved evidence list, in a fixed order.
func sharedHelpers(u *CandidateUse) []Evidence {
	var out []Evidence
	seen := map[[3]string]bool{}
	take := func(list ...Evidence) {
		for _, e := range list {
			if e.Kind == "helper_definition" && sharedSourceBacked(e) && !seen[sharedSpanKey(e.Span)] {
				seen[sharedSpanKey(e.Span)] = true
				out = append(out, e)
			}
		}
	}
	take(u.Sink)
	take(u.Context...)
	if u.Completeness != nil {
		roles := make([]string, 0, len(u.Completeness.Evidence))
		for role := range u.Completeness.Evidence {
			roles = append(roles, role)
		}
		slices.Sort(roles)
		for _, role := range roles {
			take(u.Completeness.Evidence[role]...)
		}
	}
	if f := u.InputFacts; f != nil {
		take(f.Binding)
		take(f.Controls...)
		for _, v := range f.Values {
			take(v.Source)
			take(v.Transfers...)
		}
	}
	for _, d := range u.Dependencies {
		take(d.Source)
		take(d.Transfers...)
	}
	return out
}

// sharedSmallestHolder is the smallest helper that holds the sink, the
// function that holds the operation; earlier start breaks a tie.
func sharedSmallestHolder(helpers []Evidence, sink Span) *Evidence {
	var best *Evidence
	for i := range helpers {
		h := &helpers[i]
		if !sharedContains(h.Span, sink) {
			continue
		}
		if best == nil || sharedSmallerSpan(h.Span, best.Span) {
			best = h
		}
	}
	return best
}

// sharedExcludedSpans holds, per use, the spans of its handler and its entry
// registration, which are not value steps.
func sharedExcludedSpans(r *AnalysisReport) map[string]map[[3]string]bool {
	entrySpans := map[string][]Span{}
	for _, e := range r.Entries {
		entrySpans[e.ID] = append(entrySpans[e.ID], e.Location.Span)
	}
	for _, reg := range r.Registrations {
		entrySpans[reg.EntryID] = append(entrySpans[reg.EntryID], reg.Origin.Span)
	}
	contexts := map[string]string{}
	for _, c := range r.InvocationContexts {
		contexts[c.ID] = c.DispatchBindingID
	}
	callables := map[string]Span{}
	for _, c := range r.Callables {
		callables[c.ID] = c.Definition.Span
	}
	handlers := map[string]Span{}
	for _, b := range r.DispatchBindings {
		if s, ok := callables[b.CallableID]; ok {
			handlers[b.ID] = s
		}
	}
	out := make(map[string]map[[3]string]bool, len(r.Uses))
	for _, u := range r.Uses {
		set := map[[3]string]bool{}
		for _, s := range entrySpans[u.EntryID] {
			set[sharedSpanKey(s)] = true
		}
		if s, ok := handlers[contexts[u.InvocationContextID]]; ok {
			set[sharedSpanKey(s)] = true
		}
		for _, e := range u.Context {
			if e.Kind == "handler" {
				set[sharedSpanKey(e.Span)] = true
			}
		}
		if u.Completeness != nil {
			for _, list := range u.Completeness.Evidence {
				for _, e := range list {
					if e.Kind == "handler" {
						set[sharedSpanKey(e.Span)] = true
					}
				}
			}
		}
		out[u.ID] = set
	}
	return out
}

// sharedSiblings lists, for each wrapper place, the entries in the folder of
// an entry that cites it which cite neither it nor another wrapper place.
func sharedSiblings(r *AnalysisReport, places []SharedPlace, wrappers []sharedKey, cited map[string][]sharedKey) {
	listed := map[sharedKey]bool{}
	for _, k := range wrappers {
		listed[k] = true
	}
	// The folder of an entry is that of its first row; the entries of a
	// folder are indexed once, so a wrapper reads only its own folders.
	folders, byFolder := map[string]string{}, map[string][]string{}
	for _, e := range r.Entries {
		if _, seen := folders[e.ID]; !seen {
			folders[e.ID] = path.Dir(e.Location.Span.File)
			byFolder[folders[e.ID]] = append(byFolder[folders[e.ID]], e.ID)
		}
	}
	for i := range places {
		p := &places[i]
		if p.Role != SharedRoleWrapper {
			continue
		}
		key := sharedKey{p.Role, p.Location.File, p.Location.StartByte, p.Location.EndByte}
		inPlace, dirs := map[string]bool{}, map[string]bool{}
		for _, e := range p.Entries {
			inPlace[e.EntryID] = true
			if dir, ok := folders[e.EntryID]; ok {
				dirs[dir] = true
			}
		}
		for dir := range dirs {
			for _, id := range byFolder[dir] {
				if inPlace[id] || slices.ContainsFunc(cited[id], func(k sharedKey) bool { return k != key && listed[k] }) {
					continue
				}
				p.SiblingsWithout = append(p.SiblingsWithout, id)
			}
		}
		slices.Sort(p.SiblingsWithout)
	}
}
