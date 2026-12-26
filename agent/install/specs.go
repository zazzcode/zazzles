package main

import (
	_ "embed"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"strings"

	"github.com/zazzcode/zazzles/internal/sensitivefields"
)

const specsDir = ".zazzles/specs"

var (
	//go:embed specs/README.md
	specsReadme []byte
	//go:embed specs/specs-index.md
	specsIndex []byte
	//go:embed runs/README.md
	runsReadme []byte
	//go:embed settings.yaml
	settings []byte
	//go:embed standards/index.yaml
	standards []byte
	//go:embed standards/README.md
	standardsGuide []byte
	//go:embed standards/project-preferences.md
	preferences []byte
	//go:embed standards/sensitive-data-logging.md
	logging []byte
	//go:embed standards/input-validation.md
	validation []byte
	//go:embed standards/query-binding.md
	queryBinding []byte
	//go:embed standards/document-queries.md
	documentQueries []byte
	//go:embed standards/text-output.md
	textOutput []byte
	//go:embed standards/coding-guidelines-python.md
	codingGuidelinesPython []byte
	//go:embed standards/writing-tests.md
	writingTests []byte
	//go:embed standards/writing-tests-javascript.md
	writingTestsJavaScript []byte
	//go:embed standards/writing-tests-python.md
	writingTestsPython []byte
	//go:embed standards/writing-tests-php.md
	writingTestsPHP []byte
)

//go:embed starters.sha256
var starterTexts string

// published reports whether body was the text of this starter file on the integration branch at
// some time. starters.sha256 lists every such text, the current one included.
func (s starter) published(digest string) bool {
	return strings.Contains(starterTexts, digest+"  "+strings.TrimPrefix(s.path, ".zazzles/")+"\n")
}

type starter struct {
	path string
	body []byte
}

var starters = []starter{
	{specsDir + "/README.md", specsReadme},
	{specsDir + "/specs-index.md", specsIndex},
	{runsDir + "/README.md", runsReadme},
	{".zazzles/settings.yaml", settings},
	{".zazzles/standards/index.yaml", standards},
	{".zazzles/standards/README.md", standardsGuide},
	{".zazzles/standards/project-preferences.md", preferences},
	{".zazzles/standards/sensitive-data-logging.md", logging},
	{".zazzles/standards/input-validation.md", validation},
	{".zazzles/standards/query-binding.md", queryBinding},
	{".zazzles/standards/document-queries.md", documentQueries},
	{".zazzles/standards/text-output.md", textOutput},
	{".zazzles/standards/coding-guidelines-python.md", codingGuidelinesPython},
	{".zazzles/standards/writing-tests.md", writingTests},
	{".zazzles/standards/writing-tests-javascript.md", writingTestsJavaScript},
	{".zazzles/standards/writing-tests-python.md", writingTestsPython},
	{".zazzles/standards/writing-tests-php.md", writingTestsPHP},
}

type starterPlan struct {
	dirs  []string
	files []starter
	// updates replace an earlier starter text that nobody changed; kept says which files stay and why.
	updates []starterUpdate
	kept    []string
	// notes explain migration or an invalid sensitive field list.
	notes []string
}

type starterUpdate struct {
	starter
	before *fingerprint
}

func (t target) planStarters() (starterPlan, error) {
	var plan starterPlan
	for _, dir := range []string{specsDir, ".zazzles/policies", ".zazzles/standards"} {
		if err := t.checkDirectories(dir); errors.Is(err, fs.ErrNotExist) {
			plan.dirs = append(plan.dirs, dir)
		} else if err != nil {
			return plan, err
		}
	}
	if err := plan.planFieldLists(t); err != nil {
		return starterPlan{}, err
	}
	for _, template := range starters {
		info, err := t.root.Lstat(template.path)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			plan.files = append(plan.files, template)
		case err != nil:
			return starterPlan{}, err
		case !info.Mode().IsRegular():
			return starterPlan{}, fmt.Errorf("%s is not a regular file", template.path)
		default:
			found, err := t.fingerprint(template.path)
			switch {
			case err != nil:
				plan.kept = append(plan.kept, fmt.Sprintf("%s: it cannot be compared: %v", template.path, err))
			case found.Digest == digest(template.body):
			case template.published(found.Digest):
				plan.updates = append(plan.updates, starterUpdate{template, found})
			default:
				plan.kept = append(plan.kept, template.path+": it is neither the current starter text nor an earlier one that the installer knows")
			}
		}
	}
	return plan, nil
}

// Project lists are never starter updates. Read the source once so both
// missing names receive identical bytes, including any migrated names.
func (p *starterPlan) planFieldLists(t target) error {
	var missing []string
	for _, path := range []string{sensitivefields.ProjectFile, sensitivefields.File} {
		info, err := t.root.Lstat(path)
		switch {
		case errors.Is(err, fs.ErrNotExist):
			missing = append(missing, path)
		case err != nil:
			return err
		case !info.Mode().IsRegular():
			return fmt.Errorf("%s is not a regular file", path)
		}
	}
	if len(missing) == 0 {
		return nil
	}
	body, old, err := sensitivefields.NewFile(t.root)
	if err != nil {
		p.notes = append(p.notes, fmt.Sprintf("%v. Skipping %s. Correct the source file and install again.", err, strings.Join(missing, ", ")))
		return nil
	}
	if old {
		p.notes = append(p.notes, fmt.Sprintf("The names of %s go into both project lists. The old file stays. Delete it only when you will not go back to the earlier version.", sensitivefields.OldFile))
	}
	for _, path := range missing {
		p.files = append(p.files, starter{path, body})
	}
	return nil
}

func (p starterPlan) seed(t target) error {
	for _, template := range p.files {
		if err := t.replace(template.path, nil, template.body, 0o644); err != nil {
			return err
		}
	}
	// The report comes after all writes, so an error names what was already renewed.
	var renewed []string
	for _, u := range p.updates {
		if err := t.replace(u.path, u.before, u.body, u.before.Mode); err != nil {
			if len(renewed) != 0 {
				err = fmt.Errorf("%w; already updated: %s", err, strings.Join(renewed, ", "))
			}
			return err
		}
		renewed = append(renewed, u.path)
	}
	return nil
}

func (p starterPlan) say(out io.Writer, prefix string) {
	for _, dir := range p.dirs {
		fmt.Fprintf(out, "%screate %s/\n", prefix, dir)
	}
	var newStandard, newIndex bool
	for _, template := range p.files {
		fmt.Fprintf(out, "%sadd %s\n", prefix, template.path)
		switch {
		case template.path == ".zazzles/standards/index.yaml":
			newIndex = true
		case template.path == ".zazzles/standards/README.md":
			// The README explains the folder and needs no route.
		case strings.HasPrefix(template.path, ".zazzles/standards/"):
			newStandard = true
		}
	}
	for _, u := range p.updates {
		fmt.Fprintf(out, "%supdate %s: it was an earlier starter text that nobody changed\n", prefix, u.path)
		newIndex = newIndex || u.path == ".zazzles/standards/index.yaml"
	}
	for _, line := range p.kept {
		fmt.Fprintf(out, "keep %s\n", line)
	}
	for _, note := range p.notes {
		fmt.Fprintln(out, note)
	}
	if newStandard && !newIndex {
		fmt.Fprintln(out, "New project standards listed above. Please review routes in .zazzles/standards/index.yaml before use.")
	}
}
