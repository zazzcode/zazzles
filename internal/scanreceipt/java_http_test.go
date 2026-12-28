package scanreceipt

import "testing"

// A class mapping joins its method by file, digest and order. Without an input no
// later check repeats that.
func TestJavaClassDispatch(t *testing.T) {
	mapping := Site{File: "a/Shop.java", Digest: "one", Kind: "java_http_mapping", Start: 10, End: 30}
	method := Site{File: "a/Shop.java", Digest: "one", Kind: "java_method", Start: 30, End: 90}
	for _, tc := range []struct {
		name   string
		change func(*Site)
		want   bool
	}{
		{"after the mapping", func(*Site) {}, true},
		{"another file", func(s *Site) { s.File = "b/Shop.java" }, false},
		{"another digest", func(s *Site) { s.Digest = "two" }, false},
		{"before the end of the mapping", func(s *Site) { s.Start = 29 }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, def := JavaCatalog{}, method
			tc.change(&def)
			if !c.Entry("e", mapping, true) || !c.Registration("e", mapping, "java-annotation") {
				t.Fatal("the entry is not accepted")
			}
			if got := c.Dispatch("e", "java_class_handler", "resolved", "java", def); got != tc.want {
				t.Fatalf("dispatch accepted: %t, want %t", got, tc.want)
			}
		})
	}
}
