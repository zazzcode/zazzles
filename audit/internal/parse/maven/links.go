package maven

import (
	"slices"
	"strings"
)

// Links are the other files that a POM file names, as it writes them.
type Links struct {
	Modules []string // of the main part and of every profile
	// ProfileOnly are those of Modules that the main part does not list.
	ProfileOnly []string
	Parent      string // where it looks for its parent, or "" when it has none or names the registry
}

// ReadLinks reads the links of a POM file as Resolve reads the file.
func ReadLinks(data []byte) (Links, error) {
	var file struct {
		Parent   *struct{} `xml:"parent"`
		Modules  []string  `xml:"modules>module"`
		Profiles []string  `xml:"profiles>profile>modules>module"`
	}
	if err := decode(data, &file); err != nil {
		return Links{}, err
	}
	var links Links
	links.Modules = modulePaths(file.Modules)
	for _, module := range modulePaths(file.Profiles) {
		if !slices.Contains(links.Modules, module) {
			links.ProfileOnly = append(links.ProfileOnly, module)
		}
	}
	links.Modules = append(links.Modules, links.ProfileOnly...)
	if file.Parent != nil {
		var err error
		if links.Parent, err = parentPath(data); err != nil {
			return Links{}, err
		}
	}
	return links, nil
}

// modulePaths reads module names as Maven does: it passes over an empty one and reads a backslash
// as a separator.
func modulePaths(names []string) []string {
	var paths []string
	for _, name := range names {
		if name = strings.ReplaceAll(strings.TrimSpace(name), `\`, "/"); name != "" {
			paths = append(paths, name)
		}
	}
	return paths
}
