package parse

import "testing"

func TestChooseHandler(t *testing.T) {
	f, u, o := CallableRead, CallableUnread, NoCallable
	for name, tt := range map[string]struct {
		parts       []HandlerPart
		first, last int
	}{
		"nothing":                         {nil, -1, -1},
		"by position":                     {[]HandlerPart{{"", o}, {"", f}, {"", f}}, 1, 2},
		"by position beside an unread":    {[]HandlerPart{{"", f}, {"", u}}, 0, 0},
		"a name before the position":      {[]HandlerPart{{"", f}, {"Handler", f}, {"guard", f}}, 1, 1},
		"the position before other names": {[]HandlerPart{{"guard", f}, {"", f}}, 1, 1},
		"one other name":                  {[]HandlerPart{{"", o}, {"run", f}, {"name", u}}, 1, 1},
		"two other names":                 {[]HandlerPart{{"run", f}, {"guard", f}}, -1, -1},
		"an unread position":              {[]HandlerPart{{"", u}, {"guard", f}}, -1, -1},
		"an unread name":                  {[]HandlerPart{{"", f}, {"view", u}, {"guard", f}}, -1, -1},
		"a name that holds no function":   {[]HandlerPart{{"view", o}, {"run", f}}, 1, 1},
	} {
		if first, last := ChooseHandler(tt.parts, false), ChooseHandler(tt.parts, true); first != tt.first || last != tt.last {
			t.Errorf("%s: %d and %d, want %d and %d", name, first, last, tt.first, tt.last)
		}
	}
}
