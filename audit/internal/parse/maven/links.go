package maven

import "strings"

// Links are the other files that a POM file names, as it writes them.
type Links struct {
	Modules []string // of the main part and of every profile
	Parent  string   // where it looks for its parent, or "" when it has none or names the registry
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
	for _, module := range append(file.Modules, file.Profiles...) {
		// Maven passes over an empty module and reads a backslash as a separator.
		if module = strings.ReplaceAll(strings.TrimSpace(module), `\`, "/"); module != "" {
			links.Modules = append(links.Modules, module)
		}
	}
	if file.Parent != nil {
		var err error
		if links.Parent, err = parentPath(data); err != nil {
			return Links{}, err
		}
	}
	return links, nil
}
