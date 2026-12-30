package langjs

import "testing"

// TestDeclaredStoreNames pins the source filter separately from import
// resolution. Even a quoted word in a comment passes this first check.
func TestDeclaredStoreNames(t *testing.T) {
	for _, tt := range []struct {
		text string
		want bool
	}{
		{"", false},
		{"mongodb", false},
		{"'mongodb'", true},
		{"import x from \"mongodb\"\n", true},
		{"load(`mongodb`)", true},
		{"// text 'mongodb' here", true},
		{"'MONGODB'", false},
		{"'MongoDB'", false},
		{"'mongodb/client'", false},
		{"'@x/mongodb'", false},
		{"'mongodb-extra'", false},
		{"'mongodb\"", false},
		{"'mongodb", false},
		{"'other' or `mongodb`", true},
	} {
		if got := namesStorePackage([]byte(tt.text)); got != tt.want {
			t.Errorf("namesStorePackage(%q) = %t, want %t", tt.text, got, tt.want)
		}
	}
}

// TestDeclaredStoreKinds pins the startup set independently of its source.
func TestDeclaredStoreKinds(t *testing.T) {
	if len(storeKinds) != 1 || !storeKinds["nosql_query_candidate"] {
		t.Errorf("storeKinds = %v, want the original document kind only", storeKinds)
	}
}

// BenchmarkJSStoreNames includes all three quote styles and misses.
func BenchmarkJSStoreNames(b *testing.B) {
	sources := [][]byte{
		[]byte("import x from 'mongodb'"),
		[]byte("const name = \"mongodb/client\""),
		[]byte("const m = require(\"mongodb\")"),
		[]byte("import x from 'unrelated'"),
		[]byte("load(`mongodb`)"),
		[]byte("// unquoted mongodb"),
		[]byte("export {item} from 'mongodb'"),
		[]byte("import x from 'MongoDB'"),
	}
	b.ReportAllocs()
	i := 0
	for b.Loop() {
		namesStorePackage(sources[i&7])
		i++
	}
}
