package langjs

import (
	"testing"

	"github.com/zazzcode/zazzles/scan/internal/analysis"
)

func TestRequestKeyOfEveryForm(t *testing.T) {
	for text, want := range map[string][2]string{
		"req.body":                 {"body", ""},
		"req.body.email":           {"body", "email"},
		"req.body?.email":          {"body", "email"},
		"query.email":              {"query", "email"},
		`req.headers["x-api-key"]`: {"headers", "x-api-key"},
		`req.body["member code"]`:  {"body", "member code"},
		"req.body['member.code']":  {"body", "member.code"},
		"req.body[`member code`]":  {"body", "member code"},
		`req.body ["full name"]`:   {"body", "full name"},
		`req.body["email[]"]`:      {"body", "email[]"},
		`req.body?.["full name"]`:  {"body", "full name"},
		"req.body.größe_email":     {"body", "größe_email"},
		"req.body[name]":           {"body", "name"},
		`req.body["a"].b`:          {"body", "a"},
	} {
		container, key := requestKey(analysis.Dependency{Source: analysis.Evidence{Text: text}})
		if container != want[0] || key != want[1] {
			t.Errorf("%s: container %q, key %q, want %q", text, container, key, want)
		}
	}
}
