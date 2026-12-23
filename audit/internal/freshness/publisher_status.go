package freshness

import (
	"context"
	"encoding/json"
	"time"

	"github.com/zazzcode/zazzles/audit/internal/model"
)

// PublisherStatus is a package's current abandonment on Packagist, or the reason it was not read.
type PublisherStatus struct {
	Abandoned   bool   `json:"abandoned"`
	Replacement string `json:"replacement,omitempty"`
	Reason      string `json:"reason,omitempty"`
}

var publisherStatusReasons = []string{"", "metadata_limit", "metadata_missing", "metadata_expired", "metadata_unavailable", "metadata_timeout"}

// publisherStatusTime bounds the wall time of these requests in one project, so a registry that
// does not answer cannot hold a run. Every package without an answer by then is unknown.
var publisherStatusTime = 2 * time.Minute

// ReadPublisherStatus reads the current abandonment of public Composer packages. It runs after
// the evaluation, so its requests never take a lookup from a recommendation. A document that the
// evaluation read is not requested again.
func (c *CandidateClient) ReadPublisherStatus(ctx context.Context, names []string) {
	if c.used.PublisherStatus == nil && len(names) > 0 {
		c.used.PublisherStatus = map[string]PublisherStatus{}
	}
	var asked, addresses []string
	for _, name := range names {
		if _, done := c.used.PublisherStatus[name]; done || !model.IsComposerPackage(name) {
			continue
		}
		if status, read := c.publisher[name]; read {
			c.used.PublisherStatus[name] = status
			continue
		}
		if c.limits.lookups == 0 || c.limits.metadata < 1 {
			c.used.PublisherStatus[name] = PublisherStatus{Reason: "metadata_limit"}
			continue
		}
		c.limits.lookups--
		asked, addresses = append(asked, name), append(addresses, "https://"+Packagist+"/p2/"+name+".json")
	}
	start := c.clock()
	ctx, stop := context.WithTimeout(ctx, publisherStatusTime)
	defer stop()
	results, statuses := make([]registryResult, len(asked)), make([]PublisherStatus, len(asked))
	c.registry.each(ctx, addresses, func(i int, result registryResult) {
		statuses[i] = packagistStatus(result.body, asked[i])
		result.body = nil
		results[i] = result
	})
	c.capture += c.clock().Sub(start)
	// The budget is charged in name order, whatever order the answers came in.
	for i, name := range asked {
		switch _, reason := c.charge(results[i]); reason {
		case "":
			c.used.PublisherStatus[name] = statuses[i]
		case offlineMiss:
			c.used.PublisherStatus[name] = PublisherStatus{Reason: "metadata_missing"}
		default:
			c.used.PublisherStatus[name] = PublisherStatus{Reason: reason}
		}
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
