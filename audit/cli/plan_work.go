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
// beside the plan. audit report reads the one of a run folder. The one of the plans folder begins with audit plan save, which
// also carries its entries over to a new plan.
const planWorkName = "remediation-work.json"

// What audit report says when it cannot use what somebody wrote about the work. The reason follows.
const (
	workNotUsed = "work: " + planWorkName + " was not used: "
	listNotUsed = "list: the pull requests in " + planPageName + " were not carried over, and the page stays as it is: "
)

// planWork is the page that audit report draws from a saved plan and from what became of its pull requests. problem says
// why there is none, after the words of notUsed, and then the plan and the page stay as they are.
type planWork struct {
	page    []byte
	notUsed string
	problem error
}

// readPlanWork gives nil for a folder in which nobody wrote what became of the plan. Rule: the record of the work decides
// alone. Without it, what somebody wrote into the list of the page that stands there is kept.
func readPlanWork(out string) *planWork {
	draw, notUsed := drawPlanWork, workNotUsed
	if _, err := os.Lstat(filepath.Join(out, planWorkName)); errors.Is(err, fs.ErrNotExist) {
		list, err := savedList(out)
		if err == nil && (list == nil || !list.Begun()) {
			return nil
		}
		draw, notUsed = func(out string, page io.Writer) error { return drawPlanAgain(out, list, err, page) }, listNotUsed
	}
	var page bytes.Buffer
	if err := draw(out, &page); err != nil {
		return &planWork{notUsed: notUsed, problem: err}
	}
	return &planWork{page: page.Bytes()}
}

// savedList reads the list of pull requests in the page that stands in the folder, nil without a page or a list. What is
// no regular file is left to publish, which refuses to replace it.
func savedList(out string) (*remediationplan.Work, error) {
	if info, err := os.Lstat(filepath.Join(out, planPageName)); err != nil || !info.Mode().IsRegular() {
		return nil, nil
	}
	page, err := boundedRawFile(out, planPageName, remediationplan.FileLimit)
	if err != nil {
		return nil, err
	}
	return planpage.ReadList(page)
}

// drawPlanAgain draws the page of the saved plan with what its older list says. problem is why that list was not read.
func drawPlanAgain(out string, list *remediationplan.Work, problem error, page io.Writer) error {
	if problem != nil {
		return problem
	}
	plan, err := savedPlanFile(out, planName, remediationplan.FileLimit)
	if err != nil {
		return err
	}
	if err := list.Follows(plan); err != nil {
		return err
	}
	record, err := remediationplan.Decode(plan)
	if err != nil {
		return err
	}
	return planpage.WriteAgain(page, record, *list)
}

func drawPlanWork(out string, page io.Writer) error {
	plan, work, err := readWorkAndPlan(out)
	if err != nil {
		return err
	}
	record, err := remediationplan.Decode(plan)
	if err != nil {
		return err
	}
	return planpage.WriteWork(page, record, *work)
}

// readWorkAndPlan reads the record of the work and the bytes of the plan that it is about. An error about the record does not
// name its file: each caller does.
func readWorkAndPlan(folder string) (plan []byte, work *remediationplan.Work, err error) {
	data, err := savedPlanFile(folder, planWorkName, remediationplan.WorkLimit)
	if err != nil {
		return nil, nil, err
	}
	read, err := remediationplan.DecodeWork(data)
	if err != nil {
		return nil, nil, err
	}
	if plan, err = savedPlanFile(folder, planName, remediationplan.FileLimit); err != nil {
		return nil, nil, err
	}
	return plan, &read, read.Follows(plan)
}

// savedPlanFile asks for a regular file before it opens one: opening a named pipe waits for a writer.
func savedPlanFile(out, name string, limit int64) ([]byte, error) {
	if info, err := os.Lstat(filepath.Join(out, name)); err == nil && !info.Mode().IsRegular() {
		return nil, errors.New(name + " is not a regular file")
	}
	return boundedRawFile(out, name, limit)
}

// names are the files that report replaces when somebody worked on the plan: the page, and never the plan.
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
		summary.plan = append(summary.plan, w.notUsed+model.CleanText(w.problem.Error()))
		summary.planMissing = true
		return nil
	}
	return writeArtifact(filepath.Join(stage, planPageName), func(to io.Writer) error {
		_, err := to.Write(w.page)
		return err
	})
}
