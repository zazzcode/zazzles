package platform

import (
	"bytes"
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"gopkg.in/yaml.v3"
)

type yamlEntry struct {
	key   string
	value *yaml.Node
}

func yamlEntries(node *yaml.Node) []yamlEntry {
	if node == nil || node.Kind != yaml.MappingNode {
		return nil
	}
	count := make(map[string]int)
	for i := 0; i+1 < len(node.Content); i += 2 {
		key := node.Content[i]
		if key.Kind == yaml.ScalarNode {
			count[key.Value]++
		}
	}
	var entries []yamlEntry
	for i := 0; i+1 < len(node.Content); i += 2 {
		key := node.Content[i]
		if key.Kind == yaml.ScalarNode && count[key.Value] == 1 {
			entries = append(entries, yamlEntry{key: key.Value, value: node.Content[i+1]})
		}
	}
	return entries
}

func yamlValue(node *yaml.Node, key string) *yaml.Node {
	for _, entry := range yamlEntries(node) {
		if entry.key == key {
			return entry.value
		}
	}
	return nil
}

func yamlText(node *yaml.Node) string {
	if node != nil && node.Kind == yaml.ScalarNode && node.ShortTag() == "!!str" {
		return node.Value
	}
	return ""
}

// hasAlias reports whether a YAML alias stands anywhere in the node. A merge key names one too. What
// it stands for is not followed.
func hasAlias(node *yaml.Node) bool {
	return node != nil && (node.Kind == yaml.AliasNode || slices.ContainsFunc(node.Content, hasAlias))
}

// repeatedKey reports whether a mapping anywhere in the node has a key twice, or a key that is no plain text.
// yamlEntries passes over such a key, so what it holds is not known.
func repeatedKey(node *yaml.Node) bool {
	if node.Kind == yaml.MappingNode {
		seen := make(map[string]bool)
		for i := 0; i+1 < len(node.Content); i += 2 {
			key := node.Content[i]
			if key.Kind != yaml.ScalarNode || seen[key.Value] {
				return true
			}
			seen[key.Value] = true
		}
	}
	return slices.ContainsFunc(node.Content, repeatedKey)
}

func (d *discovery) readConfiguration(file, kind string, data []byte) {
	if kind == "package_script" && !json.Valid(data) {
		d.limits = append(d.limits, "platform_declaration_unreadable")
		return
	}
	decoder := yaml.NewDecoder(bytes.NewReader(data))
	var document yaml.Node
	err := decoder.Decode(&document)
	if err == io.EOF {
		return
	}
	if err != nil || len(document.Content) != 1 {
		d.limits = append(d.limits, "platform_declaration_unreadable")
		d.notRead(file, kind)
		return
	}
	if err := decoder.Decode(new(yaml.Node)); err != io.EOF {
		d.limits = append(d.limits, "platform_multiple_yaml_documents")
		d.notRead(file, kind)
		return
	}
	root := document.Content[0]
	if repeatedKey(root) {
		d.notRead(file, kind)
	}
	switch kind {
	case "compose":
		d.readCompose(file, root)
	case "github_actions":
		d.readWorkflow(file, root)
	case "travis":
		d.readTravis(file, root)
	case "package_script":
		for _, script := range yamlEntries(yamlValue(root, "scripts")) {
			site := imageSite{file: file, source: kind, name: safeLabel(script.key), environment: "local", role: "service", line: script.value.Line, column: script.value.Column}
			d.readDockerCommands(site, yamlText(script.value), false)
		}
	case "symfony":
		d.readSymfony(file, root)
	}
}

func safeLabel(label string) string {
	if imageLabel.MatchString(label) {
		return label
	}
	return ""
}

func (d *discovery) readCompose(file string, root *yaml.Node) {
	services := yamlValue(root, "services")
	if services == nil {
		// Compose v1 defined service mappings at the top level.
		services = root
	}
	if services.Kind == yaml.AliasNode {
		d.limits = append(d.limits, "platform_yaml_alias_unresolved")
		d.notRead(file, "compose")
		return
	}
	environment, known, read := composeEnvironment(file), composeServices{}, map[*yaml.Node]bool{}
	for _, service := range yamlEntries(services) {
		settings := known.read(service.value)
		node := settings.image
		if node == nil && (service.value.Kind == yaml.AliasNode || yamlValue(service.value, "<<") != nil) {
			d.limits = append(d.limits, "platform_yaml_alias_unresolved")
		}
		// Merged services are not followed. The image of a build names the result, and the Dockerfile says what it
		// runs on.
		build := known.read(settings.build)
		if service.key == "<<" || settings.open || build.open || !d.readArguments(build.args, read) {
			d.notRead(file, "compose")
		}
		if node == nil {
			continue
		}
		site := imageSite{file: file, source: "compose", name: safeLabel(service.key), environment: environment, role: "service", line: node.Line, column: node.Column,
			candidate: !settings.built()}
		if settings.built() {
			d.sites.Built = append(d.sites.Built, site.declaration().ID)
		}
		d.readImageScalar(site, aliased(node), yamlText(aliased(settings.platform)), true)
	}
}

// composeService is what decides whether the image of a Compose service says what the project runs on. Each
// setting is the nearest one, from the service or a merged block. The arguments are those of its build.
type composeService struct {
	image, build, args, platform *yaml.Node
	open                         bool // a merge key names something that is no block
}

// composeServices reads each block once, however many services merge it.
type composeServices map[*yaml.Node]composeService

func (known composeServices) read(node *yaml.Node) composeService {
	node = aliased(node)
	if service, ok := known[node]; ok {
		return service
	}
	known[node] = composeService{} // a block that merges itself adds nothing
	service := composeService{image: yamlValue(node, "image"), build: yamlValue(node, "build"), args: yamlValue(node, "args"),
		platform: yamlValue(node, "platform")}
	for _, block := range mergedBlocks(yamlValue(node, "<<")) {
		merged := known.read(block)
		service.image, service.build = cmp.Or(service.image, merged.image), cmp.Or(service.build, merged.build)
		service.args, service.platform = cmp.Or(service.args, merged.args), cmp.Or(service.platform, merged.platform)
		service.open = service.open || merged.open || block.ShortTag() != "!!map"
	}
	known[node] = service
	return service
}

func aliased(node *yaml.Node) *yaml.Node {
	if node != nil && node.Kind == yaml.AliasNode {
		return node.Alias
	}
	return node
}

// mergedBlocks are the blocks that a merge key names.
func mergedBlocks(node *yaml.Node) []*yaml.Node {
	if node == nil {
		return nil
	}
	if node.Kind == yaml.SequenceNode {
		return node.Content
	}
	return []*yaml.Node{node}
}

// readArguments keeps the values that a build passes. It reports false when an argument can have any name. Each
// block is read once, however many builds merge it.
func (d *discovery) readArguments(node *yaml.Node, read map[*yaml.Node]bool) bool {
	node = aliased(node)
	if node == nil || read[node] {
		return true
	}
	read[node] = true
	known := true
	switch node.Kind {
	case yaml.MappingNode:
		for _, entry := range yamlEntries(node) {
			if entry.key != "<<" {
				d.passArgument(entry.key, aliased(entry.value))
				continue
			}
			for _, block := range mergedBlocks(entry.value) {
				known = d.readArguments(block, read) && aliased(block).Kind == yaml.MappingNode && known
			}
		}
	case yaml.SequenceNode:
		for _, item := range node.Content {
			text := yamlText(aliased(item))
			name, value, set := strings.Cut(text, "=")
			known = known && text != "" && !strings.Contains(name, "$")
			if !set {
				value = "$" // the environment has it
			}
			d.passArgument(name, &yaml.Node{Kind: yaml.ScalarNode, Tag: "!!str", Value: value})
		}
	default:
		return node.ShortTag() == "!!null" || node.ShortTag() == "!reset"
	}
	return known
}

// passArgument keeps the value of an argument, with the default of a variable in it. Compose reads a value without
// quotes and writes it again: 8.4 stays 8.4, and 3.10 becomes 3.1. A value that does not stay the same, or is not
// known, is "$", which is no default of a Dockerfile.
func (d *discovery) passArgument(name string, node *yaml.Node) {
	value := "$"
	var read any
	if node.Kind == yaml.ScalarNode && node.Decode(&read) == nil && fmt.Sprint(read) == node.Value {
		if expanded, _, ok := expandImageDefault(node.Value, nil); ok {
			value = expanded
		}
	}
	if d.arguments == nil {
		d.arguments = map[string]map[string]bool{}
	}
	if d.arguments[name] == nil {
		d.arguments[name] = map[string]bool{}
	}
	d.arguments[name][value] = true
}

// built reports whether Compose builds the image. The setting is a path or a block.
func (s composeService) built() bool {
	return s.build != nil && (s.build.ShortTag() == "!!str" || s.build.ShortTag() == "!!map")
}

func composeEnvironment(file string) string {
	parts := strings.Split(path.Base(file), ".")
	if len(parts) >= 3 {
		return namedEnvironment(parts[1])
	}
	return "local"
}

func namedEnvironment(name string) string {
	switch name {
	case "prod", "production":
		return "production"
	case "dev", "development", "local", "override":
		return "local"
	case "ci", "test", "staging":
		return name
	default:
		return "unresolved"
	}
}

func (d *discovery) readImageScalar(site imageSite, node *yaml.Node, platform string, allowDefault bool) {
	value := yamlText(node)
	if value == "" {
		image := site.unresolved("unresolved_image_declaration")
		d.images = append(d.images, image)
		if node.ShortTag() != "!!null" {
			d.unresolvedImage(image, "", site.candidate)
		}
		return
	}
	defaulted := false
	if allowDefault {
		var ok bool
		declared := value
		value, defaulted, ok = expandImageDefault(value, nil)
		if !ok {
			image := site.unresolved("unresolved_image_expression")
			d.images = append(d.images, image)
			d.unresolvedImage(image, declared, site.candidate)
			return
		}
		if expanded, _, resolved := expandImageDefault(platform, nil); resolved {
			platform = expanded
		}
	}
	image := site.image(value, platform, defaulted)
	if image.State == "unresolved" {
		d.unresolvedImage(image, value, site.candidate)
	}
	d.images = append(d.images, image)
}

func (d *discovery) readWorkflow(file string, root *yaml.Node) {
	jobs := yamlValue(root, "jobs")
	if hasAlias(jobs) {
		d.notRead(file, "github_actions")
	}
	for _, job := range yamlEntries(jobs) {
		if safeLabel(job.key) == "" {
			d.notRead(file, "github_actions") // no declaration of the job can be saved under its name
		}
		container := yamlValue(job.value, "container")
		if container != nil {
			d.readWorkflowImage(file, safeLabel(job.key), "job", container)
		}
		d.readSetupSteps(file, safeLabel(job.key), job.value)
		for _, service := range yamlEntries(yamlValue(job.value, "services")) {
			d.readWorkflowImage(file, safeLabel(job.key+":"+service.key), "service", service.value)
		}
		steps := yamlValue(job.value, "steps")
		if steps == nil || steps.Kind != yaml.SequenceNode {
			continue
		}
		for _, step := range steps.Content {
			if command := yamlValue(step, "run"); command != nil {
				d.readYAMLCommand(file, "github_actions", safeLabel(job.key), command)
			}
		}
	}
}

func (d *discovery) readWorkflowImage(file, name, role string, node *yaml.Node) {
	var platform string
	if node.Kind == yaml.MappingNode {
		platform = yamlText(yamlValue(node, "platform"))
		node = yamlValue(node, "image")
	}
	if node != nil {
		site := imageSite{file: file, source: "github_actions", environment: "ci", name: name, role: role, line: node.Line, column: node.Column,
			candidate: role == "job"}
		d.readImageScalar(site, node, platform, false)
	}
}

// setupActions maps the setup actions lifecycle discovery reads to their runtime. GitHub ignores the case.
var setupActions = map[string]string{"actions/setup-node": "node", "actions/setup-python": "python", "shivammathur/setup-php": "php",
	"actions/setup-java": "java"}

var matrixExpression = regexp.MustCompile(`^\$\{\{\s*matrix\.([A-Za-z0-9_-]+)\s*\}\}$`)

// readSetupSteps records each setup step's version input, or its version-file input, and the
// finite matrix list a version expression names. Values stay text; nothing is evaluated. A step
// without such an input is recorded without one.
func (d *discovery) readSetupSteps(file, job string, node *yaml.Node) {
	steps := yamlValue(node, "steps")
	if job == "" || steps == nil || steps.Kind != yaml.SequenceNode {
		return
	}
	matrix := yamlValue(yamlValue(node, "strategy"), "matrix")
	for _, step := range steps.Content {
		action, _, _ := strings.Cut(yamlText(yamlValue(step, "uses")), "@")
		runtime := setupActions[strings.ToLower(strings.TrimSpace(action))]
		if runtime == "" {
			continue
		}
		with := yamlValue(step, "with")
		site := RuntimeStep{File: file, Job: job, Runtime: runtime, Line: step.Line}
		for _, input := range []string{runtime + "-version", runtime + "-version-file"} {
			value := yamlValue(with, input)
			if value == nil || value.Kind != yaml.ScalarNode {
				continue
			}
			// A step can name several versions, one on each line. They stay apart in the text.
			site.Input, site.Value, site.Line = input, strings.Join(strings.Fields(value.Value), " "), value.Line
			if key := matrixExpression.FindStringSubmatch(strings.TrimSpace(value.Value)); key != nil {
				site.Matrix, site.Include = matrixValues(matrix, key[1])
			}
			break
		}
		d.sites.Steps = append(d.sites.Steps, site)
	}
}

// matrixValues returns the scalar items of a finite matrix list, and reports whether matrix.include also sets the
// key, alone or beside the list. An include that is no list, or an entry that is no block, can set any key.
func matrixValues(matrix *yaml.Node, key string) ([]string, bool) {
	include := yamlValue(matrix, "include")
	included := include != nil && (include.Kind != yaml.SequenceNode || slices.ContainsFunc(include.Content, func(entry *yaml.Node) bool {
		return entry.Kind != yaml.MappingNode || yamlValue(entry, key) != nil
	}))
	list := yamlValue(matrix, key)
	if list == nil {
		return nil, included
	}
	if list.Kind != yaml.SequenceNode {
		return nil, false
	}
	var values []string
	for _, item := range list.Content {
		if item.Kind != yaml.ScalarNode {
			return nil, false
		}
		values = append(values, item.Value)
	}
	return values, included
}

var travisCommands = []string{"before_install", "install", "before_script", "script", "after_success", "after_failure", "after_script", "before_deploy", "after_deploy"}

func (d *discovery) readTravis(file string, root *yaml.Node) {
	d.readTravisJob(file, root)
	for _, matrix := range []string{"jobs", "matrix"} {
		include := yamlValue(yamlValue(root, matrix), "include")
		if include == nil || include.Kind != yaml.SequenceNode {
			continue
		}
		for _, child := range include.Content {
			d.readTravisJob(file, child)
		}
	}
}

func (d *discovery) readTravisJob(file string, job *yaml.Node) {
	for _, key := range travisCommands {
		node := yamlValue(job, key)
		if node == nil {
			continue
		}
		if node.Kind == yaml.SequenceNode {
			for _, child := range node.Content {
				d.readYAMLCommand(file, "travis", key, child)
			}
		} else {
			d.readYAMLCommand(file, "travis", key, node)
		}
	}
}

func (d *discovery) readYAMLCommand(file, source, name string, node *yaml.Node) {
	line := node.Line
	multiline := node.Style&yaml.LiteralStyle != 0
	if multiline {
		line++
	}
	site := imageSite{file: file, source: source, environment: "ci", name: name, role: "service", line: line, column: node.Column}
	d.readDockerCommands(site, yamlText(node), multiline)
}

type pendingConnection struct {
	connection model.PlatformConnection
	host       string
}

func symfonyProject(file string) string {
	parts := strings.Split(path.Dir(file), "/")
	for i := len(parts) - 2; i >= max(0, len(parts)-3); i-- {
		if parts[i] == "config" && parts[i+1] == "packages" {
			return path.Join(append([]string{"."}, parts[:i]...)...)
		}
	}
	return ""
}

func (d *discovery) readSymfony(file string, root *yaml.Node) {
	project := symfonyProject(file)
	environment := "local"
	config := path.Dir(file)
	if path.Base(config) != "packages" {
		environment = namedEnvironment(path.Base(config))
	}
	for _, entry := range yamlEntries(yamlValue(yamlValue(root, "doctrine_mongodb"), "connections")) {
		node := yamlValue(entry.value, "server")
		if node == nil {
			continue
		}
		c := model.PlatformConnection{Project: project, File: file, Line: node.Line, Environment: environment, Product: "mongodb"}
		value := yamlText(node)
		var host string
		if len(value) <= 2048 && !strings.Contains(value, "%env(") {
			parsed, err := url.Parse(value)
			if err == nil && parsed.Scheme == "mongodb" && imageLabel.MatchString(parsed.Hostname()) &&
				!strings.ContainsAny(parsed.Hostname(), ".:") {
				host = strings.ToLower(parsed.Hostname())
			}
		}
		if host == "" || environment == "unresolved" {
			c.Reason = "unresolved_connection"
			host = ""
		}
		d.connections = append(d.connections, pendingConnection{connection: c, host: host})
	}
}

func matchPlatformConnections(images []model.PlatformImage, pending []pendingConnection) []model.PlatformConnection {
	type serviceSite struct{ project, environment, name string }
	services := make(map[serviceSite][]string)
	for _, image := range images {
		if image.Source == "compose" && (image.Repository == "docker.io/library/mongo" ||
			image.Repository == "docker.io/mongodb/mongodb-community-server") {
			key := serviceSite{path.Dir(image.File), image.Environment, strings.ToLower(image.Name)}
			services[key] = append(services[key], image.ID)
		}
	}
	result := make([]model.PlatformConnection, 0, len(pending))
	for _, entry := range pending {
		connection := entry.connection
		if entry.host != "" {
			ids := services[serviceSite{connection.Project, connection.Environment, entry.host}]
			switch len(ids) {
			case 1:
				connection.ImageID = ids[0]
			case 0:
				connection.Reason = "unmatched_compose_service"
			default:
				connection.Reason = "ambiguous_compose_service"
			}
		}
		result = append(result, connection)
	}
	return result
}
