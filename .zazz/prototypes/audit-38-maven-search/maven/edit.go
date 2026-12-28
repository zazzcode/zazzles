package maven

import (
	"bytes"
	"cmp"
	"encoding/xml"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
)

// The sections of a POM that can hold a version.
const (
	SectionDependencies = "dependencies"
	SectionManagement   = "dependencyManagement"
	SectionParent       = "parent"
	SectionProperties   = "properties"
)

// Value is one version text that a file of the project writes, or could write.
type Value struct {
	File    string // the POM, by its path in the target
	Section string // one of the four sections
	// Name is groupId:artifactId of the entry as the file writes it, properties included, or the
	// name of the property.
	Name string
	// Type and Classifier name the file of an entry of dependencies or of dependencyManagement,
	// as the file writes them: "" for the plain JAR and for no classifier. Maven tells entries apart
	// by all four, so a managed version for g:a does not reach g:a with the classifier linux.
	Type, Classifier string
	Profile          string // the profile that holds the value; "" for the main part
	Text             string // what the file writes now; "" for a value that would be added
	Line             int    // the line of the text; 0 for a value that would be added
	Artifact         string // the package whose releases are the candidates for this value: the first of Readers
	// Readers are the packages of the graph whose version text reads the value, sorted. A version
	// of an entry has one reader; a property can have several, and a release that not all of them
	// have is no candidate.
	Readers []string
	Own     bool // the value is the version of the package that was asked about
	// InUse is the version that the text, or the property that would be added, stands for now, with
	// its properties replaced. It is "" for a range, for a text that is no version, and for a
	// managed version that would be added: for that one the graph says what is in use.
	InUse string
	// Keep is set for a managed version that would be added, when the management of its file sets a
	// scope or exclusions for the package now. In Maven the new entry takes the place of the entries
	// that set them, so Apply writes them into the new entry, and only the version changes.
	Keep *Managed
}

// NotApplied says why a value cannot be set.
type NotApplied struct {
	Value  Value
	Reason string
}

func (e *NotApplied) Error() string {
	return fmt.Sprintf("%s: %s %s: %s", e.Value.File, e.Value.Section, e.Value.Name, e.Reason)
}

// Apply returns the files with one value set to a new text. It changes no other byte of a value
// that exists, and nothing in the files that it is given. A value without a Text is added to the
// main part of its file, a managed version with what Keep names. The result is read again: the new text is at the place of the value. The
// error is a *NotApplied, and then there are no files.
func Apply(files map[string][]byte, value Value, to string) (map[string][]byte, error) {
	data, err := changed(files, value, to)
	if err != nil {
		return nil, &NotApplied{Value: value, Reason: err.Error()}
	}
	result := maps.Clone(files)
	result[value.File] = data
	return result, nil
}

func changed(files map[string][]byte, value Value, to string) ([]byte, error) {
	data, ok := files[value.File]
	if !ok {
		return nil, errors.New("the file is not among the files of the target")
	}
	if to == "" || to != strings.TrimSpace(to) {
		return nil, fmt.Errorf("%q is not a version text", to)
	}
	data, written, err := forEditing(data)
	if err != nil {
		return nil, err
	}
	project, err := parseTree(data)
	if err != nil {
		return nil, fmt.Errorf("the file cannot be changed: %w", err)
	}
	if value.Text == "" {
		data, err = added(data, project, value, to)
	} else {
		data, err = replacedText(data, project, value, to)
	}
	if err != nil {
		return nil, err
	}
	if project, err = parseTree(data); err != nil {
		return nil, fmt.Errorf("the file cannot be read after the change: %w", err)
	}
	value.Text = to
	if _, err = find(project, value); err != nil {
		return nil, err
	}
	return written(data)
}

func replacedText(data []byte, project *element, value Value, to string) ([]byte, error) {
	found, err := find(project, value)
	if err != nil {
		return nil, err
	}
	var text bytes.Buffer
	if err := xml.EscapeText(&text, []byte(to)); err != nil {
		return nil, err
	}
	start, end := found.textAt(data)
	return slices.Concat(data[:start], text.Bytes(), data[end:]), nil
}

// find returns the element that holds the text of a value.
func find(project *element, value Value) (*element, error) {
	named, err := entriesOf(project, value)
	if err != nil {
		return nil, err
	}
	switch len(named) {
	case 0:
		return nil, errors.New("the section does not hold it")
	case 1:
	default:
		return nil, fmt.Errorf("the section holds it %d times", len(named))
	}
	found := named[0]
	if value.Section != SectionProperties {
		switch versions := found.all("version"); len(versions) {
		case 0:
			return nil, errors.New("it writes no version")
		case 1:
			found = versions[0]
		default:
			return nil, errors.New("it writes its version twice")
		}
	}
	switch {
	case len(found.children) > 0 || found.marked:
		return nil, errors.New("its text holds a comment or an element")
	case found.text != value.Text:
		return nil, fmt.Errorf("it writes %q and not %q", found.text, value.Text)
	}
	return found, nil
}

// entriesOf returns the properties, dependencies or parents of the value's section that have its
// name.
func entriesOf(project *element, value Value) ([]*element, error) {
	holder := project
	if value.Profile != "" {
		profiles := slices.DeleteFunc(project.all("profiles", "profile"), func(p *element) bool {
			id := p.childText("id")
			return id != value.Profile && (id != "" || value.Profile != defaultProfile)
		})
		if len(profiles) != 1 {
			return nil, fmt.Errorf("the file has %d profiles %q", len(profiles), value.Profile)
		}
		holder = profiles[0]
	}
	var found []*element
	switch value.Section {
	case SectionProperties:
		return holder.all("properties", value.Name), nil
	case SectionParent:
		found = holder.all("parent")
	case SectionDependencies:
		found = holder.all("dependencies", "dependency")
	case SectionManagement:
		found = holder.all("dependencyManagement", "dependencies", "dependency")
	default:
		return nil, errors.New("a POM has no such section")
	}
	found = slices.DeleteFunc(found, func(e *element) bool {
		return e.childText("groupId")+":"+e.childText("artifactId") != value.Name
	})
	if value.Section == SectionParent {
		return found, nil
	}
	// A value that is written and names no type and no classifier means the plain JAR where the
	// section has an entry for it, and else the entries of the name, whatever their file. A value
	// that is added means its own file only: a version for the JAR does not go into the entry of
	// another file of the package.
	sameFile := func(e *element) bool {
		return cmp.Or(e.childText("type"), "jar") == cmp.Or(value.Type, "jar") && e.childText("classifier") == value.Classifier
	}
	if value.Text == "" || value.Type != "" || value.Classifier != "" || slices.ContainsFunc(found, sameFile) {
		found = slices.DeleteFunc(found, func(e *element) bool { return !sameFile(e) })
	}
	return found, nil
}

// keptParts are the scope and the exclusions of a new management entry, in the order of Maven's
// model.
func keptParts(keep *Managed) []part {
	var parts []part
	if keep == nil {
		return nil
	}
	if keep.Scope != "" {
		parts = append(parts, part{name: "scope", text: keep.Scope})
	}
	var excluded []part
	for _, name := range keep.Exclusions {
		group, artifact, _ := strings.Cut(name, ":")
		excluded = append(excluded, part{name: "exclusion", children: []part{{name: "groupId", text: group}, {name: "artifactId", text: artifact}}})
	}
	if excluded != nil {
		parts = append(parts, part{name: "exclusions", children: excluded})
	}
	return parts
}

// The children of a project that stand after a new properties section and after a new
// dependencyManagement section, in the order that Maven's own documentation gives.
var afterManagement = []string{"dependencies", "repositories", "pluginRepositories", "build", "reporting", "profiles"}
var afterProperties = append([]string{"dependencyManagement"}, afterManagement...)

func added(data []byte, project *element, value Value, to string) ([]byte, error) {
	present, err := entriesOf(project, value)
	if err != nil {
		return nil, err
	}
	l := layoutOf(data, project)
	// An entry without a version takes the version, and stays: a managed entry that sets a scope or
	// exclusions only, and a declaration whose version the management gave. That one can stand in
	// a profile.
	entries := value.Section == SectionManagement || value.Section == SectionDependencies
	if len(present) == 1 && entries && present[0].child("version") == nil {
		return l.appended(data, present[0], part{name: "version", text: to}), nil
	}
	if value.Profile != "" {
		return nil, errors.New("nothing is added to a profile")
	}
	if len(present) > 0 {
		return nil, errors.New("the section holds it already")
	}
	switch value.Section {
	case SectionProperties:
		p := part{name: value.Name, text: to}
		if section := project.child("properties"); section != nil {
			return l.appended(data, section, p), nil
		}
		return l.inserted(data, project, part{name: "properties", children: []part{p}}, afterProperties), nil
	case SectionManagement:
		group, artifact, ok := strings.Cut(value.Name, ":")
		if !ok {
			return nil, errors.New("the name has no group")
		}
		p := part{name: "dependency", children: []part{{name: "groupId", text: group}, {name: "artifactId", text: artifact}, {name: "version", text: to}}}
		if value.Type != "" {
			p.children = append(p.children, part{name: "type", text: value.Type})
		}
		if value.Classifier != "" {
			p.children = append(p.children, part{name: "classifier", text: value.Classifier})
		}
		p.children = append(p.children, keptParts(value.Keep)...)
		section := project.child("dependencyManagement")
		if section != nil && section.child("dependencies") != nil {
			return l.appended(data, section.child("dependencies"), p), nil
		}
		p = part{name: "dependencies", children: []part{p}}
		if section != nil {
			return l.appended(data, section, p), nil
		}
		return l.inserted(data, project, part{name: "dependencyManagement", children: []part{p}}, afterManagement), nil
	}
	return nil, errors.New("nothing is added to this section")
}
