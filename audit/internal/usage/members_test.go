package usage_test

import (
	"slices"
	"testing"

	. "github.com/zazzcode/zazzles/audit/internal/usage"
)

func memberTree() map[string]string {
	return map[string]string{
		"app/a.js": "require('zz-dep');\n", "app/b.js": "require('zz-dep');\n",
		"member/x.js": "require('zz-dep');\n", "member/y.js": "require('zz-dep');\n",
		"member/z.js": "require('zz-dep');\n", "zz.js": "require('zz-dep');\n",
	}
}

// A dependency two manifests declare keeps one project-wide count and status; each declaring
// manifest gets samples that list its own side first, in path order inside each group.
func TestUsageSamplesListTheDeclaringMemberFirst(t *testing.T) {
	dep := Dependency{Name: "zz-dep", BinsKnown: true, Members: []string{".", "member"}}
	res := Scan(tree(memberTree()), Request{Root: ".", Dependencies: []Dependency{dep}})
	got := res.Dependencies["zz-dep"]
	code := got.Surfaces[SurfaceCode]
	if got.Status != StatusReferenced || code.Count != 6 || !slices.Equal(code.Where, []string{"app/a.js:1", "app/b.js:1", "member/x.js:1"}) {
		t.Fatalf("project-wide record changed: %+v", got)
	}
	if want := []string{"member/x.js:1", "member/y.js:1", "member/z.js:1"}; !slices.Equal(got.Members["member"][SurfaceCode], want) {
		t.Fatalf("nested member samples %v, want %v", got.Members["member"][SurfaceCode], want)
	}
	// The root declaration lists what lies outside the nested declaring directory first.
	if want := []string{"app/a.js:1", "app/b.js:1", "zz.js:1"}; !slices.Equal(got.Members["."][SurfaceCode], want) {
		t.Fatalf("root samples %v, want %v", got.Members["."][SurfaceCode], want)
	}
}

// A root declaration whose project-wide samples would come from the nested member's files lists
// the files outside it first.
func TestUsageRootSamplesSkipTheNestedDeclaringDirectory(t *testing.T) {
	files := map[string]string{"a/x.js": "require('zz-dep');\n", "a/y.js": "require('zz-dep');\n", "z.js": "require('zz-dep');\n", "zz/q.js": "require('zz-dep');\n"}
	dep := Dependency{Name: "zz-dep", BinsKnown: true, Members: []string{".", "a"}}
	res := Scan(tree(files), Request{Root: ".", Dependencies: []Dependency{dep}})
	got := res.Dependencies["zz-dep"]
	if want := []string{"z.js:1", "zz/q.js:1", "a/x.js:1"}; !slices.Equal(got.Members["."][SurfaceCode], want) {
		t.Fatalf("root samples %v, want %v", got.Members["."][SurfaceCode], want)
	}
	if want := []string{"a/x.js:1", "a/y.js:1", "z.js:1"}; !slices.Equal(got.Surfaces[SurfaceCode].Where, want) {
		t.Fatalf("project samples %v", got.Surfaces[SurfaceCode].Where)
	}
}

// A dependency declared only at the root has no member samples.
func TestUsageRootOnlyDeclarationKeepsTheProjectOrder(t *testing.T) {
	dep := Dependency{Name: "zz-dep", BinsKnown: true, Members: []string{"."}}
	res := Scan(tree(memberTree()), Request{Root: ".", Dependencies: []Dependency{dep}})
	if got := res.Dependencies["zz-dep"]; got.Members != nil {
		t.Fatalf("members: %+v", got.Members)
	}
}
