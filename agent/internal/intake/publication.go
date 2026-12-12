package intake

import (
	"bytes"
	"cmp"
	"encoding/json"
	"maps"
	"slices"
	"time"
)

const publicationWindowDays = 365

// Publication records observed publisher evidence and the age of the newest dated release.
type Publication struct {
	Name                     string          `json:"name"`
	Version                  string          `json:"version"`
	Scope                    string          `json:"scope,omitempty"`
	AsOf                     string          `json:"as_of,omitempty"`
	Metadata                 string          `json:"metadata,omitempty"`
	LastPublished            string          `json:"last_published,omitempty"`
	LastPublishedVersion     string          `json:"last_published_version,omitempty"`
	DaysSinceLastPublication *int            `json:"days_since_last_publication"`
	ConsiderReplacement      bool            `json:"consider_replacement"`
	InstalledReleaseAgeDays  *int            `json:"installed_release_age_days,omitempty"`
	Deprecated               string          `json:"deprecated,omitempty"`
	Abandoned                json.RawMessage `json:"abandoned,omitempty"`
}

func (p *projectReport) publication() []Publication {
	var maintenance struct {
		AsOf string `json:"as_of"`
		Rows []struct {
			Publication
			ReleaseAgeDays *int `json:"release_age_days"`
		} `json:"packages"`
	}
	if len(p.Maintenance) != 0 && json.Unmarshal(p.Maintenance, &maintenance) != nil {
		return nil
	}

	rows := map[packageVersion]Publication{}
	asOf, asOfErr := time.Parse(time.DateOnly, maintenance.AsOf)
	for _, row := range maintenance.Rows {
		r := row.Publication
		r.AsOf = maintenance.AsOf
		r.InstalledReleaseAgeDays = row.ReleaseAgeDays
		r.DaysSinceLastPublication, r.ConsiderReplacement = nil, false
		if published, err := time.Parse(time.RFC3339, r.LastPublished); asOfErr == nil && err == nil {
			year, month, day := published.UTC().Date()
			utcDate := time.Date(year, month, day, 0, 0, 0, 0, time.UTC)
			if !utcDate.After(asOf) {
				// UTC midnight Unix values avoid duration overflow across distant dates.
				days := int((asOf.Unix() - utcDate.Unix()) / 86400)
				r.DaysSinceLastPublication = &days
				r.ConsiderReplacement = days >= publicationWindowDays
			}
		}
		rows[packageVersion{Name: r.Name, Version: r.Version}] = r
	}
	for _, raw := range p.Libraries {
		var lib struct {
			packageVersion
			Scope     string          `json:"scope"`
			Abandoned json.RawMessage `json:"abandoned"`
		}
		if json.Unmarshal(raw, &lib) != nil || len(lib.Abandoned) == 0 || bytes.Equal(bytes.TrimSpace(lib.Abandoned), []byte("null")) {
			continue
		}
		row, exists := rows[lib.packageVersion]
		if !exists {
			row = Publication{Name: lib.Name, Version: lib.Version, Scope: lib.Scope, AsOf: maintenance.AsOf}
		}
		row.Abandoned = lib.Abandoned
		rows[lib.packageVersion] = row
	}
	return slices.SortedFunc(maps.Values(rows), func(a, b Publication) int {
		return cmp.Or(cmp.Compare(a.Name, b.Name), cmp.Compare(a.Version, b.Version))
	})
}
