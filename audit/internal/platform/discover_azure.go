package platform

import (
	"cmp"
	"regexp"
	"strings"

	"gopkg.in/yaml.v3"
)

var azureBuildTask = regexp.MustCompile(`^(?:Maven|Gradle)@[0-9]+$`)

// readAzurePipelines records the JDK that each Maven or Gradle task of a pipeline asks for. The
// value stays text; no variable or template expression is evaluated.
func (d *discovery) readAzurePipelines(file string, data []byte) {
	var document yaml.Node
	if err := yaml.Unmarshal(data, &document); err != nil {
		d.sites.Unreadable = append(d.sites.Unreadable, file)
		return
	}
	d.readAzureTasks(file, "steps", &document)
}

// readAzureTasks walks every step list, wherever the stages, jobs and templates put it. job is
// the nearest named job.
func (d *discovery) readAzureTasks(file, job string, node *yaml.Node) {
	job = cmp.Or(safeLabel(yamlText(yamlValue(node, "job"))), safeLabel(yamlText(yamlValue(node, "deployment"))), job)
	if azureBuildTask.MatchString(yamlText(yamlValue(node, "task"))) {
		const input = "jdkVersionOption"
		inputs := yamlValue(node, "inputs")
		// With javaHomeOption Path the task takes a folder and passes over the version.
		version, byPath := yamlValue(inputs, input), strings.EqualFold(yamlText(yamlValue(inputs, "javaHomeOption")), "path")
		if version != nil && version.Kind == yaml.ScalarNode && !byPath {
			d.sites.Steps = append(d.sites.Steps, RuntimeStep{File: file, Job: job, Runtime: "java", Input: input,
				Value: version.Value, Line: version.Line, AzureTask: true})
		}
		return
	}
	for _, child := range node.Content {
		d.readAzureTasks(file, job, child)
	}
}
