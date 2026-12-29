package lifecycle

import (
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/platform"
)

// The places that can state the runtime version of a project, in the order in which they are asked.
const (
	PlacePin         = "pin"          // a version file, or the version that the package manager obeys
	PlaceImageRuns   = "image_runs"   // the image of the stage or service that runs
	PlaceImageBuilds = "image_builds" // the image of an earlier stage
	PlaceCI          = "ci"           // what the tests run on
	PlaceFloor       = "floor"        // the lowest version that the project allows
	PlaceMeasured    = "measured"     // a release that was measured outside of the audit
)

// reach says which declarations of a project are asked together.
type reach int

const (
	everywhere reach = iota // all of them, and each one has to name a version
	upward                  // directory by directory, from the project up, until one states a version
	nearest                 // only the nearest directory, from the project up, that has any
)

// statedSource is one question of the order: these sources are asked together.
type statedSource struct {
	runtime, place string
	sources        []string
	reach          reach
	field          string // only declarations of this field
	stage          string // only images with this role in their file; "" for every other declaration
}

// statedOrder is the order for every language. The rules in stated know no language and no source.
var statedOrder = []statedSource{
	{runtime: "node", place: PlacePin, reach: upward, sources: []string{"node_version_file", "nvmrc"}},
	{runtime: "node", place: PlaceImageRuns, reach: nearest, sources: []string{"container_stage"}, stage: "final"},
	{runtime: "node", place: PlaceImageBuilds, reach: nearest, sources: []string{"container_stage"}, stage: "build"},
	{runtime: "node", place: PlaceCI, sources: []string{"setup_node", "container_stage"}},
	{runtime: "node", place: PlaceFloor, reach: upward, sources: []string{"engines"}},
	{runtime: "node", place: PlaceMeasured, sources: []string{"runtime_evidence"}},

	// Composer obeys its platform value when it picks a release. Only a version manager reads .php-version.
	{runtime: "php", place: PlacePin, reach: upward, sources: []string{"composer_platform"}, field: "config.platform.php"},
	{runtime: "php", place: PlacePin, reach: upward, sources: []string{"lock_platform_override"}},
	{runtime: "php", place: PlacePin, reach: upward, sources: []string{"php_version_file"}},
	{runtime: "php", place: PlaceImageRuns, reach: nearest, sources: []string{"container_stage"}, stage: "final"},
	{runtime: "php", place: PlaceImageBuilds, reach: nearest, sources: []string{"container_stage"}, stage: "build"},
	{runtime: "php", place: PlaceCI, sources: []string{"setup_php", "container_stage"}},
	{runtime: "php", place: PlaceFloor, reach: upward, sources: []string{"composer_require"}},
	{runtime: "php", place: PlaceMeasured, sources: []string{"runtime_evidence"}},

	{runtime: "python", place: PlacePin, reach: upward, sources: []string{"python_version_file"}},
	{runtime: "python", place: PlacePin, reach: upward, sources: []string{"lock_requires_python"}},
	{runtime: "python", place: PlaceImageRuns, reach: nearest, sources: []string{"container_stage"}, stage: "final"},
	{runtime: "python", place: PlaceImageBuilds, reach: nearest, sources: []string{"container_stage"}, stage: "build"},
	{runtime: "python", place: PlaceCI, sources: []string{"setup_python", "container_stage"}},
	{runtime: "python", place: PlaceFloor, reach: upward, sources: []string{"requires_python"}},
	{runtime: "python", place: PlaceMeasured, sources: []string{"runtime_evidence"}},
}

// Statement is the declaration that states the runtime version of a project. Place is "" when none does.
type Statement struct {
	Place, Version, Kind string // Kind is exact, line or floor
	Declaration          model.RuntimeDeclaration
	// Others are the project's other declarations that name another line or no single one.
	Others []OtherStatement
	// Ended is set when the project turned the version off, so nothing after that place is asked.
	Ended bool
}

// OtherStatement is a declaration that does not state the version, and its place.
type OtherStatement struct {
	Place       string
	Declaration model.RuntimeDeclaration
}

// Stated asks the places in order which version of the runtime a project uses. It reads the saved
// declarations and limits only, so a replay gives the same answer. A saved declaration keeps the line
// of a lower bound and not its release, so the caller gives the floor, "" when there is none.
func Stated(rows []model.RuntimeDeclaration, limits []string, project, runtime, floor string) Statement {
	return stated(statedOrder, rows, limits, project, runtime, floor)
}

func stated(order []statedSource, rows []model.RuntimeDeclaration, limits []string, project, runtime, floor string) Statement {
	var out Statement
	gap := gapsOf(limits)
	asked := make([][]model.RuntimeDeclaration, len(order))
	for i, s := range order {
		if s.runtime != runtime {
			continue
		}
		for _, d := range rows {
			if d.Project == project && d.Runtime == runtime && s.has(d) {
				asked[i] = append(asked[i], d)
			}
		}
		if out.Place != "" {
			continue
		}
		if s.place == PlaceFloor {
			if floor != "" {
				out = Statement{Place: s.place, Version: floor, Kind: "floor"}
				if len(asked[i]) > 0 {
					out.Declaration = asked[i][0]
				}
			}
			continue
		}
		if slices.ContainsFunc(asked[i], func(d model.RuntimeDeclaration) bool { return d.Kind == "disabled" }) {
			return Statement{Ended: true}
		}
		out = s.ask(asked[i], project, gap)
	}
	if out.Place != "" {
		out.Others = others(order, asked, out)
	}
	return out
}

// has reports whether the question is about a declaration. An image in a file has a role there, and
// the image of a CI job has none.
func (s statedSource) has(d model.RuntimeDeclaration) bool {
	return slices.Contains(s.sources, d.Source) && (s.field == "" || s.field == d.Field) &&
		(s.stage == "") == (d.StageRole == "")
}

func (s statedSource) ask(rows []model.RuntimeDeclaration, project string, gap gaps) Statement {
	if s.reach == everywhere {
		if s.place == PlaceCI && (gap.any || gap.workflow) {
			return Statement{}
		}
		return s.answer(rows)
	}
	if s.reach == nearest && gap.any {
		return Statement{}
	}
	for _, dir := range selfAndAncestors(project) {
		var here []model.RuntimeDeclaration
		for _, d := range rows {
			if path.Dir(d.File) == dir {
				here = append(here, d)
			}
		}
		if s.reach == upward {
			if out := s.answer(here); out.Place != "" {
				return out
			}
			continue
		}
		if gap.images[dir] {
			return Statement{}
		}
		if len(here) > 0 {
			return s.answer(slices.DeleteFunc(here, func(d model.RuntimeDeclaration) bool { return d.StageRole != s.stage }))
		}
	}
	return Statement{}
}

// answer gives the version that the declarations name together. They have to name one line. The only
// release among them counts, else the line. Of a version file with several lines the first one counts,
// as version managers read it.
func (s statedSource) answer(rows []model.RuntimeDeclaration) Statement {
	out := Statement{Place: s.place}
	var line string
	releases, texts := map[string]bool{}, map[string]bool{}
	files := map[string]bool{}
	for _, d := range rows {
		if s.reach == upward && files[d.File] {
			continue
		}
		files[d.File] = true
		version, exact := namedVersion(d)
		if version == "" {
			if s.reach == everywhere {
				return Statement{}
			}
			continue
		}
		if line != "" && line != d.Normalized[0] {
			return Statement{}
		}
		texts[version] = true
		if line == "" || exact && len(releases) == 0 {
			out.Declaration, out.Version = d, version
		}
		if line = d.Normalized[0]; exact {
			releases[version] = true
		}
	}
	switch {
	case line == "":
		return Statement{}
	case len(releases) == 1:
		out.Kind = "exact"
	default:
		out.Kind = "line"
		if len(texts) > 1 {
			out.Version = line
		}
	}
	return out
}

// versionStart is the version at the start of a text, after an operator or a v.
var versionStart = regexp.MustCompile(`^[=v\s]*([0-9]+(?:\.[0-9]+){0,2})([A-Za-z0-9]*)`)

// namedVersion gives the one version that a declaration names, and whether it is one release. It is
// "" when the declaration names several lines, a range or something that was not read.
func namedVersion(d model.RuntimeDeclaration) (version string, exact bool) {
	if d.Kind != "exact" && d.Kind != "line" || len(d.Normalized) != 1 || slices.ContainsFunc(d.Limits, func(limit string) bool {
		return limit != "platform_check_disabled" // it says nothing about the version
	}) {
		return "", false
	}
	text := d.Text()
	if d.Source == "container_stage" {
		text = imageTagOf(text)
	}
	parts := versionStart.FindStringSubmatch(text)
	if line := d.Normalized[0]; parts == nil || parts[1] != line && !strings.HasPrefix(parts[1], line+".") {
		return line, false
	}
	if d.Kind == "exact" && strings.Count(parts[1], ".") == 2 {
		return parts[1] + parts[2], true
	}
	return parts[1], false
}

// imageTagOf is the tag of an image reference. A colon before the last slash belongs to the registry.
func imageTagOf(reference string) string {
	name, _, _ := strings.Cut(reference, "@")
	return name[strings.LastIndexByte(name, ':')+1:]
}

// others lists what a reader has to see beside the version, in the order of the places.
func others(order []statedSource, asked [][]model.RuntimeDeclaration, chosen Statement) []OtherStatement {
	line := strings.Join(chosen.Declaration.Normalized, " ")
	var out []OtherStatement
	seen := map[[3]string]bool{}
	for i, s := range order {
		for _, d := range asked[i] {
			version, _ := namedVersion(d)
			key := [3]string{s.place, d.File, d.Text()}
			if d.ID == chosen.Declaration.ID || version != "" && d.Normalized[0] == line || seen[key] || s.stage != "" && d.StageRole != s.stage {
				continue
			}
			seen[key] = true
			out = append(out, OtherStatement{Place: s.place, Declaration: d})
		}
	}
	return out
}

// gaps is what the audit did not read. A version there can be another one than the version that was read.
type gaps struct {
	any      bool // files or declarations that no limit names
	workflow bool
	images   map[string]bool // directories with an unread Dockerfile or Compose file
}

func gapsOf(limits []string) gaps {
	out := gaps{images: map[string]bool{}}
	for _, limit := range limits {
		if limit == limitDiscovery || limit == limitDeclarations {
			out.any = true
		}
		file, unread := strings.CutPrefix(limit, limitUnreadable)
		if !unread {
			continue
		}
		switch platform.FileKind(file) {
		case "dockerfile", "compose":
			out.images[path.Dir(file)] = true
		case "github_actions":
			out.workflow = true
		}
	}
	return out
}
