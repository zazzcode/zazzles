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
