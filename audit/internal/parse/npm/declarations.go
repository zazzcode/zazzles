package npm

import "encoding/json"

// Declaration is what one package-lock.json location declares: whether it is a link and its
// declared specs by name, optional over production over peer over development as the copy graph
// ranks them. A spec that is not a string reads as "".
type Declaration struct {
	Link  bool
	Specs map[string]string
}

// LockDeclarations reads each location's declarations from a package-lock.json, keyed by lock
// location ("" is the root package). A lock without a packages map declares nothing; a null
// location is left out.
func LockDeclarations(data []byte) (map[string]Declaration, error) {
	type entry struct {
		Link         bool                       `json:"link"`
		Dependencies map[string]json.RawMessage `json:"dependencies"`
		Development  map[string]json.RawMessage `json:"devDependencies"`
		Optional     map[string]json.RawMessage `json:"optionalDependencies"`
		Peer         map[string]json.RawMessage `json:"peerDependencies"`
	}
	var lock struct {
		Packages map[string]*entry `json:"packages"`
	}
	if err := json.Unmarshal(data, &lock); err != nil {
		return nil, err
	}
	out := make(map[string]Declaration, len(lock.Packages))
	for location, e := range lock.Packages {
		if e == nil {
			continue
		}
		specs := map[string]string{}
		for _, section := range []map[string]json.RawMessage{e.Development, e.Peer, e.Dependencies, e.Optional} {
			for name, raw := range section {
				var spec string
				_ = json.Unmarshal(raw, &spec)
				specs[name] = spec
			}
		}
		out[location] = Declaration{Link: e.Link, Specs: specs}
	}
	return out, nil
}
