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

// planWorkName is the record of what became of the planned pull requests. The remediation or a person writes it
// beside the plan. Audit only reads it, and only for audit report.
const planWorkName = "remediation-work.json"

// planWork is the page that audit report draws from a saved plan and the record of its work. problem says why there
// is none, and then the plan and the page stay as they are.
type planWork struct {
	page    []byte
	problem error
}

// readPlanWork gives nil for a folder without a record of the work.
func readPlanWork(out string) *planWork {
	if _, err := os.Lstat(filepath.Join(out, planWorkName)); errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	var page bytes.Buffer
	if err := drawPlanWork(out, &page); err != nil {
		return &planWork{problem: err}
	}
	return &planWork{page: page.Bytes()}
}

func drawPlanWork(out string, page io.Writer) error {
	data, err := savedPlanFile(out, planWorkName, remediationplan.WorkLimit)
	if err != nil {
		return err
	}
	work, err := remediationplan.DecodeWork(data)
	if err != nil {
		return err
	}
	plan, err := savedPlanFile(out, planName, remediationplan.FileLimit)
	if err != nil {
		return err
	}
	if err := work.Follows(plan); err != nil {
		return err
	}
	record, err := remediationplan.Decode(plan)
	if err != nil {
		return err
	}
	return planpage.WriteWork(page, record, work)
}

// savedPlanFile asks for a regular file before it opens one: opening a named pipe waits for a writer.
func savedPlanFile(out, name string, limit int64) ([]byte, error) {
	if info, err := os.Lstat(filepath.Join(out, name)); err == nil && !info.Mode().IsRegular() {
		return nil, errors.New(name + " is not a regular file")
	}
	return boundedRawFile(out, name, limit)
}

// names are the files that report replaces when the plan has a record of its work: the page, and never the plan.
func (w planWork) names() []string {
	if w.problem != nil {
		return nil
	}
	return []string{planPageName}
}

// write puts the page into the staged folder, or says in one line why it was not drawn. Without a plan in that folder
// nothing else draws a page there.
func (w planWork) write(stage string, summary *digestSummary) error {
	if w.problem != nil {
		summary.plan = append(summary.plan, "work: "+planWorkName+" was not used: "+model.CleanText(w.problem.Error()))
		summary.planMissing = true
		return nil
	}
	return writeArtifact(filepath.Join(stage, planPageName), func(to io.Writer) error {
		_, err := to.Write(w.page)
		return err
	})
}
