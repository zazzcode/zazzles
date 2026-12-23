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
