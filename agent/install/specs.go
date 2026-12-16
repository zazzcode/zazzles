package main

import (
	_ "embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"
)

const specsDir = ".zazzles/specs"

var (
	//go:embed specs/README.md
	specsReadme []byte
	//go:embed specs/specs-index.md
	specsIndex []byte
	//go:embed settings.yaml
	settings []byte
	//go:embed policies/redacted-fields.yaml
	fields []byte
	//go:embed standards/index.yaml
	standards []byte
	//go:embed standards/README.md
	standardsGuide []byte
	//go:embed standards/project-preferences.md
	preferences []byte
	//go:embed standards/sensitive-data-logging.md
	logging []byte
	//go:embed standards/input-validation.md
	validation []byte
	//go:embed standards/query-binding.md
	queryBinding []byte
	//go:embed standards/document-queries.md
	documentQueries []byte
	//go:embed standards/text-output.md
	textOutput []byte
)

type starter struct {
	path string
	body []byte
}

var starters = []starter{
	{specsDir + "/README.md", specsReadme},
	{specsDir + "/specs-index.md", specsIndex},
	{".zazzles/settings.yaml", settings},
	{".zazzles/policies/redacted-fields.yaml", fields},
	{".zazzles/standards/index.yaml", standards},
	{".zazzles/standards/README.md", standardsGuide},
	{".zazzles/standards/project-preferences.md", preferences},
	{".zazzles/standards/sensitive-data-logging.md", logging},
	{".zazzles/standards/input-validation.md", validation},
	{".zazzles/standards/query-binding.md", queryBinding},
	{".zazzles/standards/document-queries.md", documentQueries},
	{".zazzles/standards/text-output.md", textOutput},
}

type starterPlan struct {
	dirs  []string
	files []starter
}

func (t target) planStarters() (starterPlan, error) {
	var plan starterPlan
	for _, dir := range []string{specsDir, ".zazzles/policies", ".zazzles/standards"} {
		if err := t.checkDirectories(dir); errors.Is(err, fs.ErrNotExist) {
			plan.dirs = append(plan.dirs, dir)
		} else if err != nil {
			return plan, err
		}
	}
	for _, template := range starters {
		info, err := t.root.Lstat(template.path)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			plan.files = append(plan.files, template)
		case err != nil:
			return starterPlan{}, err
		case !info.Mode().IsRegular():
			return starterPlan{}, fmt.Errorf("%s is not a regular file", template.path)
		}
	}
	return plan, nil
}

func (p starterPlan) seed(t target) error {
	for _, template := range p.files {
		if err := t.replace(template.path, nil, template.body, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func (p starterPlan) say(out io.Writer, prefix string) {
	for _, dir := range p.dirs {
		fmt.Fprintf(out, "%screate %s/\n", prefix, dir)
	}
	var newStandard, newIndex bool
	for _, template := range p.files {
		fmt.Fprintf(out, "%sadd %s\n", prefix, template.path)
		switch {
		case template.path == ".zazzles/standards/index.yaml":
			newIndex = true
		case template.path == ".zazzles/standards/README.md":
			// The README explains the folder and needs no route.
		case strings.HasPrefix(template.path, ".zazzles/standards/"):
			newStandard = true
		}
	}
	if newStandard && !newIndex {
		fmt.Fprintln(out, "New project standards listed above. Please review routes in .zazzles/standards/index.yaml before use.")
	}
}
