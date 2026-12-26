package maven

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"

	"deps.dev/util/maven"
)

// A property can name another one, and a few lines that each name the line before twice grow
// without end. Two bounds keep the work small: one text is at most maxTextSize long after its
// properties are replaced, and one resolution produces at most maxReplacedText in all.
const (
	maxTextSize     = 1 << 20
	maxReplacedText = 32 << 20
)

var (
	errTextTooLong  = errors.New("a text is longer than 1 MiB after its properties are replaced")
	errReplacedText = fmt.Errorf("a resolution replaces properties in at most %d MiB of text", maxReplacedText>>20)
)

var propertyReference = regexp.MustCompile(`\$\{([^}]*)\}`)

// textBudget counts what replacing properties has produced in one resolution.
type textBudget struct{ size int }

func (t *textBudget) full() bool { return t.size > maxReplacedText }

// replacer replaces the properties of one model. It replaces each property once and keeps the
// result, however many entries name it.
type replacer struct {
	values   map[string]string
	model    map[string]string // the model's own values by their names, such as version and project.version
	replaced map[string]string
	open     map[string]bool // the properties that are being replaced
	asked    map[string]bool // every name that a text of the model reads, set or not
	total    *textBudget
	err      error
	circle   string // a property that reads itself through others; Maven refuses the model
}

// newReplacer takes the properties of a merged model. As in Maven, project.* and pom.* are always
// the model's own values, and a bare name such as version is one only when no property has it.
func newReplacer(project maven.Project, total *textBudget) *replacer {
	r := &replacer{values: map[string]string{}, model: map[string]string{}, replaced: map[string]string{}, open: map[string]bool{}, asked: map[string]bool{}, total: total}
	for _, property := range project.Properties.Properties {
		r.values[property.Name] = property.Value
	}
	own := map[string]maven.String{
		"groupId": project.GroupID, "artifactId": project.ArtifactID, "version": project.Version,
		"packaging":      cmp.Or(project.Packaging, "jar"),
		"parent.groupId": project.Parent.GroupID, "parent.artifactId": project.Parent.ArtifactID, "parent.version": project.Parent.Version,
	}
	for name, value := range own {
		if value == "" {
			continue
		}
		if _, set := r.values[name]; !set {
			r.values[name] = string(value)
		}
		r.values["project."+name], r.values["pom."+name] = string(value), string(value)
		r.model[name], r.model["project."+name], r.model["pom."+name] = string(value), string(value), string(value)
	}
	return r
}

// text replaces every ${name} that the model sets, also inside the value of a property. What it
// does not set stays as it is written. After a bound was
// passed it returns every text unchanged.
func (r *replacer) text(s string) string {
	if !strings.Contains(s, "${") || r.err != nil {
		return s
	}
	var out strings.Builder
	rest := s
	for {
		start := strings.Index(rest, "${")
		if start < 0 {
			break
		}
		length := strings.Index(rest[start:], "}")
		if length < 0 {
			break
		}
		reference := rest[start : start+length+1]
		out.WriteString(rest[:start])
		if value, ok := r.value(reference[2:length]); ok {
			out.WriteString(value)
		} else {
			out.WriteString(reference)
		}
		rest = rest[start+length+1:]
		if out.Len()+len(rest) > maxTextSize {
			r.err = cmp.Or(r.err, errTextTooLong)
		}
		if r.err != nil {
			return s
		}
	}
	out.WriteString(rest)
	if r.total.size += out.Len(); r.total.full() {
		r.err = errReplacedText
		return s
	}
	return out.String()
}

func (r *replacer) value(name string) (string, bool) {
	r.asked[name] = true
	if value, ok := r.replaced[name]; ok {
		return value, true
	}
	written, ok := r.values[name]
	// Maven passes over a property whose text names itself, such as <java.home>${java.home}</java.home>,
	// and asks the computer that builds, and then the model, for the name. So it is no circle. The
	// resolver knows the model's answer and not the computer's.
	if ok && strings.Contains(written, "${"+name+"}") {
		written, ok = r.model[name]
	}
	if ok && r.open[name] && r.circle == "" {
		r.circle = name
	}
	if !ok || r.open[name] {
		return "", false
	}
	r.open[name] = true
	value := r.text(written)
	delete(r.open, name)
	r.replaced[name] = value
	return value, true
}

// all replaces every property of the model, as Maven does: a circle among properties that no
// entry reads is found so.
func (r *replacer) all() {
	asked := r.asked
	r.asked = map[string]bool{}
	// In the order of the names: the first property of a circle that is met gives the circle its
	// name and the others their text, and a map would meet another one on every run.
	for _, name := range slices.Sorted(maps.Keys(r.values)) {
		r.value(name)
	}
	r.asked = asked
}

// failure returns the bound that was passed while the texts of a POM were replaced, or nil.
func (r *replacer) failure(p *pom) error {
	switch {
	case r.err == nil:
		return nil
	case errors.Is(r.err, errReplacedText):
		return &Unreadable{Bound: r.err.Error()}
	}
	return &Unreadable{Path: p.String(), Err: r.err}
}
