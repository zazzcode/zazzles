package parse

import (
	"testing"
)

// TestEntryRoutesApart: two entries are apart only when both routes say so.
func TestEntryRoutesApart(t *testing.T) {
	for _, tt := range []struct {
		a, b  EntryRoute
		apart bool
	}{
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{Method: "GET", Path: "/b"}, true},
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{Method: "POST", Path: "/a"}, true},
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{Method: "POST", Path: "*"}, true},
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{Method: "GET", Path: "/a"}, false},
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{Method: "GET", Path: "A/"}, false},
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{Method: "ALL", Path: "/a"}, false},
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{Method: "", Path: "/b"}, true},
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{}, false},
		{EntryRoute{}, EntryRoute{}, false},
		{EntryRoute{"GET", "/a", "r"}, EntryRoute{"GET", "/b", "r"}, true},
		{EntryRoute{"GET", "/a", "r"}, EntryRoute{"GET", "/b", "q"}, false},
		{EntryRoute{"GET", "/a", "r"}, EntryRoute{"GET", "/b", ""}, false},
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{Method: "GET", Path: "/:b"}, false},
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{Method: "GET", Path: "/{b}"}, false},
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{Method: "GET", Path: "/<b>"}, false},
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{Method: "GET", Path: "/(a|b)"}, false},
		// A parameter takes any one segment.
		{EntryRoute{Method: "GET", Path: "/items/<id>"}, EntryRoute{Method: "GET", Path: "/section7"}, true},
		{EntryRoute{Method: "GET", Path: "/items/<id>"}, EntryRoute{Method: "GET", Path: "/section/7"}, true},
		{EntryRoute{Method: "GET", Path: "/items/<int:id>"}, EntryRoute{Method: "GET", Path: "/items/new"}, false},
		{EntryRoute{Method: "GET", Path: "/items/:id"}, EntryRoute{Method: "GET", Path: "/users/:id"}, true},
		{EntryRoute{Method: "GET", Path: "/<a>/<b>"}, EntryRoute{Method: "GET", Path: "/x/y"}, false},
		{EntryRoute{Method: "GET", Path: "/{a}/x"}, EntryRoute{Method: "GET", Path: "/y/{b}"}, false},
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{Method: "GET", Path: "/a/<b>"}, true},
		{EntryRoute{Method: "GET", Path: "/"}, EntryRoute{Method: "GET", Path: "/a/b"}, true},
		{EntryRoute{"GET", "/items/<id>", "r"}, EntryRoute{"GET", "/section7", ""}, false},
		// What can take more than a segment, or none, can take any path.
		{EntryRoute{Method: "GET", Path: "/items/new"}, EntryRoute{Method: "GET", Path: "/<path:rest>"}, false},
		{EntryRoute{Method: "GET", Path: "/items/new"}, EntryRoute{Method: "GET", Path: "/{rest:path}"}, false},
		{EntryRoute{Method: "GET", Path: "/items/new"}, EntryRoute{Method: "GET", Path: "/<own:rest>"}, false},
		{EntryRoute{Method: "GET", Path: "/items/new"}, EntryRoute{Method: "GET", Path: "*"}, false},
		{EntryRoute{Method: "GET", Path: "/items"}, EntryRoute{Method: "GET", Path: "/items/:id?"}, false},
		{EntryRoute{Method: "GET", Path: "/items/new"}, EntryRoute{Method: "GET", Path: "/:rest(.*)"}, false},
		{EntryRoute{Method: "GET", Path: "/a"}, EntryRoute{Method: "GET", Path: "/%61"}, false},
	} {
		if tt.a.apart(tt.b) != tt.apart || tt.b.apart(tt.a) != tt.apart {
			t.Errorf("%+v and %+v: apart is not %v", tt.a, tt.b, tt.apart)
		}
	}
}
