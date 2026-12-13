package lifecycle

import (
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// container is one platform image that names a runtime, with the line read from its tag or, for
// a stage alias, from the stage it names.
type container struct {
	image                  model.PlatformImage
	runtime, text          string
	environment, stageRole string
	serverRole             string
	n                      norm
}

var runtimeRepositories = map[string]string{"node": "node", "python": "python", "php": "php"}

// containerSites lists every Dockerfile stage, Compose service and workflow job container whose
// image is a node, python or php image, in platform order.
func (c *collector) containerSites() []container {
	byID := map[string]model.PlatformImage{}
	incomplete := map[string]bool{}
	for _, image := range c.in.Images {
		byID[image.ID] = image
		if image.Source == "dockerfile" {
			if _, seen := incomplete[image.File]; !seen {
				incomplete[image.File] = true
			}
			if image.Role == "final" {
				incomplete[image.File] = false
			}
		}
	}
	aliases := map[string]string{}
	aliasText := map[string]string{}
	for _, alias := range c.in.Aliases {
		aliases[alias.ImageID], aliasText[alias.ImageID] = alias.Named, alias.Text
	}
	bases := map[string]string{}
	for _, base := range c.in.Bases {
		bases[base.ImageID] = base.Text
	}
	var sites []container
	for _, image := range c.in.Images {
		site := container{image: image}
		switch {
		case image.Source == "dockerfile":
			site.environment, site.stageRole = "build", "build"
			if image.Role == "final" {
				site.environment, site.stageRole = "runtime", "final"
			}
			if incomplete[image.File] {
				site.stageRole = "undetermined"
			}
		case image.Source == "compose":
			site.environment, site.stageRole = "runtime", "final"
		case image.Source == "github_actions" && image.Role == "job":
			site.environment = "ci"
		default:
			continue
		}
		resolved, text, ok := resolveStage(image, byID, aliases, aliasText, bases)
		if !ok {
			continue
		}
		site.runtime, site.text = resolved.runtime, text
		site.n, site.serverRole = resolved.n, resolved.serverRole
		if site.stageRole == "undetermined" {
			site.n.limits = append(slices.Clone(site.n.limits), "dockerfile_incomplete")
		}
		sites = append(sites, site)
	}
	return sites
}

type stageLine struct {
	runtime, serverRole string
	n                   norm
}

// resolveStage reads the runtime and line of an image, following stage aliases to the stage
// they name. It reports false for an image that names no node, python or php repository.
func resolveStage(image model.PlatformImage, byID map[string]model.PlatformImage, aliases, aliasText, bases map[string]string) (stageLine, string, bool) {
	text := displayReference(image)
	if image.State == "stage_alias" {
		text = aliasText[image.ID]
	}
	current := image
	for range 64 {
		switch current.State {
		case "stage_alias":
			named, known := byID[aliases[current.ID]]
			if !known {
				return stageLine{}, text, false
			}
			current = named
			continue
		case "unresolved":
			declared := bases[current.ID]
			runtime := repositoryRuntime(declared)
			if runtime == "" {
				return stageLine{}, text, false
			}
			if image.State != "stage_alias" {
				text = declared
			}
			n := norm{kind: "unresolved"}
			if strings.ContainsAny(declared, "${") {
				n.limits = []string{"variable_unresolved"}
			}
			return stageLine{runtime: runtime, serverRole: serverRole(runtime, declared), n: n}, text, true
		case "scratch":
			return stageLine{}, text, false
		}
		runtime := runtimeRepositories[path.Base(current.Repository)]
		if runtime == "" {
			return stageLine{}, text, false
		}
		return stageLine{runtime: runtime, serverRole: serverRole(runtime, current.Tag), n: containerTag(runtime, current.Tag)}, text, true
	}
	return stageLine{}, text, false
}

// displayReference is an image reference without Docker Hub's implied registry and namespace.
func displayReference(image model.PlatformImage) string {
	return strings.TrimPrefix(image.Reference, "docker.io/library/")
}

// repositoryRuntime is the runtime an unresolved reference's literal repository names, "" when
// the repository itself is an expression or names another image.
func repositoryRuntime(reference string) string {
	name, _, _ := strings.Cut(reference, "@")
	if colon := strings.LastIndexByte(name, ':'); colon > strings.LastIndexByte(name, '/') {
		name = name[:colon]
	}
	if strings.ContainsAny(name, "${}") {
		return ""
	}
	return runtimeRepositories[strings.ToLower(path.Base(name))]
}

var imageVersion = regexp.MustCompile(`^v?([0-9]+(?:\.[0-9]+){0,2})(?:-[A-Za-z0-9._-]+)?$`)

// containerTag maps an image tag to a line: a Node major or any major.minor is a line, a full
// release exact, and an alias, a bare Python or PHP major or no tag floating. A distribution
// suffix never changes the upstream line.
func containerTag(runtime, tag string) norm {
	floating := norm{kind: "floating", limits: []string{"floating_tag"}}
	parts := imageVersion.FindStringSubmatch(tag)
	if parts == nil {
		return floating
	}
	switch strings.Count(parts[1], ".") {
	case 0:
		if runtime != "node" {
			return floating
		}
		return lineOf(runtime, "line", parts[1])
	case 1:
		return lineOf(runtime, "line", parts[1])
	}
	return lineOf(runtime, "exact", parts[1])
}

// serverRole tells a PHP server image (-fpm, -apache) from a CLI image.
func serverRole(runtime, tag string) string {
	if runtime != "php" {
		return "none"
	}
	switch {
	case strings.Contains(tag, "fpm"), strings.Contains(tag, "apache"):
		return "server"
	case strings.Contains(tag, "cli"):
		return "cli"
	}
	return "none"
}

// attachContainers records the images of the project's runtime that apply to it: direct for
// an image in a file inside the project and nearest to it, indirect for one in an ancestor
// directory or in a repository workflow.
func (c *collector) attachContainers(p model.Project, runtime string, sites []container) {
	for _, s := range sites {
		if s.runtime != runtime {
			continue
		}
		image := s.image
		binding := "indirect"
		if dir := path.Dir(image.File); s.environment != "ci" {
			switch {
			case c.owner(dir, runtime) == p.Dir:
				binding = "direct"
			case dir == p.Dir || !within(dir, p.Dir):
				continue
			}
		}
		context := image.File
		if image.Source != "dockerfile" {
			context += "#" + image.Name
		}
		field := map[string]string{"dockerfile": "FROM", "compose": "image", "github_actions": "container"}[image.Source]
		d := site{project: p, runtime: runtime, source: "container_stage", file: image.File, line: image.Line, field: field,
			environment: s.environment, context: context, stageRole: s.stageRole, serverRole: s.serverRole,
			binding: binding, ref: "img:" + image.ID}
		n := s.n
		c.add(d, s.text, func(string) norm { return n })
	}
}

// owner is the nearest recognized project of the runtime whose directory contains dir.
func (c *collector) owner(dir, runtime string) string {
	best := ""
	for _, p := range c.in.Projects {
		if RuntimeOf(p.Ecosystem) == runtime && p.Status != "excluded" && within(p.Dir, dir) &&
			(best == "" || len(p.Dir) > len(best)) {
			best = p.Dir
		}
	}
	return best
}

// within reports whether child is dir or inside it; "." contains every path.
func within(dir, child string) bool {
	return dir == "." || child == dir || strings.HasPrefix(child, dir+"/")
}

var expression = regexp.MustCompile(`\$\{\{`)

// setupSteps records each workflow setup step of the project's runtime. Repository workflows
// bind every project of that runtime indirectly.
func (c *collector) setupSteps(p model.Project, runtime string) {
	for _, step := range c.in.Steps {
		if step.Runtime != runtime {
			continue
		}
		s := site{project: p, runtime: runtime, source: "setup_" + runtime, file: step.File, line: step.Line,
			field: "with." + step.Input, environment: "ci", context: step.File + "#" + step.Job, binding: "indirect"}
		c.add(s, step.Value, func(text string) norm {
			switch {
			case strings.HasSuffix(step.Input, "-file"):
				return norm{kind: "file_reference", limits: []string{"file_reference:" + text}}
			case step.Matrix != nil:
				n := matrixNorm(runtime, step.Matrix)
				if step.Include {
					n.limits = append(n.limits, "matrix_include_unsupported")
				}
				return n
			case step.Include:
				return norm{kind: "unresolved", limits: []string{"matrix_include_unsupported"}}
			case expression.MatchString(text):
				return norm{kind: "unresolved", limits: []string{"variable_unresolved"}}
			}
			return versionText(runtime, text)
		})
	}
}

// matrixNorm lists each matrix value's line. A matrix of exact releases is exact; any other
// finite matrix is a set of lines.
func matrixNorm(runtime string, values []string) norm {
	n := norm{kind: "exact"}
	for _, value := range values {
		item := versionText(runtime, value)
		n.lines = append(n.lines, item.lines...)
		n.limits = append(n.limits, item.limits...)
		if item.kind != "exact" {
			n.kind = "line"
		}
	}
	slices.SortFunc(n.lines, freshness.CompareLineKeys)
	n.lines = slices.Compact(n.lines)
	if len(n.lines) == 0 {
		n.kind = "unresolved"
	}
	return n
}

// observed records each measured release of the project's runtime.
func (c *collector) observed(p model.Project, runtime string) {
	for i, record := range c.in.Observed {
		if record.Project != p.Dir || record.Runtime != runtime {
			continue
		}
		s := site{project: p, runtime: runtime, source: "runtime_evidence", field: record.Flag,
			environment: "observed:" + record.Environment, binding: "observed", occurrence: i, recordSHA256: record.SHA256}
		c.add(s, record.Version, func(text string) norm { return lineOf(runtime, "exact", text) })
	}
}
