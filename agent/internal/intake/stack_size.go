package intake

import (
	"errors"
	"path"
	"strings"
)

// Advisory review-unit limits shared with the Zazzles development pilot. At
// warnFiles the agent considers a split; staying below limitFiles is desired
// but never at the cost of an overcomplicated split. Nothing here holds work.
const (
	smallFiles = 30
	warnFiles  = 70
	limitFiles = 100
	maxDepth   = 3
)

// PlanLayer is a stack edge plus optional review-unit declarations. Readback
// compares only the embedded edge.
type PlanLayer struct {
	Layer
	Generated []Generated `json:"generated,omitempty"`
	Exception *Exception  `json:"exception,omitempty"`
}

// Generated declares one regenerated output with its command and the
// reproducibility or parity check that supports it.
type Generated struct {
	Path    string `json:"path"`
	Command string `json:"command"`
	Check   string `json:"check"`
}

// Exception records why a layer exceeds an advisory size or depth.
type Exception struct {
	Class        string `json:"class"`
	Reason       string `json:"reason"`
	Verification string `json:"verification"`
}

// LayerSize is the advisory, non-rename-aware size of one layer against its
// declared parent. Counted includes deletions and lockfiles.
type LayerSize struct {
	Counted   int        `json:"counted"`
	Lockfiles []string   `json:"lockfiles"`
	Generated []string   `json:"generated"`
	Depth     int        `json:"depth"`
	Signal    string     `json:"signal"`
	Exception *Exception `json:"exception,omitempty"`
}

// Advisory flags a layer at or over a pilot threshold. Excepted means the
// layer declared a matching exception; review and evidence gates still apply.
type Advisory struct {
	Branch   string `json:"branch"`
	Kind     string `json:"kind"`
	Value    int    `json:"value"`
	Limit    int    `json:"limit"`
	Excepted bool   `json:"excepted"`
}

var exceptionClasses = map[string]bool{"atomic": true, "mechanical": true, "generated": true, "depth": true}

var lockfiles = map[string]bool{
	"package-lock.json": true, "npm-shrinkwrap.json": true, "pnpm-lock.yaml": true, "yarn.lock": true,
	"bun.lock": true, "bun.lockb": true, "composer.lock": true, "poetry.lock": true, "uv.lock": true,
	"Pipfile.lock": true, "pdm.lock": true, "Gemfile.lock": true, "Cargo.lock": true,
	"symfony.lock": true, "go.sum": true, "Podfile.lock": true, "mix.lock": true, "pubspec.lock": true,
	"packages.lock.json": true, "gradle.lockfile": true, "deno.lock": true, "Package.resolved": true,
}

func isLockfile(p string) bool { return lockfiles[path.Base(p)] }

func blank(s string) bool { return strings.TrimSpace(s) == "" }

func sizeSignal(counted int) string {
	switch {
	case counted >= limitFiles:
		return "exceeds"
	case counted >= warnFiles:
		return "warn"
	case counted > smallFiles:
		return "normal"
	}
	return "small"
}

// sizeLayer classifies each changed path once. Undeclared outputs stay counted.
func sizeLayer(l PlanLayer, paths []string, depth int) (LayerSize, error) {
	var zero LayerSize
	if e := l.Exception; e != nil && (!exceptionClasses[e.Class] || blank(e.Reason) || blank(e.Verification)) {
		return zero, errors.New("exception needs a known class, reason and verification")
	}
	changed := make(map[string]bool, len(paths))
	for _, p := range paths {
		changed[p] = true
	}
	generated := map[string]bool{}
	for _, g := range l.Generated {
		if !changed[g.Path] || generated[g.Path] || isLockfile(g.Path) || blank(g.Command) || blank(g.Check) {
			return zero, errors.New("generated output needs a unique changed non-lockfile path, command and check")
		}
		generated[g.Path] = true
	}
	s := LayerSize{Lockfiles: []string{}, Generated: []string{}, Depth: depth, Exception: l.Exception}
	for _, p := range paths {
		switch {
		case generated[p]:
			s.Generated = append(s.Generated, p)
			continue
		case isLockfile(p):
			s.Lockfiles = append(s.Lockfiles, p)
		}
		s.Counted++
	}
	s.Signal = sizeSignal(s.Counted)
	return s, nil
}

func advise(branch string, s LayerSize) []Advisory {
	var out []Advisory
	sizeExcepted := s.Exception != nil && s.Exception.Class != "depth"
	switch s.Signal {
	case "warn":
		out = append(out, Advisory{branch, "size_warn", s.Counted, warnFiles, sizeExcepted})
	case "exceeds":
		out = append(out, Advisory{branch, "size_exceeds", s.Counted, limitFiles, sizeExcepted})
	}
	if s.Depth > maxDepth {
		out = append(out, Advisory{branch, "depth_exceeds", s.Depth, maxDepth, s.Exception != nil && s.Exception.Class == "depth"})
	}
	return out
}
