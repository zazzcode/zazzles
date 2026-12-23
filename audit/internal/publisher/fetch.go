package publisher

import (
	"cmp"
	"context"
	"slices"
	"strings"
	"sync"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// Installed is one installed version of a project.
type Installed struct {
	Project, Ecosystem, Name, Version string
	// Scope is prod or dev.
	Scope string
	// Direct marks a package that a manifest declares; those are asked for first.
	Direct bool
	// Public is set only when the copy is proven to come from a public registry.
	Public bool
	// Addresses are the repository addresses a Composer lockfile states, best first.
	Addresses []string
}

// registryOf names the ecosystem under which a package is saved.
func registryOf(ecosystem string) string {
	if model.NodeEcosystem(ecosystem) {
		return "npm"
	}
	return ecosystem
}

// Fetch asks the publishers of the installed public packages. It sends nothing for the others.
func Fetch(ctx context.Context, o Options, installed []Installed, gaps []Gap) Saved {
	c := newClient(o)
	saved := Saved{Schema: Schema, Keyed: o.Token != "", Packages: []Package{}, Repositories: []Repository{},
		NotPublic: []Private{}, Gaps: append([]Gap{}, gaps...)}

	type wanted struct {
		Package
		direct    bool
		addresses []string
	}
	names := map[string]*wanted{}
	for _, in := range installed {
		if !in.Public {
			saved.NotPublic = append(saved.NotPublic, Private{in.Project, in.Ecosystem, in.Name, in.Version})
			continue
		}
		ecosystem := registryOf(in.Ecosystem)
		w := names[ecosystem+" "+in.Name]
		if w == nil {
			w = &wanted{Package: Package{Ecosystem: ecosystem, Name: in.Name}}
			names[ecosystem+" "+in.Name] = w
		}
		w.direct = w.direct || in.Direct
		for _, address := range in.Addresses {
			if !slices.Contains(w.addresses, address) {
				w.addresses = append(w.addresses, address)
			}
		}
	}
	packages := make([]*wanted, 0, len(names))
	for _, w := range names {
		packages = append(packages, w)
	}
	slices.SortFunc(packages, func(a, b *wanted) int {
		return cmp.Or(directFirst(a.direct, b.direct), strings.Compare(a.Ecosystem, b.Ecosystem), strings.Compare(a.Name, b.Name))
	})

	each(packages, func(w *wanted) {
		own, reason, cause := c.address(ctx, w.Ecosystem, w.Name, w.addresses)
		w.State, w.Cause = reason, cause
		for _, name := range []string{own, publishing(w.Ecosystem, w.Name)} {
			if name != "" && !slices.ContainsFunc(w.Repositories, func(other string) bool { return strings.EqualFold(name, other) }) {
				w.Repositories = append(w.Repositories, name)
			}
		}
	})

	// GitHub ignores case in names: one spelling, the first, stands for a repository.
	spelling := map[string]string{}
	var asked []string
	for _, w := range packages {
		for i, name := range w.Repositories {
			key := strings.ToLower(name)
			if spelling[key] == "" {
				spelling[key] = name
				asked = append(asked, name)
			}
			w.Repositories[i] = spelling[key]
		}
	}
	answers := make(map[string]*Repository, len(asked))
	for _, name := range asked {
		answers[name] = &Repository{Name: name}
	}
	each(asked, func(name string) { *answers[name] = c.repository(ctx, name) })

	for _, w := range packages {
		if w.State == "" {
			w.State = Checked
			for _, name := range w.Repositories {
				if r := answers[name]; r.State != Checked {
					w.State, w.Cause = r.State, r.Cause
					break
				}
			}
		}
		saved.Packages = append(saved.Packages, w.Package)
	}
	for _, name := range asked {
		r := *answers[name]
		r.Advisories = keepInstalled(r, saved.Packages)
		saved.Repositories = append(saved.Repositories, r)
	}
	slices.SortFunc(saved.Packages, func(a, b Package) int {
		return cmp.Or(strings.Compare(a.Ecosystem, b.Ecosystem), strings.Compare(a.Name, b.Name))
	})
	slices.SortFunc(saved.Repositories, func(a, b Repository) int { return strings.Compare(a.Name, b.Name) })
	slices.SortFunc(saved.NotPublic, func(a, b Private) int {
		return cmp.Or(strings.Compare(a.Project, b.Project), strings.Compare(a.Ecosystem, b.Ecosystem),
			strings.Compare(a.Name, b.Name), strings.Compare(a.Version, b.Version))
	})
	saved.NotPublic = slices.Compact(saved.NotPublic)
	return saved
}

func directFirst(a, b bool) int {
	if a == b {
		return 0
	} else if a {
		return -1
	}
	return 1
}

// each runs do for all items in order, a few at a time.
func each[T any](items []T, do func(T)) {
	next := make(chan T)
	var running sync.WaitGroup
	for range min(workers, len(items)) {
		running.Go(func() {
			for item := range next {
				do(item)
			}
		})
	}
	for _, item := range items {
		next <- item
	}
	close(next)
	running.Wait()
}

// address returns the repository a package states, or why there is none.
func (c *client) address(ctx context.Context, ecosystem, name string, stated []string) (repository, reason, cause string) {
	switch ecosystem {
	case "npm":
		repository, failed := c.npmAddress(ctx, name)
		if failed != nil {
			return "", failed.reason, failed.cause
		}
		return repository, "", ""
	case "python":
		if !c.Offline && c.deadline.Sub(c.Now()) <= 0 {
			return "", Failed, timeLimit
		}
		if stated, reason, cause = c.PyPI(ctx, name); reason != "" {
			return "", reason, cause
		}
	}
	reason = NoRepository
	for _, address := range stated {
		repository, problem := Address(address, false)
		if problem == "" {
			return repository, "", ""
		}
		if problem == NotOnGitHub {
			reason = NotOnGitHub
		}
	}
	return "", reason, ""
}

// keepInstalled leaves only what an advisory says about the packages mapped to its repository. The
// cache keeps all of it.
func keepInstalled(r Repository, packages []Package) []Advisory {
	mapped := slices.DeleteFunc(slices.Clone(packages), func(p Package) bool { return !slices.Contains(p.Repositories, r.Name) })
	var kept []Advisory
	for _, a := range r.Advisories {
		entries := slices.DeleteFunc(slices.Clone(a.Entries), func(e Entry) bool {
			return !slices.ContainsFunc(mapped, func(p Package) bool { return len(entriesFor(p.Ecosystem, p.Name, []Entry{e})) > 0 })
		})
		if len(entries) > 0 || len(a.Entries) == 0 {
			a.Entries = entries
			kept = append(kept, a)
		}
	}
	return kept
}
