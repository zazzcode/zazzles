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

// wanted is an installed package with what the lockfile says about where it comes from.
type wanted struct {
	Package
	direct    bool
	addresses []string
	// located tells that the address is settled, and known is what GitHub's database answered, so that
	// a second round asks for neither again. limit is what left the package open in the first round.
	located bool
	known   *origin
	limit   problem
}

// add adds repositories to ask for the package. GitHub ignores case in names.
func (w *wanted) add(names ...string) {
	for _, name := range names {
		if name != "" && !slices.ContainsFunc(w.Repositories, func(other string) bool { return strings.EqualFold(name, other) }) {
			w.Repositories = append(w.Repositories, name)
		}
	}
}

// answers holds each repository once, by its name in lower case.
type answers map[string]*Repository

// ask asks the repositories of the packages that were not asked before, or that a limit left open.
// One spelling, the first, stands for a repository.
func (a answers) ask(ctx context.Context, c *client, packages []*wanted) {
	var open []*Repository
	for _, w := range packages {
		for i, name := range w.Repositories {
			key := strings.ToLower(name)
			if a[key] == nil {
				a[key] = &Repository{Name: name, State: RateLimited}
			}
			if a[key].State == RateLimited {
				a[key].State = "" // It is on the list, and is asked once.
				open = append(open, a[key])
			}
			w.Repositories[i] = a[key].Name
		}
	}
	each(open, func(r *Repository) { *r = c.repository(ctx, r.Name) })
}

// silent reports that all repositories of a package answered and no advisory names the package.
func (a answers) silent(w *wanted) bool {
	return w.State == "" && !slices.ContainsFunc(w.Repositories, func(name string) bool {
		r := a[strings.ToLower(name)]
		return r.State != Checked || slices.ContainsFunc(r.Advisories, func(advisory Advisory) bool {
			return slices.ContainsFunc(advisory.Entries, func(e Entry) bool {
				return len(listedNames(e.Package)) > 0 && len(entriesFor(w.Ecosystem, w.Name, []Entry{e})) > 0
			})
		})
	})
}

// finish asks the repositories of the packages, and for a package that none of them names also
// those where its known advisories were published.
func (a answers) finish(ctx context.Context, c *client, packages []*wanted) {
	a.ask(ctx, c, packages)
	var silent []*wanted
	for _, w := range packages {
		if a.silent(w) {
			silent = append(silent, w)
		}
	}
	origins := c.origins(ctx, silent)
	for i, w := range silent {
		w.State, w.Cause = origins[i].reason, origins[i].cause
		w.add(origins[i].Repositories...)
	}
	a.ask(ctx, c, silent)
	for i, w := range silent {
		// The known advisories are in none of the lists, so the lists do not speak for the package.
		if origins[i].Known && a.silent(w) {
			w.State = PublishedElsewhere
		}
	}
}

// check runs every step for the packages that are open. Direct packages are finished first, so that a
// used-up limit leaves the others open.
func (a answers) check(ctx context.Context, c *client, packages []*wanted) {
	each(packages, func(w *wanted) {
		if w.located {
			return
		}
		var own string
		own, w.State, w.Cause = c.address(ctx, w.Ecosystem, w.Name, w.addresses)
		w.located, w.Repositories = w.State != RateLimited, nil
		w.add(own, publishing(w.Ecosystem, w.Name))
	})
	for _, direct := range []bool{true, false} {
		a.finish(ctx, c, slices.DeleteFunc(slices.Clone(packages), func(w *wanted) bool { return w.direct != direct }))
	}
	for _, w := range packages {
		if w.State == "" {
			w.State = Checked
			for _, name := range w.Repositories {
				if r := a[strings.ToLower(name)]; r.State != Checked {
					w.State, w.Cause = r.State, r.Cause
					break
				}
			}
		}
		// A package that the second round did not finish in time is still open because of the limit.
		if w.State == Failed && w.Cause == timeLimit && w.limit.reason != "" {
			w.State, w.Cause = w.limit.reason, w.limit.cause
		}
	}
}

// Fetch asks the publishers of the installed public packages. It sends nothing for the others.
func Fetch(ctx context.Context, o Options, installed []Installed, gaps []Gap) Saved {
	c := newClient(o)
	saved := Saved{Schema: Schema, Keyed: o.Token != "", Packages: []Package{}, Repositories: []Repository{},
		NotPublic: []Private{}, Gaps: append([]Gap{}, gaps...)}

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

	answers := answers{}
	answers.check(ctx, c, packages)
	// Everything that can be reached is answered before the wait, so the wait costs no package.
	limited := slices.DeleteFunc(slices.Clone(packages), func(w *wanted) bool { return w.State != RateLimited })
	if len(limited) > 0 && c.waitForLimits(ctx) {
		for _, w := range limited {
			w.limit, w.State, w.Cause = problem{w.State, w.Cause}, "", ""
		}
		answers.check(ctx, c, limited)
	}

	for _, w := range packages {
		saved.Packages = append(saved.Packages, w.Package)
	}
	for _, answer := range answers {
		r := *answer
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
	saved.RetryAfter, _ = c.retryAfter()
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
