package parse

import (
	"reflect"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// A log record says that a value of the request reaches the log. That holds only when the
// reader met no write to the name or field that holds the value between the request and the
// log. What was written does not matter: after such a write, on any branch, the record stays
// and is open.
//
// A reader only reports what it meets: HoldValue when a step gives a value to another name or
// expression, OverwriteValue for each value of a name that the code writes to, and
// LogWrites.Field for a field. LogWrites.Between gives the answer for a record.

// logWritten says why a record is open after a write.
const logWritten = "the code writes to the name or field that holds this value before the log, so another value can be logged"

// LogWrittenGap returns the claim gap of a value with a write before the log.
func LogWrittenGap(label string) (kind, detail string) {
	return "log_transform_unresolved", label + ": " + logWritten
}

// IsLogWritten reports a gap of LogWrittenGap.
func IsLogWritten(g analysis.Gap) bool { return strings.HasSuffix(g.Detail, logWritten) }

// HoldValue notes that a step gives the value to another name or expression. A later write to
// the name that it comes from does not change it any more.
func HoldValue(d *analysis.Dependency) {
	d.Held = &analysis.Holder{Written: d.Held != nil && d.Held.Written, From: d.Held}
}

// OverwriteValue notes a write to the name or field that holds the value.
func OverwriteValue(d *analysis.Dependency) {
	if d.Held == nil {
		HoldValue(d)
	}
	d.Held.Written = true
}

// OverwriteWith does the same for the new value of a name that held one: what it still has of
// the old value went through the write.
func OverwriteWith(d *analysis.Dependency) {
	for h := d.Held; h != nil; h = h.From {
		if h.Written {
			OverwriteValue(d)
			return
		}
	}
}

// SeenParts are the maps of fields that a walk through a value came to. Code can put a value into
// itself twice on each line, so a walk that enters a map again would double with each line.
type SeenParts map[uintptr]bool

// First reports that the walk comes to these fields for the first time.
func (s SeenParts) First(fields any) bool {
	at := reflect.ValueOf(fields).Pointer()
	if s[at] {
		return false
	}
	s[at] = true
	return true
}

// LogPlace is a part of the request and a field of it, as LogDataClass gets them. Without a
// key it is the whole part.
type LogPlace struct{ Container, Key string }

// LogWrites are the writes that the reader met in the code of one entry so far: the fields of the
// request, and the names that a function inside another one writes to.
type LogWrites struct {
	places map[LogPlace]bool
	inside map[string]bool
}

// LogValue is one value of the request, and the place that it comes from.
type LogValue struct {
	At     LogPlace
	Source analysis.Span
}

// Field notes a write to a field. object holds the values that the object has, and target those
// that a read of the field gives. name is the field, or "" when the code computes it. known
// says that the reader saw the object being built with this field. Field returns the sources of
// the values that the object itself holds there, for OverwriteValue.
func (w *LogWrites) Field(object, target []LogValue, name string, known bool) []analysis.Span {
	var held []analysis.Span
	for _, v := range object {
		switch {
		case v.At.Key == "":
			w.add(LogPlace{v.At.Container, name})
		case name == "" || slices.ContainsFunc(target, func(t LogValue) bool { return t.Source == v.Source && (known || t.At == v.At) }):
			held = append(held, v.Source)
		}
	}
	for _, t := range target {
		// A read that gives what the object is selects no field.
		if !slices.Contains(held, t.Source) && !slices.ContainsFunc(object, func(v LogValue) bool { return v.At == t.At }) {
			w.add(t.At)
		}
	}
	return held
}

// Part notes a write to a whole part of the request, or to one field of it.
func (w *LogWrites) Part(container, name string) { w.add(LogPlace{container, name}) }

// WriteInside notes a name that an inner function writes to. That function can run at any time,
// so each later value of the name counts as written (WrittenInside).
func (w *LogWrites) WriteInside(name string) {
	if w.inside == nil {
		w.inside = map[string]bool{}
	}
	w.inside[name] = true
}

// WrittenInside reports a name of WriteInside.
func (w *LogWrites) WrittenInside(name string) bool { return w != nil && w.inside[name] }

func (w *LogWrites) add(p LogPlace) {
	if w == nil || p.Container == "" {
		return
	}
	if w.places == nil {
		w.places = map[LogPlace]bool{}
	}
	w.places[p.lower()] = true
}

func (p LogPlace) lower() LogPlace {
	return LogPlace{strings.ToLower(p.Container), strings.ToLower(p.Key)}
}

// Between reports a write to the name or field of a logged value before the log.
func (w *LogWrites) Between(d analysis.Dependency, at LogPlace) bool {
	if d.Held != nil && d.Held.Written {
		return true
	}
	at = at.lower()
	return w != nil && (w.places[at] || w.places[LogPlace{Container: at.Container}])
}
