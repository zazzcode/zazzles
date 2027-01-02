package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/sysenv"
	"github.com/zazzcode/zazzles/internal/planpage"
	"github.com/zazzcode/zazzles/internal/projectsettings"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// defaultPlans is the plans folder of an application whose settings name none.
const defaultPlans = ".zazzles/plans/audit"

// stageName is the folder in which publish works. It stays when a command was stopped.
const stageName = ".audit-publish"

// plansFolderNames are all files that Audit writes into the plans folder.
var plansFolderNames = []string{planPageName, planWorkName, planName}

var (
	errNoSavedPlan = errors.New("the plans folder has no " + planName)
	// What publish moved away is never needed again: save and draw make it again, and begun work is not moved.
	errInterrupted = errors.New(stageName + " is there: another command is writing into the plans folder, or one was stopped. If none is running, delete " +
		stageName + " and run that command again")
	errOtherTool = errors.New(planName + " in the plans folder is the plan of another tool, so Audit leaves it as it is. Give Audit a folder of its own in " +
		"plans.audit_folder of " + projectsettings.File + ", or with --plans")
	errUnreadablePlan   = errors.New(planName + " in the plans folder cannot be read")
	errUnreadableFolder = errors.New("the plans folder cannot be read")
	errNoSavedWork      = errors.New(planWorkName + " is missing. It names the plan that was saved, so without it nobody can say whether the plan was changed since")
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
	if setting == "" {
		setting = defaultPlans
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

// followedPlan is a saved plan with the work on it. work is nil for a plan that has none.
type followedPlan struct {
	provenRecord
	work *remediationplan.Work
}

// followed says whether a plan has a work file: it has a pull request, or there was work on an earlier plan.
func followed(r remediationplan.Record, work *remediationplan.Work) bool {
	return work != nil && work.HasEarlier() || slices.ContainsFunc(r.Projects, func(p remediationplan.Project) bool { return len(p.Units) > 0 })
}

// workable says why no command may work in folder: a save there was stopped, or the plan there is that of another tool. A plan
// that names no schema is not known to be one: it can be a plan of Audit that somebody edited, and save puts that back.
func workable(folder string) error {
	if _, err := os.ReadDir(folder); err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%w: %w", errUnreadableFolder, err)
	}
	if !absent(folder, stageName) {
		return errInterrupted
	}
	if absent(folder, planName) {
		return nil
	}
	data, err := savedPlanFile(folder, planName, remediationplan.FileLimit)
	if err != nil {
		return fmt.Errorf("%w: %w", errUnreadablePlan, err)
	}
	var plan struct{ Schema string }
	ours, _, _ := strings.Cut(remediationplan.Schema, "/")
	if json.Unmarshal(data, &plan) == nil && plan.Schema != "" && !strings.HasPrefix(plan.Schema, ours+"/") {
		return errOtherTool
	}
	return nil
}

// planOfAnotherBuild says how to go on with a plan that other planning rules made. Its run has the same rules, so a new one is needed.
const planOfAnotherBuild = "Run Audit again and save the new plan: the progress stays. Or use the version that saved it"

// readPlansFolder reads the plan of the remediation and its progress. The run that the plan came from is not needed:
// audit plan save proved the plan, and the work names the plan that it is about, so a plan that was changed since is refused.
func readPlansFolder(folder string) (*followedPlan, error) {
	if err := workable(folder); err != nil {
		return nil, err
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
		if data, work, err = readWorkAndPlan(folder); err != nil {
			err = fmt.Errorf("%s: %w", planWorkName, err)
		}
	}
	if err != nil {
		return nil, err
	}
	record, err := remediationplan.Decode(data)
	var other *remediationplan.OtherAlgorithmError
	if errors.As(err, &other) {
		err = fmt.Errorf("%w. "+planOfAnotherBuild, err)
	}
	if err == nil {
		err = record.Check()
	}
	if err != nil {
		return nil, err
	}
	out := &followedPlan{provenRecord: provenRecord{record: record, sha256: digest(data), data: data}}
	switch {
	case !followed(record, work):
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

// absent takes only a file that is not there as absent: one that cannot be seen can be one that must not be replaced.
func absent(folder, name string) bool {
	_, err := os.Lstat(filepath.Join(folder, name))
	return errors.Is(err, fs.ErrNotExist)
}

// draw draws the page of the plan, with the progress when it has a work file.
func (p followedPlan) draw(w io.Writer) error {
	if p.work == nil {
		return planpage.Write(w, p.record)
	}
	return planpage.WriteWork(w, p.record, *p.work)
}
