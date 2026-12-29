package analysispacks

import (
	"fmt"
	"go/token"
	"maps"
	"slices"
	"testing"
)

// TestDeclaredFactsCount holds the number of rows of each table. A change that adds or
// removes a row edits the number here, so that the growth of a table shows in review.
func TestDeclaredFactsCount(t *testing.T) {
	want := map[string]int{}
	got := map[string]int{}
	for _, table := range DeclaredTables() {
		key := fmt.Sprintf("%s/%s/%s", table.Language, table.Tag, table.Row)
		if _, twice := got[key]; twice {
			t.Errorf("%s: two tables of one language, category and row type", key)
		}
		got[key] = len(table.Names)
		family := FamilyForName(string(table.Tag))
		if family == nil {
			t.Errorf("%s: the category %q is no family of Families", key, table.Tag)
		} else if !family.supports(table.Language) {
			t.Errorf("%s: the family %q has no adapter for %s", key, table.Tag, table.Language)
		}
		if !token.IsExported(table.Row) {
			t.Errorf("%s: the row type needs a name of its own, which tells the tables of one category apart", key)
		}
		if !slices.IsSorted(table.Names) || slices.Contains(table.Names, "") {
			t.Errorf("%s: the names are not sorted, or one is empty", key)
		}
	}
	if !maps.Equal(got, want) {
		t.Errorf("rows by table\n got: %v\nwant: %v\nA change of a table edits the number in this test.", got, want)
	}
}
