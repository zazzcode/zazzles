package lifecycle

import (
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/platform"
)

// container is one platform image that names a runtime, with the line read from its tag or, for
// a stage alias, from the stage it names.
type container struct {
	image                  model.PlatformImage
	runtime, text          string
	environment, stageRole string
	serverRole             string
	n                      norm
	occurrence             int
	dir, owner             string
}

var runtimeRepositories = map[string]string{"node": "node", "python": "python", "php": "php"}

// containerSites lists every Dockerfile stage, Compose service and workflow job container whose
// image is a node, python or php image, in platform order. An image that a build of Compose makes, a service of a
// job and the image of one docker run command are no such site: no project runs on them.
func (c *collector) containerSites() []container {
	incomplete := map[string]bool{}
	for _, image := range c.in.Images {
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
	built := map[string]bool{}
	for _, id := range c.in.Built {
		built[id] = true
	}
	var sites []container
	stages := map[string]stageLine{}
	occurrences := map[sourceLine]int{}
	owners := map[projectRuntime]string{}
	for _, image := range c.in.Images {
		location := sourceLine{image.File, image.Line}
		site := container{image: image, occurrence: occurrences[location]}
		occurrences[location]++
		switch {
		case image.Source == "dockerfile":
			site.environment, site.stageRole = "build", "build"
			if image.Role == "final" {
				site.environment, site.stageRole = "runtime", "final"
			}
			if incomplete[image.File] {
				site.stageRole = "undetermined"
			}
		case image.Source == "compose" && !built[image.ID]:
			site.environment, site.stageRole = "runtime", "final"
		case image.Source == "github_actions" && image.Role == "job" && image.Name != "":
			site.environment = "ci"
		default:
			continue
		}
		resolved, text := resolveStage(image, stages, aliases, aliasText, bases)
		if resolved.runtime == "" {
			continue
		}
		stages[image.ID] = resolved
		site.runtime, site.text = resolved.runtime, text
		if site.environment != "ci" {
			site.dir = path.Dir(image.File)
			key := projectRuntime{site.dir, site.runtime}
			owner, cached := owners[key]
			if !cached {
				owner = c.owner(site.dir, site.runtime)
				owners[key] = owner
			}
			site.owner = owner
		}
		site.n, site.serverRole = resolved.n, resolved.serverRole
		if image.State == "stage_alias" && resolved.n.kind != "unresolved" {
			site.n.resolves = resolved.text
		}
		if site.stageRole == "undetermined" {
			site.n.limits = append(slices.Clone(site.n.limits), "dockerfile_incomplete")
		}
		sites = append(sites, site)
	}
	return sites
}

type stageLine struct {
	runtime, serverRole string
	text                string // the reference of the image
	n                   norm
}

// resolveStage reads the runtime and line of an image. Platform order puts an alias after
// the earlier stage it uses, so a previously resolved stage also carries transitive aliases.
func resolveStage(image model.PlatformImage, stages map[string]stageLine, aliases, aliasText, bases map[string]string) (stageLine, string) {
	// The text comes first: a build argument can change an image that has a default.
	text, open := bases[image.ID]
	name := text
	switch {
	case open || image.State == "unresolved":
	case image.State == "stage_alias":
		return stages[aliases[image.ID]], aliasText[image.ID]
	case image.State == "scratch":
		return stageLine{}, ""
	default:
		name, text = image.Repository, displayReference(image)
	}
	runtime, n := runtimeRepositories[platform.ImageName(name)], norm{kind: "unresolved"}
	switch {
	case strings.ContainsAny(text, "${"):
		n.limits = []string{"variable_unresolved"}
	case officialImage(image.Repository, runtime):
		n = containerTag(runtime, image.Tag)
	}
	return stageLine{runtime: runtime, serverRole: serverRole(runtime, imageTagOf(text)), text: text, n: n}, text
}

// officialImage reports whether a repository is the image that the publisher of the runtime names after it, on any
// registry. A mirror keeps its path, library/node. Its tag is the version of the runtime. The tag of shop/node
// counts the releases of that image.
func officialImage(repository, runtime string) bool {
	_, name, _ := strings.Cut(repository, "/")
	return name != "" && name == runtime || strings.HasSuffix(repository, "/library/"+runtime)
}

// displayReference is an image reference without Docker Hub's implied registry and namespace.
func displayReference(image model.PlatformImage) string {
	return strings.TrimPrefix(image.Reference, "docker.io/library/")
}

// imageTagOf is the tag of an image reference, "" when it has none.
func imageTagOf(reference string) string {
	_, tag, _ := platform.SplitImage(reference)
	return strings.TrimPrefix(tag, ":")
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
		if s.environment != "ci" {
			switch {
			case s.owner == p.Dir:
				binding = "direct"
			case s.dir == p.Dir || !within(s.dir, p.Dir):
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
			binding: binding, occurrence: s.occurrence, ref: "img:" + image.ID}
		n := s.n
		c.add(d, s.text, func(string) norm { return n })
	}
}

// owner is the nearest recognized project of the runtime whose directory contains dir.
func (c *collector) owner(dir, runtime string) string {
	for {
		if c.projects[projectRuntime{dir, runtime}] {
			return dir
		}
		if dir == "." || dir == "" {
			return ""
		}
		parent := path.Dir(dir)
		if parent == dir {
			return ""
		}
		dir = parent
	}
}

// within reports whether child is dir or inside it; "." contains every path.
func within(dir, child string) bool {
	return dir == "." || child == dir || strings.HasPrefix(child, dir+"/")
}

var expression = regexp.MustCompile(`\$\{\{`)

// setupSteps records each workflow setup step of the project's runtime. Repository workflows
// bind every project of that runtime indirectly.
func (c *collector) setupSteps(p model.Project, runtime string) {
	occurrences := map[sourceLine]int{}
	for _, step := range c.in.Steps {
		// A step that names no version can hide one, which matters where the order asks for it.
		if step.Runtime != runtime || step.Input == "" && !hasOrder(runtime) {
			continue
		}
		location := sourceLine{step.File, step.Line}
		source, field := "setup_"+runtime, "with."+step.Input
		switch {
		case step.AzureTask:
			source, field = "azure_task", "inputs."+step.Input
		case step.Input == "":
			field = "uses"
		}
		s := site{project: p, runtime: runtime, source: source, file: step.File, line: step.Line, occurrence: occurrences[location],
			field: field, environment: "ci", context: step.File + "#" + step.Job, binding: "indirect"}
		occurrences[location]++
		c.add(s, step.Value, func(text string) norm {
			switch {
			case strings.HasSuffix(step.Input, "-file"):
				return norm{kind: "file_reference", limits: []string{"file_reference:" + text}}
			case step.Matrix != nil:
				n := matrixNorm(runtime, step.Matrix)
				if step.Include {
					n.limits = append(n.limits, "matrix_include_unsupported")
				} else if len(step.Matrix) == 1 && len(step.Matrix[0]) <= textLimit && (n.kind == "exact" || n.kind == "line") {
					n.resolves = strings.TrimSpace(step.Matrix[0])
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
		if item.kind == "floating" {
			item.limits = append(item.limits, "floating_tag")
		}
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
