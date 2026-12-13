//go:build !darwin && !linux

package codescan

import (
	"errors"
	"os"
)

func openArtifact(_ *os.Root, _ string) (*os.File, error) {
	return nil, errors.New("unsafe_file: fixed artifact reader unavailable on this system")
}
