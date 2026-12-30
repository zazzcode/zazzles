package freshness

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"slices"

	"github.com/zazzcode/zazzles/audit/internal/cachedir"
	"github.com/zazzcode/zazzles/audit/internal/model"
)

// needsReader is part of the key of each saved answer. Change it when a file can give another answer than
// before, so that no answer of an earlier build counts.
const needsReader = "needs/2"

// needsAnswer is what one file of a release states, or why it states nothing.
type needsAnswer struct {
	Needs  *[]string `json:"needs,omitempty"`
	Reason string    `json:"reason,omitempty"`
}

// valid says that the answer has either needs or one of the reasons that its kind of file can have.
func (a needsAnswer) valid(reasons []string) bool {
	if a.Needs != nil {
		return a.Reason == "" && validRequirements(a.Needs)
	}
	return slices.Contains(reasons, a.Reason)
}

// releaseFile is a file of a release that states its needs. fetch gets it, and read finds the needs in it or
// one of the reasons. Both work within the time of the search.
type releaseFile struct {
	digest  string
	fetch   func(context.Context) ([]byte, string)
	read    func(context.Context, []byte) (*[]string, string)
	reasons []string
}

func neededKey(name, version, digest string) string {
	return needsReader + " " + TargetKey(name, version) + " sha256:" + digest
}

// statedNeeds reads what one file of a release states. The file counts only with the SHA-256 that PyPI gives
// for it, and what it states never changes. So the shared cache keeps the answer, and not the file, without an
// age limit. A file that could not be fetched or read to its end leaves no answer.
func (c *CandidateClient) statedNeeds(ctx context.Context, name, version string, file releaseFile) (needs *[]string, reason string) {
	const origin = "https://" + PyPIFiles
	key := neededKey(name, version, file.digest)
	entry := "needs/" + cachedir.Key(origin, key) + ".json"
	store := c.registry.store
	if held, ok := store.Get(cachedir.ReleaseFiles, entry, key, origin, nil); ok {
		var answer needsAnswer
		if json.Unmarshal(held.Body, &answer) == nil && answer.valid(file.reasons) {
			// The age of an answer that cannot change says nothing, so the run records the hit without one.
			store.Hit(cachedir.Registry, c.now)
			return answer.Needs, answer.Reason
		}
	}
	reason = c.withinSet(ctx, func(bounded context.Context) string {
		body, failed := file.fetch(bounded)
		if failed != "" {
			return failed
		}
		if sum := sha256.Sum256(body); hex.EncodeToString(sum[:]) != file.digest {
			return model.PinDigest
		}
		answer := needsAnswer{}
		answer.Needs, answer.Reason = file.read(bounded, body)
		if data, err := json.Marshal(answer); err == nil && answer.valid(file.reasons) {
			store.Put(entry, cachedir.Entry{Source: cachedir.ReleaseFiles, Request: key, Origin: origin, FetchedAt: c.now, Status: http.StatusOK, Body: data})
		}
		needs = answer.Needs
		return answer.Reason
	})
	return needs, reason
}
