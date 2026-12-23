package analysis

// UnreadCall says what a reader knows about one call that receives the request value and that
// it did not follow (the gap input_helper_unresolved). The decision step reads these facts and
// works nothing out from the text of the code, so they are the same for every language.
//
// What the reader of a new language (Java and Go are planned) has to fill in, for each such gap
// in Completeness.Blockers, whose At is the whole call:
//
//   - ResultUnused, when the call, or waiting for it, is a statement of its own in the syntax
//     tree. A call inside any other expression, also inside a text with placeholders, is not one.
//   - Receives, the span of each recorded operation that has run before the call starts, because
//     the call only gets what it returns: send(open(path)). An operation in a function or a
//     block that is handed to the call is not one: the call decides whether it runs.
//   - Definition, the function that the call runs, or the class of the object when the call is
//     one of its own methods, from the start of its first line. It is the whole source: of a
//     class that is too long to show, the method alone, and of a function that is too long,
//     nothing. Only when the imports, scopes and classes of the source establish it: a function
//     of the file or an imported one, a function of an imported file, or a method of an object
//     that is constructed in the call or in the only binding of its name; and only when nothing
//     in these files can put other code in its place, or gets the object that would let it.
//
// Whatever is not certain stays empty. The call is then named to the model without its code, or
// as one that can stop the operation, and the finding stays in Review when the answer needs more.
type UnreadCall struct {
	ResultUnused bool
	Receives     []Span
	Definition   *Evidence
}

// UnreadCalls holds these facts by the span of the call. It lives in memory only: what a request
// uses of it is saved as evidence of the record.
type UnreadCalls map[Span]UnreadCall

// UnreadCallGap is the kind of the gap that a reader records for such a call.
const UnreadCallGap = "input_helper_unresolved"

// Contains reports that other lies in the span, in the same file.
func (s Span) Contains(other Span) bool {
	return s.File == other.File && s.StartByte <= other.StartByte && s.EndByte >= other.EndByte && other.StartByte < other.EndByte
}
