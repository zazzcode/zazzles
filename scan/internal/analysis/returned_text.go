package analysis

import "slices"

// ReturnedTextUnread is the kind of the gap of ReturnedTextGap.
const ReturnedTextUnread = "returned_text_unread"

// ReturnedTextGap is the limit of a record of markup that a function returns which the
// project does not call: a middleware or a hook can send the text, a helper gives it to
// code that was not read. So the scanner's own rule leaves the record in Review, and the
// question about the named operation asks whether the text is sent as HTML.
func ReturnedTextGap(at Span) Gap {
	return Gap{Kind: ReturnedTextUnread, Detail: "the function returns this text; what its caller does with it was not read, so whether it is sent as a response is not known", At: at}
}

// ReturnsUnreadText reports such a record.
func ReturnsUnreadText(u CandidateUse) bool {
	return slices.ContainsFunc(u.Gaps, func(g Gap) bool { return g.Kind == ReturnedTextUnread })
}
