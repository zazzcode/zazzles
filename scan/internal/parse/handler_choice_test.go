package parse

import "testing"

func TestChooseHandler(t *testing.T) {
	f := func(name, function string) HandlerPart { return HandlerPart{Name: name, Function: function} }
	u := func(name string) HandlerPart { return HandlerPart{Name: name, Unread: true} }
	for name, tt := range map[string]struct {
		parts       []HandlerPart
		first, last int
	}{
		"nothing":                                 {nil, -1, -1},
		"no function":                             {[]HandlerPart{f("", ""), f("x", "")}, -1, -1},
		"by position":                             {[]HandlerPart{f("", ""), f("", "a"), f("", "b")}, 1, 2},
		"by position beside an unread":            {[]HandlerPart{f("", "a"), u("")}, 0, 0},
		"the name before the position":            {[]HandlerPart{f("", "a"), f("handler", "b"), f("guard", "c")}, 1, 1},
		"the position before other names":         {[]HandlerPart{f("view", "a"), f("", "b")}, 1, 1},
		"one other name":                          {[]HandlerPart{f("", ""), f("run", "a"), u("endpoint")}, 1, 1},
		"one function under two names":            {[]HandlerPart{f("run", "a"), f("doc", "a")}, 0, 0},
		"two functions under two names":           {[]HandlerPart{f("run", "a"), f("doc", "a"), f("guard", "b")}, -1, -1},
		"an unread position":                      {[]HandlerPart{u(""), f("guard", "a")}, -1, -1},
		"an unread handler":                       {[]HandlerPart{u("handler"), f("guard", "a")}, -1, -1},
		"an unread handler and a position":        {[]HandlerPart{f("", "a"), u("handler")}, -1, -1},
		"a function before a deeper one":          {[]HandlerPart{{Name: "args", Function: "b", Depth: 2}, f("run", "a")}, 1, 1},
		"only deeper ones, the least deep":        {[]HandlerPart{{Name: "args", Function: "b", Depth: 2}, {Name: "x", Function: "a", Depth: 1}}, 1, 1},
		"two at one depth":                        {[]HandlerPart{{Name: "args", Function: "b", Depth: 1}, {Name: "x", Function: "a", Depth: 1}}, -1, -1},
		"an unread part before a deeper function": {[]HandlerPart{u("callback"), {Name: "args", Function: "b", Depth: 1}}, -1, -1},
		"a deeper unread part":                    {[]HandlerPart{f("run", "a"), {Name: "args", Unread: true, Depth: 1}}, 0, 0},
		"a handler that is no function":           {[]HandlerPart{f("handler", ""), f("run", "a")}, 1, 1},
	} {
		if first, last := ChooseHandler(tt.parts, false), ChooseHandler(tt.parts, true); first != tt.first || last != tt.last {
			t.Errorf("%s: %d and %d, want %d and %d", name, first, last, tt.first, tt.last)
		}
	}
}
