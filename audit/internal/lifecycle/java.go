package lifecycle

import (
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/freshness"
	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/maven"
)

const javaRuntime = "java"

// vendorNotRead marks a Java row whose build could come from any publisher: Audit did not look
// for it, so the row states what OpenJDK does with the line.
const vendorNotRead = "not_read"

// RuntimeOf is the runtime of an ecosystem that the schedule lists, "" for any other. A bundle
// saved before Java was recorded has a snapshot without it and no rows for a Java project.
func RuntimeOf(ecosystem string, schedule *freshness.Snapshot) string {
	runtime := model.RuntimeOfEcosystem(ecosystem)
	if schedule != nil && schedule.Runtime(runtime) == nil {
		return ""
	}
	return runtime
}

// java reads the level the build compiles for and the version files of local tools.
func (c *collector) java(p model.Project, levels []maven.JavaLevel) {
	if p.Ecosystem == model.EcosystemMaven {
		c.mavenLevels(p, levels)
	} else {
		c.gradleLevels(p)
	}
	c.versionFiles(p, javaRuntime, [][2]string{{".java-version", "java_version_file"}, {".sdkmanrc", "sdkmanrc"},
		{".tool-versions", "tool_versions"}})
}

// mavenLevels records the level of each POM file of the project. Modules that inherit one value
// name the same place, which is recorded once.
func (c *collector) mavenLevels(p model.Project, levels []maven.JavaLevel) {
	seen := map[maven.JavaLevel]bool{}
	for _, level := range levels {
		if seen[level] {
			continue
		}
		seen[level] = true
		binding := "inherited"
		if within(p.Dir, path.Dir(level.File)) && !level.FromRegistry {
			binding = "direct"
		}
		s := site{project: p, runtime: javaRuntime, source: "maven_compiler", file: level.File, field: level.Field,
			line: level.Line, environment: "project", binding: binding, occurrence: len(seen)}
		c.add(s, level.Text, func(text string) norm {
			if text == "" {
				return norm{kind: "unresolved", limits: []string{"parent_not_read"}}
			}
			return javaLevel(text)
		})
	}
}

// javaLevel normalizes a compiler level: the oldest Java the code is built for, as a floor. The
// Java that runs the code can be newer.
func javaLevel(text string) norm {
	n := versionText(javaRuntime, text)
	switch n.kind {
	case "exact", "line":
		n.kind = "floor"
	case "floating":
		return norm{kind: "unsupported_syntax", limits: []string{"unsupported_syntax"}}
	}
	return n
}

var javaAliases = []string{"latest", "lts", "lts/*", "stable", "current", "default", "system"}

func javaVersionText(text string) norm {
	if slices.Contains(javaAliases, strings.ToLower(text)) {
		return norm{kind: "floating"}
	}
	if strings.ContainsAny(text, "$") {
		return norm{kind: "unresolved", limits: []string{"variable_unresolved"}}
	}
	kind := "line"
	if _, exact := freshness.JavaLine(text); exact {
		kind = "exact"
	}
	return lineOf(javaRuntime, kind, text)
}

// versionEntry is the Java version that one line of a version file states. .sdkmanrc and
// .tool-versions name a tool on each line; asdf takes the first of several versions.
func versionEntry(name, line string) (string, bool) {
	switch name {
	case ".sdkmanrc":
		tool, version, ok := strings.Cut(line, "=")
		return strings.TrimSpace(version), ok && strings.TrimSpace(tool) == "java"
	case ".tool-versions":
		fields := strings.Fields(line)
		if len(fields) < 2 || fields[0] != "java" {
			return "", false
		}
		return fields[1], true
	}
	return line, true
}

var (
	gradleToolchain = regexp.MustCompile(`\btoolchain\s*(?:\{[^{}]*?|\.\s*)\b(languageVersion)\s*(=|\.set\()[ \t]*([^\n;}]+)`)
	gradleLevel     = regexp.MustCompile(`\b(sourceCompatibility|targetCompatibility)\b(?:[ \t]*(=)|[ \t]|(\.set\())[ \t]*(["'$A-Za-z0-9][^\n;}=]*)`)
	gradleNumber    = regexp.MustCompile(`^(?:JavaLanguageVersion\.of\(\s*|JavaVersion\.toVersion\(\s*)?["']?([0-9]+(?:\.[0-9]+)*)["']?\s*\)?$`)
	gradleConstant  = regexp.MustCompile(`^(?:JavaVersion\.)?VERSION_([0-9]+(?:_[0-9]+)?)$`)
)

// gradleLevels reads the literal Java levels of the project's own build file. The toolchain is
// the Java that Gradle builds and tests with, so it is a line; a compatibility is a floor.
func (c *collector) gradleLevels(p model.Project) {
	for _, name := range []string{"build.gradle", "build.gradle.kts"} {
		rel := path.Join(p.Dir, name)
		data, ok := c.read(rel)
		if !ok {
			continue
		}
		text := withoutComments(string(data))
		add := func(source, field string, at, occurrence int, set bool, value string) {
			value = strings.TrimSpace(value)
			if set {
				value = strings.TrimSpace(strings.TrimSuffix(value, ")"))
			}
			s := site{project: p, runtime: javaRuntime, source: source, file: rel, field: field, occurrence: occurrence,
				line: strings.Count(text[:at], "\n") + 1, environment: "project", binding: "direct"}
			c.add(s, value, func(text string) norm { return gradleNorm(source, text) })
		}
		for i, m := range gradleToolchain.FindAllStringSubmatchIndex(text, -1) {
			add("gradle_toolchain", "java.toolchain.languageVersion", m[2], i, text[m[4]:m[5]] != "=", text[m[6]:m[7]])
		}
		for i, m := range gradleLevel.FindAllStringSubmatchIndex(text, -1) {
			add("gradle_compatibility", text[m[2]:m[3]], m[2], i, m[6] >= 0, text[m[8]:m[9]])
		}
	}
}

// gradleNorm reads a literal. Any other expression would have to be run, so it states no line.
func gradleNorm(source, text string) norm {
	version := ""
	if m := gradleNumber.FindStringSubmatch(text); m != nil {
		version = m[1]
	} else if m := gradleConstant.FindStringSubmatch(text); m != nil {
		version = strings.ReplaceAll(m[1], "_", ".")
	}
	if version == "" {
		return norm{kind: "unresolved", limits: []string{"variable_unresolved"}}
	}
	if source == "gradle_toolchain" {
		return versionText(javaRuntime, version)
	}
	return javaLevel(version)
}

// withoutComments blanks the comments of a Groovy or Kotlin text and keeps every offset. A quoted
// text is kept: "**/*.java" opens no comment.
func withoutComments(text string) string {
	out := []byte(text)
	quote := byte(0)
	for i := 0; i < len(out); i++ {
		switch b := out[i]; {
		case quote != 0:
			if b == '\\' {
				i++
			} else if b == quote || b == '\n' {
				quote = 0
			}
		case b == '"' || b == '\'':
			quote = b
		case b == '/' && i+1 < len(out) && (out[i+1] == '/' || out[i+1] == '*'):
			closing := "\n"
			if out[i+1] == '*' {
				closing = "*/"
			}
			end := len(out)
			if at := strings.Index(text[i+2:], closing); at >= 0 {
				end = i + 2 + at
				if closing == "*/" {
					end += 2
				}
			}
			for ; i < end; i++ {
				if out[i] != '\n' {
					out[i] = ' '
				}
			}
			i--
		}
	}
	return string(out)
}

// javaRow adds what only a Java row states: that the vendor was not read, and the pages that the
// status of its lines rests on. A row without a line names the page that lists the lines.
func javaRow(row *model.RuntimeRow, s *freshness.Snapshot) {
	row.Vendor = vendorNotRead
	add := func(line string) {
		source := s.LineSource(javaRuntime, line)
		if source == nil || source.Retrieved == nil {
			return
		}
		page := model.RuntimeSource{URL: source.URL, Retrieved: *source.Retrieved}
		if !slices.Contains(row.Sources, page) {
			row.Sources = append(row.Sources, page)
		}
	}
	for _, line := range row.Lines {
		add(line.Line)
	}
	if len(row.Lines) == 0 {
		add("")
	}
}
