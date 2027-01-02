package cli

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/schema"
	"github.com/zazzcode/zazzles/internal/planpage"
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
	if save {
		var notice string
		if notice, err = savePlan(*run, folder, env); err == nil {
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
		err = drawPlansFolder(folder)
	}
	if err != nil {
		return operational(stderr, err)
	}
	fmt.Fprintln(stdout, filepath.Join(folder, planPageName))
	return exitOK
}

// drawPlansFolder draws the page again.
func drawPlansFolder(folder string) error {
	plan, err := readPlansFolder(folder)
	if err != nil {
		return err
	}
	var page bytes.Buffer
	if err := plan.draw(&page); err != nil {
		return err
	}
	return publishPlans(folder, map[string][]byte{planPageName: page.Bytes()}, []string{planPageName})
}

// savePlan puts the plan of a run into the plans folder. Everything is made, and every refusal is done, before the first file
// is written. Rule: what somebody wrote about the work on another plan is carried over to this one, and notice says so. About
// the same plan, its file is not touched.
func savePlan(run, folder string, env Env) (notice string, err error) {
	if err := workable(folder); err != nil {
		return "", err
	}
	proven, err := planToSave(run, folder, runBuild(env))
	if err != nil {
		return "", err
	}
	work, err := savedWork(folder)
	if err != nil {
		return "", err
	}
	files, names := map[string][]byte{planName: proven.data}, []string{planPageName, planName}
	if work == nil || work.PlanSHA256 != proven.sha256 {
		next := remediationplan.Work{Schema: remediationplan.WorkSchema, PlanSHA256: proven.sha256,
			ReadAt: env.Now().UTC().Format(time.RFC3339), Projects: []remediationplan.WorkProject{}}
		if work != nil && work.Written() {
			if next.Projects, err = carryWork(folder, *work, proven.record); err != nil {
				return "", err
			}
			next.ReadAt, notice = work.ReadAt, carriedOver(next, proven.record)
		}
		data, err := next.Encode()
		if err != nil {
			return "", err
		}
		if len(data) >= remediationplan.WorkLimit {
			return "", fmt.Errorf("%s would be over its limit of %d bytes. Take entries of earlier plans out of it that nobody needs", planWorkName, remediationplan.WorkLimit)
		}
		work, files[planWorkName] = &next, append(data, '\n')
	}
	if !followed(proven.record, work) {
		work, names = nil, []string{planPageName, planWorkName, planName}
		delete(files, planWorkName)
	}
	var page bytes.Buffer
	if err := (followedPlan{provenRecord: *proven, work: work}).draw(&page); err != nil {
		return "", err
	}
	files[planPageName] = page.Bytes()
	return notice, publishPlans(folder, files, names)
}

// carryWork carries the work on the plan that lies in the folder over to a new one. The work names that plan by its digest, so it
// is the one that was saved, also when an earlier build with other planning rules made it.
func carryWork(folder string, work remediationplan.Work, now remediationplan.Record) ([]remediationplan.WorkProject, error) {
	var old remediationplan.Record
	data, err := savedPlanFile(folder, planName, remediationplan.FileLimit)
	if absent(folder, planName) {
		err = errNoSavedPlan
	}
	if err == nil {
		err = work.Follows(data)
	}
	if err == nil {
		err = json.Unmarshal(data, &old)
	}
	if err == nil {
		if err := work.Check(old); err != nil {
			return nil, fmt.Errorf("%s does not fit the plan that it is about: %w. Correct it first", planWorkName, err)
		}
		work, err = planpage.Titled(old, work)
	}
	if err != nil {
		return nil, fmt.Errorf("work has begun, and Audit needs the plan that it is about to carry it over: %w. Put that plan back first, from Git or with audit plan save and the run that it came from. "+
			"If somebody changed plan_sha256 in %s, put the SHA-256 of that plan back before", err, planWorkName)
	}
	return remediationplan.Carry(old, work, now), nil
}

// carriedOver says in one line what became of the entries, and names each one whose work ended and that the new plan asks for all the same.
func carriedOver(work remediationplan.Work, now remediationplan.Record) string {
	fit, earlier := 0, 0
	for _, p := range work.Projects {
		fit, earlier = fit+len(p.Requests), earlier+len(p.Earlier)
	}
	says := fmt.Sprintf("the work on an earlier plan was carried over. Entries that still fit: %d. Entries listed as earlier: %d", fit, earlier)
	if again := work.StillAsked(now); len(again) > 0 {
		says += ". Work that ended, but the new plan still asks for it: " + strings.Join(again, "; ") + ". See whether the audited commit has the merge, and whether the note still holds"
	}
	return says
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

// publishPlans replaces the files with these names together. One that files does not have is gone then. A work file that is not
// among the names is replaced first and at once: it can hold what somebody wrote, and a command that is stopped must not leave
// it where nobody looks. Then the same command again has the work file of its plan, and makes the other files.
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
		if files[planWorkName] == nil {
			return nil
		}
		return os.Rename(filepath.Join(stage, planWorkName), filepath.Join(folder, planWorkName))
	})
}
