package publisher

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
)

// batch is the number of package names in one question. GitHub takes up to 1000.
const batch = 100

// origin says where the known advisories of a package were published. Known without a repository
// means that GitHub's database has advisories for it and does not say where they come from.
type origin struct {
	Known        bool     `json:"known"`
	Repositories []string `json:"repositories,omitempty"`
}

type foundOrigin struct {
	origin
	problem
}

var advisoryAddress = regexp.MustCompile(`^https://api\.github\.com/repos/([^/]+/[^/]+)/security-advisories/GHSA-[0-9a-z-]+$`)

// origins asks the GitHub Advisory Database about packages whose own repositories publish nothing.
// An empty list alone does not tell a package without advisories from one, such as a read-only
// copy, whose advisories are published in another place.
func (c *client) origins(ctx context.Context, packages []*wanted) []foundOrigin {
	found := make([]foundOrigin, len(packages))
	open := map[string][]int{}
	for i, w := range packages {
		request, rel := originEntry(w.Package)
		if e, ok := c.cached(cachedir.Publisher, rel, request, api); ok {
			var saved origin
			if json.Unmarshal(e.Body, &saved) == nil && !slices.ContainsFunc(saved.Repositories, func(name string) bool { return !validRepository(name) }) {
				c.Store.Hit(cachedir.Publisher, e.FetchedAt)
				found[i].origin = saved
				continue
			}
		}
		if c.Offline {
			found[i].reason = Offline
			continue
		}
		open[w.Ecosystem] = append(open[w.Ecosystem], i)
	}
	var questions [][]int
	for _, ecosystem := range []string{"npm", "php", "python"} {
		questions = slices.AppendSeq(questions, slices.Chunk(open[ecosystem], batch))
	}
	each(questions, func(asked []int) {
		names := make([]string, len(asked))
		for n, i := range asked {
			names[n] = packages[i].Name
		}
		known, failed := c.knownOrigins(ctx, packages[asked[0]].Ecosystem, names)
		for n, i := range asked {
			if failed != nil {
				found[i].problem = *failed
				continue
			}
			found[i].origin = known[n]
			request, rel := originEntry(packages[i].Package)
			body, _ := json.Marshal(known[n])
			c.Store.Put(rel, cachedir.Entry{Source: cachedir.Publisher, Request: request, Origin: api, FetchedAt: c.FetchedAt, Status: http.StatusOK, Body: body})
		}
	})
	return found
}

func originEntry(p Package) (request, rel string) {
	request = "advisories " + p.Ecosystem + " " + p.Name
	return request, "publisher/" + cachedir.Key(api, request) + ".json"
}

// knownOrigins asks for the reviewed advisories of packages of one ecosystem.
func (c *client) knownOrigins(ctx context.Context, ecosystem string, names []string) ([]origin, *problem) {
	out := make([]origin, len(names))
	next := api + "/advisories?per_page=100&ecosystem=" + feedName(ecosystem) + "&affects=" + url.QueryEscape(strings.Join(names, ","))
	for page := 0; next != ""; page++ {
		if page == maxPages {
			return nil, &problem{Failed, "too many pages"}
		}
		got, failed := c.get(ctx, next, cachedir.Publisher)
		if failed != nil {
			return nil, failed
		} else if got.status != http.StatusOK {
			return nil, &problem{Failed, fmt.Sprintf("HTTP %d", got.status)}
		}
		var advisories []struct {
			Address         string `json:"repository_advisory_url"`
			Withdrawn       string `json:"withdrawn_at"`
			Vulnerabilities []struct {
				Package struct {
					Ecosystem string `json:"ecosystem"`
					Name      string `json:"name"`
				} `json:"package"`
			} `json:"vulnerabilities"`
		}
		if json.Unmarshal(got.body, &advisories) != nil || advisories == nil {
			return nil, &problem{Failed, "unrecognized response"}
		}
		for _, a := range advisories {
			if a.Withdrawn != "" {
				continue
			}
			repository := ""
			if m := advisoryAddress.FindStringSubmatch(a.Address); m != nil && validRepository(m[1]) {
				repository = m[1]
			}
			for i, name := range names {
				for _, v := range a.Vulnerabilities {
					if v.Package.Ecosystem != feedName(ecosystem) || normalName(ecosystem, v.Package.Name) != normalName(ecosystem, name) {
						continue
					}
					out[i].Known = true
					if repository != "" && !slices.Contains(out[i].Repositories, repository) {
						out[i].Repositories = append(out[i].Repositories, repository)
					}
				}
			}
		}
		var linked bool
		if next, linked = nextPage(got.header); !linked {
			return nil, &problem{Failed, "unrecognized response"}
		}
	}
	for i := range out {
		slices.Sort(out[i].Repositories)
	}
	return out, nil
}
