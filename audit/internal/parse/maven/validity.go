package maven

import (
	"fmt"
	"strings"
)

// Maven builds a model of every POM and refuses the ones that it calls invalid. For the project's
// own file the build fails. For the POM of a package Maven warns and installs the package without
// any of its dependencies. This file is the one place that says "Maven calls this model invalid":
// the rules of Maven's own validation of a model, for the parts that the resolver reads. They
// hold for every entry of the model, also for a test dependency that nobody follows.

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
	optional                            string // the text of the element, in lower case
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
		entries[i] = entryFacts{emptyVersion: empty("version"), emptyType: empty("type"), emptyScope: empty("scope"), systemPath: d.childText("systemPath"), optional: strings.ToLower(d.childText("optional"))}
	}
	return entries
}

// invalidModel says that Maven calls the model of a POM invalid.
type invalidModel struct {
	pom    *pom
	reason string
}

func (e *invalidModel) Error() string { return fmt.Sprintf("%s is no valid POM: %s", e.pom, e.reason) }

// problem returns why Maven calls a model invalid, or "".
//
// Two things that Maven refuses in a file of the project are not refused here, because Audit names
// them and goes on (declarations_not_read): a declaration or an import without a version, and an
// entry in which a property is not set.
func (r *reader) problem(read *reading) string {
	m := read.model
	own := m.pom.inTarget()
	for _, parent := range m.layers[1:] {
		if packaging := string(parent.pom.project.Packaging); packaging != "pom" {
			return fmt.Sprintf("its parent %s has the packaging %q and not pom", parent.pom, packaging)
		}
	}
	c := m.coordinates()
	switch version := m.pom.facts.modelVersion; {
	case version == "":
		return "it states no modelVersion"
	case own && version != "4.0.0":
		return fmt.Sprintf("its modelVersion is %s and not 4.0.0", version)
	case !validID(c.group) && !tolerated(own, c.group), !validID(c.artifact) && !tolerated(own, c.artifact):
		return fmt.Sprintf("its own name %s is no valid id", c.name())
	case m.pom.facts.emptyPackaging:
		return "its packaging is empty"
	case len(m.pom.project.Modules) > 0 && m.text(string(m.pom.project.Packaging)) != "pom":
		return "it lists modules and its packaging is not pom"
	case m.properties.circle != "":
		return fmt.Sprintf("the property %s reads itself", m.properties.circle)
	case own && sameTwice(m.pom):
		return "two of its profiles have one id"
	}
	for _, e := range m.entries {
		if reason := r.entryProblem(e, own); reason != "" && e.effective() {
			return fmt.Sprintf("%s: %s", e, reason)
		}
	}
	return ""
}

// entryProblem returns why Maven refuses one entry of a model, or "".
func (r *reader) entryProblem(e *entry, own bool) string {
	d := e.settled
	switch {
	case !validID(string(d.GroupID)) && !tolerated(own, string(d.GroupID)), !validID(string(d.ArtifactID)) && !tolerated(own, string(d.ArtifactID)):
		return "its name is no valid id"
	case own && e.facts.optional != "" && e.facts.optional != "true" && e.facts.optional != "false" && !holdsProperty(e.facts.optional):
		return "its optional mark is neither true nor false"
	case e.kind == bomImport && d.Version == "" && !own:
		return "it has no version"
	case e.kind == bomImport && d.Classifier != "" && own:
		return "an import has no classifier"
	case e.kind != declaration:
		return systemPathProblem(e, d.Scope == "system", own)
	case e.facts.emptyType:
		return "its type is empty"
	case d.Version == "" && (!own || e.facts.emptyVersion):
		return "it has no version"
	case own && strings.ContainsAny(string(d.Version), `\/:"<>|?*`):
		return fmt.Sprintf("its version %s holds a character that no version has", d.Version)
	}
	return systemPathProblem(e, d.Scope == "system", own)
}

// systemPathProblem follows Maven's rule for the path of a file: a system dependency names one,
// with an absolute path, and no other dependency does.
func systemPathProblem(e *entry, system, own bool) string {
	path := e.systemPath
	switch {
	case system && path == "" && e.kind == declaration:
		return "it has the scope system and names no file"
	case system && path != "" && !absolute(path, own):
		return fmt.Sprintf("its file %s is no absolute path", path)
	case !system && path != "":
		return "it names a file and has not the scope system"
	}
	return ""
}

// absolute reports whether Maven takes a path for absolute. A path that starts with a property of
// the computer that builds, such as java.home, is one. The directory of the POM itself is known
// only for a file of the project.
func absolute(path string, own bool) bool {
	for _, name := range []string{"${basedir}", "${project.basedir}", "${pom.basedir}"} {
		if strings.HasPrefix(path, name) {
			return own
		}
	}
	for _, prefix := range []string{"${java.", "${user.", "${os.", "${env."} {
		if strings.HasPrefix(path, prefix) {
			return true
		}
	}
	return strings.HasPrefix(path, "/") || len(path) > 2 && path[1] == ':'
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

// tolerated reports whether a name is one that Audit names and leaves out instead of refusing the
// file: a name of the project's own file in which a property is not set.
func tolerated(own bool, id string) bool { return own && holdsProperty(id) }

func sameTwice(p *pom) bool {
	seen := map[string]bool{}
	for _, profile := range p.project.Profiles {
		if id := profileName(profile); seen[id] {
			return true
		} else {
			seen[id] = true
		}
	}
	return false
}
