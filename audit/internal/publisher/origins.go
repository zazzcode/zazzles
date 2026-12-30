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

// Limits of one question. GitHub takes up to 1000 names, but refuses an address that is too long.
const (
	batch     = 100
	namesSize = 4000
)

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

// origins asks the GitHub Advisory Database about packages that no list of their repositories names.
// Such a list alone does not tell a package without advisories from one, such as a read-only copy,
// whose advisories are published in another place.
func (c *client) origins(ctx context.Context, packages []*wanted) []foundOrigin {
	found := make([]foundOrigin, len(packages))
	open := map[string][]int{}
	for i, w := range packages {
		if w.known != nil {
			found[i].origin = *w.known
			continue
		}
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
		count, size := batch, 0
		for _, i := range open[ecosystem] {
			names := spellings(ecosystem, packages[i].Name)
			more := len(url.QueryEscape(strings.Join(names, ",") + ","))
			if count+len(names) > batch || size+more > namesSize {
				questions, count, size = append(questions, nil), 0, 0
			}
			last := len(questions) - 1
			questions[last] = append(questions[last], i)
			count, size = count+len(names), size+more
		}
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
			body, _ := json.Marshal(known[n])
			// The token may have been written with escapes in the answer.
			if c.holdsToken(body) {
				found[i].problem = problem{Failed, UnrecognizedResponse}
				continue
			}
			found[i].origin, packages[i].known = known[n], &known[n]
			request, rel := originEntry(packages[i].Package)
			c.Store.Put(rel, cachedir.Entry{Source: cachedir.Publisher, Request: request, Origin: api, FetchedAt: c.FetchedAt, Status: http.StatusOK, Body: body})
		}
	})
	return found
}

// spellings returns the names to ask for. GitHub ignores case, but finds a Python name only with the
// separators its database uses, such as jaraco.context, and Audit knows the normalized name.
func spellings(ecosystem, name string) []string {
	if ecosystem != "python" || !strings.Contains(name, "-") {
		return []string{name}
	}
	return []string{name, strings.ReplaceAll(name, "-", "_"), strings.ReplaceAll(name, "-", ".")}
}

func originEntry(p Package) (request, rel string) {
	request = "advisories " + p.Ecosystem + " " + p.Name
	return request, "publisher/" + cachedir.Key(api, request) + ".json"
}

// knownOrigins asks for the reviewed advisories of packages of one ecosystem.
func (c *client) knownOrigins(ctx context.Context, ecosystem string, names []string) ([]origin, *problem) {
	out := make([]origin, len(names))
	var asked []string
	for _, name := range names {
		asked = append(asked, spellings(ecosystem, name)...)
	}
	next := api + "/advisories?per_page=100&ecosystem=" + feedName(ecosystem) + "&affects=" + url.QueryEscape(strings.Join(asked, ","))
	for page := 0; next != ""; page++ {
		if page == maxPages {
			return nil, &problem{Failed, TooManyPages}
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
			return nil, &problem{Failed, UnrecognizedResponse}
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
			return nil, &problem{Failed, UnrecognizedResponse}
		}
	}
	for i := range out {
		slices.Sort(out[i].Repositories)
	}
	return out, nil
}
