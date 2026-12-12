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
)

type specTemplate struct {
	path string
	body []byte
}

var specTemplates = []specTemplate{
	{specsDir + "/README.md", specsReadme},
	{specsDir + "/specs-index.md", specsIndex},
}

type specsPlan struct {
	createDir bool
	files     []specTemplate
}

func (t target) planSpecs(action string) (specsPlan, error) {
	var plan specsPlan
	if action != "install" {
		return plan, nil
	}
	if err := t.checkDirectories(specsDir); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return specsPlan{createDir: true, files: specTemplates}, nil
		}
		return plan, err
	}
	for _, template := range specTemplates {
		info, err := t.root.Lstat(template.path)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			plan.files = append(plan.files, template)
		case err != nil:
			return specsPlan{}, err
		case !info.Mode().IsRegular():
			return specsPlan{}, fmt.Errorf("%s is not a regular file", template.path)
		}
	}
	return plan, nil
}

func (p specsPlan) seed(t target) error {
	for _, template := range p.files {
		if err := t.replace(template.path, nil, template.body, 0o644); err != nil {
			return err
		}
	}
	return nil
}

func (p specsPlan) say(out io.Writer, prefix string) {
	if p.createDir {
		fmt.Fprintf(out, "%screate %s/\n", prefix, specsDir)
	}
	for _, template := range p.files {
		fmt.Fprintf(out, "%sadd %s\n", prefix, template.path)
	}
}
