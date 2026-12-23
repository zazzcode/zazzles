package langpy

import (
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysispacks"
)

// TestRedirectStartFacts: the reader records the fixed text before a value, and where the
// destination is the full address of the request. Anything that it cannot read exactly
// records nothing.
func TestRedirectStartFacts(t *testing.T) {
	root := t.TempDir()
	writeSource(t, root, "app.py", `from fastapi import FastAPI, Request
from fastapi.responses import RedirectResponse
from pydantic import BaseModel
app = FastAPI()
class Item(BaseModel):
    url: str
@app.get("/a")
def a(request: Request, note: str):
    return RedirectResponse(str(request.url.replace(path="/b")))
@app.get("/b")
def b(request: Request, host: str):
    return RedirectResponse(str(request.url.replace(netloc=host)))
@app.post("/c")
def c(item: Item):
    return RedirectResponse(item.url)
@app.get("/d")
def d(note: str):
    return RedirectResponse(f"/notes/{note}")
@app.get("/e")
def e(note: str):
    return RedirectResponse(url="/notes/%s/x" % note)
@app.get("/f")
def f(note: str):
    return RedirectResponse(note + "/notes/")
@app.get("/g")
def g(note: str):
    return RedirectResponse("/no\tes/" + note)
`)
	r, err := Analyze(root, "")
	if err != nil {
		t.Fatal(err)
	}
	want := map[int]string{9: analysispacks.DestinationOwnAddress + " request.url", 18: analysispacks.DestinationLiteralStart + " /notes/", 21: analysispacks.DestinationLiteralStart + " /notes/"}
	seen := 0
	for _, u := range usesOf(r, "open_redirect_candidate", "") {
		seen++
		got := ""
		for _, e := range u.Context {
			if e.Kind == analysispacks.DestinationLiteralStart || e.Kind == analysispacks.DestinationOwnAddress {
				got += e.Kind + " " + e.Text
			}
		}
		if got != want[u.Sink.Span.StartLine] {
			t.Errorf("line %d: %q, want %q", u.Sink.Span.StartLine, got, want[u.Sink.Span.StartLine])
		}
	}
	if seen < 6 {
		t.Errorf("%d redirects recorded", seen)
	}
}
