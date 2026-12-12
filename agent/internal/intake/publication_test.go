package intake

import (
	"encoding/json"
	"slices"
	"testing"
)

func TestStrategyPublication(t *testing.T) {
	report := projectReport{
		Maintenance: json.RawMessage(`{
			"as_of":"2024-03-01",
			"packages":[
				{"name":"recent","version":"1.0.0","release_age_days":900,"stale_locked_version":true,"last_published":"2024-02-29T23:30:00-02:00","last_published_version":"2.0.0-rc.1"},
				{"name":"year","version":"1.0.0","last_published":"2023-03-02T01:00:00-06:00","deprecated":"Upgrade to 2"},
				{"name":"short","version":"1.0.0","last_published":"2023-03-02T23:30:00-01:00"},
				{"name":"unknown","version":"1.0.0","release_age_days":999,"no_recent_release":true},
				{"name":"future","version":"1.0.0","last_published":"2024-03-01T23:30:00-02:00"}
			]
		}`),
		Libraries: []json.RawMessage{
			json.RawMessage(`{"name":"year","version":"1.0.0","abandoned":{"replacement":"successor"}}`),
			json.RawMessage(`{"name":"no-maintenance","version":"3.0.0","abandoned":{}}`),
		},
	}
	strategy := report.strategy("npm:.", nil, nil)
	names := make([]string, 0, len(strategy.Publication))
	byName := map[string]Publication{}
	for _, row := range strategy.Publication {
		names = append(names, row.Name)
		byName[row.Name] = row
	}
	if !slices.Equal(names, []string{"future", "no-maintenance", "recent", "short", "unknown", "year"}) {
		t.Fatalf("publication rows = %v", names)
	}
	for _, tc := range []struct {
		name string
		days int
		want bool
	}{{"year", 365, true}, {"short", 364, false}, {"recent", 0, false}, {"unknown", -1, false}, {"future", -1, false}, {"no-maintenance", -1, false}} {
		t.Run(tc.name, func(t *testing.T) {
			p := byName[tc.name]
			if p.ConsiderReplacement != tc.want ||
				(tc.days < 0 && p.DaysSinceLastPublication != nil) ||
				(tc.days >= 0 && (p.DaysSinceLastPublication == nil || *p.DaysSinceLastPublication != tc.days)) {
				t.Fatalf("publication %+v, want %d calendar days and consideration %t", p, tc.days, tc.want)
			}
		})
	}
	recent, year, missing := byName["recent"], byName["year"], byName["unknown"]
	if recent.LastPublishedVersion != "2.0.0-rc.1" || recent.InstalledReleaseAgeDays == nil || *recent.InstalledReleaseAgeDays != 900 ||
		missing.InstalledReleaseAgeDays == nil || *missing.InstalledReleaseAgeDays != 999 ||
		year.Deprecated != "Upgrade to 2" || string(year.Abandoned) != `{"replacement":"successor"}` ||
		string(byName["no-maintenance"].Abandoned) != "{}" {
		t.Fatalf("publisher evidence lost: %+v", strategy.Publication)
	}
}

func TestStrategyPublicationMalformedDateStaysUnknown(t *testing.T) {
	for _, maintenance := range []string{
		`{"as_of":"2024-02-30","packages":[{"name":"leaf","version":"1.0.0","last_published":"2022-01-01T00:00:00Z"}]}`,
		`{"as_of":"2024-03-01","packages":[{"name":"leaf","version":"1.0.0","last_published":"not-a-timestamp"}]}`,
	} {
		report := projectReport{Maintenance: json.RawMessage(maintenance)}
		rows := report.strategy("npm:.", nil, nil).Publication
		if len(rows) != 1 || rows[0].DaysSinceLastPublication != nil || rows[0].ConsiderReplacement {
			t.Fatalf("unknown publication gained a finding status: %+v", rows)
		}
	}
}
