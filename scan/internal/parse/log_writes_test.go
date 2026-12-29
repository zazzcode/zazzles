package parse

import (
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// logTestObject is an object with these values of the request and these fields.
type logTestObject struct {
	values []LogValue
	fields map[string]logTestObject
}

func (o logTestObject) LogValues() []LogValue { return o.values }
func (o logTestObject) LogField(name string) LogObject {
	if f, ok := o.fields[name]; ok {
		return f
	}
	return nil
}
func (o logTestObject) EachLogField(seen SeenParts, do func(LogObject)) {
	if len(o.fields) > 0 && seen.First(o.fields) {
		for _, f := range o.fields {
			do(f)
		}
	}
}

func logTestWrite(called bool, root string, keys ...string) LogWriteNode {
	return LogWriteNode{Called: called, paths: []logPath{{root: root, keys: keys}}}
}

func TestLogWriteToAName(t *testing.T) {
	value := analysis.Dependency{Held: &analysis.Holder{}}
	HoldValue(&value)
	otherBranch, copied := value, value
	HoldValue(&copied) // raw = name
	w := &LogWrites{}
	names := func(string) LogObject { return logTestObject{values: []LogValue{{Held: value.Held}}} }
	if !w.Note(logTestWrite(false, "name"), names) {
		t.Error("the name held a value")
	}
	part := copied
	HoldValue(&part)
	w.Replaced(LogWriteTo("name"), true, &part) // name = part of name
	for name, tt := range map[string]struct {
		value analysis.Dependency
		want  bool
	}{"the name on another branch": {otherBranch, true}, "a copy made before": {copied, false}, "a part of the old value": {part, true}} {
		if got := w.Between(tt.value, LogPlace{}); got != tt.want {
			t.Errorf("%s: written = %v, want %v", name, got, tt.want)
		}
	}
}

func TestLogWriteToAFieldOfAnObject(t *testing.T) {
	for name, tt := range map[string]struct {
		write                 LogWriteNode
		object, copied, other bool
	}{
		"the field":            {logTestWrite(false, "o", "token"), true, false, false},
		"another field":        {logTestWrite(false, "o", "size"), false, false, false},
		"any field":            {logTestWrite(false, "o", ""), true, false, false},
		"a call for the field": {logTestWrite(true, "o", "token"), true, false, false},
		"a call for another":   {logTestWrite(true, "o", "size"), false, false, false},
		"the new object":       {logTestWrite(false, "p", "token"), false, false, true},
	} {
		source := analysis.Dependency{Held: &analysis.Holder{}}
		object := source
		PutValue(&object, "token") // o = { token: source }
		copied := object
		TakeValue(&copied, "token") // copied = o.token
		other := copied
		PutValue(&other, "token") // p = { token: copied }
		names := func(root string) LogObject {
			return logTestObject{values: []LogValue{{Held: map[string]analysis.Dependency{"o": object, "p": other}[root].Held}}}
		}
		alias := object
		HoldValue(&alias)
		w := &LogWrites{}
		w.Note(tt.write, names)
		for what, c := range map[string]struct {
			value analysis.Dependency
			want  bool
		}{"the object": {object, tt.object}, "a second name": {alias, tt.object}, "the value read before": {copied, tt.copied}, "the new object": {other, tt.other}, "the source": {source, false}} {
			if got := w.Between(c.value, LogPlace{}); got != c.want {
				t.Errorf("%s, %s: written = %v, want %v", name, what, got, c.want)
			}
		}
	}
}

func TestLogWriteToAPartOfTheRequest(t *testing.T) {
	source := analysis.Span{File: "a", EndByte: 1}
	at := func(container, key string) logTestObject {
		return logTestObject{values: []LogValue{{At: LogPlace{container, key}, Source: source}}}
	}
	inObject := &analysis.Holder{In: &analysis.Holder{Key: "token"}}
	objects := map[string]logTestObject{"req": at("", ""), "headers": at("headers", ""), "token": at("body", "token"), "header": at("headers", "Cookie"),
		"user": {values: []LogValue{{At: LogPlace{"body", "token"}, Source: source, Held: &analysis.Holder{}, Made: true}}},
		"some": {values: []LogValue{{Source: source, Within: true}}}, "o": {values: []LogValue{{At: LogPlace{"headers", "Cookie"}, Held: inObject}}},
		"ctx": {fields: map[string]logTestObject{"req": at("", "")}}}
	cookie, token, size := LogPlace{"headers", "cookie"}, LogPlace{"body", "token"}, LogPlace{"body", "size"}
	for name, tt := range map[string]struct {
		write LogWriteNode
		open  []LogPlace
	}{
		"field of a part":                {logTestWrite(false, "headers", "Cookie"), []LogPlace{cookie}},
		"computed field":                 {logTestWrite(false, "headers", ""), []LogPlace{cookie}},
		"field behind the request":       {logTestWrite(false, "req", "body", "size"), []LogPlace{size}},
		"whole part":                     {logTestWrite(false, "req", "body"), []LogPlace{token, size}},
		"part behind another name":       {logTestWrite(false, "req", "upstream", "headers", "Cookie"), []LogPlace{cookie}},
		"request in an object":           {logTestWrite(false, "ctx", "req", "headers", "Cookie"), []LogPlace{cookie}},
		"field of a value":               {logTestWrite(false, "token", "x"), []LogPlace{token}},
		"field of what a call made":      {logTestWrite(false, "user", "x"), nil},
		"field of a header":              {logTestWrite(false, "header", "x"), nil},
		"computed part of the request":   {logTestWrite(false, "req", ""), []LogPlace{cookie, token, size}},
		"computed field of some part":    {logTestWrite(false, "some", ""), nil},
		"other field of an object":       {logTestWrite(false, "o", "size"), nil},
		"call on a part":                 {logTestWrite(true, "headers", ""), []LogPlace{cookie}},
		"call for another field":         {logTestWrite(true, "headers", "Host"), nil},
		"call on the request":            {logTestWrite(true, "req", ""), nil},
		"call on a text":                 {logTestWrite(true, "token", ""), nil},
		"name that is not known":         {logTestWrite(false, "", "ctx", "headers", "Cookie"), []LogPlace{cookie}},
		"name that says nothing":         {logTestWrite(false, "", "row", "Cookie"), nil},
		"more than the reader looked at": {logTestWrite(false, logAnything), []LogPlace{cookie, token, size}},
	} {
		w := &LogWrites{}
		w.Note(tt.write, func(name string) LogObject {
			if o, ok := objects[name]; ok {
				return o
			}
			return nil
		})
		open := map[LogPlace]bool{}
		for _, p := range tt.open {
			open[p] = true
		}
		for _, p := range []LogPlace{cookie, token, size} {
			if got := w.Between(analysis.Dependency{Source: analysis.Evidence{Span: source}}, p); got != open[p] {
				t.Errorf("%s, %v: written = %v, want %v", name, p, got, open[p])
			}
		}
	}
}

// The writes after a function count while it is read, and not for the code after it.
func TestLogWritesAheadAreTakenBack(t *testing.T) {
	value := analysis.Dependency{Held: &analysis.Holder{}}
	list := &LogWriteList{body: analysis.Span{EndByte: 90}, writes: []LogWriteNode{
		{end: 10, paths: []logPath{{root: "body", keys: []string{"size"}}}}, {end: 40, paths: []logPath{{root: "name"}}}, {end: 50, paths: []logPath{{root: "body", keys: []string{"token"}}}}}}
	names := func(name string) LogObject {
		if name == "name" {
			return logTestObject{values: []LogValue{{Held: value.Held}}}
		}
		return logTestObject{values: []LogValue{{At: LogPlace{Container: "body"}}}}
	}
	w := &LogWrites{}
	written := func() [3]bool {
		return [3]bool{w.Between(value, LogPlace{}), w.Between(analysis.Dependency{}, LogPlace{"body", "token"}), w.Between(analysis.Dependency{}, LogPlace{"body", "size"})}
	}
	back := w.Ahead(list, 30, names)
	if got := written(); got != [3]bool{true, true, false} {
		t.Errorf("while the function is read: %v", got)
	}
	if back(); written() != [3]bool{} {
		t.Errorf("after it: %v", written())
	}
	w.Passed(list, "", 45, names)
	if got := written(); got != [3]bool{true, false, true} {
		t.Errorf("when the walk has passed: %v", got)
	}
}
