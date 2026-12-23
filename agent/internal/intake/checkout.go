package intake

import (
	"fmt"
	"path"
	"slices"
	"strings"
)

// Committed is one project of a commit, for comparing an installed checkout with it.
type Committed struct {
	Project Project
	Lock    []byte
	// Inputs maps each file that an Audit capture binds to its SHA-256, "" when it is absent.
	Inputs  map[string]string
	objects map[string]gitTreeObject
}

// ReadCommitted reads the project from the commit, not from a working tree.
func ReadCommitted(repository, revision, project string) (Committed, error) {
	s := newSnapshot(repository)
	_, projects, err := s.inventory(revision)
	if err != nil {
		return Committed{}, err
	}
	index := slices.IndexFunc(projects, func(p Project) bool { return p.ID == project })
	if index < 0 {
		return Committed{}, fmt.Errorf("the commit has no project %q", project)
	}
	p := projects[index]
	inputs, err := s.committedInputs(p)
	if err != nil {
		return Committed{}, err
	}
	c := Committed{Project: p, Inputs: map[string]string{}, objects: s.objects}
	for name, in := range inputs {
		c.Inputs[name] = in.sha256
	}
	lock, err := s.blob(s.objects[path.Join(p.Dir, nodeManagers[p.Ecosystem].lock)].id, largeLimit)
	c.Lock = lock.data
	return c, err
}

// Folder maps the files and links that the commit holds below dir to their Git object IDs.
func (c Committed) Folder(dir string) map[string]string {
	files := map[string]string{}
	for name, object := range c.objects {
		if object.kind == "blob" && (dir == "." || strings.HasPrefix(name, dir+"/")) {
			files[name] = object.id
		}
	}
	return files
}
