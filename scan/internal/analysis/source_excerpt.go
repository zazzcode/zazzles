package analysis

// SourceExcerptKind is the kind of the context evidence that holds a part of a source
// file for the model.
const SourceExcerptKind = "source_excerpt"

// NotShownLine returns the line that names the statements of a file that no excerpt
// holds in full, or "" for any other evidence. Such a line has a ModelText and no source
// text: a reader shows it as a note, never as an excerpt.
func (e Evidence) NotShownLine() string {
	if e.Kind != SourceExcerptKind || e.Text != "" {
		return ""
	}
	return e.ModelText
}
