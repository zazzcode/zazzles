package lifecycle

import (
	"encoding/json"
	"fmt"
	"path"
	"strings"

	"github.com/pelletier/go-toml/v2"
	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// versionFiles reads the nearest directory, from the project up to the target root, that holds
// any of the named version files: every line of that directory's files, direct in the project
// and inherited from an ancestor, as pyenv and phpenv walk up. For Node the walk keeps more: it
// passes a directory whose files bind no exact release and also reads the nearest one that binds
// one, for the table of runtimes. The version of the project does not come from there, see ask.
// A directory whose files name nothing leaves no declaration, so there the walk stops, as it does
// at a file that was not read.
func (c *collector) versionFiles(p model.Project, runtime string, files [][2]string) {
	for depth, dir := range selfAndAncestors(p.Dir) {
		found, unreadable, pin, pins, stated := false, false, "", 0, 0
		for _, file := range files {
			rel := path.Join(dir, file[0])
			facts := c.versionFile(rel, runtime, c.ancestorUses[projectRuntime{dir, runtime}] > 1)
			found = found || facts.present
			unreadable = unreadable || facts.present && !facts.readable
			if facts.pin != "" && facts.pin != pin {
				pin, pins = facts.pin, pins+1
			}
			binding := "direct"
			if depth > 0 {
				binding = "inherited"
			}
			stated += len(facts.values)
			for _, value := range facts.values {
				s := site{project: p, runtime: runtime, source: file[1], file: rel, line: value.line,
					environment: "local", binding: binding}
				c.addNormalized(s, value.text, value.n)
			}
		}
		if found && (runtime != "node" || unreadable || pins == 1 || stated == 0) {
			return
		}
	}
}

type pinDeclaration struct {
	line int
	text string
	n    norm
}

type versionFileFacts struct {
	present, readable bool
	pin               string
	values            []pinDeclaration
}

func (c *collector) versionFile(rel, runtime string, shared bool) versionFileFacts {
	if facts, cached := c.versionCache[rel]; cached {
		return facts
	}
	data, readable, present := c.lookup(rel)
	facts := versionFileFacts{present: present, readable: readable}
	if readable {
		content := string(data)
		if version := strings.TrimSpace(content); model.IsStableVersion(version) {
			facts.pin = version
		}
		line := 0
		for text := range strings.SplitSeq(content, "\n") {
			line++
			text, _, _ = strings.Cut(text, "#")
			text, stated := versionEntry(path.Base(rel), strings.TrimSpace(text))
			if text == "" || !stated {
				continue
			}
			// Later lines of the same file cannot survive the global cap ahead of these.
			if len(facts.values) == declarationCap {
				c.truncated = true
				break
			}
			text, n := normalizeDeclaration(text, func(text string) norm { return versionText(runtime, text) })
			facts.values = append(facts.values, pinDeclaration{line: line, text: text, n: n})
			if runtime == "node" {
				break
			}
		}
	}
	if name := path.Base(rel); readable && (name == ".sdkmanrc" || name == ".tool-versions") {
		// A file of several tools that names no Java does not end the walk up.
		facts.present = len(facts.values) > 0
	}
	if shared {
		c.versionCache[rel] = facts
	}
	return facts
}

type engineFacts struct {
	pinDeclaration
	declared bool
}

func (c *collector) nodeEngine(rel string, shared bool) engineFacts {
	if facts, cached := c.engineCache[rel]; cached {
		return facts
	}
	var facts engineFacts
	if data, ok := c.read(rel); ok {
		var manifest struct {
			Engines map[string]json.RawMessage `json:"engines"`
		}
		var engine string
		err := json.Unmarshal(data, &manifest)
		if declared, ok := manifest.Engines["node"]; ok && err == nil {
			err = json.Unmarshal(declared, &engine)
		}
		if err != nil {
			c.limits = append(c.limits, limitUnreadable+rel)
		} else if strings.TrimSpace(engine) != "" {
			text, n := normalizeDeclaration(engine, enginesNorm)
			facts = engineFacts{pinDeclaration{line: lineAfter(data, `"engines"`, `"node"`), text: text, n: n}, true}
		}
	}
	if shared {
		c.engineCache[rel] = facts
	}
	return facts
}

// node reads .nvmrc and .node-version, and engines.node from the project's package.json or,
// when it declares none, the nearest ancestor's, as Node binding reads them.
func (c *collector) node(p model.Project) {
	c.versionFiles(p, "node", [][2]string{{".nvmrc", "nvmrc"}, {".node-version", "node_version_file"}})
	for depth, dir := range selfAndAncestors(p.Dir) {
		rel := path.Join(dir, "package.json")
		engine := c.nodeEngine(rel, c.ancestorUses[projectRuntime{dir, "node"}] > 1)
		if !engine.declared {
			continue
		}
		binding := "direct"
		if depth > 0 {
			binding = "inherited"
		}
		s := site{project: p, runtime: "node", source: "engines", file: rel, field: "engines.node",
			line: engine.line, environment: "project", binding: binding}
		c.addNormalized(s, engine.text, engine.n)
		return
	}
}

type pyproject struct {
	Project struct {
		RequiresPython *string `toml:"requires-python"`
	} `toml:"project"`
	Tool struct {
		Poetry struct {
			Dependencies map[string]any `toml:"dependencies"`
		} `toml:"poetry"`
		UV struct {
			Environments any `toml:"environments"`
		} `toml:"uv"`
	} `toml:"tool"`
}

// python reads pyproject.toml, .python-version, the project's lock metadata and the detector
// pass's interpreter markers.
func (c *collector) python(p model.Project, markers *model.PythonMarkers) {
	direct := func(source, file, field, environment string, line int) site {
		return site{project: p, runtime: "python", source: source, file: file, field: field, line: line,
			environment: environment, binding: "direct"}
	}
	rel := path.Join(p.Dir, "pyproject.toml")
	if data, ok := c.read(rel); ok {
		var manifest pyproject
		if toml.Unmarshal(data, &manifest) != nil {
			c.limits = append(c.limits, limitUnreadable+rel)
		} else {
			if spec := manifest.Project.RequiresPython; spec != nil {
				c.add(direct("requires_python", rel, "project.requires-python", "project", lineAfter(data, "requires-python")),
					*spec, c.withSchedule(pythonSpecifier))
			}
			if spec, ok := manifest.Tool.Poetry.Dependencies["python"].(string); ok {
				c.add(direct("poetry_python", rel, "tool.poetry.dependencies.python", "project", lineAfter(data, "[tool.poetry.dependencies]", "python")),
					spec, c.withSchedule(poetrySpecifier))
			}
			c.uvEnvironments(p, rel, data, manifest.Tool.UV.Environments)
		}
	}
	c.versionFiles(p, "python", [][2]string{{".python-version", "python_version_file"}})
	c.pythonLocks(p)
	if markers != nil {
		s := site{project: p, runtime: "python", source: "detector_interpreter", field: "python_markers.version",
			environment: "audit_tool", binding: "detector"}
		c.add(s, markers.Version, detectorVersion)
	}
}

func (c *collector) uvEnvironments(p model.Project, rel string, data []byte, environments any) {
	var markers []string
	switch value := environments.(type) {
	case string:
		markers = []string{value}
	case []any:
		for _, item := range value {
			if marker, ok := item.(string); ok {
				markers = append(markers, marker)
			}
		}
	}
	for i, marker := range markers {
		s := site{project: p, runtime: "python", source: "environment_marker", file: rel, field: "tool.uv.environments",
			line: lineAfter(data, "environments"), occurrence: i, environment: "lock", binding: "direct"}
		c.add(s, marker, c.withSchedule(environmentMarker))
	}
}

// pythonLocks reads the Python metadata each supported lock format records.
func (c *collector) pythonLocks(p model.Project) {
	lock := func(source, file, field, text string, line int, normalize func(string) norm) {
		s := site{project: p, runtime: "python", source: source, file: file, field: field, line: line,
			environment: "lock", binding: "direct"}
		c.add(s, text, normalize)
	}
	for _, name := range []string{"uv.lock", "pylock.toml", "poetry.lock", "pdm.lock"} {
		rel := path.Join(p.Dir, name)
		data, ok := c.read(rel)
		if !ok {
			continue
		}
		var document struct {
			RequiresPython string `toml:"requires-python"`
			Metadata       struct {
				Python  string `toml:"python-versions"`
				Targets []struct {
					Python         string `toml:"requires_python"`
					Platform       string `toml:"platform"`
					Implementation string `toml:"implementation"`
				} `toml:"targets"`
			} `toml:"metadata"`
		}
		if toml.Unmarshal(data, &document) != nil {
			c.limits = append(c.limits, limitUnreadable+rel)
			continue
		}
		locations := pythonLockLocations(data)
		switch name {
		case "uv.lock", "pylock.toml":
			if spec := document.RequiresPython; spec != "" {
				lock("lock_requires_python", rel, "requires-python", spec, locations.root, c.withSchedule(lockSpecifier))
			}
		case "poetry.lock":
			if spec := document.Metadata.Python; spec != "" {
				lock("lock_requires_python", rel, "metadata.python-versions", spec, locations.poetry, c.withSchedule(poetrySpecifier))
			}
		case "pdm.lock":
			for i, target := range document.Metadata.Targets {
				if target.Python == "" {
					continue
				}
				source, marker := "lock_requires_python", ""
				if target.Platform != "" || target.Implementation != "" {
					source, marker = "environment_marker", model.CleanText(strings.Join([]string{target.Platform, target.Implementation}, " "))
				}
				s := site{project: p, runtime: "python", source: source, file: rel, field: "metadata.targets.requires_python",
					line: locations.targetLine(i), occurrence: i, environment: "lock", binding: "direct"}
				c.add(s, target.Python, func(text string) norm {
					n := lockSpecifier(text, c.in.Schedule)
					n.marker = marker
					return n
				})
			}
		}
	}
	rel := path.Join(p.Dir, "Pipfile.lock")
	if data, ok := c.read(rel); ok {
		var document struct {
			Meta struct {
				Requires struct {
					Version     string `json:"python_version"`
					FullVersion string `json:"python_full_version"`
				} `json:"requires"`
			} `json:"_meta"`
		}
		if json.Unmarshal(data, &document) != nil {
			c.limits = append(c.limits, limitUnreadable+rel)
			return
		}
		if v := document.Meta.Requires.FullVersion; v != "" {
			lock("lock_requires_python", rel, "_meta.requires.python_full_version", v, lineAfter(data, "python_full_version"), c.withSchedule(lockSpecifier))
		} else if v := document.Meta.Requires.Version; v != "" {
			lock("lock_requires_python", rel, "_meta.requires.python_version", v, lineAfter(data, "python_version"), c.withSchedule(lockSpecifier))
		}
	}
}

// php reads require.php, config.platform.php and config.platform-check from composer.json, the
// lock's platform override, and .php-version.
func (c *collector) php(p model.Project) {
	direct := func(source, file, field, environment string, line int) site {
		return site{project: p, runtime: "php", source: source, file: file, field: field, line: line,
			environment: environment, binding: "direct"}
	}
	rel := path.Join(p.Dir, "composer.json")
	if data, ok := c.read(rel); ok {
		var manifest struct {
			Require map[string]any `json:"require"`
			Config  struct {
				Platform      map[string]any `json:"platform"`
				PlatformCheck any            `json:"platform-check"`
			} `json:"config"`
		}
		if json.Unmarshal(data, &manifest) != nil {
			c.limits = append(c.limits, limitUnreadable+rel)
		} else {
			var limits []string
			if check := manifest.Config.PlatformCheck; check == false || check == "php-only" {
				limits = []string{"platform_check_disabled"}
			}
			constraint, hasRequirement := manifest.Require["php"].(string)
			if hasRequirement {
				c.add(direct("composer_require", rel, "require.php", "project", lineAfter(data, `"require"`, `"php"`)), constraint,
					withLimits(composerRequire, limits))
			}
			value, hasPlatform := manifest.Config.Platform["php"]
			if hasPlatform {
				text, _ := value.(string)
				if value == false {
					text = "false"
				}
				c.add(direct("composer_platform", rel, "config.platform.php", "platform", lineAfter(data, `"platform"`, `"php"`)), text,
					withLimits(composerPlatform, limits))
			}
			if len(limits) > 0 && !hasRequirement && !hasPlatform {
				c.add(direct("composer_platform", rel, "config.platform-check", "platform",
					lineAfter(data, `"config"`, `"platform-check"`)), fmt.Sprint(manifest.Config.PlatformCheck), composerPlatformCheck)
			}
		}
	}
	rel = path.Join(p.Dir, "composer.lock")
	if data, ok := c.read(rel); ok {
		var lock struct {
			Overrides map[string]any `json:"platform-overrides"`
		}
		if json.Unmarshal(data, &lock) != nil {
			c.limits = append(c.limits, limitUnreadable+rel)
		} else if value, present := lock.Overrides["php"]; present {
			text, _ := value.(string)
			if value == false {
				text = "false"
			}
			c.add(direct("lock_platform_override", rel, "platform-overrides.php", "platform", lineAfter(data, `"platform-overrides"`, `"php"`)), text, composerPlatform)
		}
	}
	c.versionFiles(p, "php", [][2]string{{".php-version", "php_version_file"}})
}

// withSchedule binds a normalizer that reads the schedule's lines to the capture's snapshot.
func (c *collector) withSchedule(normalize func(string, *freshness.Snapshot) norm) func(string) norm {
	return func(text string) norm { return normalize(text, c.in.Schedule) }
}

// withLimits adds declaration limits the site states to a normalizer's result.
func withLimits(normalize func(string) norm, limits []string) func(string) norm {
	return func(text string) norm {
		n := normalize(text)
		n.limits = append(n.limits, limits...)
		return n
	}
}
