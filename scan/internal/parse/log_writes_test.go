package parse

import (
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestLogWriteMarksEveryCopyOfAName(t *testing.T) {
	first := analysis.Dependency{Held: &analysis.Holder{}}
	HoldValue(&first)
	otherBranch, copied := first, first
	HoldValue(&copied) // raw = name
	OverwriteValue(&first)
	var none *LogWrites
	for name, tt := range map[string]struct {
		value analysis.Dependency
		want  bool
	}{"the name on another branch": {otherBranch, true}, "a copy made before": {copied, false}} {
		if got := none.Between(tt.value, LogPlace{}); got != tt.want {
			t.Errorf("%s: written = %v, want %v", name, got, tt.want)
		}
	}
	part := copied
	part.Held = &analysis.Holder{From: first.Held}
	OverwriteWith(&part) // name = part of name
	if !none.Between(part, LogPlace{}) {
		t.Error("a value that comes from the written name is not marked")
	}
}

func TestLogWritesOfFields(t *testing.T) {
	source := analysis.Span{File: "a", EndByte: 1}
	at := func(container, key string) LogValue {
		return LogValue{At: LogPlace{container, key}, Source: source}
	}
	for name, tt := range map[string]struct {
		write func(*LogWrites) int
		held  int
		open  map[LogPlace]bool
	}{
		"field of a part": {func(w *LogWrites) int {
			return len(w.Field([]LogValue{at("headers", "")}, []LogValue{at("headers", "Cookie")}, "Cookie", false))
		}, 0, map[LogPlace]bool{{"headers", "cookie"}: true, {"headers", "authorization"}: false, {"body", "cookie"}: false}},
		"computed field": {func(w *LogWrites) int { return len(w.Field([]LogValue{at("query", "")}, nil, "", false)) },
			0, map[LogPlace]bool{{"query", "token"}: true, {"body", "token"}: false}},
		"alias that reads as the part": {func(w *LogWrites) int {
			return len(w.Field([]LogValue{at("body", "")}, []LogValue{at("body", "")}, "size", false))
		}, 0, map[LogPlace]bool{{"body", "size"}: true, {"body", "token"}: false}},
		"field that an object holds": {func(w *LogWrites) int {
			return len(w.Field([]LogValue{at("body", "token")}, []LogValue{at("body", "token")}, "key", true))
		}, 1, map[LogPlace]bool{{"body", "token"}: false}},
		"computed field of a parameter": {func(w *LogWrites) int { return len(w.Field([]LogValue{at("", "")}, nil, "", false)) },
			0, map[LogPlace]bool{{"headers", "cookie"}: true}},
		"computed field of some part": {func(w *LogWrites) int {
			return len(w.Field([]LogValue{{Source: source, Within: true}}, nil, "", false))
		}, 0, map[LogPlace]bool{{"headers", "cookie"}: false}},
		"computed field of an object with the parameter": {func(w *LogWrites) int { return len(w.Field([]LogValue{at("", "")}, nil, "", true)) },
			1, map[LogPlace]bool{{"headers", "cookie"}: false}},
		"part of a parameter": {func(w *LogWrites) int { return len(w.Field([]LogValue{at("", "")}, nil, "headers", false)) },
			0, map[LogPlace]bool{{"headers", "cookie"}: true, {"body", "cookie"}: false}},
		"call on a part": {func(w *LogWrites) int { return len(w.Called([]LogValue{at("headers", "")}, nil, "", false)) },
			0, map[LogPlace]bool{{"headers", "cookie"}: true}},
		"call on the request": {func(w *LogWrites) int { return len(w.Called([]LogValue{at("", "")}, nil, "", false)) },
			0, map[LogPlace]bool{{"headers", "cookie"}: false}},
		"call on a text": {func(w *LogWrites) int { return len(w.Called([]LogValue{at("body", "token")}, nil, "", false)) },
			0, map[LogPlace]bool{{"body", "token"}: false}},
		"call on an object": {func(w *LogWrites) int { return len(w.Called([]LogValue{at("body", "token")}, nil, "", true)) },
			1, map[LogPlace]bool{{"body", "token"}: false}},
		"whole part": {func(w *LogWrites) int { w.Part("headers", ""); return 0 },
			0, map[LogPlace]bool{{"Headers", "Cookie"}: true}},
	} {
		w := &LogWrites{}
		if got := tt.write(w); got != tt.held {
			t.Errorf("%s: %d held values, want %d", name, got, tt.held)
		}
		for place, want := range tt.open {
			if got := w.Between(analysis.Dependency{Source: analysis.Evidence{Span: source}}, place); got != want {
				t.Errorf("%s, %v: written = %v, want %v", name, place, got, want)
			}
		}
	}
}

func TestUnreadFunctionsHaveALimit(t *testing.T) {
	token := LogPlace{"headers", "token"}
	list := &LogWriteList{body: analysis.Span{EndByte: 1}, writes: []LogWriteNode{{field: &logField{object: LogPlace{Container: "body"}, name: "x"}}}}
	w, collected := &LogWrites{}, 0
	for i := range maxUnreadWrites + 1 {
		if open := w.Between(analysis.Dependency{}, token); open {
			t.Fatalf("open after %d functions", i)
		}
		w.Unread(analysis.Span{EndByte: 1}, func() *LogWriteList { collected++; return list })
	}
	if !w.Between(analysis.Dependency{}, token) {
		t.Error("beyond the limit a write that was not looked at must count")
	}
	if !w.Between(analysis.Dependency{}, LogPlace{"body", "x"}) || collected != 1 {
		t.Errorf("the function was listed %d times, want once", collected)
	}
}
