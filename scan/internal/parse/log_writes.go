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
// LogWrites.Field for a field. LogWriteList (log_write_list.go) gives it the writes in the parts
// of the code that it does not walk through. LogWrites.Between gives the answer for a record.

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
	unread unreadLogWrites
	places map[LogPlace]bool
	inside map[string]bool
	any    map[analysis.Span]bool // by the parameter, or without a place for the request of the entry
}

// LogValue is one value of the request, and the place that it comes from. Within says that it is
// some part of that place that has no name here.
type LogValue struct {
	At     LogPlace
	Source analysis.Span
	Within bool
}

// Field notes a write to a field. object holds the values that the object has, and target those
// that a read of the field gives. name is the field, or "" when it is not a fixed text: then any
// field can be meant. known says that the reader saw the object being built with this field, or
// with any field when there is no name.
// Field returns the values that the object itself holds there, for OverwriteValue.
func (w *LogWrites) Field(object, target []LogValue, name string, known bool) []LogValue {
	var held []LogValue
	for _, v := range object {
		switch {
		case v.At == LogPlace{} && name == "" && !known:
			if !v.Within {
				w.anyOf(v.Source)
			}
		case v.At == LogPlace{} && name != "": // the whole request
			w.add(LogPlace{Container: name})
		case v.At.Key == "" && v.At.Container != "":
			w.add(LogPlace{v.At.Container, name})
		case name == "" || slices.ContainsFunc(target, func(t LogValue) bool { return t.Source == v.Source && (known || t.At == v.At) }):
			held = append(held, v)
		}
	}
	for _, t := range target {
		// A read that gives what the object is selects no field.
		if !slices.ContainsFunc(held, func(v LogValue) bool { return v.Source == t.Source }) && !slices.ContainsFunc(object, func(v LogValue) bool { return v.At == t.At }) {
			w.add(t.At)
		}
	}
	return held
}

// Called notes a call on an object whose result nothing uses: such a call is there for its
// effect, so it counts as a write. name is the fixed text of its first argument, or "", and
// known is as for Field. A call on the request itself, or on a plain value such as a text,
// changes no field that is logged.
func (w *LogWrites) Called(object, target []LogValue, name string, known bool) []LogValue {
	object = slices.DeleteFunc(slices.Clone(object), func(v LogValue) bool { return !known && (v.At == LogPlace{} || v.At.Key != "") })
	return w.Field(object, target, name, known)
}

// Note is Called for a call and Field for any other write.
func (w *LogWrites) Note(called bool, object, target []LogValue, name string, known bool) []LogValue {
	if called {
		return w.Called(object, target, name, known)
	}
	return w.Field(object, target, name, known)
}

// Places notes a write to fields that no name of the code holds. It reports false when one of
// them has no known place.
func (w *LogWrites) Places(values []LogValue) bool {
	known := true
	for _, v := range values {
		w.add(v.At)
		known = known && v.At.Container != ""
	}
	return known
}

// anyOf notes a write to an unknown part of the request, or of the parameter that stands for it.
func (w *LogWrites) anyOf(source analysis.Span) {
	if w == nil {
		return
	}
	if w.any == nil {
		w.any = map[analysis.Span]bool{}
	}
	w.any[source] = true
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
	return w != nil && (w.places[at] || w.places[LogPlace{Container: at.Container}] || w.any[d.Source.Span] || w.any[analysis.Span{}])
}
