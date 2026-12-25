package analysis

// The kinds of evidence that a reader records about a page whose output it did not establish.
// judge/render_output.go says how they are used.
const (
	// TemplateRender is the kind of a sink that only names a template: the code that writes
	// the value is in the template.
	TemplateRender = "template_render"
	// TemplateSource is the source of a template that such a sink renders, or a part of it.
	TemplateSource = "page_template"
	// TemplateSetting is a line that sets up the template engine or its escaping.
	TemplateSetting = "page_setting"
)

// The kinds of evidence of a record about one value that an earlier line gave a page (parse/page_values.go). They are the
// facts of one question (judge/page_value.go) and stand in no other part of a request.
const (
	// PageValueName is the name under which the page gets the value. Its text is the name, its place the call or the
	// assignment that gives it.
	PageValueName = "page_value_name"
	// PageValueGiven is that call or assignment.
	PageValueGiven = "page_value_given"
	// PageValueObject is the variable of the object that gets the value.
	PageValueObject = "page_value_object"
	// PageValueInside is the text of a page name next to which the name stands inside of other data: in
	// show('error', { q }) it is error.
	PageValueInside = "page_value_inside"
	// PageValueCode is all code from the one that gives the value to the page call.
	PageValueCode = "page_value_code"
	// PageValueBefore is the code of the function before that.
	PageValueBefore = "page_value_before"
)

// EarlierValue returns the name of the one value that a record is about, and what gave it, when an earlier line did.
func EarlierValue(u CandidateUse) (name string, at Span, ok bool) {
	for _, e := range u.Context {
		if e.Kind == PageValueName {
			return e.Text, e.Span, true
		}
	}
	return "", Span{}, false
}

// PageValueFact reports evidence that only the question about such a value reads.
func PageValueFact(e Evidence) bool {
	switch e.Kind {
	case PageValueName, PageValueGiven, PageValueObject, PageValueInside, PageValueCode, PageValueBefore:
		return true
	}
	return false
}

// PageSetupCut is the gap of a record whose page has more settings or helpers than a limit
// shows. The code that decides the output can be among them, so nothing is asked about it.
const PageSetupCut = "page_setup_cut"

// PageValueUnresolved is the gap of a record whose values code can replace before the page gets them, and whose
// request would not show how: a map that the code mentions elsewhere, an object that other code gets or that a call gives, too much code,
// or too many values at one page call.
// It is not known that the value arrives, and an answer about the output would confirm safe pages.
const PageValueUnresolved = "page_value_unresolved"

// PageValueGap is that gap, at the code that shows the page.
func PageValueGap(at Span) Gap {
	return Gap{Kind: PageValueUnresolved, Detail: "other code can have changed this value before the page got it, and that was not read", At: at}
}

// NothingToAsk reports a gap that no answer about the page can close. The record stays in Review.
func NothingToAsk(g Gap) bool { return g.Kind == PageSetupCut || g.Kind == PageValueUnresolved }
