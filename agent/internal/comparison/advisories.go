package comparison

import (
	"encoding/json"
	"path/filepath"
)

// SavedAdvisory is one advisory of a package that a capture saved. Capture is before or after.
type SavedAdvisory struct {
	Project, Name, Range, Capture string
	IDs                           []string
}

// SavedAdvisories lists what both captures saved. The error says that a capture was unreadable.
func (r Result) SavedAdvisories() ([]SavedAdvisory, error) { return r.saved, r.savedErr }

func savedAdvisories(pair [2]snapshot) ([]SavedAdvisory, error) {
	var out []SavedAdvisory
	for i, s := range pair {
		data, err := readFile(filepath.Join(s.dir, s.findings), findingsLimit)
		if err != nil {
			return nil, err
		}
		var findings struct {
			Projects []struct {
				Dir       string `json:"dir"`
				Ecosystem string `json:"ecosystem"`
				Libraries []struct {
					Name       string `json:"name"`
					Advisories []struct {
						IDs      []string `json:"ids"`
						Affected string   `json:"affected"`
					} `json:"advisories"`
				} `json:"libraries"`
			} `json:"projects"`
		}
		if err := json.Unmarshal(data, &findings); err != nil {
			return nil, err
		}
		for _, p := range findings.Projects {
			for _, library := range p.Libraries {
				for _, a := range library.Advisories {
					out = append(out, SavedAdvisory{projectKey(p.Dir, p.Ecosystem), library.Name, a.Affected, []string{"before", "after"}[i], a.IDs})
				}
			}
		}
	}
	return out, nil
}
