package main

import (
	_ "embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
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
	//go:embed standards/sensitive-data-logging.md
	logging []byte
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
	{".zazzles/standards/sensitive-data-logging.md", logging},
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
	for _, template := range p.files {
		fmt.Fprintf(out, "%sadd %s\n", prefix, template.path)
	}
}
