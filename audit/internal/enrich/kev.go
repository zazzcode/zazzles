package enrich

import (
	"encoding/json"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

type kevCatalog struct {
	Version string `json:"catalogVersion"`
	Entries []struct {
		CVE        string `json:"cveID"`
		Added      string `json:"dateAdded"`
		Due        string `json:"dueDate"`
		Action     string `json:"requiredAction"`
		Ransomware string `json:"knownRansomwareCampaignUse"`
	} `json:"vulnerabilities"`
}

func readKEV(r response) (string, map[string]model.KEVEntry, lookupStatus) {
	if status := responseStatus(r); status.state != fetched {
		return "", nil, status
	}
	var data kevCatalog
	if json.Unmarshal(r.body, &data) != nil || data.Version == "" || data.Entries == nil {
		return "", nil, invalidResponse
	}
	version := model.CleanText(data.Version)
	entries := make(map[string]model.KEVEntry, len(data.Entries))
	for _, v := range data.Entries {
		if !cvePattern.MatchString(v.CVE) || !validDate(v.Added) || !validDate(v.Due) || v.Action == "" || v.Ransomware == "" || entries[v.CVE].Listed {
			return "", nil, invalidResponse
		}
		entries[v.CVE] = model.KEVEntry{CVE: v.CVE, CatalogVersion: version, Listed: true,
			DateAdded: v.Added, DueDate: v.Due, RansomwareUse: model.CleanText(v.Ransomware),
			RequiredAction: model.CleanDescription(v.Action)}
	}
	return version, entries, success
}

func validDate(date string) bool {
	_, err := time.Parse(time.DateOnly, date)
	return err == nil
}
