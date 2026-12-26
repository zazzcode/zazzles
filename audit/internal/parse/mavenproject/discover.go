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

	"github.com/zazzcode/zazzles/audit/internal/inventory"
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
	// Refused names the parents and modules at whose place something is that was not read.
	Refused []string
	// Looked holds what was found at each path that was read, or looked for, for this project and that
	// is no member's file: a state of the inventory's files.
	Looked map[string]string
}

// Member is one file of a project.
type Member struct {
	Path string // its directory, relative to the project's directory
	File string // relative to the target
}

// Discover returns the projects among these POM files, sorted by directory. unread names the places
// that a listing or a parent's path names and that are not known yet. The caller looks at each, adds
// what is there to files or to refused, and calls again until there is nothing to add. At a place that
// is still unread there is then no file. A project that lists such a module has failed, or, when only a
// profile lists the module, names it in NotRead. refused holds the path of what was not read, by place.
// without are files that count for no project and no module; they can still be a parent.
func Discover(files map[string][]byte, refused map[string]string, without ...string) (projects []Project, unread []string) {
	l := readListings(files, without)
	l.refused = refused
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
	return projects, l.unread()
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
	files   map[string][]byte
	refused map[string]string
	links   map[string]maven.Links // of every file that can be read
	modules map[string][]module    // of the files that start a project, and of those below them
	listers map[string][]string    // the files that list a file, once for each time
	starts  []string               // every such pom.xml, sorted
}

func readListings(files map[string][]byte, without []string) *listings {
	l := &listings{files: files, links: map[string]maven.Links{}, modules: map[string][]module{}, listers: map[string][]string{}}
	var next []string
	for _, file := range slices.Sorted(maps.Keys(files)) {
		// A file that cannot be read lists nothing. Resolving it gives the reason.
		if links, err := maven.ReadLinks(files[file]); err == nil {
			l.links[file] = links
		}
		if path.Base(file) == pomFile && !BelowTarget(file) && !slices.Contains(without, file) {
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
				if _, ok := files[candidate]; ok && m.file == "" && !slices.Contains(without, candidate) {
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
				if l.refused[m.at] == "" { // Refused names the others.
					p.NotRead = append(p.NotRead, file+": "+m.text)
				}
			case m.file == "" && l.refused[m.at] != "":
				problem = "is a link, or something else that Audit does not read."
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
	p.Looked, p.Refused = l.looked(files)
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

// find says what is at a place that a file names: the path and the state of a file there. Where nothing
// is, the path is the one that Maven would read. ok is false for a place outside the target.
func (l *listings) find(at string) (file, state string, ok bool) {
	for _, candidate := range candidates(at) {
		if _, read := l.files[candidate]; read {
			return candidate, inventory.Read, true
		}
	}
	switch {
	case outside(at):
		return "", "", false
	case l.refused[at] != "":
		return l.refused[at], inventory.Unreadable, true
	case strings.HasSuffix(at, ".xml"):
		return at, inventory.Absent, true
	}
	return path.Join(at, pomFile), inventory.Absent, true
}

// parentOf returns what is at the place where a file looks for its parent. ok is false when there is no
// such place in the target.
func (l *listings) parentOf(file string) (found, state string, ok bool) {
	if l.links[file].Parent == "" {
		return "", "", false
	}
	return l.find(path.Join(path.Dir(file), l.links[file].Parent))
}

// looked returns what was found at every path that these files name, and that their parents name for
// theirs, without the files themselves. refused names what was not read.
func (l *listings) looked(members []string) (looked map[string]string, refused []string) {
	looked = map[string]string{}
	note := func(by, text, file, state string) {
		if state == inventory.Unreadable && looked[file] == "" {
			refused = append(refused, by+": "+text)
		}
		looked[file] = state
	}
	for _, member := range members {
		for _, m := range l.modules[member] {
			if file, state, ok := l.find(m.at); ok {
				note(member, m.text, file, state)
			}
		}
		seen := map[string]bool{}
		for child := member; !seen[child]; {
			seen[child] = true
			file, state, ok := l.parentOf(child)
			if !ok {
				break
			}
			note(child, l.links[child].Parent, file, state)
			if state == inventory.Read {
				child = file
			}
		}
	}
	for _, member := range members {
		delete(looked, member)
	}
	if len(looked) == 0 {
		return nil, nil
	}
	return looked, refused
}

// unread returns the places at which no file is known, of every file that a project can need.
func (l *listings) unread() []string {
	missing, seen := map[string]bool{}, map[string]bool{}
	var visit func(file string)
	visit = func(file string) {
		if seen[file] {
			return
		}
		seen[file] = true
		for _, m := range l.modules[file] {
			if _, state, _ := l.find(m.at); state == inventory.Absent {
				missing[m.at] = true
			}
		}
		switch parent, state, _ := l.parentOf(file); state {
		case inventory.Read:
			visit(parent)
		case inventory.Absent:
			missing[path.Join(path.Dir(file), l.links[file].Parent)] = true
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
