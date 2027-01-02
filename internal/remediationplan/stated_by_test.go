package remediationplan

import (
	"encoding/json"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// statedSupport is the support of a made-up runtime, with what states its version of today.
func statedSupport(by StatedBy) Support {
	return Support{Name: "engine", Today: &SupportLine{Line: "11.x", Status: StatusSupported}, DeclaredIn: []string{}, StatedBy: &by}
}

// What states the version of a runtime is kept as it is, and a value that no run can give is refused, also in a
// saved record.
func TestStatedByOfARuntime(t *testing.T) {
	p, sound := forkOfFive(t)
	end := "2027-10"
	waiting := func(months int) Support {
		return Support{Name: "engine", Today: &SupportLine{Line: "11.x", Status: StatusEnding, End: &end}, DeclaredIn: []string{}, UpgradeMonths: months}
	}
	eleven := slices.Repeat([]InFile{{File: "a", Text: "1"}}, MaxOthers+1)
	for name, tc := range map[string]struct {
		support Support
		look    string
	}{
		"a version and its file":           {statedSupport(StatedBy{Version: "11.0.4", File: "app/wanted.json", Others: []InFile{}}), ""},
		"a file with an ordinary name":     {statedSupport(StatedBy{File: ".ci/..a folder/é (1).yml", Others: []InFile{}}), ""},
		"others, one of them measured":     {statedSupport(StatedBy{File: "a", Others: []InFile{{"b/c", "12"}, {"", "13.1"}, {"d", ""}}}), ""},
		"a measured release":               {statedSupport(StatedBy{Version: "11.0.4", Others: []InFile{}}), ""},
		"ten others and more":              {statedSupport(StatedBy{File: "a", Others: eleven[1:], OthersMore: 3}), ""},
		"files without a version line":     {Support{Name: "engine", DeclaredIn: []string{}, NotUsable: []InFile{{"Dockerfile", "engine:latest"}}}, ""},
		"no list of others":                {statedSupport(StatedBy{File: "a"}), "/support/0/stated_by/others is no list"},
		"eleven others":                    {statedSupport(StatedBy{File: "a", Others: eleven}), "stated_by of engine has 11 others, above 10"},
		"fewer than none":                  {statedSupport(StatedBy{File: "a", Others: eleven[1:], OthersMore: -1}), "stated_by.others_more of engine is -1"},
		"a file of the computer":           {statedSupport(StatedBy{File: "/etc/engine", Others: []InFile{}}), `engine names the file "/etc/engine"`},
		"a file outside the project":       {statedSupport(StatedBy{File: "app/../../engine", Others: []InFile{}}), `engine names the file "app/../../engine"`},
		"a file of another system":         {statedSupport(StatedBy{File: `C:\engine`, Others: []InFile{}}), `engine names the file "C:\\engine"`},
		"a folder":                         {statedSupport(StatedBy{File: ".", Others: []InFile{}}), `engine names the file "."`},
		"another file outside the project": {statedSupport(StatedBy{File: "a", Others: []InFile{{"b", "1"}, {"../c", "1"}}}), `engine names the file "../c"`},
		"an unusable name outside the project": {Support{Name: "engine", DeclaredIn: []string{}, NotUsable: []InFile{{"../Dockerfile", "engine:latest"}}},
			`engine names the file "../Dockerfile"`},
		"an unusable name without a file": {Support{Name: "engine", DeclaredIn: []string{}, NotUsable: []InFile{{"", "latest"}}}, `engine names the file ""`},
		"no line of today": {Support{Name: "engine", DeclaredIn: []string{}, StatedBy: &StatedBy{File: "a", Others: []InFile{}}},
			"engine has stated_by and no line of today"},
		"an upgrade later":                               {waiting(6), ""},
		"an upgrade a month before":                      {waiting(1), ""},
		"fewer months than none":                         {waiting(-1), "upgrade_months of engine is -1"},
		"a lower bound, and a file that says too little": {Support{Name: "engine", Today: &SupportLine{Line: "11.x", Status: StatusEOL}, DeclaredIn: []string{}, LowerBound: true, NotUsable: []InFile{{"a", "b"}}}, ""},
		"a lower bound without a line of today":          {Support{Name: "engine", DeclaredIn: []string{}, LowerBound: true}, "engine has lower_bound and no line of today"},
		"version files that differ":                      {Support{Name: "engine", DeclaredIn: []string{}, VersionFiles: []InFile{{"a", "11"}, {"b", "12"}}}, ""},
		"one version file":                               {Support{Name: "engine", DeclaredIn: []string{}, VersionFiles: []InFile{{"a", "11"}}}, "engine has one version file"},
		"a version file outside the project":             {Support{Name: "engine", DeclaredIn: []string{}, VersionFiles: []InFile{{"a", "11"}, {"/b", "12"}}}, `engine names the file "/b"`},
		"version files that differ, and a line of today": {Support{Name: "engine", Today: &SupportLine{Line: "11.x", Status: StatusSupported}, DeclaredIn: []string{}, VersionFiles: []InFile{{"a", "11"}, {"b", "12"}}},
			"engine has version_files and a line of today"},
		"a line of today, and nothing usable": {Support{Name: "engine", Today: &SupportLine{Line: "11.x", Status: StatusSupported}, DeclaredIn: []string{}, NotUsable: []InFile{{"a", "b"}}},
			"engine has not_usable and a line of today"},
	} {
		t.Run(name, func(t *testing.T) {
			b := clone(t, sound)
			b.Support = []Support{tc.support}
			got := p.WithBeside(b)
			if tc.look == "" {
				if got.Beside == nil || !reflect.DeepEqual(got.Beside.Support, b.Support) {
					t.Fatalf("it is refused or changed: %+v", got.Open)
				}
			} else if got.Beside != nil || !strings.Contains(got.Open[len(got.Open)-1].Look, tc.look) {
				t.Errorf("it says %+v, want %q", got.Open, tc.look)
			}
			data, err := json.Marshal(b)
			if err != nil {
				t.Fatal(err)
			}
			var read Beside
			if err := json.Unmarshal(data, &read); (err == nil) != (tc.look == "") {
				t.Errorf("a saved one is read with %v", err)
			}
		})
	}
	// An empty list is left out, so a saved one is no record of Audit.
	b := clone(t, sound)
	b.Support = []Support{{Name: "engine", DeclaredIn: []string{}, NotUsable: []InFile{{"a", "b"}}}}
	empty := strings.Replace(inJSON(t, b), `"not_usable":[{"file":"a","text":"b"}]`, `"not_usable":[]`, 1)
	if err := json.Unmarshal([]byte(empty), &Beside{}); err == nil || !strings.Contains(empty, `"not_usable":[]`) {
		t.Error("an empty list is read")
	}
}
