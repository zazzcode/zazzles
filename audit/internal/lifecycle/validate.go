package lifecycle

import (
	"errors"
	"fmt"
	"io/fs"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/platform"
)

// sourceEnvironments lists each source and the environments it may record.
var sourceEnvironments = map[string][]string{
	"engines": {"project"}, "nvmrc": {"local"}, "node_version_file": {"local"},
	"requires_python": {"project"}, "poetry_python": {"project"}, "python_version_file": {"local"},
	"lock_requires_python": {"lock"}, "environment_marker": {"lock"}, "detector_interpreter": {"audit_tool"},
	"composer_require": {"project"}, "composer_platform": {"platform"}, "lock_platform_override": {"platform"},
	"php_version_file": {"local"}, "runtime_evidence": nil, "setup_node": {"ci"}, "setup_python": {"ci"},
	"setup_php": {"ci"}, "container_stage": {"build", "runtime", "ci"},
	"maven_compiler": {"project"}, "gradle_toolchain": {"project"}, "gradle_compatibility": {"project"},
	"java_version_file": {"local"}, "sdkmanrc": {"local"}, "tool_versions": {"local"}, "setup_java": {"ci"}, "azure_task": {"ci"},
}

var (
	kinds = []string{"floor", "range", "missing_minimum", "exact", "line", "floating", "unsupported_syntax",
		"unsupported_implementation", "disabled", "unresolved", "file_reference"}
	bindings          = []string{"direct", "inherited", "indirect", "observed", "detector"}
	declarationLimits = []string{"variable_unresolved", "matrix_include_unsupported", "floating_tag", "marker_conflict",
		"unsupported_syntax", "unsupported_implementation", "platform_check_disabled", "dockerfile_incomplete",
		"declaration_oversized", "parent_not_read"}
	idPattern           = regexp.MustCompile(`^rd:[0-9a-f]{64}$`)
	linePattern         = regexp.MustCompile(`^[0-9]{1,4}(?:\.[0-9]{1,4})?$`)
	hexPattern          = regexp.MustCompile(`^[0-9a-f]{64}$`)
	observedPattern     = regexp.MustCompile(`^observed:[a-z][a-z0-9_-]{0,39}$`)
	refPattern          = regexp.MustCompile(`^img:image-[0-9a-f]{16}$`)
	errInvalidLifecycle = errors.New("invalid saved runtime lifecycle")
)

// Validate checks a saved object: its closed codes, its provenance, its order, and that every
// declaration whose text alone decides its form still normalizes to the saved form. projects
// are the bundle's recognized projects, by directory and ecosystem.
func Validate(raw Raw, projects []Project, s *freshness.Snapshot) error {
	if raw.Schema != Schema || raw.Algorithm == "" || model.HasFilePath(raw.Algorithm) ||
		raw.CapturedBy != "run" && raw.CapturedBy != "external" || raw.Projects == nil ||
		raw.Declarations == nil || raw.Limits == nil || len(raw.Declarations) > declarationCap {
		return errInvalidLifecycle
	}
	if _, err := time.Parse(time.RFC3339Nano, raw.AssessedAt); err != nil {
		return errInvalidLifecycle
	}
	if !slices.Equal(raw.Projects, projects) {
		return errors.New("saved runtime lifecycle projects differ from the bundle's projects")
	}
	if s == nil || raw.Schedule.ID != s.ID || raw.Schedule.SHA256 != s.SHA256() {
		return errors.New("saved runtime lifecycle names a schedule snapshot the bundle does not hold")
	}
	for _, limit := range raw.Limits {
		if !validTopLimit(limit) {
			return errInvalidLifecycle
		}
	}
	ecosystems := map[projectRuntime]bool{}
	for _, p := range raw.Projects {
		ecosystems[projectRuntime{p.Project, model.RuntimeOfEcosystem(p.Ecosystem)}] = true
	}
	seen := map[string]bool{}
	for i, d := range raw.Declarations {
		if seen[d.ID] || !validDeclaration(d, ecosystems) {
			return fmt.Errorf("%w: declaration %d", errInvalidLifecycle, i)
		}
		seen[d.ID] = true
		if slices.Contains(d.Limits, "declaration_oversized") && (d.Kind != "unresolved" || len(d.Normalized) != 0 ||
			len(d.Limits) != 1 || len(d.Declaration) <= textLimit-utf8.UTFMax) {
			return fmt.Errorf("%w: declaration %s is marked oversized but was not cut", errInvalidLifecycle, d.ID)
		}
		if n, known := normalizeText(d.Runtime, d.Source, d.Field, d.Declaration, s); known && !slices.Contains(d.Limits, "declaration_oversized") && !openLevel(d) &&
			(n.kind != d.Kind || !slices.Equal(n.lines, d.Normalized) && len(n.lines)+len(d.Normalized) > 0) {
			return fmt.Errorf("%w: declaration %s differs from its declared text", errInvalidLifecycle, d.ID)
		}
	}
	sorted := slices.Clone(raw.Declarations)
	sortDeclarations(sorted)
	if !slices.EqualFunc(sorted, raw.Declarations, func(a, b model.RuntimeDeclaration) bool { return a.ID == b.ID }) {
		return fmt.Errorf("%w: declarations out of order", errInvalidLifecycle)
	}
	return nil
}

// openLevel reports a compiler level that its text does not decide: a parent was not read, or a
// part of Maven that is not followed can set another level. The kind and the limit say so, because
// the text can be a plain level. Such a declaration names no line.
func openLevel(d model.RuntimeDeclaration) bool {
	return d.Source == "maven_compiler" && d.Kind == "unresolved" && len(d.Normalized) == 0 && len(d.Limits) == 1 &&
		(d.Limits[0] == "parent_not_read" || d.Limits[0] == "unsupported_syntax")
}

func validTopLimit(limit string) bool {
	switch limit {
	case limitDeclarations, limitDiscovery:
		return true
	}
	for _, prefix := range []string{limitUnreadable, "runtime_project_excluded:"} {
		if rest, ok := strings.CutPrefix(limit, prefix); ok {
			return relative(rest)
		}
	}
	return false
}

func relative(p string) bool {
	return p == "." || p != "" && fs.ValidPath(p) && !strings.ContainsAny(p, "\\:")
}

func validDeclaration(d model.RuntimeDeclaration, projects map[projectRuntime]bool) bool {
	known := projects[projectRuntime{d.Project, d.Runtime}]
	environments, source := sourceEnvironments[d.Source]
	if !known || !source || !idPattern.MatchString(d.ID) ||
		!slices.Contains(kinds, d.Kind) || !slices.Contains(bindings, d.Binding) || d.Normalized == nil || d.Limits == nil ||
		!slices.Contains([]string{"", "final", "build", "undetermined"}, d.StageRole) ||
		!slices.Contains([]string{"", "server", "cli", "none"}, d.ServerRole) || d.Line < 0 ||
		len(d.Declaration) > textLimit || len(d.Marker) > textLimit || len(d.ResolvesTo) > textLimit || !validResolution(d) {
		return false
	}
	for _, text := range []string{d.Declaration, d.ResolvesTo, d.Marker, d.Field, d.Context} {
		if model.HasFilePath(text) || strings.ContainsFunc(text, func(r rune) bool { return r < 0x20 || r == 0x7f }) {
			return false
		}
	}
	for _, line := range d.Normalized {
		if !linePattern.MatchString(line) {
			return false
		}
	}
	for _, limit := range d.Limits {
		if !slices.Contains(declarationLimits, limit) && !strings.HasPrefix(limit, "file_reference:") {
			return false
		}
	}
	if d.Source == "runtime_evidence" {
		return observedPattern.MatchString(d.Environment) && d.Binding == "observed" && d.File == "" &&
			hexPattern.MatchString(d.RecordSHA256) && d.Ref == "" && d.Context == ""
	}
	if d.Source == "detector_interpreter" {
		return d.Environment == "audit_tool" && d.Binding == "detector" && d.File == "" && d.Context == "" &&
			d.Ref == "" && d.RecordSHA256 == ""
	}
	if !slices.Contains(environments, d.Environment) || !relative(d.File) || d.File == "." || d.RecordSHA256 != "" ||
		(d.Source == "container_stage") != refPattern.MatchString(d.Ref) || d.Source != "container_stage" && d.Ref != "" {
		return false
	}
	switch d.Environment {
	case "ci":
		return strings.HasPrefix(d.Context, d.File+"#") && len(d.Context) > len(d.File)+1
	case "build", "runtime":
		return d.Context == d.File || strings.HasPrefix(d.Context, d.File+"#")
	}
	return d.Context == ""
}

// validResolution checks that what a declared name stands for has the saved kind and line. Only the
// name of a stage and a matrix expression stand for something.
func validResolution(d model.RuntimeDeclaration) bool {
	var n norm
	switch {
	case d.ResolvesTo == "":
		return true
	case d.Source == "container_stage" && d.StageRole != "":
		n = containerTag(d.Runtime, imageTagOf(d.ResolvesTo))
	case d.Environment == "ci" && d.Source != "container_stage" && expression.MatchString(d.Declaration):
		n = versionText(d.Runtime, d.ResolvesTo)
	default:
		return false
	}
	return n.kind == d.Kind && slices.Equal(n.lines, d.Normalized)
}

// ValidateRefs checks that every container declaration names a saved platform image read from
// the same file and line, and that deriving it again from the saved images gives the saved
// declaration: its text, line, kind, roles, environment, context and binding.
func ValidateRefs(raw Raw, images []model.PlatformImage) error {
	byID := map[string]model.PlatformImage{}
	for _, image := range images {
		if image.File == "." || !relative(image.File) {
			return fmt.Errorf("%w: invalid platform image file", errInvalidLifecycle)
		}
		byID["img:"+image.ID] = image
	}
	for _, d := range raw.Declarations {
		if d.Ref == "" {
			continue
		}
		image, known := byID[d.Ref]
		if !known || image.File != d.File || image.Line != d.Line {
			return fmt.Errorf("saved runtime lifecycle declaration %s names an unknown platform image", d.ID)
		}
	}
	derived := containerDeclarations(raw, images, byID)
	for _, d := range raw.Declarations {
		if d.Ref == "" {
			continue
		}
		want, found := derived[d.ID]
		if slices.Contains(d.Limits, "declaration_oversized") && openImage(byID[d.Ref], d.Declaration) {
			// The saved text is all that remains of it; it was cut, maybe before the name of the image.
			if !found {
				continue
			}
			want.Declaration, want.Kind, want.Normalized, want.Limits = d.Declaration, d.Kind, d.Normalized, d.Limits
		}
		if !found || !reflect.DeepEqual(d, want) {
			return fmt.Errorf("%w: container declaration %s differs from its platform image", errInvalidLifecycle, d.ID)
		}
	}
	return nil
}

// openImage reports an image whose saved text has no version: it was not resolved, or Compose can pass
// another value for a variable in it than the default that the image has.
func openImage(image model.PlatformImage, text string) bool {
	return image.State == "unresolved" || strings.Contains(text, "$")
}

// containerDeclarations derives every container declaration again from the saved platform
// images, as capture did. The text of a stage alias and of an unresolved base is not in the
// platform evidence, so it is read from the saved declaration that names the image; an alias
// still has to name an earlier stage of the same Dockerfile.
func containerDeclarations(raw Raw, images []model.PlatformImage, byID map[string]model.PlatformImage) map[string]model.RuntimeDeclaration {
	in := Input{Images: images}
	texts := map[string]string{}
	for _, d := range raw.Declarations {
		image, known := byID[d.Ref]
		if known {
			texts[image.ID] = d.Declaration
		}
	}
	type stageName struct{ file, name string }
	stages := map[stageName]model.PlatformImage{}
	for _, image := range images {
		text, saved := texts[image.ID]
		if !saved && image.Source == "compose" {
			// A build makes it, or the rows were cut before it. Its rows would take the room of saved ones.
			in.Built = append(in.Built, image.ID)
		}
		if saved {
			switch {
			case image.State == "stage_alias":
				if named, found := stages[stageName{image.File, strings.ToLower(text)}]; found && named.Line < image.Line {
					in.Aliases = append(in.Aliases, platform.StageAlias{ImageID: image.ID, Named: named.ID, Text: text})
				}
			case openImage(image, text):
				in.Bases = append(in.Bases, platform.ImageText{ImageID: image.ID, Text: text})
			}
		}
		if image.Source == "dockerfile" && image.Name != "" {
			stages[stageName{image.File, strings.ToLower(image.Name)}] = image
		}
	}
	for _, p := range raw.Projects {
		in.Projects = append(in.Projects, model.Project{Dir: p.Project, Ecosystem: p.Ecosystem})
	}
	c := newCollector(in)
	sites := c.containerSites()
	for _, p := range in.Projects {
		c.attachContainers(p, model.RuntimeOfEcosystem(p.Ecosystem), sites)
	}
	c.trimDeclarations()
	derived := map[string]model.RuntimeDeclaration{}
	for _, d := range c.declarations {
		derived[d.ID] = d
	}
	return derived
}
