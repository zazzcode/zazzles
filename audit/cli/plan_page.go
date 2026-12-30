package cli

import (
	"bytes"
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/internal/planpage"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// planPageName is the page of the remediation plan. It follows the record: written with it, taken
// away with it and left with it. The manifest names neither.
const planPageName = "remediation-plan.html"

// drawPlanPage draws a record; tests replace it to reach its failure.
var drawPlanPage = planpage.Write

// writePlanPage draws the page of the record that is in the staged folder. It reads the file and
// takes no value from the command, so the page of a run is the page that anybody gets from the file.
// Without a record there is no page. The notice says why a page that has a record is missing. A page
// that was drawn and that the disk refuses is an error, as for every other staged file.
func writePlanPage(stage string) (notice string, err error) {
	data, err := os.ReadFile(filepath.Join(stage, planName))
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	var page bytes.Buffer
	if err == nil {
		err = planPageOf(data, &page)
	}
	if err != nil {
		return "plan page: not written: " + model.CleanText(err.Error()), nil
	}
	return "", writeArtifact(filepath.Join(stage, planPageName), func(w io.Writer) error {
		_, err := w.Write(page.Bytes())
		return err
	})
}

func planPageOf(data []byte, w io.Writer) error {
	record, err := remediationplan.Decode(data)
	if err != nil {
		return err
	}
	return drawPlanPage(w, record)
}

// planPageBeside says what report.html needs to know of the page that will stand beside it, nil when none
// will. The staged files come first, then those that stay in the saved folder. Rule: a record that is not
// known to be of these findings gives nil, so the report keeps its own recommendations.
func planPageBeside(f model.Findings, stage, saved string) *model.PlanPageView {
	read := func(name string) (data []byte, folder string) {
		for _, folder := range []string{stage, saved} {
			if folder == "" {
				continue
			}
			if data, err := savedPlanFile(folder, name, remediationplan.FileLimit); err == nil {
				return data, folder
			}
		}
		return nil, ""
	}
	data, folder := read(planName)
	if _, page := read(planPageName); data == nil || page == "" {
		return nil
	}
	record, err := remediationplan.Decode(data)
	if err != nil {
		return nil
	}
	of := record.Identity.AuditRun
	if known := of != nil && f.AuditRun != nil; known && of.DataSHA256 != f.AuditRun.DataSHA256 || !known && folder != stage {
		return nil
	}
	view := &model.PlanPageView{File: planPageName}
	for _, p := range record.Projects {
		if p.NoPlan == nil {
			view.Steps = append(view.Steps, model.PlanPageProject{Dir: p.Dir, Ecosystem: p.Ecosystem, Pins: p.Source == remediationplan.SourcePlanner})
		}
	}
	return view
}

// withoutPage adds the notice about the page, "" when there is none, after the lines about the plan.
// A missing page ends the command as a missing record does.
func (s *digestSummary) withoutPage(notice string) {
	if notice != "" {
		s.plan, s.planMissing = append(s.plan, notice), true
	}
}
