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
// Two things decide whether a write is one to the logged value.
//
//   - Which object. A value that enters an object, a list or a dictionary goes through a
//     analysis.Holder that stands for this field (PutValue). Every other name of the object, a
//     parameter and a loop variable get the value from there, so a write through any of them
//     marks the same field. A value that is read from the field leaves it (TakeValue).
//   - When. The writes of a function body are listed in the order of the code (LogWriteList).
//     A function in that body can run later than it stands, so for a log in it the writes after
//     it count too (Ahead).
//
// A reader tells what a write is in its syntax (LogWriteSyntax) and what a name holds (LogNames).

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
	from := d.Held
	if d.Held = (&analysis.Holder{From: from}); from != nil {
		d.Held.Written, d.Held.In = from.Written, from.In
	}
}

// PutValue notes that the value enters a field of an object. An unknown field is "".
func PutValue(d *analysis.Dependency, field string) {
	HoldValue(d)
	d.Held.In = &analysis.Holder{Written: d.Held.Written, In: d.Held.In, Key: field}
}

// TakeValue notes that a step reads this field of the object that the value stands in. A later
// write to the field does not change the value any more. of are the values that the object had.
func TakeValue(d *analysis.Dependency, field string, of ...analysis.Dependency) {
	HoldValue(d)
	for _, v := range of {
		d.Held.Written = d.Held.Written || v.Held != nil && v.Held.Written && v.Source.Span == d.Source.Span
	}
	if in := d.Held.In; in != nil && sameField(in.Key, field) {
		d.Held.Written, d.Held.In = d.Held.Written || in.Written, in.In
	}
}

func sameField(a, b string) bool { return a == b || anyField(a) || anyField(b) }

// anyField reports a key that can be each field.
func anyField(key string) bool { return key == "" || key == logBelow }

// writtenWith marks the new value of a name or field that held one before: what it still has of
// the old value went through the write.
func writtenWith(d *analysis.Dependency) {
	for h := d.Held; h != nil; h = h.From {
		if IsWritten(h) {
			d.Held.Written = true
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
// key it is the whole part, and without a container the whole request.
type LogPlace struct{ Container, Key string }

// LogValue is one value of the request, and the place that it comes from. Within says that it is
// some part of that place that has no name here, and Made that a call made it which was not read.
type LogValue struct {
	At           LogPlace
	Source       analysis.Span
	Held         *analysis.Holder
	Within, Made bool
}

// LogObject is what a reader knows about a value: the values of the request in it, and its fields.
type LogObject interface {
	LogValues() []LogValue
	LogField(name string) LogObject // or nil
	EachLogField(seen SeenParts, do func(LogObject))
}

// LogNames returns what a name holds at this place of the code, or nil.
type LogNames func(name string) LogObject

// LogWrites are the writes that the reader met in the code of one entry so far: the fields of the
// request, and the names that a function inside another one writes to.
type LogWrites struct {
	places map[LogPlace]bool
	inside map[string]bool
	any    map[analysis.Span]bool // by the parameter, or without a place for the request of the entry
	deep   map[string]bool        // the fields that are written at any depth of the request
	work   int
	undo   []func() // set while Ahead notes writes
	ahead  bool
}

// maxLogWork is how many writes one entry looks at that its walk does not meet: those that it has
// passed, and those that stand after a function inside.
const maxLogWork = 1 << 16

// Note notes a write that the walk of the code meets. names tells what the names stand for. It
// reports whether the target held a value of the request.
func (w *LogWrites) Note(n LogWriteNode, names LogNames) bool { return w.note(n, names, true) }

func (w *LogWrites) note(n LogWriteNode, names LogNames, met bool) bool {
	held := false
	for _, p := range n.paths {
		if p.block && !met {
			continue
		}
		switch p.root {
		case "":
			w.unknown(p.keys)
			continue
		case logAnything:
			setLogKey(w, &w.any, analysis.Span{})
			continue
		}
		o := names(p.root)
		switch {
		case len(p.keys) > 0 && o != nil:
			held = w.write(o, p, n.Called, SeenParts{}, SeenParts{}) || held
		case len(p.keys) == 0:
			if n.Inside {
				setLogKey(w, &w.inside, p.root)
			}
			if o == nil {
				continue
			}
			for _, v := range o.LogValues() {
				if v.Held == nil && v.At.Container != "" { // $_SERVER = []: the name is the part
					w.place(v, []string{""})
				}
				held = w.mark(v.Held) || held
			}
		}
	}
	return held
}

// write notes a write to the field at the end of a path from an object. seen are the fields that it
// looked at, and marked those that it marked.
func (w *LogWrites) write(o LogObject, p logPath, called bool, seen, marked SeenParts) bool {
	keys, held := p.keys, false
	name := keys[len(keys)-1]
	if called {
		keys = keys[:len(keys)-1] // the last key is the first argument
	}
	// The fields that the reader knows.
	at, rest, walk := o, keys, len(keys)
	for len(rest) > 0 && rest[0] != "" {
		next := at.LogField(rest[0])
		if next == nil {
			break
		}
		at, rest = next, rest[1:]
	}
	every := func(field LogObject) { held = w.fields(field, marked) || held }
	switch {
	case len(rest) > 0 && rest[0] == logBelow:
		keys = p.keys[len(keys)-len(rest)+1:]
		return w.below(at, logPath{keys: keys, inside: p.inside || len(rest) < walk}, called, SeenParts{}, marked)
	case called && len(rest) == 0 && name != "":
		if field := at.LogField(name); field != nil {
			every(field)
		}
	case !called && len(rest) == 0:
		every(at)
	case len(rest) == 0 || rest[0] == "" && !called:
		at.EachLogField(marked, every)
	case p.within:
		at.EachLogField(seen, func(field LogObject) {
			held = w.write(field, logPath{keys: p.keys[len(keys)-len(rest):], within: true}, called, seen, marked) || held
		})
	}
	values := o.LogValues()
	held = w.through(values, p, called) || held
	if len(rest) == 0 && !called {
		return held
	}
	if len(rest) < len(keys) {
		values = at.LogValues()
	}
	for _, v := range values { // the parts of the request
		if v.Held != nil && v.Held.In != nil && (len(rest) == len(keys) && !p.inside || v.Held.In.In != nil) {
			continue // another field of the object that the value stands in
		}
		object, _ := v.At.behind(rest[:len(p.keys)-1-(len(keys)-len(rest))])
		switch {
		case v.Made && object.Key != "": // user = find(req.body.id): not what stands in the request
			held = w.mark(v.Held) || held
		case (called || p.part) && (object.Container == "" || object.Key != ""): // a text, or the request itself
		default:
			w.place(v, append(slices.Clip(rest), p.keys[len(keys):]...))
		}
	}
	return held
}

// through notes a write to a field that a value went through on its way into an object.
func (w *LogWrites) through(values []LogValue, p logPath, called bool) (held bool) {
	name := p.keys[len(p.keys)-1]
	for _, v := range values {
		at := v.Held
		if p.inside && at != nil {
			at = at.In // the field that the object stands in
		}
		in := fieldAt(at, p.keys)
		for called && name == "" && p.within && in != nil && isIndex(in.Key) {
			in = in.In
		}
		// rows.push(x) replaces no item of a list
		if in != nil && !(called && name == "" && isIndex(in.Key)) {
			held = w.mark(in) || held
		}
	}
	return held
}

// below notes a write to a path that starts behind one key or more in an object.
func (w *LogWrites) below(o LogObject, p logPath, called bool, seen, marked SeenParts) bool {
	field, values := p.keys[len(p.keys)-1], o.LogValues()
	behind := logPath{keys: append([]string{logBelow}, p.keys...), inside: p.inside}
	held := w.through(values, behind, called)
	for _, v := range values { // the path can start behind a part of the request
		switch {
		case called: // on a text, or a call on the request that names no part of it
		case v.Made:
			held = w.mark(v.Held) || held
		case v.At.Container == "" && field != "":
			setLogKey(w, &w.deep, LogPlace{"server", field}.lower().Key)
		default:
			w.place(v, behind.keys)
		}
	}
	p.inside = true
	o.EachLogField(seen, func(in LogObject) {
		held = w.write(in, p, called, SeenParts{}, marked) || held
		held = w.below(in, p, called, seen, marked) || held
	})
	return held
}

// logText reports a part of the request that holds texts, which have no fields.
func logText(container string) bool { return container == "headers" || container == "cookies" }

// isIndex reports the place of an item in a list.
func isIndex(key string) bool { return key != "" && key[0] >= '0' && key[0] <= '9' }

// fields marks the fields that the values of this one stand in, and those in it.
func (w *LogWrites) fields(o LogObject, seen SeenParts) bool {
	held := false
	for _, v := range o.LogValues() {
		if v.Held != nil && v.Held.In != nil {
			held = w.mark(v.Held.In) || held
		} else {
			held = w.mark(v.Held) || held
		}
	}
	o.EachLogField(seen, func(field LogObject) { held = w.fields(field, seen) || held })
	return held
}

// fieldAt is the field at the end of the keys, from the outermost object that a value stands in.
// A key that is not known can be any field, so nothing after it says more.
func fieldAt(h *analysis.Holder, keys []string) *analysis.Holder {
	if h == nil {
		return nil
	}
	for in := h.In; in != nil; in = in.In {
		if keys[0] == logBelow { // one key or more
			keys = keys[1:]
			continue
		}
		if !sameField(in.Key, keys[0]) {
			continue // the name can stand for an object further in
		}
		if len(keys) == 1 || keys[0] == "" {
			return in
		}
		keys = keys[1:]
	}
	return nil
}

// mark notes a write to what holds a value.
func (w *LogWrites) mark(h *analysis.Holder) bool {
	if h == nil {
		return false
	}
	if !h.Written {
		h.Written = true
		if w.ahead {
			w.undo = append(w.undo, func() { h.Written = false })
		}
	}
	return true
}

// place notes a write to the part of the request at the end of the keys from a value.
func (w *LogWrites) place(v LogValue, keys []string) {
	at, unknown := v.At.behind(keys)
	if whole, _ := v.At.behind(keys[:max(len(keys)-1, 0)]); whole.Key != "" {
		// A header is a text, which has no fields. In $_SERVER a part of it can be set by its place.
		field := keys[len(keys)-1]
		if logText(whole.Container) || logText(whole.lower().Container) && field != "" && !isIndex(field) {
			return
		}
	}
	switch {
	case at.Container != "":
		setLogKey(w, &w.places, at.lower())
	case unknown && !v.Within:
		setLogKey(w, &w.any, v.Source)
	}
}

// Field is the place of a field of this one.
func (p LogPlace) Field(name string) LogPlace {
	at, _ := p.behind([]string{name})
	return at
}

// behind follows keys from a part of the request. The name of a part of a request decides, also behind
// other names: in req.upstream.headers.authorization the header is meant.
func (p LogPlace) behind(keys []string) (at LogPlace, unknown bool) {
	for _, key := range keys {
		switch {
		case key == logBelow && logText(p.Container) && p.Key == "":
			p.Key = key // it is one key or more, so the next one stands in a text
		case anyField(key):
			return p, true
		case p.Container == "" || p.Key == "" && logPart(key) != "" && logPart(p.Container) == "":
			if p.Container = key; logPart(key) != "" {
				p.Container = logPart(key)
			}
		case p.Key == "":
			p.Key = key
		}
	}
	return p, false
}

// unknown notes a write through a name that can stand for any object: when a part of a request is
// named in the path, that part is meant.
func (w *LogWrites) unknown(keys []string) {
	for i := len(keys) - 1; i >= 0; i-- {
		if class, _, _ := LogDataClass(nil, keys[i], ""); class == "container" {
			w.place(LogValue{At: LogPlace{Container: keys[i]}}, keys[i+1:])
			return
		}
	}
}

// logPart is the part of a request that a name stands for by itself, or "".
func logPart(name string) string { return logParts[strings.ToLower(name)] }

// logParts are the names of the parts, and what LogDataClass calls them.
var logParts = map[string]string{"body": "body", "query": "query", "headers": "headers", "cookies": "cookies", "params": "params", "payload": "payload", "args": "query", "get": "query", "_params": "query", "form": "body",
	"json": "body", "data": "body", "values": "body", "post": "body", "cookie": "cookies", "meta": "headers"}

func setLogKey[K comparable](w *LogWrites, in *map[K]bool, key K) {
	if *in == nil {
		*in = map[K]bool{}
	}
	if m := *in; !m[key] {
		m[key] = true
		if w.ahead {
			w.undo = append(w.undo, func() { delete(m, key) })
		}
	}
}

// lower gives one place that has several names the same name.
func (p LogPlace) lower() LogPlace {
	p = LogPlace{strings.ToLower(p.Container), strings.ToLower(p.Key)}
	if header, ok := strings.CutPrefix(p.Key, "http_"); ok && p.Container == "server" {
		return LogPlace{"headers", strings.ReplaceAll(header, "_", "-")}
	}
	if p.Container == "request" {
		p.Container = "body"
	}
	return p
}

// Replaced marks the new value of the target of a write. held says that the target held a value
// before. A function inside that writes to the name can run at any time, so then each new value
// counts as written.
func (w *LogWrites) Replaced(n LogWriteNode, held bool, d *analysis.Dependency) {
	if held {
		writtenWith(d)
	}
	if d.Held != nil && len(n.paths) > 0 && len(n.paths[0].keys) == 0 && w.inside[n.paths[0].root] {
		d.Held.Written = true
	}
}

// Ahead notes the writes that stand after a function inside, for the time in which its body is
// read: the function can run after them. The caller takes them back with what Ahead returns. end is
// where the function ends.
func (w *LogWrites) Ahead(l *LogWriteList, end uint, names LogNames) (back func()) {
	if w == nil || l == nil || w.ahead {
		return func() {}
	}
	w.ahead = true
	for _, n := range l.writes {
		if n.end <= end {
			continue
		}
		n.Inside = false
		w.look(n, names)
	}
	undo := w.undo
	w.undo, w.ahead = nil, false
	return func() {
		for _, back := range undo {
			back()
		}
	}
}

// look notes a write that the walk does not meet itself. Above the limit the entry looks at no more,
// and each value counts as written (Between).
func (w *LogWrites) look(n LogWriteNode, names LogNames) {
	if w.work = min(w.work+1, maxLogWork+1); w.work <= maxLogWork {
		w.note(n, names, false)
	}
}

// Around notes the writes of the code around a function that is read on its own.
func (w *LogWrites) Around(l *LogWriteList, fn analysis.Span, names LogNames) {
	for _, n := range l.writes {
		if n.from < uint(fn.StartByte) || n.from >= uint(fn.EndByte) {
			w.note(n, names, false)
		}
	}
}

// IsWritten reports a write to what holds a value, or to a field that the value stands in.
func IsWritten(h *analysis.Holder) bool {
	if h == nil || h.Written {
		return h != nil
	}
	for h = h.In; h != nil; h = h.In {
		if h.Written {
			return true
		}
	}
	return false
}

// Between reports a write to the name or field of a logged value before the log.
func (w *LogWrites) Between(d analysis.Dependency, at LogPlace) bool {
	if IsWritten(d.Held) || w != nil && w.work > maxLogWork {
		return true
	}
	at = at.lower()
	if w != nil && len(w.deep) > 0 && (!logText(at.Container) || w.deep[at.Key]) {
		return true // a field in another part can hold the value
	}
	return w != nil && (w.places[at] || w.places[LogPlace{Container: at.Container}] || w.any[d.Source.Span] || w.any[analysis.Span{}])
}
