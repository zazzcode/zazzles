package freshness

import (
	"context"
	"encoding/json"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// PublisherStatus is a package's current abandonment on Packagist, or the reason it was not read.
type PublisherStatus struct {
	Abandoned   bool   `json:"abandoned"`
	Replacement string `json:"replacement,omitempty"`
	Reason      string `json:"reason,omitempty"`
}

var publisherStatusReasons = []string{"", "metadata_limit", "metadata_missing", "metadata_expired", "metadata_unavailable", "metadata_timeout"}

// ReadPublisherStatus reads the current abandonment of public Composer packages. It runs after
// the evaluation, so its requests never take a lookup from a recommendation.
func (c *CandidateClient) ReadPublisherStatus(ctx context.Context, names []string) {
	address := func(name string) string { return "https://" + Packagist + "/p2/" + name + ".json" }
	var addresses []string
	for _, name := range names {
		if _, read := c.used.PublisherStatus[name]; !read && len(addresses) < c.limits.lookups {
			addresses = append(addresses, address(name))
		}
	}
	if !c.offline && len(addresses) > 0 {
		start := c.clock()
		c.registry.warm(ctx, addresses)
		c.capture += c.clock().Sub(start)
	}
	if c.used.PublisherStatus == nil && len(names) > 0 {
		c.used.PublisherStatus = map[string]PublisherStatus{}
	}
	for _, name := range names {
		if _, read := c.used.PublisherStatus[name]; read {
			continue
		}
		status := PublisherStatus{Reason: "metadata_limit"}
		if c.limits.lookups > 0 {
			c.limits.lookups--
			document, reason := c.document(ctx, address(name))
			switch reason {
			case "":
				status = packagistStatus(document.body, name)
			case offlineMiss:
				status.Reason = "metadata_missing"
			default:
				status.Reason = reason
			}
		}
		c.used.PublisherStatus[name] = status
	}
}

// packagistStatus reads the newest release: Packagist writes the flag to every release of an
// abandoned package, and the first entry of a minified document holds every field.
func packagistStatus(body []byte, name string) PublisherStatus {
	var data struct {
		Packages map[string][]map[string]json.RawMessage `json:"packages"`
	}
	if json.Unmarshal(body, &data) != nil || len(data.Packages[name]) == 0 {
		return PublisherStatus{Reason: "metadata_unavailable"}
	}
	raw := data.Packages[name][0]["abandoned"]
	if len(raw) == 0 {
		return PublisherStatus{}
	}
	marked := candidateDeprecated(raw)
	if marked == nil {
		return PublisherStatus{Reason: "metadata_unavailable"}
	}
	status := PublisherStatus{Abandoned: *marked}
	var replacement string
	if *marked && json.Unmarshal(raw, &replacement) == nil {
		status.Replacement = model.CleanText(replacement)
	}
	return status
}
