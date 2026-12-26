package publisher

import "slices"

// Stated is one advisory of a package's publishers, read for that package. It keeps only the entries
// that name the package.
type Stated struct {
	Repository string
	Advisory
	Line
}

// Of returns what the saved check holds for a package. found is false for a package that was not
// asked for. The state of the package says whether every one of its repositories answered.
func (s Saved) Of(ecosystem, name string) (p Package, stated []Stated, found bool) {
	i := slices.IndexFunc(s.Packages, func(p Package) bool { return p.Ecosystem == registryOf(ecosystem) && p.Name == name })
	if i < 0 {
		return Package{}, nil, false
	}
	p = s.Packages[i]
	for _, r := range s.Repositories {
		if !slices.Contains(p.Repositories, r.Name) {
			continue
		}
		for _, a := range r.Advisories {
			line, named := Match(ecosystem, name, a.Entries)
			if named && !slices.ContainsFunc(stated, func(other Stated) bool { return other.ID == a.ID }) {
				own := []Entry{}
				for _, e := range entriesFor(ecosystem, name, a.Entries) {
					own = append(own, e.Entry)
				}
				a.Entries = own
				stated = append(stated, Stated{r.Name, a, line})
			}
		}
	}
	return p, stated, true
}

// Decide returns what an advisory says about an installed version. The matcher that reads the
// written range elsewhere must agree, else the version is undecided. match is nil for an ecosystem
// without a matcher.
func (l Line) Decide(version string, match func(version, constraint string) (matches, supported bool)) State {
	state := l.State(version)
	if state == Affected {
		if match == nil {
			return Undecided
		}
		if matches, supported := match(version, l.Affected()); !matches || !supported {
			return Undecided
		}
	}
	return state
}
