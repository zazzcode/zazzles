package maven

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/mavenorder"
)

// described is one version of a package as its documents describe it.
type described struct {
	at    coordinates   // the coordinates after every relocation
	moved []coordinates // the coordinates that were relocated, the first first
	read  *reading      // nil when the documents give no dependencies
	// missing is the document that neither the project nor the registry holds: the package's own, or
	// a parent or an imported BOM of it.
	missing string
	// invalid says why a document of the package cannot be used. Maven warns, keeps the package
	// without dependencies and builds.
	invalid string
	// installed is the version that was read for one of Maven's words for "the newest", or "".
	installed string
}

// describe reads a package and follows its relocations. Only a failure of the registry, a bound and
// a bad file of the project are errors: what is wrong with a document of the registry marks the
// package and does not end the resolution.
func (r *reader) describe(ctx context.Context, c coordinates) (described, error) {
	if known, ok := r.descriptions[c]; ok {
		return known, nil
	}
	d := described{at: c}
	for visited := map[coordinates]bool{}; ; {
		concrete := d.at
		var err error
		if concrete.version, err = r.source.concreteVersion(ctx, d.at); err != nil {
			return d, err
		}
		if visited[concrete] {
			// The package stays where it was asked for: following the circle would never end.
			d = described{at: c, invalid: fmt.Sprintf("the relocations of %s form a cycle", c)}
			break
		}
		visited[concrete] = true
		read, err := r.readPackage(ctx, concrete)
		if err != nil {
			if d.missing, d.invalid, err = r.marked(ctx, concrete, err); err != nil {
				return d, err
			}
			break
		}
		to, moved := relocationOf(read, concrete)
		if !moved {
			d.read = read
			if concrete != d.at {
				d.installed = concrete.version
			}
			break
		}
		d.moved, d.at = append(d.moved, d.at), to
	}
	r.descriptions[c] = d
	return d, nil
}

func (r *reader) readPackage(ctx context.Context, c coordinates) (*reading, error) {
	p, err := r.source.at(ctx, c)
	if err != nil {
		return nil, err
	}
	return r.read(ctx, p)
}

// marked sorts the error of a package's documents: a document that is not held, a document that
// cannot be used, or an error that ends the resolution.
func (r *reader) marked(ctx context.Context, c coordinates, err error) (missing, invalid string, fatal error) {
	var absent *notHeld
	var unreadable *Unreadable
	switch {
	case errors.As(err, &absent):
		return absent.coordinates.String(), "", nil
	case ctx.Err() != nil, r.source.isMember(c):
		return "", "", err
	case errors.As(err, &unreadable) && !errors.Is(err, errTextTooLong):
		return "", "", err
	}
	return "", err.Error(), nil
}

// relocationOf returns the new coordinates of a package whose POM relocates it. What the
// relocation does not name stays.
func relocationOf(read *reading, from coordinates) (coordinates, bool) {
	named := read.model.pom.project.DistributionManagement.Relocation
	to := coordinates{
		group:    cmp.Or(read.model.text(string(named.GroupID)), from.group),
		artifact: cmp.Or(read.model.text(string(named.ArtifactID)), from.artifact),
		version:  cmp.Or(read.model.text(string(named.Version)), from.version),
	}
	return to, to != from
}

// versionsFor returns the versions that Maven reads for a requirement: the version itself, the one
// version of a range such as [1.0], or every listed version of another range, the lowest first.
// Only the last asks which versions exist.
func (r *reader) versionsFor(ctx context.Context, name string, asked mavenorder.Constraint) ([]string, error) {
	if !asked.Hard() {
		return []string{asked.String()}, nil
	}
	if only, ok := asked.Only(); ok {
		return []string{only}, nil
	}
	listed, err := r.source.versions(ctx, name)
	if err != nil {
		return nil, err
	}
	var within []mavenorder.Version
	for _, text := range listed {
		if v := mavenorder.Parse(text); asked.Contains(v) {
			within = append(within, v)
		}
	}
	if len(within) == 0 {
		return nil, fmt.Errorf("no version of %s is within %s", name, asked)
	}
	slices.SortStableFunc(within, mavenorder.Version.Compare)
	texts := make([]string, len(within))
	for i, v := range within {
		texts[i] = v.String()
	}
	return texts, nil
}
