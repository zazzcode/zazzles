package platform

import (
	"bytes"
	"encoding/json"
	"io"
	"net/url"
	"path"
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
		return
	}
	if err := decoder.Decode(new(yaml.Node)); err != io.EOF {
		d.limits = append(d.limits, "platform_multiple_yaml_documents")
		return
	}
	root := document.Content[0]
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
		return
	}
	environment := composeEnvironment(file)
	for _, service := range yamlEntries(services) {
		if service.value.Kind == yaml.AliasNode {
			d.limits = append(d.limits, "platform_yaml_alias_unresolved")
			continue
		}
		node := yamlValue(service.value, "image")
		if node == nil {
			if yamlValue(service.value, "<<") != nil {
				d.limits = append(d.limits, "platform_yaml_alias_unresolved")
			}
			continue
		}
		site := imageSite{file: file, source: "compose", name: safeLabel(service.key), environment: environment, role: "service", line: node.Line, column: node.Column}
		d.readImageScalar(site, node, yamlText(yamlValue(service.value, "platform")), true)
	}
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
		d.images = append(d.images, site.unresolved("unresolved_image_declaration"))
		return
	}
	defaulted := false
	if allowDefault {
		var ok bool
		value, defaulted, ok = expandImageDefault(value, nil)
		if !ok {
			d.images = append(d.images, site.unresolved("unresolved_image_expression"))
			return
		}
		if expanded, _, resolved := expandImageDefault(platform, nil); resolved {
			platform = expanded
		}
	}
	d.images = append(d.images, site.image(value, platform, defaulted))
}

func (d *discovery) readWorkflow(file string, root *yaml.Node) {
	for _, job := range yamlEntries(yamlValue(root, "jobs")) {
		container := yamlValue(job.value, "container")
		if container != nil {
			d.readWorkflowImage(file, safeLabel(job.key), "job", container)
		}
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
		site := imageSite{file: file, source: "github_actions", environment: "ci", name: name, role: role, line: node.Line, column: node.Column}
		d.readImageScalar(site, node, platform, false)
	}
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
