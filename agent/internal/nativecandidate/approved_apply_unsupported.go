//go:build !darwin && !linux

package nativecandidate

import (
	"context"
	"errors"
	"os"
)

func applyReviewedCandidate(context.Context, AuditClient, *os.Root, string, string, Item, string) error {
	return errors.New("exact replacement transactions are unavailable on this platform")
}
