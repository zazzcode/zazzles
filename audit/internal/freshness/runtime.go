package freshness

import (
	_ "embed"
	"encoding/json"
	"io"
	"io/fs"
	"os"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/npm"
	"gopkg.in/yaml.v3"
)

//go:embed node-schedule.json
var nodeScheduleJSON []byte

type nodeSchedule struct {
	Source string `json:"source"`
	Lines  map[string]struct {
		Start string `json:"start"`
		End   string `json:"end"`
	} `json:"lines"`
}

var literalNode = regexp.MustCompile(`^v?([0-9]+)(?:\.([0-9]+|[xX*]))?(?:\.([0-9]+|[xX*]))?$`)
var dockerNode = regexp.MustCompile(`(?im)^\s*FROM\s+(?:--platform=\S+\s+)?(?:docker\.io/library/)?node:([0-9][0-9.xX*]*)(?:[-@\s]|$)`)

// NodeEvidence checks local declarations without executing project code or tool commands.
func NodeEvidence(project string, now time.Time) []model.RuntimeHealth {
	var schedule nodeSchedule
	_ = json.Unmarshal(nodeScheduleJSON, &schedule)
	result := []model.RuntimeHealth{}
	root, err := os.OpenRoot(project)
	if err != nil {
		return result
	}
	defer root.Close()
	var manifest struct {
		Engines map[string]string `json:"engines"`
	}
	if data := readLocal(root, "package.json"); json.Unmarshal(data, &manifest) == nil {
		declared := strings.TrimSpace(manifest.Engines["node"])
		minimum := npm.MinimumVersion(declared)
		check := nodeCheck(schedule, now, "package.json", declared, minimum)
		switch {
		case declared == "", minimum == "0.0.0":
			check.Status = "missing_minimum"
		case minimum == "":
			check.Status = "unknown"
		}
		result = append(result, check)
	}
	for _, name := range []string{".nvmrc", ".node-version"} {
		if version := strings.TrimSpace(string(readLocal(root, name))); version != "" {
			result = append(result, nodeCheck(schedule, now, name, version, version))
		}
	}
	for _, match := range dockerNode.FindAllStringSubmatch(string(readLocal(root, "Dockerfile")), -1) {
		result = append(result, nodeCheck(schedule, now, "Dockerfile", match[1], match[1]))
	}
	if entries, err := fs.ReadDir(root.FS(), ".github/workflows"); err == nil {
		for _, entry := range entries {
			if ext := path.Ext(entry.Name()); ext == ".yaml" || ext == ".yml" {
				name := path.Join(".github/workflows", entry.Name())
				for _, version := range workflowVersions(readLocal(root, name)) {
					result = append(result, nodeCheck(schedule, now, name, version, version))
				}
			}
		}
	}
	return slices.Compact(result)
}

func nodeCheck(schedule nodeSchedule, now time.Time, file, declaration, version string) model.RuntimeHealth {
	result := model.RuntimeHealth{File: model.CleanText(file), Declaration: model.CleanText(declaration),
		Status: "unknown", Source: schedule.Source}
	parts := literalNode.FindStringSubmatch(version)
	if parts == nil {
		return result
	}
	result.Version = strings.TrimPrefix(version, "v")
	line := "v" + parts[1]
	if parts[1] == "0" && parts[2] != "" {
		line += "." + parts[2]
	}
	window := schedule.Lines[line]
	start, startErr := time.Parse(time.DateOnly, window.Start)
	if startErr != nil || now.Before(start) {
		return result
	}
	result.EOL = window.End
	if end, err := time.Parse(time.DateOnly, result.EOL); err == nil {
		result.Status = "supported"
		if !now.Before(end) {
			result.Status = "eol"
		}
	}
	return result
}

func readLocal(root *os.Root, name string) []byte {
	stat, err := root.Lstat(name)
	if err != nil || !stat.Mode().IsRegular() || stat.Size() > 1024*1024 {
		return nil
	}
	f, err := root.Open(name)
	if err != nil {
		return nil
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, 1024*1024))
	if err != nil {
		return nil
	}
	return data
}

func workflowVersions(data []byte) []string {
	var workflow struct {
		Jobs map[string]struct {
			Strategy struct {
				Matrix map[string]yaml.Node `yaml:"matrix"`
			} `yaml:"strategy"`
			Steps []struct {
				Uses string            `yaml:"uses"`
				With map[string]string `yaml:"with"`
			} `yaml:"steps"`
		} `yaml:"jobs"`
	}
	if yaml.Unmarshal(data, &workflow) != nil {
		return nil
	}
	var versions []string
	for _, job := range workflow.Jobs {
		for _, step := range job.Steps {
			if !strings.HasPrefix(step.Uses, "actions/setup-node@") {
				continue
			}
			input := step.With["node-version"]
			if literalNode.MatchString(input) {
				versions = append(versions, input)
			}
			if inputs := job.Strategy.Matrix["node-version"]; inputs.Kind == yaml.SequenceNode && strings.Contains(input, "matrix.node-version") {
				for _, item := range inputs.Content {
					if item.Kind == yaml.ScalarNode && literalNode.MatchString(item.Value) {
						versions = append(versions, item.Value)
					}
				}
			}
		}
	}
	slices.Sort(versions)
	return slices.Compact(versions)
}
