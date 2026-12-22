package judge

import (
	"bytes"
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

// TestEntryContextLeavesPrefixUnreadOut: the fact that the path of a route can lack a prefix
// is shown in reports and never sent. The request of a record is byte-identical with and
// without it, while the rest of the route's metadata is sent.
func TestEntryContextLeavesPrefixUnreadOut(t *testing.T) {
	c, _ := New("openai", "fixture-model", "fixture-token")
	u := xssClaim("raw")
	u.EntryID, u.InvocationContextID, u.EntryKind = "entry", "invocation", "http"
	route := &analysis.HTTPEntryMetadata{Method: "GET", Path: "/b", Framework: "express"}
	u.EntryFacts = &analysis.EntryPoint{ID: "entry", Kind: "http", InstanceID: "app", HTTP: route, Location: u.Sink}
	u.InvocationFacts = &analysis.InvocationContext{ID: "invocation", EntryID: "entry", DispatchBindingID: "binding"}
	u.DispatchFacts = &analysis.DispatchBinding{ID: "binding", EntryID: "entry", CallableID: "callable", Resolution: "resolved", Mechanism: "route_handler"}
	request := func(u analysis.CandidateUse) []byte {
		t.Helper()
		trace, err := c.Preview(u)
		if err != nil {
			t.Fatal(err)
		}
		return trace.Request
	}
	without := request(u)
	handed := *route
	handed.PrefixUnread = &analysis.Evidence{Kind: analysis.RouterHandoverEvidence, Text: "mount(app, a)", Span: analysis.Span{File: "server.js", StartLine: 3, EndLine: 3, StartByte: 40, EndByte: 53}, SHA256: "5e88d6e1b0e6c5bb6fb2a9cd1d6a3d3e0a7c0f6c3f6c1d4d6e1c6c3f5d6e1c6c"}
	entry := *u.EntryFacts
	entry.HTTP = &handed
	u.EntryFacts = &entry
	if with := request(u); !bytes.Equal(with, without) {
		t.Fatalf("the fact changed the request: %d and %d bytes, prefix_unread sent: %v", len(without), len(with), bytes.Contains(with, []byte("prefix_unread")))
	}
	if bytes.Contains(without, []byte("prefix_unread")) || !bytes.Contains(without, []byte(`\"path\":\"/b\"`)) {
		t.Fatalf("request of %d bytes: the route's metadata is not sent as before", len(without))
	}
	if handed.PrefixUnread == nil {
		t.Fatal("the request took the fact away from the entry")
	}
}
