package report

import (
	"html"
	"strings"
	"testing"

	"github.com/zazzcode/zazzles/audit/internal/digest"
)

// TestQueryCommandsQuoteTheID: an ID holds a member directory from the repository, so every
// query command quotes it, and an ID that cannot be printed exactly gets no command.
func TestQueryCommandsQuoteTheID(t *testing.T) {
	const advisory = "GHSA-zzzz-zzzz-zzzz"
	sites := map[string]func(id string) string{
		"row": func(id string) string {
			var row tableRow
			rowDetail(&row, digest.Record{ID: id}, nil, true)
			return string(row.Fallback)
		},
		"left open line": func(id string) string {
			return string(lineFallback([]digest.Record{{Kind: digest.KindDependency, ID: id}}, "", id))
		},
		"cause line": func(id string) string {
			return string(lineFallback([]digest.Record{{Kind: digest.KindDependency, ID: id, Residual: []digest.ResidualCause{{ID: "left:zz"}}}}, "", "left:zz"))
		},
		"advisory": func(id string) string {
			out := recordFallback([]digest.Record{{Kind: digest.KindDependency, ID: id, Advisories: &digest.AdvisoryRefs{IDs: []string{advisory}}}}, advisory)
			if len(out) != 1 {
				t.Fatalf("%d lines", len(out))
			}
			return string(out[0])
		},
	}
	for name, render := range sites {
		for _, id := range []string{
			"dep:package.json:zz-a",
			"dep:packages/zz;zz-run/package.json:zz-a",
			"dep:packages/$(zz-run)/package.json:zz-a",
			"dep:packages/zz && zz-run | zz/package.json:zz-a",
			"dep:packages/\"zz\" <zz>\\/package.json:zz-a",
			"dep:packages/zé/package.json:zz-a",
		} {
			want := "<code>audit query dep &#39;" + html.EscapeString(id) + "&#39;</code> after the bundle is replayed with <code>audit ingest --raw</code>."
			if got := render(id); !strings.Contains(got, want) {
				t.Errorf("%s: %s\nwant %s", name, got, want)
			}
		}
		for _, id := range []string{
			"dep:packages/zz'; zz-run; '/package.json:zz-a",
			"dep:packages/zz`zz-run`/package.json:zz-a",
			"dep:packages/zz\nzz-run/package.json:zz-a",
			"dep:packages/zz\u202ezz/package.json:zz-a",
			"dep:packages/zz\xffzz/package.json:zz-a",
		} {
			got := render(id)
			if strings.Contains(got, "audit query") || !strings.Contains(got, "no query command") || !strings.Contains(got, "<code>audit ingest --raw</code>") {
				t.Errorf("%s with %q: %s", name, id, got)
			}
		}
	}
}
