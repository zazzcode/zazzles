//go:build !unix

package review

import (
	"errors"
	"os"
)

const noFollow = 0

// lockFileExclusive refuses: the review log needs a Unix file lock.
func lockFileExclusive(*os.File) error {
	return errors.New("the review log needs a Unix system")
}
