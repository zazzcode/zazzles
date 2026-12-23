package parse

import "testing"

func TestHandlerRankOf(t *testing.T) {
	if name, position := HandlerRankOf("handler"), HandlerRankOf(""); name >= position {
		t.Errorf("the name handler has rank %d, not below %d of a function by position", name, position)
	}
	for _, name := range []string{"guard", "view", "endpoint", "callback", "Handler", "handler_of_errors"} {
		if position, other := HandlerRankOf(""), HandlerRankOf(name); position >= other {
			t.Errorf("a function by position has rank %d, not below %d of %q", position, other, name)
		}
	}
}
