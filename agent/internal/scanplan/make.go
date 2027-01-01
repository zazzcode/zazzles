package scanplan

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/zazzcode/zazzles/agent/internal/codescan"
)

// ErrPlanExists is returned by Make when remediation-plan.json already exists.
var ErrPlanExists = errors.New("remediation-plan.json already exists; leaving it unchanged")

// MakeOptions configures Make.
type MakeOptions struct {
	FindingsPath string
	TargetDir    string
	PlansDir     string
	Name         string
}

// MakeResult summarizes a freshly written remediation-plan.json.
type MakeResult struct {
	Kind        string `json:"kind"`
	Path        string `json:"path"`
	PlanSHA256  string `json:"plan_sha256"`
	Application string `json:"application"`
	Items       int    `json:"items"`
	Findings    int    `json:"findings"`
	ReviewItems int    `json:"review_items"`
}

// Make reads a saved scan, builds remediation-plan.json, and writes it atomically
// into the resolved plans folder without overwriting an existing plan.
func Make(opts MakeOptions) (MakeResult, error) {
	if opts.FindingsPath == "" {
		return MakeResult{}, errors.New("--findings FILE is required")
	}
	target := opts.TargetDir
	if target == "" {
		target = "."
	}
	absTarget, err := filepath.Abs(filepath.Clean(target))
	if err != nil {
		return MakeResult{}, fmt.Errorf("cannot resolve target directory: %w", err)
	}
	appName := opts.Name
	if appName == "" {
		appName = filepath.Base(absTarget)
	}

	plansDir, err := ResolvePlansFolder(absTarget, opts.PlansDir)
	if err != nil {
		return MakeResult{}, err
	}
	planPath := filepath.Join(plansDir, PlanFileName)
	if _, err := os.Lstat(planPath); err == nil {
		return MakeResult{}, ErrPlanExists
	} else if !errors.Is(err, fs.ErrNotExist) {
		return MakeResult{}, fmt.Errorf("cannot check existing plan: %w", err)
	}

	src, err := codescan.LoadPlanSource(opts.FindingsPath)
	if err != nil {
		return MakeResult{}, err
	}
	plan, err := Build(src, appName)
	if err != nil {
		return MakeResult{}, err
	}
	data, err := MarshalPlan(plan)
	if err != nil {
		return MakeResult{}, err
	}
	if err := os.MkdirAll(plansDir, 0o755); err != nil {
		return MakeResult{}, fmt.Errorf("cannot create plans folder: %w", err)
	}
	if err := writeAtomicNew(planPath, data); err != nil {
		return MakeResult{}, err
	}

	repairCount, reviewCount := 0, 0
	for _, it := range plan.Items {
		for _, f := range it.Findings {
			if len(f.ID) > 0 && f.ID[0] == 'F' {
				repairCount++
			} else {
				reviewCount++
			}
		}
	}
	return MakeResult{
		Kind:        "plan",
		Path:        planPath,
		PlanSHA256:  SHA256(data),
		Application: appName,
		Items:       len(plan.Items),
		Findings:    repairCount,
		ReviewItems: reviewCount,
	}, nil
}

func writeAtomicNew(dest string, data []byte) error {
	if _, err := os.Lstat(dest); err == nil {
		return ErrPlanExists
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".remediation-plan-*.tmp")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()
	if _, err := tmp.Write(data); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Chmod(tmpPath, 0o644); err != nil {
		return err
	}
	// Link atomically fails if dest appeared concurrently; remove temp afterward.
	if err := os.Link(tmpPath, dest); err != nil {
		if errors.Is(err, fs.ErrExist) {
			return ErrPlanExists
		}
		return err
	}
	cleanup = false
	_ = os.Remove(tmpPath)
	return nil
}
