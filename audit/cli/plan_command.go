package cli

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/schema"
	"github.com/zazzcode/zazzles/internal/projectsettings"
	"github.com/zazzcode/zazzles/internal/remediationplan"
)

// planUsage is the command line of audit plan.
const planUsage = `usage: audit plan <save|draw> [options]

  save  put the plan of an audit run into the plans folder of the application, with its page and a file for the progress
        audit plan save --bundle <run> [--target <project>] [--plans <dir>]
  draw  draw the page again from the plan and the progress
        audit plan draw [--target <project>] [--plans <dir>]
`

// plansCommand keeps the plan of a remediation in the application. Only the person or the Agent who starts the remediation
// knows which run it follows, so audit run never does this by itself.
func plansCommand(args []string, env Env, stdout, stderr io.Writer) int {
	if len(args) == 0 || args[0] != "save" && args[0] != "draw" {
		fmt.Fprint(stderr, planUsage)
		return exitUsage
	}
	save := args[0] == "save"
	fs := flags("plan "+args[0], stderr)
	target := fs.String("target", ".", "the application")
	plans := fs.String("plans", "", "the plans folder, used as it is; without it plans.audit_folder in .zazzles/settings.yaml")
	var run *string
	if save {
		run = fs.String("bundle", "", "the folder of the audit run")
	}
	if fs.Parse(args[1:]) != nil {
		return exitUsage
	}
	switch {
	case fs.NArg() != 0:
		return usage(stderr, "plan "+args[0]+" takes no positional arguments")
	case save && *run == "":
		return usage(stderr, "plan save requires --bundle")
	case explicitlySet(fs, "plans") && *plans == "":
		return usage(stderr, "--plans requires a directory")
	}
	folder, err := plansFolderFor(*target, *plans, env.vars)
	if err != nil {
		return operational(stderr, err)
	}
	var written string
	if save {
		var notice string
		if written, notice, err = savePlan(*run, folder, env); err == nil {
			if notice != "" {
				fmt.Fprintln(stderr, "audit: "+notice)
			}
			// Only the settings tell the next audit where the plan lies.
			if *plans != "" {
				fmt.Fprintln(stderr, "audit: if this folder lies in the application, plans.audit_folder in "+projectsettings.File+
					" has to name it. Without that setting it is "+defaultPlans+". Otherwise the next audit counts the plan as a change, and the packages in it as used")
			}
		}
	} else {
		written, err = drawPlansFolder(folder)
	}
	if err != nil {
		return operational(stderr, err)
	}
	fmt.Fprintln(stdout, filepath.Join(folder, written))
	return exitOK
}

// drawPlansFolder draws the page again and gives its name.
func drawPlansFolder(folder string) (string, error) {
	plan, err := readPlansFolder(folder)
	if err != nil {
		return "", err
	}
	var page bytes.Buffer
	if err := plan.draw(&page); err != nil {
		return "", err
	}
	return planPageName, publishPlans(folder, map[string][]byte{planPageName: page.Bytes()}, []string{planPageName})
}

// savePlan puts the plan of a run into the plans folder and gives the name of the file to look at. Everything is made,
// and every refusal is done, before the first file is written. Rule: what somebody wrote about the work on another plan is
// never replaced, and its file not even moved. The new plan then waits beside it, and notice says so. A plan that waits
// stays until it is the one that is saved.
func savePlan(run, folder string, env Env) (written, notice string, err error) {
	if !absent(folder, stageName) {
		return "", "", errInterrupted
	}
	proven, err := planToSave(run, folder, runBuild(env))
	if err != nil {
		return "", "", err
	}
	old, err := savedWork(folder)
	if err != nil {
		return "", "", err
	}
	plan := followedPlan{provenRecord: *proven}
	files, names := map[string][]byte{planName: proven.data}, []string{planPageName, planWorkName, planName}
	switch {
	case old != nil && old.PlanSHA256 != proven.sha256 && old.BegunRequest():
		return nextPlanName, "work on the plan that is there has begun, so it stays, and the new plan is " + nextPlanName,
			publishPlans(folder, map[string][]byte{nextPlanName: proven.data}, []string{nextPlanName})
	case !hasRequests(proven.record):
	case old != nil && old.PlanSHA256 == proven.sha256:
		plan.work, names = old, []string{planPageName, planName}
	default:
		plan.work = &remediationplan.Work{Schema: remediationplan.WorkSchema, PlanSHA256: proven.sha256,
			ReadAt: env.Now().UTC().Format(time.RFC3339), Projects: []remediationplan.WorkProject{}}
		data, err := plan.work.Encode()
		if err != nil {
			return "", "", err
		}
		files[planWorkName] = append(data, '\n')
	}
	var page bytes.Buffer
	if err := plan.draw(&page); err != nil {
		return "", "", err
	}
	files[planPageName] = page.Bytes()
	if waiting, err := savedPlanFile(folder, nextPlanName, remediationplan.FileLimit); err == nil && bytes.Equal(waiting, proven.data) {
		names = append([]string{nextPlanName}, names...)
	}
	return planPageName, "", publishPlans(folder, files, names)
}

// planToSave gives the plan of a run that a remediation can follow, or says why there is none.
func planToSave(run, folder string, running model.RunBuild) (*provenRecord, error) {
	dir, err := absDir(run)
	if err != nil {
		return nil, errors.New("the audit run cannot be opened")
	}
	base, _ := schema.BundleBase(dir)
	if _, isRun := schema.BundleBase(folder); isRun || within(base, folder) {
		return nil, errors.New("the plans folder is an audit run or lies in this one, and a run keeps its own plan. Choose another folder")
	}
	q, err := openQuery(dir)
	if err != nil {
		return nil, err
	}
	defer q.close()
	if !q.hasRun {
		return nil, errors.New("the audit run has no raw/run.json, so its plan cannot be proven")
	}
	if q.m.Scope != "all" {
		return nil, fmt.Errorf("the audit run has --scope %s, and a remediation needs the plan of all dependencies", model.CleanText(q.m.Scope))
	}
	proven, line, _ := q.provenPlan(running)
	if line != nil {
		why, err := line.MarshalJSON()
		if err != nil {
			return nil, err
		}
		return nil, fmt.Errorf("the plan of the audit run is not proven: %s", why)
	}
	if proven == nil {
		return nil, errors.New("the audit run has no " + planName)
	}
	var why []string
	for _, p := range proven.record.Projects {
		if p.NoPlan == nil || p.NoPlan.Reason == remediationplan.NoPlanNothingAffected {
			return proven, nil
		}
		why = append(why, p.NoPlan.Reason)
	}
	slices.Sort(why)
	return nil, fmt.Errorf("no project of the audit run has an order of pull requests, and none is clean (%s)", strings.Join(slices.Compact(why), ", "))
}

// savedWork is the progress that lies in the plans folder, nil when there is none. What cannot be read can
// be the work of somebody, so it is refused and not replaced.
func savedWork(folder string) (*remediationplan.Work, error) {
	if absent(folder, planWorkName) {
		return nil, nil
	}
	data, err := savedPlanFile(folder, planWorkName, remediationplan.WorkLimit)
	if err == nil {
		var work remediationplan.Work
		if work, err = remediationplan.DecodeWork(data); err == nil {
			return &work, nil
		}
	}
	return nil, fmt.Errorf("%s in the plans folder cannot be read, and it can hold what somebody wrote: %w. Correct it, or take it away", planWorkName, err)
}

// publishPlans replaces the files with these names in one step. One that files does not have is gone then.
func publishPlans(folder string, files map[string][]byte, names []string) error {
	return publish(folder, names, true, func(stage string) error {
		for name, data := range files {
			if err := writeArtifact(filepath.Join(stage, name), func(w io.Writer) error {
				_, err := w.Write(data)
				return err
			}); err != nil {
				return err
			}
		}
		return nil
	})
}
