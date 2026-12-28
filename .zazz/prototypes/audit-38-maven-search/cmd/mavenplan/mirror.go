package main

import (
	"context"
	"os"
	"path/filepath"

	"example.test/resolver/maven"
)

// mirroring is a registry that writes every document that it finds into a directory, at the path
// that a local Maven repository gives it. With it, the documents that a resolution read can be
// handed to Maven for an offline run. It is for the check command only.
type mirroring struct {
	maven.Registry
	dir string
}

func (m mirroring) Document(ctx context.Context, path string) ([]byte, bool, error) {
	data, found, err := m.Registry.Document(ctx, path)
	if err == nil && found {
		file := filepath.Join(m.dir, filepath.FromSlash(path))
		if _, exists := os.Stat(file); exists != nil {
			if err := os.MkdirAll(filepath.Dir(file), 0o755); err == nil {
				_ = os.WriteFile(file, data, 0o644) // A mirror that cannot be written is no mirror.
			}
		}
	}
	return data, found, err
}
