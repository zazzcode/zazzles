// Package mavenproject finds the Maven projects among the POM files of a target, resolves each to
// an inventory, and writes the input of the vulnerability scanner. It reads no file itself.
package mavenproject

import (
	"cmp"
	"fmt"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/model"
	"github.com/zazzcode/zazzles/audit/internal/parse/maven"
)

const pomFile = "pom.xml"

// Project is a pom.xml that no other file lists, with the files that it lists.
type Project struct {
	File    string   // the root's file, relative to the target
	Dir     string   // its directory
	Members []Member // the root as ".", then the others sorted by path
	Failure string   // why the project cannot be audited, or ""
	// NotRead names the modules without a file that only a profile lists. Maven needs them only
	// when a build activates the profile.
	NotRead []string
}

// Member is one file of a project.
type Member struct {
	Path string // its directory, relative to the project's directory
	File string // relative to the target
}

// Discover returns the projects among these POM files, sorted by directory. unread names the paths
// that a listing or a parent's path can mean and that are not among the files. The caller reads
// those that are files and calls again with them, until there is none to add. A listed module whose
// file is still unread then has no file: its project has failed, or, when only a profile lists the
// module, names it in NotRead.
func Discover(files map[string][]byte) (projects []Project, unread []string) {
	l := readListings(files)
	rootless := map[string]bool{}
	for file := range l.modules {
		rootless[file] = true
	}
	for _, file := range l.starts {
		if len(l.listers[file]) == 0 {
			files := l.below(file)
			for _, m := range files {
				delete(rootless, m)
			}
			projects = append(projects, l.project(file, files))
		}
	}
	for _, file := range l.starts {
		if rootless[file] { // It is in a cycle or below one.
			projects = append(projects, Project{File: file, Dir: path.Dir(file), Members: []Member{{".", file}}, Failure: l.cycleAbove(file, rootless)})
		}
	}
	slices.SortFunc(projects, func(a, b Project) int { return cmp.Compare(a.Dir, b.Dir) })
	return projects, l.unread(files)
}

// module is one entry of a listing.
type module struct {
	text string // as the file writes it
	// profile is set when only a profile lists the module.
	profile bool
	at      string // the path that the text names, which can leave the target
	file    string // the file there, or ""
}

// listings are the modules of every file that a project can hold.
type listings struct {
	links   map[string]maven.Links // of every file that can be read
	modules map[string][]module    // of the files that start a project, and of those below them
	listers map[string][]string    // the files that list a file, once for each time
	starts  []string               // every such pom.xml, sorted
}

func readListings(files map[string][]byte) *listings {
	l := &listings{links: map[string]maven.Links{}, modules: map[string][]module{}, listers: map[string][]string{}}
	var next []string
	for _, file := range slices.Sorted(maps.Keys(files)) {
		// A file that cannot be read lists nothing. Resolving it gives the reason.
		if links, err := maven.ReadLinks(files[file]); err == nil {
			l.links[file] = links
		}
		if path.Base(file) == pomFile && !BelowTarget(file) {
			next = append(next, file)
		}
	}
	for len(next) > 0 {
		file := next[0]
		next = next[1:]
		if _, known := l.modules[file]; known {
			continue
		}
		modules := []module{}
		for _, text := range l.links[file].Modules {
			m := module{text: text, profile: slices.Contains(l.links[file].ProfileOnly, text), at: path.Join(path.Dir(file), text)}
			for _, candidate := range candidates(m.at) {
				if _, ok := files[candidate]; ok && m.file == "" {
					m.file = candidate
					l.listers[candidate] = append(l.listers[candidate], file)
					next = append(next, candidate)
				}
			}
			modules = append(modules, m)
		}
		l.modules[file] = modules
	}
	for file := range l.modules {
		if path.Base(file) == pomFile {
			l.starts = append(l.starts, file)
		}
	}
	slices.Sort(l.starts)
	for _, listers := range l.listers {
		slices.Sort(listers)
	}
	return l
}

// BelowTarget reports whether a file is below the directory where Maven writes. A pom.xml there is
// a copy that a build wrote.
func BelowTarget(file string) bool {
	return slices.Contains(strings.Split(path.Dir(file), "/"), "target")
}

// candidates are the files that a path can mean: itself, or the pom.xml of a directory. There is
// none for a path that leaves the target.
func candidates(at string) []string {
	if outside(at) {
		return nil
	}
	return []string{at, path.Join(at, pomFile)}
}

func outside(at string) bool { return at == ".." || strings.HasPrefix(at, "../") }

// below returns a file and every file that it lists, directly or not.
func (l *listings) below(file string) []string {
	found := []string{file}
	seen := map[string]bool{file: true}
	for i := 0; i < len(found); i++ {
		for _, m := range l.modules[found[i]] {
			if m.file != "" && !seen[m.file] {
				seen[m.file] = true
				found = append(found, m.file)
			}
		}
	}
	return found
}

// project collects the members of a root and what is wrong with its listing.
func (l *listings) project(root string, files []string) Project {
	p := Project{File: root, Dir: path.Dir(root), Members: []Member{{".", root}}}
	slices.Sort(files)
	in := map[string]string{p.Dir: root} // the file of each directory
	var problems []string
	for _, file := range files {
		for _, m := range l.modules[file] {
			problem, notYet := "", " Audit does not read this layout yet."
			dir := path.Dir(m.file)
			relative, inside := below(p.Dir, dir)
			switch {
			case outside(m.at) || m.file != "" && !inside:
				problem = "is outside the directory of the project." + notYet
			case m.file != "" && !model.SafeRelative(relative):
				problem = "has a colon or a backslash in its path, which a saved run cannot hold."
			case m.file == "" && m.profile:
				p.NotRead = append(p.NotRead, file+": "+m.text)
			case m.file == "":
				problem = "has no file."
			case in[dir] == "":
				in[dir] = m.file
				p.Members = append(p.Members, Member{relative, m.file})
			case in[dir] != m.file:
				problem = "is in the directory of " + in[dir] + "." + notYet
			}
			if problem != "" {
				problems = append(problems, fmt.Sprintf("Module %s of %s %s", m.text, file, problem))
			}
		}
	}
	if cycle := l.cycleIn(files); cycle != "" {
		problems = append(problems, cycle)
	}
	p.Failure = strings.Join(firstOf(problems, "more modules cannot be read."), " ")
	slices.SortFunc(p.Members[1:], func(a, b Member) int { return cmp.Compare(a.Path, b.Path) })
	return p
}

// below returns a directory relative to another one that holds it.
func below(root, dir string) (string, bool) {
	if root == "." {
		return dir, true
	}
	return strings.CutPrefix(dir, root+"/")
}

// cycleIn gives the reason when some of these files list each other, or "". It takes away every
// file that no other of them lists, again and again. What stays is in a cycle or below one.
func (l *listings) cycleIn(files []string) string {
	rest, listers := map[string]bool{}, map[string]int{}
	for _, file := range files {
		rest[file] = true
		for _, m := range l.modules[file] {
			listers[m.file]++
		}
	}
	next := slices.DeleteFunc(slices.Clone(files), func(file string) bool { return listers[file] > 0 })
	for len(next) > 0 {
		file := next[0]
		next = next[1:]
		delete(rest, file)
		for _, m := range l.modules[file] {
			if listers[m.file]--; listers[m.file] == 0 && m.file != "" {
				next = append(next, m.file)
			}
		}
	}
	if len(rest) == 0 {
		return ""
	}
	return l.cycleAbove(slices.Min(slices.Collect(maps.Keys(rest))), rest)
}

// cycleAbove names the files of a cycle that a file is in or below. Each file of among is listed
// by another of them, so going from lister to lister ends where it has been before.
func (l *listings) cycleAbove(file string, among map[string]bool) string {
	var trail []string
	place := map[string]int{}
	for {
		if start, been := place[file]; been {
			cycle := slices.Sorted(slices.Values(trail[start:]))
			return "The modules of " + strings.Join(firstOf(cycle, "more files"), ", ") + " list each other."
		}
		place[file] = len(trail)
		trail = append(trail, file)
		file = l.listers[file][slices.IndexFunc(l.listers[file], func(lister string) bool { return among[lister] })]
	}
}

// unread returns the paths that a file names and that are not among the files.
func (l *listings) unread(files map[string][]byte) []string {
	missing := map[string]bool{}
	seen := map[string]bool{}
	var visit func(file string)
	visit = func(file string) {
		if seen[file] {
			return
		}
		seen[file] = true
		links := l.links[file]
		named := slices.Clone(links.Modules)
		if links.Parent != "" {
			named = append(named, links.Parent)
		}
		for _, text := range named {
			var found string
			options := candidates(path.Join(path.Dir(file), text))
			for _, candidate := range options {
				if _, ok := files[candidate]; ok && found == "" {
					found = candidate
				}
			}
			if found != "" {
				visit(found)
				continue
			}
			for _, candidate := range options {
				missing[candidate] = true
			}
		}
	}
	for file := range l.modules {
		visit(file)
	}
	return slices.Sorted(maps.Keys(missing))
}

// firstOf returns up to five texts and says how many more there are.
func firstOf(texts []string, more string) []string {
	const most = 5
	if len(texts) <= most {
		return texts
	}
	return append(slices.Clone(texts[:most]), fmt.Sprintf("and %d %s", len(texts)-most, more))
}
