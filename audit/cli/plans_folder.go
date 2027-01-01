package cli

import (
	"errors"
	"io"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/zazzcode/zazzles/audit/internal/sysenv"
	"github.com/zazzcode/zazzles/internal/planpage"
	"github.com/zazzcode/zazzles/internal/projectsettings"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// nextPlanName is the plan of a later run that waits in the plans folder, because somebody works on the one that is there.
const nextPlanName = "remediation-plan.next.json"

// plansFolderNames are all files that Audit writes into the plans folder. The plan comes last, as publish wants it.
var plansFolderNames = []string{nextPlanName, planPageName, planWorkName, planName}

var (
	errNoSavedPlan = errors.New("the plans folder has no " + planName)
	errNoSavedWork = errors.New(planWorkName + " is missing. It names the plan that was saved, so without it nobody can say whether the plan was changed since")
)

// plansFolderFor is the plans folder that a command works in. option is its --plans: it wins and is used as it is.
func plansFolderFor(target, option string, vars sysenv.Vars) (string, error) {
	if option != "" {
		return canonicalOutput(option)
	}
	target, err := absDir(target)
	if err != nil {
		return "", err
	}
	settings, err := projectsettings.Load(target)
	if err != nil {
		return "", err
	}
	return plansFolder(target, settings.Plans.AuditFolder, vars)
}

// plansFolder is the folder that the settings of target name for its plan. Rule: a folder in the application is used as
// it is. One outside can be that of several applications, so each has a folder with its name there.
func plansFolder(target, setting string, vars sysenv.Vars) (string, error) {
	wrong := func(why string) error {
		return errors.New("plans.audit_folder in " + projectsettings.File + ": " + why + "; choose another folder there, or use --plans")
	}
	root, err := settingsFolder(target, setting, vars)
	if err != nil {
		return "", wrong(err.Error())
	}
	folder, err := canonicalOutput(root)
	if err == nil && !within(target, folder) {
		folder, err = canonicalOutput(filepath.Join(folder, filepath.Base(target)))
	}
	if err != nil {
		return "", wrong(err.Error())
	}
	if within(folder, target) {
		return "", wrong("it is the application itself, or holds it")
	}
	return folder, nil
}

// savedPlanFiles are the files of the plan that lie in target, relative to it and with slashes. They are written for the
// remediation, so they are no change of the checkout and no use of a package. Another file in that folder counts. A
// setting that gives no folder is refused where a plan is saved, and not here.
func savedPlanFiles(target, setting string, vars sysenv.Vars) []string {
	folder, err := plansFolder(target, setting, vars)
	if err != nil || !within(target, folder) {
		return nil
	}
	relative, err := filepath.Rel(target, folder)
	if err != nil {
		return nil
	}
	var out []string
	for _, name := range plansFolderNames {
		out = append(out, filepath.ToSlash(filepath.Join(relative, name)))
	}
	return out
}

// countedNotice says that the next audit does not leave out the plan that was saved into folder, because only the settings
// can tell it where the plan lies. It is empty when the folder is that of the settings, or outside of the application.
func countedNotice(target, folder string, vars sysenv.Vars) string {
	target, err := absDir(target)
	if err != nil || !within(target, folder) {
		return ""
	}
	if settings, err := projectsettings.Load(target); err == nil {
		if named, err := plansFolder(target, settings.Plans.AuditFolder, vars); err == nil && named == folder {
			return ""
		}
	}
	return "the next audit counts these files as a change of the application, and can take the packages that they name for used ones, " +
		"because plans.audit_folder in " + projectsettings.File + " does not name this folder"
}

// followedPlan is a saved plan with the work on it. work is nil for a plan without a pull request, which has none.
type followedPlan struct {
	provenRecord
	work *remediationplan.Work
}

// readPlansFolder reads the plan of the remediation and its progress. The run that the plan came from is not needed:
// audit plan save proved the plan, and the work names the plan that it is about, so a plan that was changed since is refused.
func readPlansFolder(folder string) (*followedPlan, error) {
	if !absent(folder, stageName) {
		return nil, errInterrupted
	}
	if absent(folder, planName) {
		return nil, errNoSavedPlan
	}
	var data []byte
	var work *remediationplan.Work
	var err error
	if absent(folder, planWorkName) {
		data, err = savedPlanFile(folder, planName, remediationplan.FileLimit)
	} else {
		data, work, err = readWorkAndPlan(folder)
	}
	if err != nil {
		return nil, err
	}
	record, err := remediationplan.Decode(data)
	if err == nil {
		err = record.Check()
	}
	if err != nil {
		return nil, err
	}
	out := &followedPlan{provenRecord: provenRecord{record: record, sha256: digest(data), data: data}}
	switch {
	case !hasRequests(record):
		return out, nil
	case work == nil:
		return nil, errNoSavedWork
	}
	out.work = work
	if err := work.Check(record); err != nil {
		return nil, errors.New(planWorkName + " does not fit the plan: " + err.Error())
	}
	return out, nil
}

func absent(folder, name string) bool {
	_, err := os.Lstat(filepath.Join(folder, name))
	return errors.Is(err, fs.ErrNotExist)
}

// draw draws the page of the plan, with the progress when the plan has pull requests.
func (p followedPlan) draw(w io.Writer) error {
	if p.work == nil {
		return planpage.Write(w, p.record)
	}
	return planpage.WriteWork(w, p.record, *p.work)
}

func hasRequests(r remediationplan.Record) bool {
	for _, p := range r.Projects {
		if len(p.Units) > 0 {
			return true
		}
	}
	return false
}
