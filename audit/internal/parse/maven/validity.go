package maven

import (
	"fmt"
	"strings"
)

// Maven builds a model of every POM and refuses the ones that it calls invalid. For the POM of a
// package Maven warns and installs the package without any of its dependencies. This file is the
// one place that says "Maven calls the POM of this package invalid".
//
// It holds a small set of rules, and each one is proven against Maven in both directions by
// cases of the saved sets package-forms, package-forms-2 and invalid: Maven drops the
// dependencies where the rule holds, and keeps them where it does not. Maven's other rules for a POM are not judged, so a package can keep dependencies
// that Maven would drop. A rule is added here only with saved cases of Maven for both directions.
//
// A file of the project is never judged. Maven fails a build for many reasons; the resolver reads
// every file that is one XML project and says what the file declares.

// documentFacts is what the document of a POM says and the library's model does not keep.
type documentFacts struct {
	modelVersion   string
	emptyPackaging bool // <packaging/> is written and holds nothing
	// entries holds, for each list of dependencies of the document, what its entries write. The
	// main part is the profile -1.
	entries map[listOf][]entryFacts
}

// listOf names one list of dependencies of a document.
type listOf struct {
	profile    int
	management bool
}

// entryFacts is what one dependency writes beside the texts of the library's model.
type entryFacts struct {
	emptyVersion, emptyType, emptyScope bool // the element is written and holds nothing
	systemPath                          string
}

func factsOf(project *element) documentFacts {
	w := documentFacts{modelVersion: project.childText("modelVersion"), entries: map[listOf][]entryFacts{}}
	if packaging := project.child("packaging"); packaging != nil {
		w.emptyPackaging = packaging.text == ""
	}
	for i, section := range append([]*element{project}, project.all("profiles", "profile")...) {
		w.entries[listOf{i - 1, false}] = entryFactsOf(section.all("dependencies", "dependency"))
		w.entries[listOf{i - 1, true}] = entryFactsOf(section.all("dependencyManagement", "dependencies", "dependency"))
	}
	return w
}

func entryFactsOf(dependencies []*element) []entryFacts {
	entries := make([]entryFacts, len(dependencies))
	for i, d := range dependencies {
		empty := func(name string) bool { part := d.child(name); return part != nil && part.text == "" }
		entries[i] = entryFacts{emptyVersion: empty("version"), emptyType: empty("type"), emptyScope: empty("scope"), systemPath: d.childText("systemPath")}
	}
	return entries
}

// invalidModel says that Maven calls the model of a POM invalid.
type invalidModel struct {
	pom    *pom
	reason string
}

func (e *invalidModel) Error() string { return fmt.Sprintf("%s is no valid POM: %s", e.pom, e.reason) }

// problem returns why Maven calls the model of a package's POM invalid, or "". A file of the
// project has no problem here.
func (r *reader) problem(read *reading) string {
	m := read.model
	if m.pom.inTarget() {
		return ""
	}
	for _, parent := range m.layers[1:] {
		if packaging := string(parent.pom.project.Packaging); packaging != "pom" {
			return fmt.Sprintf("its parent %s has the packaging %q and not pom", parent.pom, packaging)
		}
	}
	c := m.coordinates()
	switch {
	case m.pom.facts.modelVersion == "":
		return "it states no modelVersion"
	case !validID(c.group), !validID(c.artifact):
		return fmt.Sprintf("its own name %s is no valid id", c.name())
	case m.pom.facts.emptyPackaging:
		return "its packaging is empty"
	case len(m.pom.project.Modules) > 0 && m.text(string(m.pom.project.Packaging)) != "pom":
		return "it lists modules and its packaging is not pom"
	case m.properties.circle != "":
		return fmt.Sprintf("the property %s reads itself through another one", m.properties.circle)
	}
	for _, e := range m.entries {
		if reason := entryProblem(e); reason != "" && e.effective() {
			return fmt.Sprintf("%s: %s", e, reason)
		}
	}
	return ""
}

// entryProblem returns why Maven refuses one entry of a package's model, or "".
func entryProblem(e *entry) string {
	d := e.settled
	system := d.Scope == "system"
	switch {
	case !validID(string(d.GroupID)), !validID(string(d.ArtifactID)):
		return "its name is no valid id"
	case e.kind == bomImport && d.Version == "":
		return "it has no version"
	case e.kind == declaration && e.facts.emptyType:
		return "its type is empty"
	case e.kind == declaration && d.Version == "":
		return "it has no version"
	case e.kind == declaration && system && e.systemPath == "":
		return "it has the scope system and names no file"
	case system && relative(e.systemPath):
		return fmt.Sprintf("its file %s is no absolute path", e.systemPath)
	case !system && e.systemPath != "":
		return "it names a file and has not the scope system"
	}
	return ""
}

// relative reports whether a path of a package's POM is known to be relative: it starts with a
// text that is none of an absolute path, or with the directory of the project, which the POM of a
// package does not have. A path that starts with another property is not judged: the computer
// that builds sets it, or does not.
func relative(path string) bool {
	for _, name := range []string{"${basedir}", "${project.basedir}", "${pom.basedir}"} {
		if strings.HasPrefix(path, name) {
			return true
		}
	}
	absolute := strings.HasPrefix(path, "/") || len(path) > 2 && path[1] == ':'
	return path != "" && !absolute && !strings.HasPrefix(path, "${")
}

// validID reports whether a text is a group or an artifact as Maven accepts it: letters, digits,
// and the characters - _ and .
func validID(id string) bool {
	if id == "" {
		return false
	}
	for _, c := range []byte(id) {
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || c == '-' || c == '_' || c == '.') {
			return false
		}
	}
	return true
}
