package platform

import (
	"bytes"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// A word is a heredoc only when it starts with "<<", with or without the number of a file before it, as in
// BuildKit. So "$((1<<2))" and "s/<<NAME>>/x/" are none, and neither is the here-string "<<<".
var (
	heredocStart       = regexp.MustCompile(`^[0-9]*<<(?:[^<]|$)`)
	heredocDeclaration = regexp.MustCompile(`^[0-9]*<<(-?)(?:['"])?([a-zA-Z_][a-zA-Z0-9_]*)(?:['"])?$`)
)

type dockerHeredoc struct {
	delimiter string
	stripTabs bool
}

func (d *discovery) readDockerfile(file string, data []byte) {
	// Docker skips a byte order mark at the start of the file.
	data = bytes.TrimPrefix(data, []byte("\xef\xbb\xbf"))
	var stages []model.PlatformImage
	aliases := map[string]string{}
	args := dockerArgs{defaults: map[string]string{}, open: map[string]bool{}}
	var pending strings.Builder
	escape := "\\"
	start := 0
	body := false
	complete := true
	var heredocs []dockerHeredoc
readLines:
	for line, raw := range strings.Split(string(data), "\n") {
		raw = strings.TrimSuffix(raw, "\r")
		if len(heredocs) != 0 {
			doc := heredocs[0]
			if doc.stripTabs {
				raw = strings.TrimLeft(raw, "\t")
			}
			if raw == doc.delimiter {
				heredocs = heredocs[1:]
			}
			continue
		}
		value := strings.TrimSpace(raw)
		if value == "" || strings.HasPrefix(value, "#") {
			if !body {
				if directive, ok := strings.CutPrefix(strings.ToLower(strings.ReplaceAll(value, " ", "")), "#escape="); ok && (directive == "\\" || directive == "\x60") {
					escape = directive
				}
			}
			continue
		}
		body = true
		if pending.Len() == 0 {
			start = line + 1
		}
		value, continuation := strings.CutSuffix(value, escape)
		pending.WriteString(value)
		if continuation {
			continue
		}
		words := strings.Fields(pending.String())
		pending.Reset()
		if len(words) == 0 {
			continue
		}
		switch strings.ToUpper(words[0]) {
		case "ARG":
			if len(stages) == 0 {
				d.addDockerArgs(args, words[1:])
			}
		case "FROM":
			site := imageSite{file: file, source: "dockerfile", environment: "build", role: "build", line: start}
			image, base := dockerBase(site, words[1:], args.defaults, aliases)
			stages = append(stages, image)
			declared, open := args.passed(words[1:])
			switch {
			case open:
				d.unresolvedImage(image, declared, true)
			case image.State == "stage_alias":
				d.sites.Aliases = append(d.sites.Aliases, StageAlias{ImageID: image.ID, Named: aliases[strings.ToLower(base)], Text: base})
			case image.State == "unresolved":
				d.unresolvedImage(image, base, true)
			}
			if image.Name != "" {
				aliases[strings.ToLower(image.Name)] = image.ID
			}
		case "RUN", "COPY", "ADD":
			if len(words) > 1 && strings.HasPrefix(words[1], "[") {
				continue
			}
			for _, word := range words[1:] {
				if !heredocStart.MatchString(word) {
					continue
				}
				if marker := heredocDeclaration.FindStringSubmatch(word); marker != nil {
					heredocs = append(heredocs, dockerHeredoc{delimiter: marker[2], stripTabs: marker[1] != ""})
					continue
				}
				d.limits = append(d.limits, "platform_dockerfile_heredoc_unresolved")
				complete = false
				break readLines
			}
		}
	}
	if pending.Len() > 0 || len(heredocs) > 0 {
		d.limits = append(d.limits, "platform_dockerfile_incomplete")
		complete = false
	}
	if !complete {
		d.notRead(file, "dockerfile")
	}
	if complete && len(stages) != 0 {
		stages[len(stages)-1].Role = "final"
	}
	d.images = append(d.images, stages...)
}

// dockerArgs are the arguments that a Dockerfile declares before its first stage.
type dockerArgs struct {
	defaults map[string]string
	open     map[string]bool // Compose can pass another value than the default
}

var dockerVariable = regexp.MustCompile(`\$\{?([A-Za-z_][A-Za-z0-9_]*)`)

// opens reports whether a text uses an argument for which Compose can pass another value.
func (a dockerArgs) opens(text string) bool {
	return slices.ContainsFunc(dockerVariable.FindAllStringSubmatch(text, -1), func(name []string) bool { return a.open[name[1]] })
}

// passed gives the word of a FROM instruction that such an argument can change.
func (a dockerArgs) passed(words []string) (string, bool) {
	for _, word := range words {
		if !strings.HasPrefix(word, "--") {
			return word, a.opens(word)
		}
	}
	return "", false
}

func (d *discovery) addDockerArgs(args dockerArgs, words []string) {
	for _, word := range words {
		name, value, eq := strings.Cut(word, "=")
		if plain := strings.Trim(name, `"'`); eq && plain != name {
			delete(args.defaults, plain) // quotes around the whole word are not read, and the earlier default does not hold any more
			continue
		}
		if !shellVariable.MatchString(name) {
			continue
		}
		if !eq {
			args.open[name] = args.open[name] || d.passes(name, args.defaults[name])
			continue
		}
		if len(value) >= 2 && (value[0] == '\'' || value[0] == '"') && value[0] == value[len(value)-1] {
			value = value[1 : len(value)-1]
		}
		if resolved, _, ok := expandImageDefault(value, args.defaults); ok && len(resolved) <= 512 {
			args.defaults[name] = resolved
		} else {
			delete(args.defaults, name) // an earlier default does not hold any more
		}
		args.open[name] = args.opens(value) || d.passes(name, args.defaults[name])
	}
}

// passes reports whether a Compose file can pass another value for an argument than its default.
func (d *discovery) passes(name, value string) bool {
	passed := d.arguments[name]
	return d.anyArgument || len(passed) > 1 || len(passed) == 1 && !passed[value]
}

// dockerBase reads a FROM instruction. It also returns the base text: the expanded base, or the
// declared one when it cannot be expanded.
func dockerBase(site imageSite, words []string, args map[string]string, aliases map[string]string) (model.PlatformImage, string) {
	var platform string
	if len(words) > 0 {
		if value, ok := strings.CutPrefix(words[0], "--platform="); ok {
			platform = value
			words = words[1:]
		}
	}
	if len(words) != 1 && (len(words) != 3 || !strings.EqualFold(words[1], "as") || !imageLabel.MatchString(words[2])) {
		return site.unresolved("unrecognized_dockerfile_from"), ""
	}
	if len(words) == 3 {
		site.name = words[2]
	}
	base, defaulted, ok := expandImageDefault(words[0], args)
	if !ok {
		return site.unresolved("unresolved_image_expression"), words[0]
	}
	if target, _, ok := expandImageDefault(platform, args); ok {
		platform = target
	}
	switch {
	case base == "scratch":
		image := site.declaration()
		image.State = "scratch"
		return image, base
	case aliases[strings.ToLower(base)] != "":
		image := site.declaration()
		image.State = "stage_alias"
		return image, base
	default:
		return site.image(base, platform, defaulted), base
	}
}

type platformCommand struct {
	words   []string
	line    int
	dynamic bool
}

// readDockerCommands treats command scalars as text. It identifies Docker only at a
// simple command boundary and never interprets environment values or expansions.
func (d *discovery) readDockerCommands(site imageSite, script string, physicalLines bool) {
	script, complete := stripShellHeredocBodies(script)
	if !complete {
		d.limits = append(d.limits, "platform_shell_heredoc_unresolved")
	}
	if strings.Contains(script, "$(") || strings.ContainsRune(script, '\x60') {
		// Command substitutions can span lines and contain apparent commands. The
		// outer input is not sufficient to establish any of those invocations.
		if regexpDockerRun.MatchString(script) {
			d.images = append(d.images, site.unresolved("unsupported_shell_expression"))
		}
		return
	}
	for i, cmd := range splitPlatformCommands(script, site.line, physicalLines) {
		words := cmd.words
		if len(words) > 0 && words[0] == "sudo" {
			words = words[1:]
		}
		if len(words) < 2 || words[0] != "docker" {
			continue
		}
		words = words[1:]
		if len(words) > 1 && words[0] == "container" {
			words = words[1:]
		}
		if words[0] != "run" {
			continue
		}
		site.line, site.occurrence = cmd.line, i
		if cmd.dynamic {
			d.images = append(d.images, site.unresolved("unsupported_shell_expression"))
			continue
		}
		d.images = append(d.images, dockerRunImage(site, words[1:]))
	}
}

// stripShellHeredocBodies removes inert prose before the command tokenizer sees it.
// Keep blank lines in its place so later source locations retain their original lines.
func stripShellHeredocBodies(script string) (string, bool) {
	if !strings.Contains(script, "<<") {
		return script, true
	}
	lines := strings.Split(script, "\n")
	var pending []dockerHeredoc
	var quote byte
	readingBody := false
	for i, line := range lines {
		if readingBody && len(pending) != 0 {
			text := strings.TrimSuffix(line, "\r")
			if pending[0].stripTabs {
				text = strings.TrimLeft(text, "\t")
			}
			if text == pending[0].delimiter {
				pending = pending[1:]
			}
			lines[i] = ""
			continue
		}
		readingBody = false
		continued := false
		for index := 0; index < len(line); index++ {
			ch := line[index]
			if ch == '\\' && quote != '\'' {
				index++
				continued = index == len(line)
				continue
			}
			if quote != 0 {
				if ch == quote {
					quote = 0
				}
				continue
			}
			if ch == '\'' || ch == '"' {
				quote = ch
				continue
			}
			if ch == '#' && (index == 0 || strings.ContainsRune(" \t;&|", rune(line[index-1]))) {
				break
			}
			if !strings.HasPrefix(line[index:], "<<") {
				continue
			}
			if strings.HasPrefix(line[index:], "<<<") {
				index += 2
				continue
			}
			document, consumed, ok := shellHeredocDelimiter(line[index+2:])
			if !ok {
				// An unsupported delimiter prevents distinguishing later commands from text.
				clear(lines[i+1:])
				return strings.Join(lines, "\n"), false
			}
			pending = append(pending, document)
			index += consumed + 1
		}
		readingBody = len(pending) != 0 && quote == 0 && !continued
	}
	return strings.Join(lines, "\n"), len(pending) == 0
}

func shellHeredocDelimiter(rest string) (dockerHeredoc, int, bool) {
	start := rest
	doc := dockerHeredoc{}
	rest, doc.stripTabs = strings.CutPrefix(rest, "-")
	rest = strings.TrimLeft(rest, " \t")
	if rest == "" {
		return doc, 0, false
	}
	var word, tail string
	if rest[0] == '\'' || rest[0] == '"' {
		var closed bool
		word, tail, closed = strings.Cut(rest[1:], rest[:1])
		if !closed {
			return doc, 0, false
		}
		if tail != "" && !strings.ContainsRune(" \t\r;&|<>", rune(tail[0])) {
			return doc, 0, false
		}
	} else {
		rest = strings.TrimPrefix(rest, "\\")
		end := strings.IndexAny(rest, " \t\r;&|<>")
		if end < 0 {
			end = len(rest)
		}
		word, tail = rest[:end], rest[end:]
	}
	if !shellHeredocName.MatchString(word) {
		return doc, 0, false
	}
	doc.delimiter = word
	return doc, len(start) - len(tail), true
}

var shellHeredocName = regexp.MustCompile(`^[a-zA-Z0-9_.-]{1,128}$`)

var regexpDockerRun = regexp.MustCompile(`(?m)^[\t ]*(?:sudo[\t ]+)?docker[\t ]+(?:container[\t ]+)?run(?:$|[\t ])`)

func splitPlatformCommands(script string, sourceLine int, physicalLines bool) []platformCommand {
	var commands []platformCommand
	var words []string
	var word strings.Builder
	var quote byte
	line, start := sourceLine, sourceLine
	haveWord, dynamic := false, false
	endWord := func() {
		if haveWord {
			words = append(words, word.String())
			word.Reset()
			haveWord = false
		}
	}
	endCommand := func() {
		endWord()
		if len(words) != 0 {
			commands = append(commands, platformCommand{words: words, line: start, dynamic: dynamic})
		}
		words, dynamic = nil, false
		start = line
	}
	for i := 0; i < len(script); i++ {
		ch := script[i]
		if ch == '\\' && quote != '\'' && i+1 < len(script) {
			i++
			if script[i] == '\n' {
				if physicalLines {
					line++
				}
			} else {
				haveWord = true
				word.WriteByte(script[i])
			}
			continue
		}
		if quote != 0 {
			if ch == quote {
				quote = 0
			} else {
				word.WriteByte(ch)
				if ch == '\n' && physicalLines {
					line++
				}
			}
			continue
		}
		if ch == '#' && !haveWord {
			// The rest of the line is a comment outside a shell word.
			for i+1 < len(script) && script[i+1] != '\n' {
				i++
			}
			continue
		}
		switch ch {
		case '\'', '"':
			quote, haveWord = ch, true
		case ' ', '\t', '\r':
			endWord()
		case '\n', ';':
			endCommand()
			if ch == '\n' && physicalLines {
				line++
			}
			start = line
		case '&', '|':
			if i+1 < len(script) && script[i+1] == ch {
				i++
			} else if ch == '|' {
				dynamic = true
			}
			endCommand()
		case '<', '>', '(', ')':
			dynamic = true
			haveWord = true
			word.WriteByte(ch)
		default:
			haveWord = true
			word.WriteByte(ch)
		}
	}
	if quote != 0 {
		dynamic = true
	}
	endCommand()
	return commands
}

var runSwitch = map[string]bool{
	"-d": true, "-i": true, "-t": true, "-it": true, "-ti": true, "-dit": true, "-dti": true,
	"--detach": true, "--interactive": true, "--tty": true, "--rm": true, "--init": true,
	"--privileged": true, "--read-only": true, "--publish-all": true, "-P": true,
}

var runValue = map[string]bool{
	"--name": true, "--platform": true, "--publish": true, "-p": true, "--volume": true,
	"-v": true, "--mount": true, "--env": true, "-e": true, "--env-file": true, "--label": true,
	"-l": true, "--network": true, "--net": true, "--network-alias": true, "--restart": true,
	"--entrypoint": true, "--user": true, "-u": true, "--workdir": true, "-w": true,
	"--pull": true, "--add-host": true, "--health-cmd": true, "--tmpfs": true, "--expose": true,
	"--memory": true, "-m": true, "--cpus": true, "--cap-add": true, "--cap-drop": true,
}

func dockerRunImage(site imageSite, words []string) model.PlatformImage {
	var platform string
	for i := 0; i < len(words); i++ {
		word := words[i]
		if word == "--" && i+1 < len(words) {
			return site.image(words[i+1], platform, false)
		}
		if !strings.HasPrefix(word, "-") {
			return site.image(word, platform, false)
		}
		option, value, eq := strings.Cut(word, "=")
		if runSwitch[option] {
			if eq && dynamicDockerValue(value) {
				return site.unresolved("unsupported_shell_expression")
			}
			continue
		}
		if !runValue[option] {
			return site.unresolved("unsupported_docker_run_option")
		}
		if !eq {
			if i+1 == len(words) || strings.HasPrefix(words[i+1], "-") {
				return site.unresolved("missing_docker_run_option_value")
			}
			i++
			value = words[i]
		}
		if dynamicDockerValue(value) {
			return site.unresolved("unsupported_shell_expression")
		}
		if option == "--platform" {
			platform = value
		}
	}
	return site.unresolved("missing_docker_run_image")
}

func dynamicDockerValue(value string) bool {
	// Shell expansion can change the number and placement of command arguments.
	return strings.ContainsAny(value, "$*?[") || strings.HasPrefix(value, "~")
}
