package analysis

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

// TestEntryPrefixUnread: the fact that the path of a route can lack a prefix is one evidence
// of the kind router_handover with a place in the source; anything else is refused.
func TestEntryPrefixUnread(t *testing.T) {
	at := func(kind, text string) *Evidence {
		return &Evidence{Kind: kind, Text: text, SHA256: fmt.Sprintf("%x", sha256.Sum256([]byte(text))),
			Span: Span{File: "server.js", StartLine: 4, EndLine: 4, StartByte: 10, EndByte: 10 + len(text)}}
	}
	location := *at("entry_registration", "a.get('/b', show)")
	route := func(f *Evidence) EntryPoint {
		return EntryPoint{ID: "entry:1", Kind: "http", InstanceID: "app", Location: location, HTTP: &HTTPEntryMetadata{Method: "GET", Path: "/b", PrefixUnread: f}}
	}
	for name, f := range map[string]*Evidence{"without the fact": nil, "with the fact": at(RouterHandoverEvidence, "mount(app, a)")} {
		if err := validateEntryPoint(route(f), entryCatalogIndex{}); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
	noPlace := at(RouterHandoverEvidence, "mount(app, a)")
	noPlace.Span = Span{}
	noHash := at(RouterHandoverEvidence, "mount(app, a)")
	noHash.SHA256 = "x"
	for name, f := range map[string]*Evidence{
		"another kind":     at("router_mount", "app.use('/a', a)"),
		"no place":         noPlace,
		"no hash":          noHash,
		"an absolute path": {Kind: RouterHandoverEvidence, Text: "x", SHA256: at("", "x").SHA256, Span: Span{File: "/etc/x.js", StartLine: 1, EndLine: 1}},
	} {
		if validateEntryPoint(route(f), entryCatalogIndex{}) == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}
