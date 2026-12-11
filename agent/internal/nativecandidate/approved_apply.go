//go:build darwin || linux

package nativecandidate

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"time"
)

func applyReviewedCandidate(ctx context.Context, client AuditClient, root *os.Root, evidenceDir, target string, item Item, itemHash string) error {
	if itemHash != os.Getenv("ZAZZLES_NATIVE_APPROVED_ITEM_SHA256") {
		return errors.New("operator reviewed item digest required")
	}
	q, req, err := loadQualifiedPatch(root, item)
	if err != nil {
		return err
	}
	abs, err := filepath.Abs(target)
	if err != nil {
		return err
	}
	physical, err := filepath.EvalSymlinks(abs)
	if err != nil || inside(evidenceDir, physical) || inside(physical, evidenceDir) {
		return errors.New("target and qualification evidence must have separate roots")
	}
	client, err = client.trusted(physical, evidenceDir)
	if err != nil {
		return err
	}
	actualAudit, err := client.binaryDigest()
	if err != nil || actualAudit != q.AuditSHA256 {
		return errors.New("trusted Audit executable differs from qualification")
	}
	ctx, cancel := context.WithTimeout(ctx, time.Duration(req.Budget.TotalSeconds)*time.Second)
	defer cancel()
	verified, err := verifyQualification(ctx, client, root, evidenceDir, q, req, item, os.Getenv("ZAZZLES_NATIVE_EXECUTION_SHA256"), nil, nil)
	if err != nil {
		return err
	}
	return runApprovedTransaction(ctx, physical, itemHash, q.ParentTree, item, verified.Replacements)
}
