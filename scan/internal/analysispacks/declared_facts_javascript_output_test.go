package analysispacks

import (
	"slices"
	"testing"
)

// TestNodeOutputLibrariesAreTheCatalog holds the table of the output libraries to its one
// source: each recognized row of the protection-form catalog that names a library is a row of
// the table with the same methods and the same mode, and the table has one other row, the
// package that makes markup and protects nothing. TestDeclaredFactsCount holds the number.
func TestNodeOutputLibrariesAreTheCatalog(t *testing.T) {
	catalog := map[string]ProtectionForm{}
	for _, p := range ProtectionForms() {
		if p.Basis == ProtectionRecognized && p.Library != "" {
			if _, twice := catalog[p.Library]; twice {
				t.Errorf("%s: two rows of the catalog name this library", p.Library)
			}
			catalog[p.Library] = p
		}
	}
	for library, p := range catalog {
		row, ok := NodeOutputLibraries.Get(library)
		if !ok || !slices.Equal(row.Methods, p.Methods) || row.Itself != (len(p.Methods) == 0) || row.Mode != p.RecognizerMode() || row.Mode == "" {
			t.Errorf("%s: row %+v, found %v; the catalog has the methods %q and the mode %q", library, row, ok, p.Methods, p.RecognizerMode())
		}
	}
	var other []string
	for _, name := range NodeOutputLibraries.Names() {
		if _, ok := catalog[name]; !ok {
			other = append(other, name)
		}
	}
	if !slices.Equal(other, []string{NodeMarked}) {
		t.Errorf("rows that are no library of the catalog: %q, want only %q", other, NodeMarked)
	}
	// No mode of the catalog is the mode of the package that protects nothing.
	converter, _ := NodeOutputLibraries.Get(NodeMarked)
	for library, p := range catalog {
		if p.RecognizerMode() == converter.Mode {
			t.Errorf("%s has the mode %q of %s, which protects nothing", library, converter.Mode, NodeMarked)
		}
	}
}

// TestNodeOutputPackageNames holds the two names that the reader asks a version for to
// their rows, and says what a row of an engine of Express and of a class of markup must have.
func TestNodeOutputPackageNames(t *testing.T) {
	if row, ok := NodeOutputLibraries.Get(NodeMarked); !ok || row.Mode != "markdown" {
		t.Errorf("%s: row %+v, found %v", NodeMarked, row, ok)
	}
	if row, ok := NodeOutputLibraries.Get(NodeSanitizeHTML); !ok || row.Mode != "sanitize_html" {
		t.Errorf("%s: row %+v, found %v", NodeSanitizeHTML, row, ok)
	}
	for _, name := range NodeViewEngines.Names() {
		if row, _ := NodeViewEngines.Get(name); row.Extension == "" || row.Itself == (len(row.Methods) > 0) {
			t.Errorf("%s: row %+v has no extension, or both a member and the binding itself, or neither", name, row)
		}
	}
	for _, name := range NodeUnescapedMarkups.Names() {
		if row, _ := NodeUnescapedMarkups.Get(name); len(row.Class) == 0 {
			t.Errorf("%s: no class", name)
		}
	}
}

// TestNodeOutputLookupAllocatesNothing fails when a lookup of one of the five tables
// allocates: the reader asks for every call on a path to a page.
func TestNodeOutputLookupAllocatesNothing(t *testing.T) {
	names := []string{"sanitize-html", "marked", "handlebars", "ejs", "lodash.template", "express", ""}
	found := 0
	allocations := testing.AllocsPerRun(1000, func() {
		for _, name := range names {
			if _, ok := NodeOutputLibraries.Get(name); ok {
				found++
			}
			if _, ok := NodeUnescapedMarkups.Get(name); ok {
				found++
			}
			if _, ok := NodePageCompilers.Get(name); ok {
				found++
			}
			if _, ok := NodeViewEngines.Get(name); ok {
				found++
			}
			if _, ok := NodeTemplateEngines.Get(name); ok {
				found++
			}
		}
	})
	if allocations != 0 {
		t.Errorf("a lookup allocates %v times, want 0", allocations)
	}
	if found == 0 {
		t.Error("no name was found")
	}
}

// BenchmarkNodeOutputLookup measures the lookup that the reader makes for two calls of an
// import on a path to a page: one of a package that protects and one of a package that is no
// row. BenchmarkNodeOutputReaderLookup is the same as the reader had it before: one
// comparison with a name, then one read of a plain map of the rows of the catalog.
func BenchmarkNodeOutputLookup(b *testing.B) {
	found := 0
	b.ReportAllocs()
	for b.Loop() {
		found += nodeOutputLookup("isomorphic-dompurify") + nodeOutputLookup("express")
	}
	if found == 0 {
		b.Fatal("no name was found")
	}
}

//go:noinline
func nodeOutputLookup(module string) int {
	if row, ok := NodeOutputLibraries.Get(module); ok {
		return len(row.Mode)
	}
	return 0
}

func BenchmarkNodeOutputReaderLookup(b *testing.B) {
	plain := map[string]ProtectionForm{}
	for _, p := range ProtectionForms() {
		if p.Basis == ProtectionRecognized && p.Library != "" {
			plain[p.Library] = p
		}
	}
	lookup := func(module string) int {
		if module == NodeMarked {
			return 2
		}
		if row, ok := plain[module]; ok {
			return len(row.RecognizerMode())
		}
		return 0
	}
	found := 0
	b.ReportAllocs()
	for b.Loop() {
		found += lookup("isomorphic-dompurify") + lookup("express")
	}
	if found == 0 {
		b.Fatal("no name was found")
	}
}
