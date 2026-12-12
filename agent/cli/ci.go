package cli

import (
	json "encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"os"
	"syscall"

	"github.com/zazzcode/zazzles/agent/internal/intake"
)

func ci(planPath, observedPath string) (intake.CIReport, error) {
	var plan intake.CIPlan
	if err := readCI(planPath, &plan); err != nil {
		return intake.CIReport{}, fmt.Errorf("CI plan: %w", err)
	}
	var observed intake.CIObservations
	if err := readCI(observedPath, &observed); err != nil {
		return intake.CIReport{}, fmt.Errorf("CI observations: %w", err)
	}
	return intake.CheckCI(plan, observed)
}

func readCI(file string, target any) error {
	f, err := os.OpenFile(file, os.O_RDONLY|syscall.O_NOFOLLOW|syscall.O_NONBLOCK, 0)
	if err != nil {
		return err
	}
	defer f.Close()

	info, err := f.Stat()
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return errors.New("expected a regular file")
	}
	const limit = 32 << 20
	if info.Size() > limit {
		return errors.New("oversized request")
	}
	data, err := io.ReadAll(io.LimitReader(f, limit+1))
	if err != nil {
		return err
	}
	if len(data) > limit {
		return errors.New("oversized request")
	}
	return json.Unmarshal(data, target, json.RejectUnknownMembers(true))
}
