package lifecycle

import (
	"cmp"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/platform"
)

// The places that can state the runtime version of a project, in the order in which they are asked.
const (
	PlaceMeasured = "measured" // a release that was measured outside of the audit
	PlacePin      = "pin"      // a version file, or the version that the package manager obeys
	PlaceImage    = "image"    // the images in Dockerfiles and Compose files
	PlaceCI       = "ci"       // what the tests run on
	PlaceFloor    = "floor"    // the lowest version that the project allows
)

// reach says which declarations of a project are asked together.
type reach int

const (
	everywhere reach = iota // all of them, and each one has to name a version
	upward                  // directory by directory, from the project up, until one states a version. A pin ends at the first that has any
	nearest                 // only the nearest directory, from the project up, that has any, and each one has to name a version
)

// statedSource is one question of the order: these sources are asked together.
type statedSource struct {
	runtime, place string
	sources        []string
	files          []string // names or kinds of the files that can hold a version found nowhere else
	reach          reach
	field          string // only declarations of this field
	obeyed         bool   // the package manager obeys it, so the other files of its place do not have to agree
	lowest         bool   // of several releases of one line the lowest counts: each machine has the one that was measured there
}

var (
	imageFiles    = []string{"dockerfile", "compose"}
	workflowFiles = []string{"github_actions"}
)

// statedOrder is the order for every language. The rules in stated know no language and no source.
//
// composer.lock repeats the platform value of composer.json, and uv.lock, pylock.toml, poetry.lock and
// pdm.lock the range of pyproject.toml. So they are no files that close a place.
var statedOrder = []statedSource{
	{runtime: "node", place: PlaceMeasured, sources: []string{"runtime_evidence"}, lowest: true},
	{runtime: "node", place: PlacePin, reach: upward, sources: []string{"node_version_file", "nvmrc"}, files: []string{".node-version", ".nvmrc"}},
	{runtime: "node", place: PlaceImage, reach: nearest, sources: []string{"container_stage"}, files: imageFiles},
	{runtime: "node", place: PlaceCI, sources: []string{"setup_node", "container_stage"}, files: workflowFiles},
	{runtime: "node", place: PlaceFloor, reach: upward, sources: []string{"engines"}},

	{runtime: "php", place: PlaceMeasured, sources: []string{"runtime_evidence"}, lowest: true},
	// Composer obeys its platform value when it picks a release. Only a version manager reads .php-version.
	{runtime: "php", place: PlacePin, reach: upward, sources: []string{"composer_platform"}, files: []string{"composer.json"}, field: "config.platform.php", obeyed: true},
	{runtime: "php", place: PlacePin, reach: upward, sources: []string{"lock_platform_override"}, obeyed: true},
	{runtime: "php", place: PlacePin, reach: upward, sources: []string{"php_version_file"}, files: []string{".php-version"}},
	{runtime: "php", place: PlaceImage, reach: nearest, sources: []string{"container_stage"}, files: imageFiles},
	{runtime: "php", place: PlaceCI, sources: []string{"setup_php", "container_stage"}, files: workflowFiles},
	{runtime: "php", place: PlaceFloor, reach: upward, sources: []string{"composer_require"}},

	{runtime: "python", place: PlaceMeasured, sources: []string{"runtime_evidence"}, lowest: true},
	{runtime: "python", place: PlacePin, reach: upward, sources: []string{"python_version_file"}, files: []string{".python-version"}},
	{runtime: "python", place: PlacePin, reach: upward, sources: []string{"lock_requires_python"}, files: []string{"Pipfile.lock"}},
	{runtime: "python", place: PlaceImage, reach: nearest, sources: []string{"container_stage"}, files: imageFiles},
	{runtime: "python", place: PlaceCI, sources: []string{"setup_python", "container_stage"}, files: workflowFiles},
	{runtime: "python", place: PlaceFloor, reach: upward, sources: []string{"requires_python"}},
}

// Statement is the declaration that states the runtime version of a project. Place is "" when none does.
type Statement struct {
	Place, Version, Kind string // Kind is exact, line or floor
	Declaration          model.RuntimeDeclaration
	// Others are the project's other declarations that name another line or no single one.
	Others []OtherStatement
	// Ended is set when the project turned the version off, so nothing after that place is asked.
	Ended bool
	// Closed is the place in which something was not read before a version was found. That place and
	// the later ones state nothing. Only the floor is asked after it.
	Closed string
	// Newest is the newest line that the pins, the images and the floor of the project name, whatever states the version.
	// No target is below it. CI is not asked: it can be there for a tool only.
	Newest string
	// Oldest is the pin with the oldest line when the pins name different ones and so state nothing. The floor is
	// then not asked: the project uses one of those lines, and a floor is none of them.
	Oldest *Statement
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
	asked := make([][]model.RuntimeDeclaration, len(order))
	for i, s := range order {
		for _, d := range rows {
			if s.runtime == runtime && d.Project == project && d.Runtime == runtime && s.has(d) {
				asked[i] = append(asked[i], d)
			}
		}
	}
	out := inFiles(order, asked, limits, project, runtime, floor)
	if out.Ended { // a project that turned the version off has none, whatever was measured
		return out
	}
	for i, s := range order {
		if s.runtime != runtime || s.place != PlaceMeasured {
			continue
		}
		// Rule: files that state a newer version are ahead of what runs, when each pin and image does. It has to be
		// deployed, not upgraded. When one still names the version that runs, the next build brings that one back.
		if seen := s.ask(asked[i], limits, project); seen.Place != "" && (out.Place == "" || out.Place == PlaceFloor ||
			!newer(out.Version, seen.Version) || stillNamed(order, asked, project, runtime, out.Version, seen.Version)) {
			seen.Oldest = out.Oldest
			out = seen
		}
	}
	if out.Place != "" {
		out.Others = others(order, asked, out)
	}
	if out.Oldest != nil {
		out.Oldest.Others = others(order, asked, *out.Oldest)
	}
	for i, s := range order {
		if s.runtime == runtime && slices.Contains([]string{PlacePin, PlaceImage, PlaceFloor}, s.place) {
			for _, d := range s.governing(asked[i], project) {
				if lines := linesOf(d); len(lines) > 0 {
					out.Newest = newestLine(out.Newest, slices.MinFunc(lines, freshness.CompareLineKeys))
				}
			}
		}
	}
	return out
}

// stillNamed reports whether a pin or an image names the version that was measured, or an older one, beside a newer
// one that the files state.
func stillNamed(order []statedSource, asked [][]model.RuntimeDeclaration, project, runtime, stated, measured string) bool {
	for i, s := range order {
		if s.runtime == runtime && (s.place == PlacePin || s.place == PlaceImage) &&
			slices.ContainsFunc(s.governing(asked[i], project), func(d model.RuntimeDeclaration) bool {
				version, _ := namedVersion(d)
				agrees := !newer(version, stated) && !newer(stated, version) // 24 and 24.11.1
				return version != "" && !agrees && !newer(version, measured)
			}) {
			return true
		}
	}
	return false
}

// inFiles asks each place but the measured one.
func inFiles(order []statedSource, asked [][]model.RuntimeDeclaration, limits []string, project, runtime, floor string) Statement {
	var out Statement
	var oldest *Statement // of pins that name different lines
	for i, s := range order {
		if s.runtime != runtime || s.place == PlaceMeasured || s.place == PlacePin && oldest != nil {
			continue
		}
		if out.Place == "" && slices.ContainsFunc(asked[i], func(d model.RuntimeDeclaration) bool { return d.Kind == "disabled" }) {
			return Statement{Ended: true}
		}
		switch {
		case out.Place != "":
		case s.place == PlaceFloor:
			if floor != "" && oldest == nil {
				out.Place, out.Version, out.Kind = s.place, floor, "floor"
				if len(asked[i]) > 0 {
					out.Declaration = asked[i][0]
				}
			}
		case out.Closed == "":
			out = s.ask(asked[i], limits, project)
			if out.Place == PlacePin && !s.obeyed {
				out = withOtherPins(order, asked, i, out)
			}
			oldest = cmp.Or(oldest, out.Oldest)
		}
	}
	out.Oldest = oldest
	return out
}

// withOtherPins compares the answer of question i with the later questions of the same place. All files of one place have to
// name one line. When one names another line, the place states nothing.
func withOtherPins(order []statedSource, asked [][]model.RuntimeDeclaration, i int, answer Statement) Statement {
	line, rows := answer.Declaration.Normalized[0], []model.RuntimeDeclaration{answer.Declaration}
	for j := i + 1; j < len(order); j++ {
		if order[j].runtime == order[i].runtime && order[j].place == order[i].place {
			rows = append(rows, asked[j]...)
		}
	}
	if !slices.ContainsFunc(rows, func(d model.RuntimeDeclaration) bool {
		version, _ := namedVersion(d)
		return version != "" && d.Normalized[0] != line
	}) {
		return answer
	}
	return Statement{Oldest: oldestNamed(answer.Place, rows)}
}

func newestLine(a, b string) string {
	if freshness.CompareLineKeys(a, b) < 0 {
		return b
	}
	return a
}

// newer compares two versions as far as both go: 24.1.0 is not newer than 24, because 24 can be each of its releases.
func newer(a, b string) bool {
	left, right := versionStart.FindStringSubmatch(a), versionStart.FindStringSubmatch(b)
	if left == nil || right == nil {
		return false
	}
	x, y := strings.Split(left[1], "."), strings.Split(right[1], ".")
	n := min(len(x), len(y))
	return freshness.CompareLineKeys(strings.Join(x[:n], "."), strings.Join(y[:n], ".")) > 0
}

// has reports whether the question is about a declaration. An image in a file has a role there, and
// the image of a CI job has none.
func (s statedSource) has(d model.RuntimeDeclaration) bool {
	return slices.Contains(s.sources, d.Source) && (s.field == "" || s.field == d.Field) &&
		(s.place == PlaceImage) == (d.StageRole != "")
}

// ask gives the answer of one question. A file that was not read can name any version, so the question
// has no answer when it meets one before it has a version.
func (s statedSource) ask(rows []model.RuntimeDeclaration, limits []string, project string) Statement {
	if s.reach == everywhere {
		if s.unread(limits, "") {
			return Statement{Closed: s.place}
		}
		return s.answer(rows)
	}
	for _, dir := range selfAndAncestors(project) {
		if s.unread(limits, dir) {
			return Statement{Closed: s.place}
		}
		here := s.in(rows, dir)
		if out := s.answer(here); out.Place != "" || len(here) > 0 && (s.reach == nearest || s.place == PlacePin) {
			return out
		}
	}
	return Statement{}
}

// unread reports whether a file of this question was not read, in the directory or, for a question that
// asks everywhere, in any. A limit without a name can stand for each file that the search has to find. A
// version file has a fixed place, and Audit looks there itself.
func (s statedSource) unread(limits []string, dir string) bool {
	return slices.ContainsFunc(limits, func(limit string) bool {
		if limit == limitDiscovery || limit == limitDeclarations {
			return s.reach != upward && len(s.files) > 0
		}
		file, named := strings.CutPrefix(limit, limitUnreadable)
		return named && slices.Contains(s.files, cmp.Or(platform.FileKind(file), path.Base(file))) &&
			(s.reach == everywhere || path.Dir(file) == dir)
	})
}

// in has the declarations of one directory that a question asks. A Dockerfile whose last stage is an image of the
// runtime answers with that one, and its earlier stages are not asked.
func (s statedSource) in(rows []model.RuntimeDeclaration, dir string) []model.RuntimeDeclaration {
	final := map[string]bool{}
	for _, d := range rows {
		final[d.File] = final[d.File] || d.StageRole == "final"
	}
	var out []model.RuntimeDeclaration
	for _, d := range rows {
		if path.Dir(d.File) == dir && (d.StageRole != "build" || !final[d.File]) {
			out = append(out, d)
		}
	}
	return out
}

// governing has the declarations of the nearest directory, from the project up, that has any.
func (s statedSource) governing(rows []model.RuntimeDeclaration, project string) []model.RuntimeDeclaration {
	for _, dir := range selfAndAncestors(project) {
		if here := s.in(rows, dir); len(here) > 0 {
			return here
		}
	}
	return nil
}

// answer gives the version that the declarations name together. They have to name one line. The only
// release among them counts, else the line, and of several that were measured the lowest. An image or a setup step that names no version can use any, so
// there every one has to name it. A pin that names none leaves the other files of its place. Of a version file with
// several lines the first one counts, as version managers read it.
func (s statedSource) answer(rows []model.RuntimeDeclaration) Statement {
	out := Statement{Place: s.place}
	var line string
	releases, texts := map[string]bool{}, map[string]bool{}
	var counted []model.RuntimeDeclaration
	open := map[string]bool{} // the files that name no single version
	for _, d := range rows {
		if d.Environment == "local" && slices.ContainsFunc(counted, func(c model.RuntimeDeclaration) bool { return c.File == d.File }) {
			continue
		}
		counted = append(counted, d)
		if version, _ := namedVersion(d); version == "" {
			open[d.File] = true
		}
	}
	if s.reach != upward && len(open) > 0 {
		return Statement{}
	}
	for _, d := range counted {
		if open[d.File] {
			continue
		}
		version, exact := namedVersion(d)
		if line != "" && line != d.Normalized[0] {
			if s.place == PlacePin {
				return Statement{Oldest: oldestNamed(s.place, counted)}
			}
			return Statement{}
		}
		texts[version] = true
		if line == "" || exact && len(releases) == 0 || s.lowest && newer(out.Version, version) {
			out.Declaration, out.Version = d, version
		}
		if line = d.Normalized[0]; exact {
			releases[version] = true
		}
	}
	switch {
	case line == "":
		return Statement{}
	case len(releases) == 1, s.lowest:
		out.Kind = "exact"
	default:
		out.Kind = "line"
		if len(texts) > 1 {
			out.Version = line
		}
	}
	return out
}

// namedLines gives the version lines that a declaration names, one or those of a matrix. It is empty when the
// declaration is a range, or when it can name another line too.
func namedLines(d model.RuntimeDeclaration) []string {
	if d.Kind != "exact" && d.Kind != "line" || slices.ContainsFunc(d.Limits, func(limit string) bool {
		return limit != "platform_check_disabled" // it says nothing about the version
	}) {
		return nil
	}
	return d.Normalized
}

// Named is what a declaration says for certain about the version of a runtime: the lines that it names, or the range
// that it allows. For a range, Lines has the lowest line that it allows, where that is known.
type Named struct {
	Place, Range string
	Lines        []string
	Declaration  model.RuntimeDeclaration
}

// rangeKinds are the kinds of a declaration that is a range of versions.
var rangeKinds = []string{"range", "floor", "missing_minimum"}

// NamedIn lists the declarations of a project that name version lines or a range, in the order in which Stated asks for
// them. One that names nothing for certain is left out.
func NamedIn(rows []model.RuntimeDeclaration, project string) []Named {
	var out []Named
	for _, s := range statedOrder {
		for _, d := range rows {
			if d.Project != project || d.Runtime != s.runtime || !s.has(d) {
				continue
			}
			n := Named{Place: s.place, Lines: namedLines(d), Declaration: d}
			if slices.Contains(rangeKinds, d.Kind) {
				n.Range, n.Lines = d.Text(), linesOf(d)
				if specifier, ok := PythonRequires(d); ok {
					n.Range = specifier
				}
			}
			if n.Range != "" || len(n.Lines) > 0 {
				out = append(out, n)
			}
		}
	}
	return out
}

// linesOf gives the lines that a declaration names or, for a range, those that it allows, where they are known.
func linesOf(d model.RuntimeDeclaration) []string {
	if slices.Contains(rangeKinds, d.Kind) {
		return d.Normalized
	}
	return namedLines(d)
}

// oldestNamed gives the declaration of the oldest line among those that name one.
func oldestNamed(place string, rows []model.RuntimeDeclaration) *Statement {
	var oldest *Statement
	for _, d := range rows {
		version, exact := namedVersion(d)
		if version == "" || oldest != nil && freshness.CompareLineKeys(d.Normalized[0], oldest.Declaration.Normalized[0]) >= 0 {
			continue
		}
		oldest = &Statement{Place: place, Version: version, Kind: "line", Declaration: d}
		if exact {
			oldest.Kind = "exact"
		}
	}
	return oldest
}

// versionStart is the version at the start of a text, after an operator or a v.
var versionStart = regexp.MustCompile(`^[=v\s]*([0-9]+(?:\.[0-9]+){0,2})([A-Za-z0-9]*)`)

// namedVersion gives the one version that a declaration names, and whether it is one release. It is
// "" when the declaration names several lines, a range or something that was not read.
func namedVersion(d model.RuntimeDeclaration) (version string, exact bool) {
	if len(namedLines(d)) != 1 {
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

// others lists what a reader has to see beside the version, in the order of the places.
func others(order []statedSource, asked [][]model.RuntimeDeclaration, chosen Statement) []OtherStatement {
	line := strings.Join(chosen.Declaration.Normalized, " ")
	var out []OtherStatement
	seen := map[[3]string]bool{}
	for i, s := range order {
		for _, d := range asked[i] {
			version, _ := namedVersion(d)
			key := [3]string{s.place, d.File, d.Text()}
			if d.ID == chosen.Declaration.ID || version != "" && d.Normalized[0] == line || seen[key] {
				continue
			}
			seen[key] = true
			out = append(out, OtherStatement{Place: s.place, Declaration: d})
		}
	}
	return out
}

// hasOrder reports whether the version of a runtime is looked for.
func hasOrder(runtime string) bool {
	return slices.ContainsFunc(statedOrder, func(s statedSource) bool { return s.runtime == runtime })
}
