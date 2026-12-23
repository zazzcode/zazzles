package publisher

import "testing"

// A repository that publishes for many packages states only its entries for the one asked for.
func TestStatedEntries(t *testing.T) {
	both := []Entry{written("composer", "symfony/a", "<1.0.0", "1.0.0"), written("composer", "symfony/b", "<2.0.0", "2.0.0")}
	saved := Saved{Packages: []Package{{Ecosystem: "php", Name: "symfony/b", Repositories: []string{"symfony/symfony"}, State: Checked}},
		Repositories: []Repository{{Name: "symfony/symfony", State: Checked, Advisories: []Advisory{{ID: "1", Entries: both}, {ID: "2", Entries: []Entry{}}}}}}
	_, stated, _ := saved.Of("php", "symfony/b")
	if len(stated) != 2 || len(stated[0].Entries) != 1 || stated[0].Entries[0] != both[1] || stated[0].State("1.5.0") != Affected {
		t.Errorf("%+v", stated)
	}
	if stated[1].Entries == nil || len(stated[1].Entries) != 0 || !stated[1].Unsettled() || len(saved.Repositories[0].Advisories[0].Entries) != 2 {
		t.Errorf("%+v", stated[1].Entries)
	}
}
