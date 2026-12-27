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
			if level.Open != "" {
				return norm{kind: "unresolved", limits: []string{level.Open}}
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
	// gradleSetting is the closed list of names that are looked for, and gradleSets what follows one
	// that sets a level. Code that only reads a level has the name without it.
	gradleSetting = regexp.MustCompile(`\b(?:languageVersion|jvmToolchain|options\.release|(?:s|setS)ourceCompatibility|(?:t|setT)argetCompatibility)\b`)
	gradleSets    = regexp.MustCompile(`^(?:[ \t]*(?:=(?:[^=]|\z)|[("'])|\.set\(|[ \t]+[\w$])`)
	// gradleUnfinished is the end of a statement that goes on: a condition, or a header without its body.
	gradleUnfinished = regexp.MustCompile(`(?:^|[^\w.$])(?:if|for|while|else)$`)
	gradleValue      = regexp.MustCompile(`^(?:[ \t]*=|(\.set\()|[ \t])[ \t]*([^\n;}]+)`)
	gradleQuiet      = regexp.MustCompile(`(?s)//[^\n]*|/\*.*?(?:\*/|\z)|""".*?(?:"""|\z)|'''.*?(?:'''|\z)|` +
		`"(?:\\.|[^"\\\n])*(?:["\n]|\z)|'(?:\\.|[^'\\\n])*(?:['\n]|\z)`)
	gradleNumber   = regexp.MustCompile(`^(?:JavaLanguageVersion\.of\(\s*|JavaVersion\.toVersion\(\s*)?["']?([0-9]+(?:\.[0-9]+)*)["']?\s*\)?$`)
	gradleConstant = regexp.MustCompile(`^(?:JavaVersion\.)?VERSION_([0-9]+(?:_[0-9]+)?)$`)
)

// gradlePlain are the places where a plain script sets the Java of its project.
var gradlePlain = []string{"java.toolchain.languageVersion", "java.sourceCompatibility", "java.targetCompatibility",
	"sourceCompatibility", "targetCompatibility"}

// gradleLevels reads the Java levels of the project's own build file: a literal in a plain place.
// The toolchain is the Java that Gradle builds and tests with, so it is a line; a compatibility is
// a floor. The name of a setting anywhere else is recorded without a line.
func (c *collector) gradleLevels(p model.Project) {
	for _, name := range []string{"build.gradle", "build.gradle.kts"} {
		rel := path.Join(p.Dir, name)
		data, ok := c.read(rel)
		if !ok {
			continue
		}
		text, code := gradleText(string(data))
		for i, place := range gradlePlaces(code) {
			if !gradleSets.MatchString(text[place.end:]) {
				continue
			}
			s := site{project: p, runtime: javaRuntime, source: "gradle_compatibility", file: rel, field: place.name, occurrence: i,
				line: place.line, environment: "project", binding: "direct"}
			if place.name == "languageVersion" || place.name == "jvmToolchain" {
				s.source = "gradle_toolchain"
			}
			if place.name == "languageVersion" && place.path != notPlain && !strings.Contains(strings.ToLower(place.path), "toolchain") {
				continue // Kotlin's own setting of this name; it is Java's only in a toolchain.
			}
			var value []string
			if slices.Contains(gradlePlain, place.path) {
				value = gradleValue.FindStringSubmatch(text[place.end:])
			}
			if value == nil {
				c.add(s, place.name, func(string) norm { return norm{kind: "unresolved", limits: []string{"unsupported_syntax"}} })
				continue
			}
			s.field = place.path
			literal := strings.TrimSpace(value[2])
			if value[1] != "" {
				literal = strings.TrimSpace(strings.TrimSuffix(literal, ")"))
			}
			c.add(s, literal, func(text string) norm { return gradleNorm(s.source, text) })
		}
	}
}

// gradleText returns a Groovy or Kotlin text without its comments, and the same text with its
// strings blanked too. Both keep every offset and line.
func gradleText(text string) (kept, code string) {
	plain, blank := []byte(text), []byte(text)
	for _, at := range gradleQuiet.FindAllStringIndex(text, -1) {
		for i := at[0]; i < at[1]; i++ {
			switch {
			case text[i] == '\n':
			case text[at[0]] == '/':
				plain[i], blank[i] = ' ', ' '
			default:
				blank[i] = '"'
			}
		}
	}
	return string(plain), string(blank)
}

// gradlePlace is the name of a setting in code. Its path is the headers of the blocks around it
// and the statement up to the name, so nested blocks and dots give one path.
type gradlePlace struct {
	name, path string
	end, line  int
}

// gradlePlaces finds the names of the settings. A new line ends a statement, except after the
// header of an if, a for, a while or an else, whose body can stand on the next line.
func gradlePlaces(code string) []gradlePlace {
	type block struct {
		path      string
		statement int  // where the statement that opens it begins
		header    bool // the brackets of an if, a for or a while
	}
	var places []gradlePlace
	names := gradleSetting.FindAllStringIndex(code, -1)
	open, statement, line := []block{{}}, 0, 1
	last, header := 0, -1 // the ends of the last text that is no space and of the last header
	unfinished := func() bool {
		return last > statement && gradleUnfinished.MatchString(code[max(statement, last-len(" while")):last])
	}
	for i := 0; i < len(code) && len(names) > 0; i++ {
		around := open[len(open)-1].path
		if i == names[0][0] {
			end := names[0][1]
			places = append(places, gradlePlace{name: code[i:end], path: gradlePath(around, code[statement:end]), end: end, line: line})
			names = names[1:]
		}
		switch code[i] {
		case '{':
			open, statement = append(open, block{path: gradlePath(around, code[statement:i]), statement: statement}), i+1
		case '(', '[':
			open, statement = append(open, block{notPlain, statement, unfinished()}), i+1
		case '}', ')', ']':
			if closed := open[len(open)-1]; len(open) > 1 {
				statement, open = closed.statement, open[:len(open)-1]
				if closed.header {
					header = i + 1
				}
			}
		case '\n':
			line++
			if last != header && !unfinished() {
				statement = i + 1
			}
		case ';':
			statement = i + 1
		}
		if !strings.ContainsRune(" \t\r\n", rune(code[i])) {
			last = i + 1
		}
	}
	return places
}

const notPlain = "?"

// gradlePath adds a part to the path of a block. A part without a name, or longer than any that
// is read, makes the path one that is not plain; that also bounds the text that is copied.
func gradlePath(around, part string) string {
	if len(part) > 200 || around == notPlain {
		return notPlain
	}
	part = strings.TrimSpace(part)
	switch {
	case part == "" || len(around)+len(part) > 200:
		return notPlain
	case around == "":
		return part
	}
	return around + "." + part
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
