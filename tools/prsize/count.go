package main

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"path"
	"slices"
	"strconv"
	"strings"
)

// Report is the size of one pull request against its pinned base.
type Report struct {
	Settings  Applied    `json:"settings"`
	Base      string     `json:"base"`
	Head      string     `json:"head"`
	Counted   int        `json:"counted"`
	Size      string     `json:"size"`
	Fixtures  int        `json:"fixtures"`
	Paths     Paths      `json:"paths"`
	Signals   []Signal   `json:"signals"`
	OverCap   bool       `json:"over_cap"`
	Exception *Exception `json:"exception,omitempty"`
}

// Paths lists every changed path under the one class it belongs to.
type Paths struct {
	Counted   []string `json:"counted"`
	Fixtures  []string `json:"fixtures"`
	Generated []string `json:"generated"`
	Mirrors   []string `json:"mirrors"`
	Renames   []Rename `json:"renames"`
	Excluded  []string `json:"excluded"`
}

// Rename is an exact rename: identical content and file mode.
type Rename struct {
	From string `json:"from"`
	To   string `json:"to"`
}

// Signal flags a count at or over a limit. Excepted means the pull request
// declared an exception; review and evidence gates still apply.
type Signal struct {
	Kind     string `json:"kind"`
	Value    int    `json:"value"`
	Limit    int    `json:"limit"`
	Excepted bool   `json:"excepted"`
}

type change struct {
	oldMode, newMode string
	rename           bool
	path, to         string
}

func git(dir string, args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = dir
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		detail, _, _ := strings.Cut(strings.TrimSpace(stderr.String()), "\n")
		return nil, fmt.Errorf("git %s: %w (%+q)", args[0], err, detail)
	}
	return out, nil
}

func resolve(dir, ref string) (string, error) {
	out, err := git(dir, "rev-parse", "--verify", "--end-of-options", ref+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("unknown commit %q", ref)
	}
	return strings.TrimSpace(string(out)), nil
}

func sizeBand(counted int, s Settings) string {
	switch {
	case counted >= int(s.MaxFiles):
		return "exceeds"
	case counted >= int(s.WarnFiles):
		return "warn"
	}
	return "normal"
}

// count classifies each path changed between the pinned base and the head,
// under the settings the base commit holds.
func count(dir, baseRef, headRef, settingsFile string, declared declaration) (Report, error) {
	var zero Report
	base, err := resolve(dir, baseRef)
	if err != nil {
		return zero, err
	}
	head, err := resolve(dir, headRef)
	if err != nil {
		return zero, err
	}
	if _, err := git(dir, "merge-base", "--is-ancestor", base, head); err != nil {
		return zero, fmt.Errorf("base %s is not an ancestor of head %s: bring the head up to date with the base or pin its actual base", base, head)
	}
	settings, err := loadSettings(dir, base, head, settingsFile)
	if err != nil {
		return zero, err
	}
	changes, err := diff(dir, base, head)
	if err != nil {
		return zero, err
	}
	paths, err := classify(dir, head, changes, declared.Generated, settings.Settings)
	if err != nil {
		return zero, err
	}
	report := Report{Settings: settings, Base: base, Head: head, Counted: len(paths.Counted), Fixtures: len(paths.Fixtures),
		Paths: paths, Signals: []Signal{}, Exception: declared.Exception}
	report.Size = sizeBand(report.Counted, settings.Settings)
	excepted := declared.Exception != nil
	switch report.Size {
	case "warn":
		report.Signals = append(report.Signals, Signal{"size_warn", report.Counted, int(settings.WarnFiles), excepted})
	case "exceeds":
		report.Signals = append(report.Signals, Signal{"size_exceeds", report.Counted, int(settings.MaxFiles), excepted})
		report.OverCap = !excepted
	}
	if report.Fixtures >= int(settings.WarnFixtures) {
		report.Signals = append(report.Signals, Signal{"fixture_warn", report.Fixtures, int(settings.WarnFixtures), excepted})
	}
	return report, nil
}

// diff lists changes with exact renames paired. Any other rename arrives as a
// deletion and an addition.
func diff(dir, base, head string) ([]change, error) {
	out, err := git(dir, "diff", "--raw", "--no-relative", "--no-abbrev", "--no-ext-diff", "-M100%", "-z", "--end-of-options", base, head, "--")
	if err != nil {
		return nil, err
	}
	fields := strings.Split(strings.TrimSuffix(string(out), "\x00"), "\x00")
	var changes []change
	for i := 0; i < len(fields) && fields[i] != ""; i++ {
		meta := strings.Fields(strings.TrimPrefix(fields[i], ":"))
		if len(meta) != 5 || i+1 >= len(fields) {
			return nil, errors.New("unreadable git diff output")
		}
		c := change{oldMode: meta[0], newMode: meta[1], rename: strings.HasPrefix(meta[4], "R")}
		i++
		c.path = fields[i]
		if c.rename {
			if i+1 >= len(fields) {
				return nil, errors.New("unreadable git diff output")
			}
			i++
			c.to = fields[i]
		}
		changes = append(changes, c)
	}
	return changes, nil
}

// classify puts each changed path in the first class that takes it. An exact
// rename is a pair of paths and is taken first; a single path is then
// excluded, generated, mirror, fixture or counted.
func classify(dir, head string, changes []change, generated []Generated, s Settings) (Paths, error) {
	paths := Paths{Counted: []string{}, Fixtures: []string{}, Generated: []string{}, Mirrors: []string{}, Renames: []Rename{}, Excluded: []string{}}
	used := make([]bool, len(generated))
	var single []string
	for _, c := range changes {
		for i, g := range generated {
			used[i] = used[i] || g.covers(c.path) || (c.rename && g.covers(c.to))
		}
		switch {
		case c.rename && c.oldMode == c.newMode:
			paths.Renames = append(paths.Renames, Rename{c.path, c.to})
		case c.rename:
			single = append(single, c.path, c.to)
		default:
			single = append(single, c.path)
		}
	}
	for i, g := range generated {
		if !used[i] {
			return paths, fmt.Errorf("generated path %q matches no changed path", g.Path)
		}
		if slices.Contains(s.Excluded, g.Path) {
			return paths, fmt.Errorf("generated path %q is an excluded file", g.Path)
		}
	}
	mirrored, err := provenMirrors(dir, head, single, s.Mirrors)
	if err != nil {
		return paths, err
	}
	for _, p := range single {
		dirs := strings.Split(path.Dir(p), "/")
		switch {
		case slices.Contains(s.Excluded, p):
			paths.Excluded = append(paths.Excluded, p)
		case slices.ContainsFunc(generated, func(g Generated) bool { return g.covers(p) }):
			paths.Generated = append(paths.Generated, p)
		case mirrored[p]:
			paths.Mirrors = append(paths.Mirrors, p)
		case slices.ContainsFunc(s.FixtureDirs, func(name string) bool { return slices.Contains(dirs, name) }):
			paths.Fixtures = append(paths.Fixtures, p)
		default:
			paths.Counted = append(paths.Counted, p)
		}
	}
	return paths, nil
}

// provenMirrors reports the changed copies whose content at the head equals
// their source's, including a copy removed together with its source.
func provenMirrors(dir, head string, changed []string, mirrors []Mirror) (map[string]bool, error) {
	sources := map[string]string{}
	args := []string{"ls-tree", "-r", "-z", "--full-tree", head, "--"}
	for _, p := range changed {
		for _, m := range mirrors {
			if name, ok := strings.CutPrefix(p, m.Copies); ok {
				sources[p] = m.Sources + name
				args = append(args, p, m.Sources+name)
			}
		}
	}
	proven := map[string]bool{}
	if len(sources) == 0 {
		return proven, nil
	}
	out, err := git(dir, args...)
	if err != nil {
		return nil, err
	}
	blobs := map[string]string{}
	for entry := range strings.SplitSeq(strings.TrimSuffix(string(out), "\x00"), "\x00") {
		if meta, name, ok := strings.Cut(entry, "\t"); ok {
			blobs[name] = meta
		}
	}
	for p, source := range sources {
		proven[p] = blobs[p] == blobs[source]
	}
	return proven, nil
}

func (r Report) print(w io.Writer) {
	p := r.Paths
	fmt.Fprintf(w, "prsize: %d counted (%s), %d fixtures, %d generated, %d mirrors, %d renames, %d excluded; base %s head %s\n",
		r.Counted, r.Size, r.Fixtures, len(p.Generated), len(p.Mirrors), len(p.Renames), len(p.Excluded), r.Base, r.Head)
	fmt.Fprintf(w, "settings: warn at %d, max %d, fixture warning at %d; %s at %s\n",
		r.Settings.WarnFiles, r.Settings.MaxFiles, r.Settings.WarnFixtures, show(r.Settings.File), r.Settings.Commit)
	for _, s := range r.Signals {
		switch {
		case s.Excepted:
			fmt.Fprintf(w, "excepted: %s %d (limit %d)\n", s.Kind, s.Value, s.Limit)
		case s.Kind == "size_exceeds":
			fmt.Fprintf(w, "over cap: %s %d (limit %d); split the pull request or declare an exception\n", s.Kind, s.Value, s.Limit)
		default:
			fmt.Fprintf(w, "warning: %s %d (limit %d)\n", s.Kind, s.Value, s.Limit)
		}
	}
	if e := r.Exception; e != nil {
		fmt.Fprintf(w, "exception: %s; reason %q; verification %q\n", e.Class, e.Reason, e.Verification)
	}
	classes := []struct {
		name  string
		paths []string
	}{{"counted", p.Counted}, {"fixtures", p.Fixtures}, {"generated", p.Generated}, {"mirrors", p.Mirrors}, {"renames", nil}, {"excluded", p.Excluded}}
	for _, class := range classes {
		lines := make([]string, len(class.paths))
		for i, name := range class.paths {
			lines[i] = show(name)
		}
		if class.name == "renames" {
			for _, rename := range p.Renames {
				lines = append(lines, show(rename.From)+" -> "+show(rename.To))
			}
		}
		if len(lines) != 0 {
			fmt.Fprintf(w, "%s (%d):\n  %s\n", class.name, len(lines), strings.Join(lines, "\n  "))
		}
	}
}

// show quotes a path only when it holds characters that would break a line.
func show(name string) string {
	if quoted := strconv.Quote(name); quoted != `"`+name+`"` {
		return quoted
	}
	return name
}
