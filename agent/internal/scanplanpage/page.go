// Package scanplanpage renders the self-contained Code Scan remediation plan
// HTML page from saved plan, phase, and work records without network access.
package scanplanpage

import (
	"bytes"
	"crypto/sha256"
	_ "embed"
	"encoding/base64"
	"errors"
	"fmt"
	"html/template"
	"io"
	"os"
	"path/filepath"

	"github.com/zazzcode/zazzles/agent/internal/scanplan"
	"github.com/zazzcode/zazzles/internal/planpage"
	"github.com/zazzcode/zazzles/internal/reportview"
)

// PageFileName is the canonical HTML filename inside the Code Scan plans folder.
const PageFileName = "remediation-plan.html"

//go:embed page.html
var pageTemplateSource string

//go:embed scanpage.css
var scanPageStyles string

//go:embed progress.js
var progressScript string

//go:embed choose.js
var chooseScript string

//go:embed save.js
var saveScript string

func embeddedScript() string {
	return "(function(){\n'use strict';\n" + chooseScript + "\n" + progressScript + "\n" + saveScript + "\n})();\n"
}

// Options configures HTML page rendering.
type Options struct {
	PlansFolder string
}

// DrawResult reports a freshly written remediation-plan.html.
type DrawResult struct {
	Kind        string `json:"kind"`
	Path        string `json:"path"`
	PlansFolder string `json:"plans_folder"`
	PlanSHA256  string `json:"plan_sha256"`
	Application string `json:"application"`
}

func scriptHash() string {
	sum := sha256.Sum256([]byte(embeddedScript()))
	return base64.StdEncoding.EncodeToString(sum[:])
}

func cspAttr() template.HTMLAttr {
	return template.HTMLAttr(fmt.Sprintf(`content="default-src 'none'; img-src data:; style-src 'unsafe-inline'; script-src 'sha256-%s'; base-uri 'none'; form-action 'none'"`, scriptHash()))
}

var pageTmpl = template.Must(template.New("scanplanpage").Funcs(template.FuncMap{
	"styles":     func() template.CSS { return planpage.Styles() + template.CSS(scanPageStyles) },
	"workStyles": func() template.CSS { return planpage.WorkStyles() },
	"script":     func() template.JS { return template.JS(embeddedScript()) },
	"jsonJS":     func(s string) template.JS { return template.JS(s) },
	"csp":        cspAttr,
}).Parse(pageTemplateSource + reportview.Header))

// Write renders remediation-plan.html to w from a validated plan and optional
// phases and work records. It writes nothing if validation fails.
func Write(w io.Writer, plan scanplan.Plan, planBytes []byte, phases *scanplan.Phases, work *scanplan.Work, opts Options) error {
	if len(planBytes) == 0 {
		var err error
		planBytes, err = scanplan.MarshalPlan(plan)
		if err != nil {
			return err
		}
	}
	if plan.Schema != scanplan.PlanSchema {
		return fmt.Errorf("plan schema is %q, want %q", plan.Schema, scanplan.PlanSchema)
	}
	if phases != nil {
		if errs := scanplan.CheckPhases(plan, planBytes, *phases); len(errs) > 0 {
			return &scanplan.RefusalError{Lines: errs}
		}
	}
	if work != nil {
		if errs := scanplan.ValidateWork(plan, planBytes, phases, *work); len(errs) > 0 {
			return &scanplan.RefusalError{Lines: errs}
		}
	}
	v, err := buildPageView(plan, planBytes, phases, work, opts)
	if err != nil {
		return err
	}
	var buf bytes.Buffer
	if err := pageTmpl.Execute(&buf, v); err != nil {
		return err
	}
	_, err = w.Write(planpage.SanitizeHTML(buf.Bytes()))
	return err
}

// WriteFile renders remediation-plan.html and replaces it atomically inside plansDir.
func WriteFile(plansDir string, plan scanplan.Plan, planBytes []byte, phases *scanplan.Phases, work *scanplan.Work, opts Options) (string, error) {
	var buf bytes.Buffer
	if err := Write(&buf, plan, planBytes, phases, work, opts); err != nil {
		return "", err
	}
	if err := os.MkdirAll(plansDir, 0o755); err != nil {
		return "", fmt.Errorf("cannot create plans folder: %w", err)
	}
	dest := filepath.Join(plansDir, PageFileName)
	if err := writeAtomicHTML(dest, buf.Bytes()); err != nil {
		return "", err
	}
	return dest, nil
}

// DrawFromDir loads remediation-plan.json (and optional phases/work files) from
// the resolved plans directory and writes remediation-plan.html atomically.
func DrawFromDir(targetDir, plansDirFlag string) (DrawResult, error) {
	plansDir, err := scanplan.ResolvePlansFolder(targetDir, plansDirFlag)
	if err != nil {
		return DrawResult{}, err
	}
	plan, planBytes, err := scanplan.LoadPlan(plansDir)
	if err != nil {
		return DrawResult{}, err
	}
	var phases *scanplan.Phases
	if ph, _, ok, err := scanplan.LoadOptionalPhases(plansDir); err != nil {
		return DrawResult{}, &scanplan.RefusalError{Lines: []string{err.Error()}}
	} else if ok {
		if errs := scanplan.CheckPhases(plan, planBytes, ph); len(errs) > 0 {
			return DrawResult{}, &scanplan.RefusalError{Lines: errs}
		}
		phases = &ph
	}
	var work *scanplan.Work
	if w, _, ok, err := scanplan.LoadOptionalWork(plansDir); err != nil {
		return DrawResult{}, &scanplan.RefusalError{Lines: []string{err.Error()}}
	} else if ok {
		if errs := scanplan.ValidateWork(plan, planBytes, phases, w); len(errs) > 0 {
			return DrawResult{}, &scanplan.RefusalError{Lines: errs}
		}
		work = &w
	}

	displayFolder := displayPlansFolder(targetDir, plansDir)
	pagePath, err := WriteFile(plansDir, plan, planBytes, phases, work, Options{PlansFolder: displayFolder})
	if err != nil {
		return DrawResult{}, err
	}
	return DrawResult{
		Kind:        "page",
		Path:        pagePath,
		PlansFolder: displayFolder,
		PlanSHA256:  scanplan.SHA256(planBytes),
		Application: plan.Application,
	}, nil
}

func displayPlansFolder(targetDir, plansDir string) string {
	target := targetDir
	if target == "" {
		target = "."
	}
	absTarget, err := filepath.Abs(filepath.Clean(target))
	if err != nil {
		return ".zazzles/plans/scan"
	}
	if eval, err := filepath.EvalSymlinks(absTarget); err == nil {
		absTarget = eval
	}
	absPlans := plansDir
	if eval, err := filepath.EvalSymlinks(plansDir); err == nil {
		absPlans = eval
	}
	if rel, err := filepath.Rel(absTarget, absPlans); err == nil && rel != "" && rel != "." && rel != ".." && !filepath.IsAbs(rel) && !startsWithParent(rel) {
		return filepath.ToSlash(rel)
	}
	return ".zazzles/plans/scan"
}

func startsWithParent(rel string) bool {
	return rel == ".." || len(rel) >= 3 && rel[:3] == ".."+string(filepath.Separator)
}

func writeAtomicHTML(dest string, data []byte) error {
	if fi, err := os.Lstat(dest); err == nil {
		if fi.Mode()&os.ModeSymlink != 0 || !fi.Mode().IsRegular() {
			return errors.New("refusing to write remediation-plan.html through a symlink or non-regular file")
		}
	}
	tmp, err := os.CreateTemp(filepath.Dir(dest), ".remediation-plan-html-*.tmp")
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
	if err := os.Rename(tmpPath, dest); err != nil {
		return err
	}
	cleanup = false
	return nil
}
