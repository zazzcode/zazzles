package publisher

import (
	"net/url"
	"regexp"
	"strings"
)

// Reasons why a package was not checked. Checked is the state of one that was.
const (
	Checked            = "checked"
	NoRepository       = "no_repository"
	NotOnGitHub        = "not_on_github"
	NotPublic          = "not_public"
	RepositoryNotFound = "repository_not_found"
	NoAccess           = "no_access"
	RateLimited        = "rate_limited"
	Offline            = "offline"
	Failed             = "failed"
	ProjectNotAudited  = "project_not_audited"
	InventoryPartial   = "inventory_incomplete"
	// PublishedElsewhere is a package that GitHub's database has advisories for, although no advisory
	// of the repositories asked names it.
	PublishedElsewhere = "published_elsewhere"
	// NothingToAsk is the state of a run in which no installed package is proven public.
	NothingToAsk = "nothing_to_ask"
)

var (
	repositoryName = regexp.MustCompile(`^[A-Za-z0-9_.-]{1,100}/[A-Za-z0-9_.-]{1,100}$`)
	hostedForm     = regexp.MustCompile(`^(gitlab|bitbucket|gist):`)
	scpForm        = regexp.MustCompile(`^(?:git@)?([A-Za-z0-9.-]+):([^/].*)$`)
)

// validRepository reports an owner and a repository that are safe in a request path.
func validRepository(name string) bool {
	if !repositoryName.MatchString(name) {
		return false
	}
	for segment := range strings.SplitSeq(name, "/") {
		if segment == "." || segment == ".." {
			return false
		}
	}
	return true
}

// Address reads the repository address a package states and returns its owner/repository on
// github.com, or the reason why there is none. npm packages may also use npm's git and short forms.
func Address(raw string, npm bool) (repository, reason string) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", NoRepository
	}
	if npm {
		if short := strings.TrimSuffix(strings.TrimPrefix(raw, "github:"), ".git"); validRepository(short) {
			return short, ""
		}
		if hostedForm.MatchString(raw) {
			return "", NotOnGitHub
		}
		raw = strings.TrimPrefix(raw, "git+")
		if m := scpForm.FindStringSubmatch(raw); m != nil && !strings.Contains(raw, "://") {
			raw = "ssh://" + m[1] + "/" + m[2]
		}
	}
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.Scheme != "https" && (!npm || u.Scheme != "git" && u.Scheme != "ssh") {
		return "", NoRepository
	}
	if !strings.EqualFold(u.Host, "github.com") {
		return "", NotOnGitHub
	}
	name := strings.TrimSuffix(strings.TrimSuffix(strings.TrimPrefix(u.Path, "/"), "/"), ".git")
	if u.RawQuery != "" || u.Fragment != "" || !validRepository(name) {
		return "", NoRepository
	}
	return name, ""
}

// splitVendors maps the vendors that develop several packages in one repository and publish their
// advisories there. The package's own address names a read-only copy.
var splitVendors = map[string]string{
	"symfony": "symfony/symfony", "illuminate": "laravel/framework", "twig": "twigphp/Twig",
}

// publishing returns the repository that publishes for a package split from it, or "".
func publishing(ecosystem, name string) string {
	vendor, _, found := strings.Cut(name, "/")
	if ecosystem != "php" || !found {
		return ""
	}
	return splitVendors[strings.ToLower(vendor)]
}
