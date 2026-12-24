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

// PageSetupCut is the gap of a record whose page has more settings or helpers than a limit
// shows. The code that decides the output can be among them, so nothing is asked about it.
const PageSetupCut = "page_setup_cut"

// PageValueUnresolved is the gap of a record whose page gets a value that an earlier line set. A
// later line can replace it or hand it to another page, and every library has its own rule for that.
// So it is not known that the value arrives, and an answer about the output would confirm safe pages.
const PageValueUnresolved = "page_value_unresolved"

// PageValueGap is that gap, at the code that shows the page.
func PageValueGap(at Span) Gap {
	return Gap{Kind: PageValueUnresolved, Detail: "an earlier line set this value, and whether the page still has it was not read", At: at}
}

// NothingToAsk reports a gap that no answer about the page can close. The record stays in Review.
func NothingToAsk(g Gap) bool { return g.Kind == PageSetupCut || g.Kind == PageValueUnresolved }
