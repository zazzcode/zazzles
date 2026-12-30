package freshness

import (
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
const needsReader = "needs/1"

// needsAnswer is what one file of a release states, or why it states nothing.
type needsAnswer struct {
	Needs  *[]string `json:"needs,omitempty"`
	Reason string    `json:"reason,omitempty"`
}

func (a needsAnswer) valid() bool {
	return validRequirements(a.Needs) && (a.Needs == nil) == slices.Contains([]string{model.PinSourceUnclear, model.PinSourceUnread,
		model.PinSourceLimit, model.NeedsUnreadable, "release_identity_unverified"}, a.Reason)
}

func neededKey(name, version, digest string) string {
	return needsReader + " " + TargetKey(name, version) + " sha256:" + digest
}

// statedNeeds reads what one file of a release states. The file counts only with the SHA-256 that PyPI gives
// for it, and what it states never changes. So the shared cache keeps the answer, and not the file, without an
// age limit. A file that could not be fetched leaves no answer.
func (c *CandidateClient) statedNeeds(digest, name, version string, fetch func() ([]byte, string), read func([]byte) (*[]string, string)) (*[]string, string) {
	const origin = "https://" + PyPIFiles
	key := neededKey(name, version, digest)
	entry := "needs/" + cachedir.Key(origin, key) + ".json"
	store := c.registry.store
	if held, ok := store.Get(cachedir.ReleaseFiles, entry, key, origin, nil); ok {
		var answer needsAnswer
		if json.Unmarshal(held.Body, &answer) == nil && answer.valid() {
			// The age of an answer that cannot change says nothing, so the run records the hit without one.
			store.Hit(cachedir.Registry, c.now)
			return answer.Needs, answer.Reason
		}
	}
	body, reason := fetch()
	if reason != "" {
		return nil, reason
	}
	if sum := sha256.Sum256(body); hex.EncodeToString(sum[:]) != digest {
		return nil, model.PinDigest
	}
	var answer needsAnswer
	answer.Needs, answer.Reason = read(body)
	if data, err := json.Marshal(answer); err == nil {
		store.Put(entry, cachedir.Entry{Source: cachedir.ReleaseFiles, Request: key, Origin: origin, FetchedAt: c.now, Status: http.StatusOK, Body: data})
	}
	return answer.Needs, answer.Reason
}
