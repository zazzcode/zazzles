package langpy

import (
	"fmt"
	"testing"
)

// TestReboundKeptWay holds that one question answers all places on a long way, with an open name at
// its end and without one. So the names of the way do not each start the walk again. The imports
// of two files that go in a circle end the walk too.
func TestReboundKeptWay(t *testing.T) {
	const names = 200
	for _, open := range []bool{false, true} {
		text := "from b import x\ndef own(v):\n    return v\na0 = own(1)\n"
		for i := 1; i < names; i++ {
			text += fmt.Sprintf("a%d = a%d\n", i, i-1)
		}
		if open {
			text += "own, o = str, 1\n"
		}
		s, err := newPythonSet(pythonFixture(t, map[string]string{"a.py": text, "b.py": "from a import x as y\nx = y\n"}))
		if err != nil {
			t.Fatal(err)
		}
		defer s.close()
		m := s.modules["a.py"]
		if got := s.openAt(m, m.tree.RootNode(), fmt.Sprintf("a%d", names-1)); got != open {
			t.Errorf("open %t: got %t", open, got)
		}
		for i := range names {
			at := openPlace{pythonPlace{m, fmt.Sprintf("a%d", i)}, anyScope}
			if got, known := s.leads[at]; got != open || !known {
				t.Fatalf("open %t: %s is %t, known %t", open, at.name, got, known)
			}
		}
		if s.openAt(m, m.tree.RootNode(), "x") {
			t.Errorf("the circle of imports is open")
		}
	}
}
